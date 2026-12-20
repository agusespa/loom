package store

import (
	"context"
	"time"
)

// Insights are the numbers the week grid can't show: how long each habit has
// kept going and how adherence moved over the last weeks. All are counted up
// to the week's "as of" day: today for the current week, otherwise its Sunday.
//
// Adherence is counted week by week (see weekTally) over every habit that
// isn't archived.
type Insights struct {
	AsOf   string     `json:"as_of"`
	Streak *Streak    `json:"streak"`
	Trend  []*float64 `json:"trend"` // adherence of the last TrendWeeks weeks, oldest first; nil = no chances
	// Adherence over the TrendWeeks weeks of the trend, and over the
	// TrendWeeks weeks before them.
	Adherence     *float64       `json:"adherence"`
	PrevAdherence *float64       `json:"prev_adherence"`
	Habits        []HabitInsight `json:"habits"`
}

// Streak is the longest current run among the habits. Daily habits count
// days in a row; the others weeks in a row that met their target (a week
// still under way keeps the run while it can still be met).
type Streak struct {
	Habit string `json:"habit"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Unit  string `json:"unit"` // "days" or "weeks"
}

// HabitInsight is one habit's streak and adherence, for the per-habit table.
type HabitInsight struct {
	Key           string   `json:"key"`
	Name          string   `json:"name"`
	Target        int      `json:"target"`
	Streak        int      `json:"streak"`
	Unit          string   `json:"unit"`
	Adherence     *float64 `json:"adherence"`
	PrevAdherence *float64 `json:"prev_adherence"`
}

const TrendWeeks = 8

// tally is what a habit (or several) did with its chances in a stretch:
// done, missed (can no longer be done), and open (still ahead).
type tally struct{ done, missed, open int }

func (t *tally) add(o tally) { t.done += o.done; t.missed += o.missed; t.open += o.open }

func (t tally) ratio() *float64 {
	if t.done+t.missed == 0 {
		return nil
	}
	a := float64(t.done) / float64(t.done+t.missed)
	return &a
}

func unit(target int) string {
	if target == Daily {
		return "days"
	}
	return "weeks"
}

// targetAsOf is the habit's target on day, or its first one before it began.
func (h Habit) targetAsOf(day time.Time) int {
	if t, ok := h.targetOn(day); ok {
		return t
	}
	return h.targets[0].target
}

func (s *Store) insights(ctx context.Context, habits []Habit, monday, today time.Time) (Insights, error) {
	asOf := monday.AddDate(0, 0, 6)
	if today.Before(asOf) {
		asOf = today
	}
	in := Insights{AsOf: asOf.Format(time.DateOnly), Habits: make([]HabitInsight, len(habits))}

	// stretch tallies TrendWeeks weeks ending with the week of last, per habit
	// and in all, and each week's sum.
	stretch := func(last time.Time) (per []tally, sum tally, weeks []tally, err error) {
		per = make([]tally, len(habits))
		for w := TrendWeeks - 1; w >= 0; w-- {
			start := last.AddDate(0, 0, -7*w)
			var week tally
			for i, h := range habits {
				t, err := s.weekTally(ctx, h, start, asOf, today)
				if err != nil {
					return nil, sum, nil, err
				}
				per[i].add(t)
				week.add(t)
			}
			sum.add(week)
			weeks = append(weeks, week)
		}
		return per, sum, weeks, nil
	}

	cur, curSum, weeks, err := stretch(monday)
	if err != nil {
		return in, err
	}
	prev, prevSum, _, err := stretch(monday.AddDate(0, 0, -7*TrendWeeks))
	if err != nil {
		return in, err
	}
	for _, w := range weeks {
		in.Trend = append(in.Trend, w.ratio())
	}
	in.Adherence, in.PrevAdherence = curSum.ratio(), prevSum.ratio()

	for i, h := range habits {
		// Counted by the target in force as of then, not today's.
		target := h.targetAsOf(asOf)
		n, err := s.streak(ctx, h, target, asOf, today)
		if err != nil {
			return in, err
		}
		in.Habits[i] = HabitInsight{
			Key: h.Key, Name: h.Name, Target: target, Streak: n, Unit: unit(target),
			Adherence: cur[i].ratio(), PrevAdherence: prev[i].ratio(),
		}
		if n > 0 && (in.Streak == nil || n > in.Streak.Count) {
			in.Streak = &Streak{Habit: h.Key, Name: h.Name, Count: n, Unit: unit(target)}
		}
	}
	return in, nil
}

// weekTally counts one habit's week starting monday, with days up to asOf.
// The habit does its goal for the week (see weekGoal) on any days. Days done
// count up to the goal; what is left of it is open while the week has days
// enough to do it (today among them until it's done: the day isn't over),
// and missed once it hasn't. Plans don't count either way: they are
// intentions, not the measure.
func (s *Store) weekTally(ctx context.Context, h Habit, monday, asOf, today time.Time) (tally, error) {
	var t tally
	goal, from, ok := h.weekGoal(monday)
	if !ok {
		return t, nil
	}
	sunday := monday.AddDate(0, 0, 6)
	to := sunday
	if asOf.Before(to) {
		to = asOf
	}
	if to.Before(from) {
		return t, nil
	}
	var done, doneToday int
	if err := s.db.QueryRowContext(ctx, `
		SELECT count(*), count(*) FILTER (WHERE date = ?)
		FROM habit_days WHERE habit = ? AND status = 'done' AND date BETWEEN ? AND ?`,
		today.Format(time.DateOnly), h.Key, from.Format(time.DateOnly), to.Format(time.DateOnly),
	).Scan(&done, &doneToday); err != nil {
		return t, err
	}
	left := 0 // days of the week still to come, today included until it's done
	switch {
	case today.After(sunday):
	case today.Before(from):
		left = days(from, sunday)
	default:
		left = days(today, sunday) - doneToday
	}
	t.done = min(done, goal)
	t.missed = max(0, goal-t.done-left)
	t.open = goal - t.done - t.missed
	return t, nil
}

// days counts the days from a to b, both included.
func days(a, b time.Time) int { return int(b.Sub(a).Hours()/24) + 1 }

// mondayOf returns the Monday starting day's week.
func mondayOf(day time.Time) time.Time {
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

// streak counts the habit's current run ending at asOf, in days for a daily
// target and in weeks otherwise.
func (s *Store) streak(ctx context.Context, h Habit, target int, asOf, today time.Time) (int, error) {
	if target == Daily {
		return s.dayStreak(ctx, h, asOf, asOf.Equal(today))
	}
	return s.weekStreak(ctx, h, asOf, today)
}

// weekStreak counts weeks in a row that met the target, back from asOf's
// week. A week still under way neither counts nor breaks the run until it
// has met its target or can no longer meet it.
func (s *Store) weekStreak(ctx context.Context, h Habit, asOf, today time.Time) (int, error) {
	n := 0
	for m := mondayOf(asOf); ; m = m.AddDate(0, 0, -7) {
		if _, _, ok := h.weekGoal(m); !ok {
			break
		}
		t, err := s.weekTally(ctx, h, m, asOf, today)
		if err != nil {
			return 0, err
		}
		if t.missed > 0 {
			break
		}
		if t.open == 0 {
			n++
		}
	}
	return n, nil
}

// dayStreak counts days in a row the habit was done. When asOf is today a
// habit not done yet still keeps yesterday's run: the day isn't over.
func (s *Store) dayStreak(ctx context.Context, h Habit, asOf time.Time, isToday bool) (int, error) {
	q := "SELECT date FROM habit_days WHERE habit = ? AND date <= ? AND status = 'done' ORDER BY date DESC"
	rows, err := s.db.QueryContext(ctx, q, h.Key, asOf.Format(time.DateOnly))
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()

	n := 0
	expect := asOf // the next date the run needs
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return 0, err
		}
		want := expect.Format(time.DateOnly)
		if n == 0 && isToday && date != want {
			expect = expect.AddDate(0, 0, -1) // today not done yet
			want = expect.Format(time.DateOnly)
		}
		if date != want {
			break
		}
		n++
		expect = expect.AddDate(0, 0, -1)
	}
	return n, rows.Err()
}
