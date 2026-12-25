package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func TestCreateHabit(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	today := date(t, "2026-11-18")
	for _, tc := range []struct{ name, key string }{
		{"Guitar practice", "guitar_practice"},
		{"Guitar  practice!", "guitar_practice_2"},
		{"Läsa", "lasa"},
		{"100 push-ups", "habit_100_push_ups"},
	} {
		h, err := s.CreateHabit(ctx, HabitInput{Name: tc.name, Target: 3, UsualDays: []string{"mon", "thu"}}, today)
		if err != nil {
			t.Fatal(err)
		}
		if h.Key != tc.key || h.Target != 3 || h.Since != "2026-11-18" || !slices.Equal(h.UsualDays, []string{"mon", "thu"}) {
			t.Fatalf("%s: %+v", tc.name, h)
		}
	}
	habits, err := s.Habits(ctx, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(habits) != 7 || habits[3].Key != "guitar_practice" || habits[6].Position != 7 {
		t.Fatalf("habits: %+v", habits)
	}
	for _, bad := range []HabitInput{
		{Name: " ", Target: 3},
		{Name: "Guitar", Target: 0},
		{Name: "Guitar", Target: 8},
		{Name: "Guitar", Target: 3, UsualDays: []string{"monday"}},
	} {
		var verr *ValidationError
		if _, err := s.CreateHabit(ctx, bad, today); !errors.As(err, &verr) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
}

func TestTargetHistory(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	in := HabitInput{Name: "Workout", Target: 5}
	if _, err := s.UpdateHabit(ctx, "workout", in, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	in.Target = 4 // changed again the same week: corrected in place
	h, err := s.UpdateHabit(ctx, "workout", in, date(t, "2026-11-19"))
	if err != nil || h.Target != 4 || h.Since != "2026-09-07" {
		t.Fatalf("%v %+v", err, h)
	}
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM habit_targets WHERE habit = 'workout'").Scan(&n); err != nil || n != 2 {
		t.Fatalf("targets: %d %v", n, err)
	}
	// Last week keeps the old target; this week has the new one.
	for start, want := range map[string]int{"2026-11-09": 3, "2026-11-16": 4} {
		w, err := s.Week(ctx, date(t, start), date(t, "2026-11-19"))
		if err != nil {
			t.Fatal(err)
		}
		if w.Habits[0].Target != want {
			t.Fatalf("week of %s: %d", start, w.Habits[0].Target)
		}
	}
	if _, err := s.UpdateHabit(ctx, "juggling", in, date(t, "2026-11-19")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown habit: %v", err)
	}
}

func plans(t *testing.T, s *Store, habit string) map[string]string {
	t.Helper()
	rows, err := s.db.Query("SELECT date, source FROM habit_days WHERE habit = ? AND status = 'planned'", habit)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]string{}
	for rows.Next() {
		var d, src string
		if err := rows.Scan(&d, &src); err != nil {
			t.Fatal(err)
		}
		got[d] = src
	}
	return got
}

func TestUsualDays(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	in := HabitInput{Name: "Guitar", Target: 3, UsualDays: []string{"mon", "wed", "fri"}}
	// Added on Wednesday: the usual days left this week are planned at once.
	if _, err := s.CreateHabit(ctx, in, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); len(got) != 2 || got["2026-11-18"] != SourceLoom || got["2026-11-20"] != SourceLoom {
		t.Fatalf("this week: %v", got)
	}
	// A plan cleared by hand isn't made again.
	put(t, s, "guitar", "2026-11-20", nil)
	if err := s.PlanWeek(ctx, date(t, "2026-11-19")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); len(got) != 1 {
		t.Fatalf("after clearing: %v", got)
	}
	// Next week is planned once it starts, around what's already logged.
	put(t, s, "guitar", "2026-11-25", ptr(StatusDone))
	put(t, s, "guitar", "2026-11-28", ptr(StatusPlanned))
	if err := s.PlanWeek(ctx, date(t, "2026-11-23")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); got["2026-11-23"] != SourceLoom || got["2026-11-27"] != SourceLoom || len(got) != 4 {
		t.Fatalf("next week: %v", got)
	}
	// New usual days on Tuesday replace Loom's plans from today on; plans made by hand stay.
	in.UsualDays = []string{"tue", "thu"}
	if _, err := s.UpdateHabit(ctx, "guitar", in, date(t, "2026-11-24")); err != nil {
		t.Fatal(err)
	}
	got := plans(t, s, "guitar")
	want := map[string]string{"2026-11-18": "loom", "2026-11-23": "loom", "2026-11-24": "loom", "2026-11-26": "loom", "2026-11-28": "n8n"}
	if len(got) != len(want) {
		t.Fatalf("new days: %v", got)
	}
	for d, src := range want {
		if got[d] != src {
			t.Fatalf("new days: %v", got)
		}
	}
	// Archived on Wednesday: its plans from today on go (Tuesday's stays), and nothing new is planned.
	in.Archived = true
	if _, err := s.UpdateHabit(ctx, "guitar", in, date(t, "2026-11-25")); err != nil {
		t.Fatal(err)
	}
	if err := s.PlanWeek(ctx, date(t, "2026-11-30")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); len(got) != 4 || got["2026-11-24"] != "loom" || got["2026-11-28"] != "n8n" {
		t.Fatalf("archived: %v", got)
	}
}

func TestArchivedHabitKeepsHistoryOffTheDashboard(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	put(t, s, "workout", "2026-11-16", ptr(StatusDone))
	if _, err := s.UpdateHabit(ctx, "dance", HabitInput{Name: "Dance", Target: 4, Archived: true}, monday(t)); err != nil {
		t.Fatal(err)
	}
	w, err := s.Week(ctx, monday(t), monday(t).AddDate(0, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Habits) != 2 || w.Habits[1].Key != "writing" || len(w.Insights.Habits) != 2 {
		t.Fatalf("habits: %+v", w.Habits)
	}
	// Dance's 4 no longer count against the week. Sunday, with a day left
	// for one more each: workout 1 of 3 (1 missed), writing 0 of 4 (3 missed).
	if w.Summary.Done != 1 || w.Summary.Missed != 4 || w.Summary.Open != 2 {
		t.Fatalf("summary: %+v", w.Summary)
	}
}

func TestDeleteHabit(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	put(t, s, "dance", "2026-11-16", ptr(StatusDone))
	put(t, s, "dance", "2026-11-17", ptr(StatusDone))
	habits, _ := s.Habits(ctx, monday(t))
	if habits[1].DoneDays != 2 {
		t.Fatalf("done days: %+v", habits[1])
	}
	if err := s.DeleteHabit(ctx, "dance"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"habits WHERE key", "habit_days WHERE habit", "habit_targets WHERE habit"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table + " = 'dance'").Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d %v", table, n, err)
		}
	}
	if err := s.DeleteHabit(ctx, "dance"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("again: %v", err)
	}
}

func TestReorderHabits(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if err := s.ReorderHabits(ctx, []string{"writing", "workout", "dance"}); err != nil {
		t.Fatal(err)
	}
	habits, _ := s.Habits(ctx, monday(t))
	if habits[0].Key != "writing" || habits[2].Key != "dance" {
		t.Fatalf("order: %+v", habits)
	}
	for _, bad := range [][]string{
		{"writing", "workout"},
		{"writing", "workout", "workout"},
		{"writing", "workout", "juggling"},
	} {
		if err := s.ReorderHabits(ctx, bad); err == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
}

func TestOpenRefusesOtherDatabases(t *testing.T) {
	for name, setup := range map[string]string{
		"another app":    "CREATE TABLE habits (name TEXT); PRAGMA user_version = 1",
		"no version":     "CREATE TABLE habits (name TEXT)",
		"another schema": schema + "; PRAGMA user_version = 99",
	} {
		path := filepath.Join(t.TempDir(), "other.db")
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(setup); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		if s, err := Open(path); err == nil {
			_ = s.Close()
			t.Errorf("%s: opened", name)
		}
	}
}

func TestReopenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loom.db")
	for want := range 2 {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		habits, err := s.Habits(context.Background(), date(t, "2026-12-20"))
		if err != nil || len(habits) != want {
			t.Fatalf("habits: %+v, %v", habits, err)
		}
		if want == 0 {
			if _, err := s.db.Exec("INSERT INTO habits (key, name, position) VALUES ('run', 'Run', 0); INSERT INTO habit_targets VALUES ('run', '2026-12-01', 3)"); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFreshDatabaseStartsWithoutHabits(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if habits, err := s.Habits(context.Background(), date(t, "2026-12-20")); err != nil || len(habits) != 0 {
		t.Fatalf("habits: %+v, %v", habits, err)
	}
}

func TestNewUsualDaysKeepPlansClearedByHand(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	in := HabitInput{Name: "Guitar", Target: 3, UsualDays: []string{"tue", "fri"}}
	if _, err := s.CreateHabit(ctx, in, date(t, "2026-11-16")); err != nil {
		t.Fatal(err)
	}
	put(t, s, "guitar", "2026-11-20", nil) // not this Friday
	// Adding Saturday on Wednesday plans Saturday, and Friday stays cleared.
	in.UsualDays = []string{"tue", "fri", "sat"}
	if _, err := s.UpdateHabit(ctx, "guitar", in, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); len(got) != 2 || got["2026-11-17"] != SourceLoom || got["2026-11-21"] != SourceLoom {
		t.Fatalf("plans: %v", got)
	}
	// Archived and restored: the week is planned afresh from today.
	in.Archived = true
	if _, err := s.UpdateHabit(ctx, "guitar", in, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	in.Archived = false
	if _, err := s.UpdateHabit(ctx, "guitar", in, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	if got := plans(t, s, "guitar"); len(got) != 3 || got["2026-11-20"] != SourceLoom || got["2026-11-21"] != SourceLoom {
		t.Fatalf("restored: %v", got)
	}
}

func TestDoneBeforeTheFirstDayMovesItBack(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if _, err := s.CreateHabit(ctx, HabitInput{Name: "Guitar", Target: 3}, date(t, "2026-11-18")); err != nil {
		t.Fatal(err)
	}
	put(t, s, "guitar", "2026-11-17", ptr(StatusPlanned)) // a plan doesn't
	put(t, s, "guitar", "2026-11-16", ptr(StatusDone))
	h, err := s.habit(ctx, "guitar", date(t, "2026-11-18"))
	if err != nil || h.Since != "2026-11-16" {
		t.Fatalf("since: %+v, %v", h, err)
	}
	// Monday counts toward the weekly target.
	w, err := s.Week(ctx, date(t, "2026-11-16"), date(t, "2026-11-18"))
	if err != nil {
		t.Fatal(err)
	}
	if g := w.Habits[3]; g.Key != "guitar" || g.Target != 3 || w.Summary.Done != 1 {
		t.Fatalf("week: %+v, %+v", g, w.Summary)
	}
	// A later day doesn't move it forward.
	put(t, s, "guitar", "2026-11-19", ptr(StatusDone))
	if h, _ := s.habit(ctx, "guitar", date(t, "2026-11-19")); h.Since != "2026-11-16" {
		t.Fatalf("since after: %+v", h)
	}
}
