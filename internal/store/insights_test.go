package store

import (
	"context"
	"testing"
	"time"
)

func date(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func insightsFor(t *testing.T, s *Store, today string) Insights {
	t.Helper()
	w, err := s.Week(context.Background(), monday(t), date(t, today))
	if err != nil {
		t.Fatal(err)
	}
	return w.Insights
}

func TestStreakDays(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec("UPDATE habit_targets SET target = 7 WHERE habit = 'writing'"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"2026-11-14", "2026-11-15", "2026-11-16", "2026-11-17", "2026-11-18"} {
		put(t, s, "writing", d, ptr(StatusDone))
	}
	put(t, s, "writing", "2026-11-12", ptr(StatusDone)) // before the gap on the 13th

	// Today (19th) not written yet: the run up to yesterday still counts.
	in := insightsFor(t, s, "2026-11-19")
	if in.Streak == nil || in.Streak.Habit != "writing" || in.Streak.Count != 5 || in.Streak.Unit != "days" {
		t.Fatalf("streak: %+v", in.Streak)
	}
	// A day later, with yesterday missed, it's gone.
	if in := insightsFor(t, s, "2026-11-20"); in.Streak != nil {
		t.Fatalf("broken streak: %+v", in.Streak)
	}
	// Writing today extends it.
	put(t, s, "writing", "2026-11-19", ptr(StatusDone))
	if in := insightsFor(t, s, "2026-11-19"); in.Streak.Count != 6 {
		t.Fatalf("with today: %+v", in.Streak)
	}
}

func eq(a *float64, want float64) bool { return a != nil && *a == want }

func TestTrendAndAdherence(t *testing.T) {
	s := open(t)
	// Only workout (3 a week, from 7 Sep) has started.
	if _, err := s.db.Exec("UPDATE habit_targets SET since = '2027-01-04' WHERE habit != 'workout'"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{
		"2026-09-21",                                           // the stretch before
		"2026-10-20",                                           // 1 of 3
		"2026-11-10", "2026-11-11", "2026-11-12", "2026-11-13", // 4 of 3: the extra doesn't count
		"2026-11-16", // this week, so far
		"2026-11-19", // after today: outside
	} {
		put(t, s, "workout", d, ptr(StatusDone))
	}
	put(t, s, "workout", "2026-11-03", ptr(StatusPlanned)) // a lapsed plan changes nothing

	in := insightsFor(t, s, "2026-11-18")
	if in.AsOf != "2026-11-18" || len(in.Trend) != TrendWeeks {
		t.Fatalf("as of %s, trend %v", in.AsOf, in.Trend)
	}
	// Oldest first: the weeks of 28 Sep ... 16 Nov. This week 1 done with
	// Wednesday to Sunday left for the other 2: nothing missed yet.
	if !eq(in.Trend[0], 0) || !eq(in.Trend[3], 1.0/3) || !eq(in.Trend[5], 0) || !eq(in.Trend[6], 1) || !eq(in.Trend[7], 1) {
		t.Fatalf("trend: %v", in.Trend)
	}
	// 5 done; 3 missed in each of 5 empty weeks and 2 in the week of 19 Oct.
	// Before: from 7 Sep, 1 done of 9.
	if !eq(in.Adherence, 5.0/22) || !eq(in.PrevAdherence, 1.0/9) {
		t.Fatalf("adherence %v, prev %v", in.Adherence, in.PrevAdherence)
	}
	if len(in.Habits) != 3 || in.Habits[1].Adherence != nil {
		t.Fatalf("habits: %+v", in.Habits)
	}
	// The week under way neither counts nor breaks the run; last week met it.
	if w := in.Habits[0]; w.Streak != 1 || w.Unit != "weeks" || w.Target != 3 || !eq(w.Adherence, 5.0/22) {
		t.Fatalf("workout: %+v", w)
	}

	// A past week counts up to its Sunday.
	if in := insightsFor(t, s, "2026-12-30"); in.AsOf != "2026-11-22" {
		t.Fatalf("past week as of %s", in.AsOf)
	}
}

func TestWeeklyTarget(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	// Starting on Thursday keeps the full weekly target of 3.
	if _, err := s.CreateHabit(ctx, HabitInput{Name: "Guitar", Target: 3}, date(t, "2026-11-05")); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"2026-11-05", "2026-11-06", "2026-11-07",
		"2026-11-09", "2026-11-11", "2026-11-13", "2026-11-14", // 4 of 3: the extra one doesn't count
		"2026-11-16"} {
		put(t, s, "guitar", d, ptr(StatusDone))
	}
	week := func(today string) (HabitWeek, HabitInsight) {
		t.Helper()
		w, err := s.Week(ctx, monday(t), date(t, today))
		if err != nil {
			t.Fatal(err)
		}
		return w.Habits[3], w.Insights.Habits[3]
	}

	// Wednesday: 1 of 3 so far, with the rest of the week to do the other 2.
	h, g := week("2026-11-18")
	if h.Key != "guitar" || h.Target != 3 || !eq(g.Adherence, 1) || g.Streak != 2 || g.Unit != "weeks" {
		t.Fatalf("wednesday: %+v %+v", h, g)
	}
	// Saturday: still reachable on Saturday and Sunday.
	if _, g := week("2026-11-21"); g.Streak != 2 {
		t.Fatalf("saturday: %+v", g)
	}
	// Sunday morning: one can still be done today, the other is gone; the run is broken.
	if _, g := week("2026-11-22"); g.Streak != 0 || !eq(g.Adherence, 7.0/8) {
		t.Fatalf("sunday: %+v", g)
	}
	// Met by Friday (16th, 18th, 20th): the week counts toward the run before it ends.
	put(t, s, "guitar", "2026-11-18", ptr(StatusDone))
	put(t, s, "guitar", "2026-11-20", ptr(StatusDone))
	if _, g := week("2026-11-20"); g.Streak != 3 {
		t.Fatalf("met early: %+v", g)
	}
	// The week of 2 Nov shows guitar with its chosen target; the week before doesn't show it.
	w, err := s.Week(ctx, date(t, "2026-11-02"), date(t, "2026-11-20"))
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Habits) != 4 || w.Habits[3].Target != 3 {
		t.Fatalf("first week: %+v", w.Habits)
	}
	if w, _ := s.Week(ctx, date(t, "2026-10-26"), date(t, "2026-11-20")); len(w.Habits) != 3 {
		t.Fatalf("before it started: %+v", w.Habits)
	}
}

func TestStreakCountsByTheTargetThen(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	for _, d := range []string{"2026-11-09", "2026-11-10", "2026-11-11"} {
		put(t, s, "workout", d, ptr(StatusDone))
	}
	// Daily from the next week on.
	if _, err := s.UpdateHabit(ctx, "workout", HabitInput{Name: "Workout", Target: Daily}, date(t, "2026-11-17")); err != nil {
		t.Fatal(err)
	}
	streakOf := func(monday, today string) HabitInsight {
		w, err := s.Week(ctx, date(t, monday), date(t, today))
		if err != nil {
			t.Fatal(err)
		}
		return w.Insights.Habits[0]
	}
	// The week it met 3 still reads as a week's streak.
	if h := streakOf("2026-11-09", "2026-11-17"); h.Streak != 1 || h.Unit != "weeks" || h.Target != 3 {
		t.Fatalf("that week: %+v", h)
	}
	// This week counts days toward the daily target.
	put(t, s, "workout", "2026-11-16", ptr(StatusDone))
	if h := streakOf("2026-11-16", "2026-11-17"); h.Streak != 1 || h.Unit != "days" || h.Target != Daily {
		t.Fatalf("this week: %+v", h)
	}
}

func TestChangeTargetOnFirstSunday(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	sunday := date(t, "2026-11-22")
	in := HabitInput{Name: "Guitar", Target: 3}
	if _, err := s.CreateHabit(ctx, in, sunday); err != nil {
		t.Fatal(err)
	}
	in.Target = 5
	h, err := s.UpdateHabit(ctx, "guitar", in, sunday)
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.Week(ctx, monday(t), sunday)
	if err != nil {
		t.Fatal(err)
	}
	if w.Habits[3].Target != 5 || w.Insights.Habits[3].Target != 5 {
		t.Fatalf("grid and insights must reflect the edited target")
	}
	got, err := s.weekTally(ctx, h, monday(t), sunday, sunday)
	if err != nil || got != (tally{open: 1, missed: 4}) {
		t.Fatalf("Sunday tally: %+v, %v", got, err)
	}
}
