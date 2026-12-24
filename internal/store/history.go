package store

import (
	"context"
	"time"
)

// History is one year of habit days, in whole weeks: like week numbers, a
// week belongs to the year its Thursday is in.
type History struct {
	Year  int    `json:"year"`
	Start string `json:"start"` // the Monday of its first week
	Weeks int    `json:"weeks"` // 52 or 53
	// Since is the first day any habit counts from, in any year; nil without habits.
	Since *string `json:"since"`
	// Adherence and Trend count the habits that aren't archived (see
	// weekTally). Trend has one value a week up to the current one; nil = no
	// chances that week.
	Adherence *float64       `json:"adherence"`
	Trend     []*float64     `json:"trend"`
	Habits    []HabitHistory `json:"habits"`
}

// HabitHistory is the days one habit was done in the year. An archived habit
// has no adherence: nothing says when it stopped counting.
type HabitHistory struct {
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	Archived  bool     `json:"archived"`
	Since     string   `json:"since"`
	Adherence *float64 `json:"adherence"`
	Days      []string `json:"days"` // done, oldest first
}

// YearOf is the year day's week belongs to.
func YearOf(day time.Time) int {
	year, _ := day.ISOWeek()
	return year
}

// History returns a year's habit days up to today: habits in dashboard order
// that had started by then, and after them the archived ones done that year.
func (s *Store) History(ctx context.Context, year int, today time.Time) (*History, error) {
	// 4 January is always in the first week.
	start := mondayOf(time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC))
	next := mondayOf(time.Date(year+1, 1, 4, 0, 0, 0, 0, time.UTC))
	asOf := next.AddDate(0, 0, -1)
	if today.Before(asOf) {
		asOf = today
	}
	out := &History{
		Year: year, Start: start.Format(time.DateOnly), Weeks: days(start, next) / 7,
		Trend: []*float64{}, Habits: []HabitHistory{},
	}

	all, err := s.Habits(ctx, today)
	if err != nil {
		return nil, err
	}
	done, err := s.doneDays(ctx, start, asOf)
	if err != nil {
		return nil, err
	}
	var habits []Habit
	var archived []HabitHistory
	for _, h := range all {
		if out.Since == nil || h.Since < *out.Since {
			out.Since = &h.Since
		}
		row := HabitHistory{Key: h.Key, Name: h.Name, Archived: h.Archived, Since: h.Since, Days: done[h.Key]}
		switch {
		case h.Archived:
			if len(row.Days) > 0 {
				archived = append(archived, row)
			}
		case !h.targets[0].since.After(asOf):
			if row.Days == nil {
				row.Days = []string{}
			}
			habits = append(habits, h)
			out.Habits = append(out.Habits, row)
		}
	}

	var sum tally
	per := make([]tally, len(habits))
	for m := start; !m.After(asOf); m = m.AddDate(0, 0, 7) {
		var week tally
		for i, h := range habits {
			t, err := s.weekTally(ctx, h, m, asOf, today)
			if err != nil {
				return nil, err
			}
			per[i].add(t)
			week.add(t)
		}
		sum.add(week)
		out.Trend = append(out.Trend, week.ratio())
	}
	out.Adherence = sum.ratio()
	for i := range per {
		out.Habits[i].Adherence = per[i].ratio()
	}
	out.Habits = append(out.Habits, archived...)
	return out, nil
}

// doneDays lists the days each habit was done from one day to another, both
// included, oldest first.
func (s *Store) doneDays(ctx context.Context, from, to time.Time) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT habit, date FROM habit_days WHERE status = 'done' AND date BETWEEN ? AND ? ORDER BY date",
		from.Format(time.DateOnly), to.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	done := map[string][]string{}
	for rows.Next() {
		var habit, date string
		if err := rows.Scan(&habit, &date); err != nil {
			return nil, err
		}
		done[habit] = append(done[habit], date)
	}
	return done, rows.Err()
}
