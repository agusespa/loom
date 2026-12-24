package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrGoalNotFound means the goal does not exist.
var ErrGoalNotFound = errors.New("goal not found")

// What a goal is set for.
const (
	HorizonShortTerm = "short_term" // until it's done, usually by a due date
	HorizonPerennial = "perennial"  // ongoing
)

// How a goal went in a year.
const (
	OutcomeAchieved = "achieved"
	OutcomePartly   = "partly"
	OutcomeMissed   = "missed"
)

const maxGoalName = 500

var priorities = []string{"high", "mid", "low"} // stored as 1, 2, 3

// Goal is something to reach. Every year it's worked on ends with a result;
// it then carries on into the next year or is closed.
type Goal struct {
	ID       int64   `json:"id"`
	Horizon  string  `json:"horizon"` // short_term or perennial
	Name     string  `json:"name"`
	Priority *string `json:"priority"` // high, mid or low
	Due      *string `json:"due"`      // short-term goals only
	// Year is the one it's being worked on for: the first without a result.
	// Once that year is up for review (see PlanningYear), it's due one.
	Year     int          `json:"year"`
	ClosedOn *string      `json:"closed_on"` // nil while open
	Results  []YearResult `json:"results"`   // oldest first
	// Progress is the latest value in History, nil when there is none.
	Progress *float64        `json:"progress"` // 0-1
	History  []ProgressEntry `json:"history"`  // oldest first
}

// YearResult is how a goal went in one year.
type YearResult struct {
	Year    int    `json:"year"`
	Outcome string `json:"outcome"` // achieved, partly or missed
}

// ProgressEntry is the progress a goal had from a day on.
type ProgressEntry struct {
	Date     string  `json:"date"`
	Progress float64 `json:"progress"`
}

// GoalInput is a goal as the app creates or changes it. Progress, Results and
// Closed stay as they are when nil. Results replaces all of the goal's results.
type GoalInput struct {
	Horizon  string        `json:"horizon"`
	Name     string        `json:"name"`
	Priority *string       `json:"priority"`
	Due      *string       `json:"due"`
	Progress *float64      `json:"progress"`
	Results  *[]YearResult `json:"results"`
	Closed   *bool         `json:"closed"`
}

// PlanningYear is the year goals are being set for. From 15 December on that
// is the next one, and the year ending is up for review.
func PlanningYear(today time.Time) int {
	return today.AddDate(0, 0, 17).Year()
}

func (in *GoalInput) check(today time.Time) (priority *int, err error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > maxGoalName {
		return nil, invalid("goal name must be 1-%d characters", maxGoalName)
	}
	switch in.Horizon {
	case HorizonShortTerm, HorizonPerennial:
	default:
		return nil, invalid("horizon must be short_term or perennial")
	}
	if in.Due != nil {
		if in.Horizon != HorizonShortTerm {
			return nil, invalid("only a short-term goal has a due date")
		}
		if err := checkDate(*in.Due); err != nil {
			return nil, invalid("due must be a real date as YYYY-MM-DD")
		}
	}
	if in.Results != nil {
		seen := map[int]bool{}
		for _, r := range *in.Results {
			if r.Year < 2000 || r.Year > today.Year() {
				return nil, invalid("a result's year must be from 2000 to this year")
			}
			if seen[r.Year] {
				return nil, invalid("%d has more than one result", r.Year)
			}
			seen[r.Year] = true
			if !slices.Contains([]string{OutcomeAchieved, OutcomePartly, OutcomeMissed}, r.Outcome) {
				return nil, invalid("outcome must be achieved, partly or missed")
			}
		}
	}
	if in.Progress != nil {
		if err := checkProgress(*in.Progress); err != nil {
			return nil, err
		}
	}
	if in.Priority != nil {
		i := slices.Index(priorities, *in.Priority)
		if i < 0 {
			return nil, invalid("priority must be high, mid, low or null")
		}
		i++
		priority = &i
	}
	return priority, nil
}

func checkProgress(p float64) error {
	if math.IsNaN(p) || p < 0 || p > 1 {
		return invalid("progress must be between 0 and 1")
	}
	return nil
}

// closedOn is the day a goal closed today counts as closed: one closed with
// an earlier year's result ended with that year.
func closedOn(results []YearResult, today time.Time) string {
	if last := results[len(results)-1].Year; last < today.Year() {
		return fmt.Sprintf("%d-12-31", last)
	}
	return today.Format(time.DateOnly)
}

// Goals returns every goal, closed ones included: by priority, then due
// date, then least progress first.
func (s *Store) Goals(ctx context.Context) ([]Goal, error) {
	return listGoals(ctx, s.db, "")
}

// querier is the database or a transaction on it.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func getGoal(ctx context.Context, db querier, id int64) (Goal, error) {
	goals, err := listGoals(ctx, db, "WHERE id = ?", id)
	if err != nil {
		return Goal{}, err
	}
	if len(goals) == 0 {
		return Goal{}, ErrGoalNotFound
	}
	return goals[0], nil
}

func listGoals(ctx context.Context, db querier, where string, args ...any) ([]Goal, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, horizon, name, priority, due, from_year, closed_on FROM goals g `+where+`
		ORDER BY priority IS NULL, priority, due IS NULL, due,
			(SELECT progress FROM goal_progress p WHERE p.goal = g.id ORDER BY date DESC LIMIT 1), name, id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	goals := []Goal{}
	index := map[int64]int{}
	for rows.Next() {
		g := Goal{Results: []YearResult{}, History: []ProgressEntry{}}
		var priority *int
		if err := rows.Scan(&g.ID, &g.Horizon, &g.Name, &priority, &g.Due, &g.Year, &g.ClosedOn); err != nil {
			return nil, err
		}
		if priority != nil {
			p := priorities[*priority-1]
			g.Priority = &p
		}
		index[g.ID] = len(goals)
		goals = append(goals, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rrows, err := db.QueryContext(ctx, "SELECT goal, year, outcome FROM goal_results ORDER BY goal, year")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rrows.Close() }()
	for rrows.Next() {
		var id int64
		var r YearResult
		if err := rrows.Scan(&id, &r.Year, &r.Outcome); err != nil {
			return nil, err
		}
		if i, ok := index[id]; ok {
			goals[i].Results = append(goals[i].Results, r)
			goals[i].Year = max(goals[i].Year, r.Year+1)
		}
	}
	if err := rrows.Err(); err != nil {
		return nil, err
	}

	prows, err := db.QueryContext(ctx, "SELECT goal, date, progress FROM goal_progress ORDER BY goal, date")
	if err != nil {
		return nil, err
	}
	defer func() { _ = prows.Close() }()
	for prows.Next() {
		var id int64
		var e ProgressEntry
		if err := prows.Scan(&id, &e.Date, &e.Progress); err != nil {
			return nil, err
		}
		if i, ok := index[id]; ok {
			goals[i].History = append(goals[i].History, e)
			goals[i].Progress = &e.Progress
		}
	}
	return goals, prows.Err()
}

// CreateGoal adds a goal for the year being planned. today is the current
// tracker day, which its progress is recorded on.
func (s *Store) CreateGoal(ctx context.Context, in GoalInput, today time.Time) (Goal, error) {
	priority, err := in.check(today)
	if err != nil {
		return Goal{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Goal{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := s.nowMs()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO goals (horizon, name, priority, due, from_year, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.Horizon, in.Name, priority, in.Due, PlanningYear(today), now, now)
	if err != nil {
		return Goal{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Goal{}, err
	}
	return s.finishGoalWrite(ctx, tx, id, in, today)
}

// UpdateGoal changes a goal.
func (s *Store) UpdateGoal(ctx context.Context, id int64, in GoalInput, today time.Time) (Goal, error) {
	priority, err := in.check(today)
	if err != nil {
		return Goal{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Goal{}, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, "UPDATE goals SET horizon = ?, name = ?, priority = ?, due = ?, updated_at = ? WHERE id = ?",
		in.Horizon, in.Name, priority, in.Due, s.nowMs(), id)
	if err := changedGoal(res, err); err != nil {
		return Goal{}, err
	}
	return s.finishGoalWrite(ctx, tx, id, in, today)
}

// finishGoalWrite applies the parts of in that may be left out, commits and
// returns the goal.
func (s *Store) finishGoalWrite(ctx context.Context, tx *sql.Tx, id int64, in GoalInput, today time.Time) (Goal, error) {
	if in.Progress != nil {
		if err := recordProgress(ctx, tx, id, *in.Progress, today); err != nil {
			return Goal{}, err
		}
	}
	if in.Results != nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM goal_results WHERE goal = ?", id); err != nil {
			return Goal{}, err
		}
		for _, r := range *in.Results {
			if _, err := tx.ExecContext(ctx, "INSERT INTO goal_results (goal, year, outcome) VALUES (?, ?, ?)",
				id, r.Year, r.Outcome); err != nil {
				return Goal{}, err
			}
		}
	}
	g, err := getGoal(ctx, tx, id)
	if err != nil {
		return Goal{}, err
	}
	closed := g.ClosedOn != nil
	if in.Closed != nil {
		closed = *in.Closed
	}
	switch {
	case closed && len(g.Results) == 0:
		return Goal{}, invalid("a closed goal needs a result")
	case closed && g.ClosedOn == nil:
		_, err = tx.ExecContext(ctx, "UPDATE goals SET closed_on = ? WHERE id = ?", closedOn(g.Results, today), id)
	case !closed && g.ClosedOn != nil:
		// Taken up again. The years it was closed for aren't reviewed.
		year := today.Year()
		if (*g.ClosedOn)[:4] != today.Format("2006") {
			year = PlanningYear(today)
		}
		_, err = tx.ExecContext(ctx, "UPDATE goals SET closed_on = NULL, from_year = max(from_year, ?) WHERE id = ?", year, id)
	}
	if err != nil {
		return Goal{}, err
	}
	if g, err = getGoal(ctx, tx, id); err != nil {
		return Goal{}, err
	}
	return g, tx.Commit()
}

// SetGoalProgress records a goal's progress from today on.
func (s *Store) SetGoalProgress(ctx context.Context, id int64, progress float64, today time.Time) (Goal, error) {
	if err := checkProgress(progress); err != nil {
		return Goal{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Goal{}, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, "UPDATE goals SET updated_at = ? WHERE id = ?", s.nowMs(), id)
	if err := changedGoal(res, err); err != nil {
		return Goal{}, err
	}
	if err := recordProgress(ctx, tx, id, progress, today); err != nil {
		return Goal{}, err
	}
	g, err := getGoal(ctx, tx, id)
	if err != nil {
		return Goal{}, err
	}
	return g, tx.Commit()
}

// recordProgress keeps one value a day, and none for a day nothing changed.
func recordProgress(ctx context.Context, tx *sql.Tx, id int64, progress float64, today time.Time) error {
	date := today.Format(time.DateOnly)
	if _, err := tx.ExecContext(ctx, "DELETE FROM goal_progress WHERE goal = ? AND date >= ?", id, date); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO goal_progress (goal, date, progress) SELECT ?1, ?2, ?3
		WHERE ?3 IS NOT (SELECT progress FROM goal_progress WHERE goal = ?1 ORDER BY date DESC LIMIT 1)`,
		id, date, progress)
	return err
}

// DeleteGoal removes a goal with its results and progress history.
func (s *Store) DeleteGoal(ctx context.Context, id int64) error {
	return changedGoal(s.db.ExecContext(ctx, "DELETE FROM goals WHERE id = ?", id))
}

// changedGoal turns a write that matched no goal into ErrGoalNotFound.
func changedGoal(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrGoalNotFound
	}
	return nil
}
