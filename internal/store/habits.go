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

// Habit is something done on some days of the week toward a weekly target.
// Its days can be planned ahead; its usual days are planned each week.
type Habit struct {
	Key      string `json:"key"` // made from the name when it's created; never changes
	Name     string `json:"name"`
	Position int    `json:"position"`
	// Target is the days a week it should be done, 1-7: the one in force
	// today (in a HabitWeek, that week's).
	Target    int      `json:"target"`
	UsualDays []string `json:"usual_days"` // mon ... sun
	Since     string   `json:"since"`      // the first day it counts from
	Archived  bool     `json:"archived"`   // hidden from the dashboard, history kept
	DoneDays  int      `json:"done_days"`  // days ever done, so a delete can say what it loses

	targets []targetChange // oldest first; never empty
}

// targetChange is a target in force from since until the next one.
type targetChange struct {
	since  time.Time
	target int
}

// HabitInput is a habit as the app creates or changes it.
type HabitInput struct {
	Name      string   `json:"name"`
	Target    int      `json:"target"`
	UsualDays []string `json:"usual_days"`
	Archived  bool     `json:"archived"`
}

// Daily is the target of a habit done every day.
const Daily = 7

var dayNames = [7]string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// weekday is day's index in dayNames.
func weekday(day time.Time) int { return (int(day.Weekday()) + 6) % 7 }

func (in *HabitInput) check() (mask int, err error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 40 {
		return 0, invalid("habit name must be 1-40 characters")
	}
	if in.Target < 1 || in.Target > Daily {
		return 0, invalid("target must be 1-7 days a week")
	}
	for _, d := range in.UsualDays {
		i := slices.Index(dayNames[:], d)
		if i < 0 {
			return 0, invalid("usual days must be mon, tue, wed, thu, fri, sat or sun")
		}
		mask |= 1 << i
	}
	return mask, nil
}

func maskOf(days []string) int {
	mask := 0
	for _, d := range days {
		if i := slices.Index(dayNames[:], d); i >= 0 {
			mask |= 1 << i
		}
	}
	return mask
}

func daysOf(mask int) []string {
	days := []string{}
	for i, d := range dayNames {
		if mask&(1<<i) != 0 {
			days = append(days, d)
		}
	}
	return days
}

// targetOn is the target in force on day; false before the habit's first.
func (h Habit) targetOn(day time.Time) (int, bool) {
	t, ok := 0, false
	for _, c := range h.targets {
		if c.since.After(day) {
			break
		}
		t, ok = c.target, true
	}
	return t, ok
}

// weekGoal is what the habit should get done in the week starting monday,
// counting from the day from. In the week it starts the target shrinks to
// the share of the week left, so starting midweek isn't a failure. False
// when the habit hadn't started by the week's end.
func (h Habit) weekGoal(monday time.Time) (goal int, from time.Time, ok bool) {
	sunday := monday.AddDate(0, 0, 6)
	goal, ok = h.targetOn(sunday)
	if !ok {
		return 0, monday, false
	}
	from = monday
	if first := h.targets[0].since; first.After(monday) {
		from = first
		goal = max(1, int(math.Round(float64(goal)*float64(days(first, sunday))/7)))
	}
	return goal, from, true
}

// Habits returns every habit, archived ones included, in dashboard order,
// with the targets in force today.
func (s *Store) Habits(ctx context.Context, today time.Time) ([]Habit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT key, name, position, usual_days, archived,
			(SELECT count(*) FROM habit_days d WHERE d.habit = h.key AND d.status = 'done')
		FROM habits h ORDER BY position, key`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	habits := []Habit{}
	index := map[string]int{}
	for rows.Next() {
		var h Habit
		var mask int
		if err := rows.Scan(&h.Key, &h.Name, &h.Position, &mask, &h.Archived, &h.DoneDays); err != nil {
			return nil, err
		}
		h.UsualDays = daysOf(mask)
		index[h.Key] = len(habits)
		habits = append(habits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	trows, err := s.db.QueryContext(ctx, "SELECT habit, since, target FROM habit_targets ORDER BY habit, since")
	if err != nil {
		return nil, err
	}
	defer func() { _ = trows.Close() }()
	for trows.Next() {
		var key, since string
		var c targetChange
		if err := trows.Scan(&key, &since, &c.target); err != nil {
			return nil, err
		}
		if c.since, err = time.Parse(time.DateOnly, since); err != nil {
			return nil, err
		}
		if i, ok := index[key]; ok {
			habits[i].targets = append(habits[i].targets, c)
		}
	}
	if err := trows.Err(); err != nil {
		return nil, err
	}
	for i := range habits {
		h := &habits[i]
		if len(h.targets) == 0 { // can't happen: every habit is created with one
			return nil, fmt.Errorf("habit %s has no target", h.Key)
		}
		h.Since = h.targets[0].since.Format(time.DateOnly)
		var ok bool
		if h.Target, ok = h.targetOn(today); !ok {
			h.Target = h.targets[0].target
		}
	}
	return habits, nil
}

func (s *Store) habit(ctx context.Context, key string, today time.Time) (Habit, error) {
	habits, err := s.Habits(ctx, today)
	if err != nil {
		return Habit{}, err
	}
	for _, h := range habits {
		if h.Key == key {
			return h, nil
		}
	}
	return Habit{}, ErrNotFound
}

// CreateHabit adds a habit at the end of the list, counted from today. Its
// key is made from its name.
func (s *Store) CreateHabit(ctx context.Context, in HabitInput, today time.Time) (Habit, error) {
	mask, err := in.check()
	if err != nil {
		return Habit{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Habit{}, err
	}
	defer func() { _ = tx.Rollback() }()

	key, err := uniqueKey(ctx, tx, in.Name)
	if err != nil {
		return Habit{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO habits (key, name, position, usual_days)
		VALUES (?, ?, (SELECT coalesce(max(position), 0) + 1 FROM habits), ?)`,
		key, in.Name, mask); err != nil {
		return Habit{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO habit_targets (habit, since, target) VALUES (?, ?, ?)",
		key, today.Format(time.DateOnly), in.Target); err != nil {
		return Habit{}, err
	}
	if err := s.planHabit(ctx, tx, key, mask, today); err != nil {
		return Habit{}, err
	}
	if err := tx.Commit(); err != nil {
		return Habit{}, err
	}
	return s.habit(ctx, key, today)
}

// UpdateHabit changes a habit. A new target applies from this week on, so
// past weeks keep theirs. Usual days dropped lose the plans Loom made for
// them from today on, and days added are planned; the rest of the week stays
// as it is, plans cleared by hand included. Archiving drops Loom's plans from
// today on, and restoring plans the usual days again.
func (s *Store) UpdateHabit(ctx context.Context, key string, in HabitInput, today time.Time) (Habit, error) {
	mask, err := in.check()
	if err != nil {
		return Habit{}, err
	}
	before, err := s.habit(ctx, key, today)
	if err != nil {
		return Habit{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Habit{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "UPDATE habits SET name = ?, usual_days = ?, archived = ? WHERE key = ?",
		in.Name, mask, in.Archived, key); err != nil {
		return Habit{}, err
	}
	if in.Target != before.Target {
		monday := mondayOf(today).Format(time.DateOnly)
		// A target already set this week (or the first, if it started this
		// week) is corrected in place; otherwise the new one starts Monday.
		res, err := tx.ExecContext(ctx, "UPDATE habit_targets SET target = ? WHERE habit = ? AND since >= ?",
			in.Target, key, monday)
		if err != nil {
			return Habit{}, err
		}
		if n, err := res.RowsAffected(); err != nil {
			return Habit{}, err
		} else if n == 0 {
			if _, err := tx.ExecContext(ctx, "INSERT INTO habit_targets (habit, since, target) VALUES (?, ?, ?)",
				key, monday, in.Target); err != nil {
				return Habit{}, err
			}
		}
	}
	if err := s.replan(ctx, tx, before, mask, in.Archived, today); err != nil {
		return Habit{}, err
	}
	if err := tx.Commit(); err != nil {
		return Habit{}, err
	}
	return s.habit(ctx, key, today)
}

// DeleteHabit removes a habit and every day logged for it.
func (s *Store) DeleteHabit(ctx context.Context, key string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM habits WHERE key = ?", key)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ReorderHabits puts the habits in the order of keys, which must name every
// habit (archived ones too) once.
func (s *Store) ReorderHabits(ctx context.Context, keys []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var n int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM habits").Scan(&n); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, k := range keys {
		seen[k] = true
	}
	if len(keys) != n || len(seen) != n {
		return invalid("the order must name every habit once")
	}
	for i, k := range keys {
		res, err := tx.ExecContext(ctx, "UPDATE habits SET position = ? WHERE key = ?", i+1, k)
		if err != nil {
			return err
		}
		if m, err := res.RowsAffected(); err != nil {
			return err
		} else if m == 0 {
			return invalid("the order must name every habit once")
		}
	}
	return tx.Commit()
}

// PlanWeek plans the usual days left in today's week for every habit that
// hasn't had them planned this week yet. Run it after the week rolls over.
func (s *Store) PlanWeek(ctx context.Context, today time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, "SELECT key, usual_days FROM habits WHERE NOT archived AND usual_days != 0")
	if err != nil {
		return err
	}
	type plan struct {
		key  string
		mask int
	}
	var plans []plan
	for rows.Next() {
		var p plan
		if err := rows.Scan(&p.key, &p.mask); err != nil {
			_ = rows.Close()
			return err
		}
		plans = append(plans, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, p := range plans {
		if err := s.planHabit(ctx, tx, p.key, p.mask, today); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// replan brings this week's plans in line with a habit's new usual days
// (mask) or archived state.
func (s *Store) replan(ctx context.Context, tx *sql.Tx, before Habit, mask int, archived bool, today time.Time) error {
	key, monday := before.Key, mondayOf(today)
	switch {
	case archived && !before.Archived:
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM habit_days WHERE habit = ? AND status = 'planned' AND source = 'loom' AND date >= ?`,
			key, today.Format(time.DateOnly)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM planned_weeks WHERE habit = ? AND week = ?",
			key, monday.Format(time.DateOnly))
		return err
	case archived:
		return nil
	case before.Archived: // restored, so planned afresh
		return s.planHabit(ctx, tx, key, mask, today)
	}

	old := maskOf(before.UsualDays)
	for d := today; !d.After(monday.AddDate(0, 0, 6)); d = d.AddDate(0, 0, 1) {
		if (old&^mask)&(1<<weekday(d)) == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM habit_days WHERE habit = ? AND date = ? AND status = 'planned' AND source = 'loom'`,
			key, d.Format(time.DateOnly)); err != nil {
			return err
		}
	}
	// Once this week is planned, only the days added are new.
	var planned bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM planned_weeks WHERE habit = ? AND week = ?)",
		key, monday.Format(time.DateOnly)).Scan(&planned); err != nil {
		return err
	}
	if planned {
		return s.planDays(ctx, tx, key, mask&^old, today)
	}
	return s.planHabit(ctx, tx, key, mask, today)
}

// planHabit plans the habit's usual days from today to Sunday on days with
// nothing logged, once a week: a plan cleared by hand isn't made again.
func (s *Store) planHabit(ctx context.Context, tx *sql.Tx, key string, mask int, today time.Time) error {
	if mask == 0 {
		return nil
	}
	monday := mondayOf(today)
	res, err := tx.ExecContext(ctx, "INSERT INTO planned_weeks (habit, week) VALUES (?, ?) ON CONFLICT DO NOTHING",
		key, monday.Format(time.DateOnly))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	return s.planDays(ctx, tx, key, mask, today)
}

// planDays plans the days in mask from today to Sunday that have nothing logged.
func (s *Store) planDays(ctx context.Context, tx *sql.Tx, key string, mask int, today time.Time) error {
	monday := mondayOf(today)
	for d := today; !d.After(monday.AddDate(0, 0, 6)); d = d.AddDate(0, 0, 1) {
		if mask&(1<<weekday(d)) == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO habit_days (date, habit, status, source, updated_at) VALUES (?, ?, 'planned', 'loom', ?)
			ON CONFLICT DO NOTHING`, d.Format(time.DateOnly), key, s.nowMs()); err != nil {
			return err
		}
	}
	return nil
}

func habitExists(ctx context.Context, tx *sql.Tx, key string) error {
	var one int
	err := tx.QueryRowContext(ctx, "SELECT 1 FROM habits WHERE key = ?", key).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

var folds = strings.NewReplacer("å", "a", "ä", "a", "á", "a", "à", "a", "ö", "o", "ó", "o", "ø", "o",
	"é", "e", "è", "e", "ë", "e", "í", "i", "ü", "u", "ú", "u", "ñ", "n", "ç", "c")

// uniqueKey makes a key from a habit's name: lowercase letters, digits and _,
// with a number added if another habit has it.
func uniqueKey(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	var b strings.Builder
	for _, r := range folds.Replace(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteByte('_')
		}
	}
	base := strings.TrimSuffix(b.String(), "_")
	if base == "" || base[0] < 'a' {
		base = "habit_" + base
	}
	base = strings.TrimSuffix(base[:min(len(base), 28)], "_")
	for n := 1; n < 100; n++ {
		key := base
		if n > 1 {
			key = fmt.Sprintf("%s_%d", base, n)
		}
		switch err := habitExists(ctx, tx, key); {
		case errors.Is(err, ErrNotFound):
			return key, nil
		case err != nil:
			return "", err
		}
	}
	return "", invalid("too many habits named %q", name)
}
