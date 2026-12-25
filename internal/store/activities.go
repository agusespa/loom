package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrActivityNotFound means there is no such activity.
var ErrActivityNotFound = errors.New("activity not found")

// How much of an activity was done.
const (
	AmountNone    = "none"
	AmountLittle  = "little"
	AmountRegular = "regular"
)

const maxActivityName = 60

// ActivityDays is how many days, up to today, an activity's habit is counted
// over. It doesn't follow the month, so an early check-in sees a full one too.
const ActivityDays = 30

// Activity is something you do for a sphere.
type Activity struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Habit is the key of the habit that tracks it, or nil when each check-in
	// asks how much was done.
	Habit *string `json:"habit"`
	// Days is how many of the last ActivityDays days the habit was done; nil
	// without one.
	Days    *int     `json:"days"`
	Answers []Answer `json:"answers"` // oldest first, one a month at most
}

// Answer is how much of an activity was done, as of a check-in.
type Answer struct {
	Date   string `json:"date"`
	Amount string `json:"amount"` // none, little or regular
}

// ActivityInput is an activity as the app adds or changes it.
type ActivityInput struct {
	Name  string  `json:"name"`
	Habit *string `json:"habit"`
}

// AnswerInput is an answer as a check-in sends it.
type AnswerInput struct {
	ID     int64  `json:"id"`
	Amount string `json:"amount"`
}

func (s *Store) checkActivity(ctx context.Context, in *ActivityInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > maxActivityName {
		return invalid("activity name must be 1-%d characters", maxActivityName)
	}
	if in.Habit == nil {
		return nil
	}
	var known bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM habits WHERE key = ?)", *in.Habit).Scan(&known); err != nil {
		return err
	}
	if !known {
		return ErrNotFound
	}
	return nil
}

// CreateActivity adds an activity to the end of a sphere's list.
func (s *Store) CreateActivity(ctx context.Context, sphere string, in ActivityInput) (int64, error) {
	if !knownSphere(sphere) {
		return 0, ErrSphereNotFound
	}
	if err := s.checkActivity(ctx, &in); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, "INSERT INTO sphere_activities (sphere, name, habit) VALUES (?, ?, ?)",
		sphere, in.Name, in.Habit)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateActivity renames an activity or changes the habit it points to. Its
// answers stay.
func (s *Store) UpdateActivity(ctx context.Context, id int64, in ActivityInput) error {
	if err := s.checkActivity(ctx, &in); err != nil {
		return err
	}
	return changedActivity(s.db.ExecContext(ctx, "UPDATE sphere_activities SET name = ?, habit = ? WHERE id = ?",
		in.Name, in.Habit, id))
}

// DeleteActivity removes an activity with its answers. Its habit stays.
func (s *Store) DeleteActivity(ctx context.Context, id int64) error {
	return changedActivity(s.db.ExecContext(ctx, "DELETE FROM sphere_activities WHERE id = ?", id))
}

func changedActivity(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return ErrActivityNotFound
}

// activities returns each sphere's activities, in the order they were added.
func (s *Store) activities(ctx context.Context, today time.Time) (map[string][]Activity, error) {
	answers := map[int64][]Answer{}
	arows, err := s.db.QueryContext(ctx, "SELECT activity, date, amount FROM activity_answers ORDER BY date")
	if err != nil {
		return nil, err
	}
	defer func() { _ = arows.Close() }()
	for arows.Next() {
		var id int64
		var a Answer
		if err := arows.Scan(&id, &a.Date, &a.Amount); err != nil {
			return nil, err
		}
		answers[id] = append(answers[id], a)
	}
	if err := arows.Err(); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sphere, name, habit, CASE WHEN habit IS NOT NULL THEN
			(SELECT count(*) FROM habit_days d
			 WHERE d.habit = a.habit AND d.status = 'done' AND d.date > ? AND d.date <= ?) END
		FROM sphere_activities a ORDER BY id`,
		today.AddDate(0, 0, -ActivityDays).Format(time.DateOnly), today.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	bySphere := map[string][]Activity{}
	for rows.Next() {
		var sphere string
		a := Activity{Answers: []Answer{}}
		if err := rows.Scan(&a.ID, &sphere, &a.Name, &a.Habit, &a.Days); err != nil {
			return nil, err
		}
		a.Answers = append(a.Answers, answers[a.ID]...)
		bySphere[sphere] = append(bySphere[sphere], a)
	}
	return bySphere, rows.Err()
}

// recordAnswers saves a check-in's answers for the activities of a sphere,
// replacing this month's. Activities left out keep the answer they have.
func recordAnswers(ctx context.Context, tx *sql.Tx, sphere string, answers []AnswerInput, date string) error {
	for _, a := range answers {
		if !slices.Contains([]string{AmountNone, AmountLittle, AmountRegular}, a.Amount) {
			return invalid("amount must be none, little or regular")
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO activity_answers (activity, date, amount)
			SELECT id, ?, ? FROM sphere_activities WHERE id = ? AND sphere = ?
			ON CONFLICT (activity, substr(date, 1, 7)) DO UPDATE SET date = excluded.date, amount = excluded.amount`,
			date, a.Amount, a.ID, sphere)
		if err := changedActivity(res, err); err != nil {
			return err
		}
	}
	return nil
}
