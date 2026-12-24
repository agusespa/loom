package store

import (
	"context"
	"slices"
	"testing"
)

func TestHistory(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	// Workout (3 a week) from 7 Sep; writing from the next year; dance is archived.
	if _, err := s.db.Exec(`
		UPDATE habit_targets SET since = '2027-01-04' WHERE habit = 'writing';
		UPDATE habits SET archived = 1 WHERE key = 'dance'`); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"2026-09-07", "2026-09-08", "2026-09-09", "2026-09-14", "2026-09-24"} {
		put(t, s, "workout", d, ptr(StatusDone))
	}
	put(t, s, "workout", "2026-09-10", ptr(StatusPlanned))
	put(t, s, "dance", "2026-09-10", ptr(StatusDone))

	// Wednesday 23 Sep: the 24th is still ahead.
	h, err := s.History(ctx, 2026, date(t, "2026-09-23"))
	if err != nil {
		t.Fatal(err)
	}
	if h.Start != "2025-12-29" || h.Weeks != 53 || h.Since == nil || *h.Since != "2026-09-07" {
		t.Fatalf("year: %s, %d weeks, since %v", h.Start, h.Weeks, h.Since)
	}
	if len(h.Habits) != 2 || h.Habits[0].Key != "workout" || h.Habits[1].Key != "dance" {
		t.Fatalf("habits: %+v", h.Habits)
	}
	if w := h.Habits[0]; !slices.Equal(w.Days, []string{"2026-09-07", "2026-09-08", "2026-09-09", "2026-09-14"}) || !eq(w.Adherence, 4.0/6) {
		t.Fatalf("workout: %+v", w)
	}
	if d := h.Habits[1]; !d.Archived || d.Adherence != nil || len(d.Days) != 1 {
		t.Fatalf("dance: %+v", d)
	}
	// 7 Sep starts week 37; the current week 39 has nothing missed yet.
	if len(h.Trend) != 39 || h.Trend[35] != nil || !eq(h.Trend[36], 1) || !eq(h.Trend[37], 1.0/3) || h.Trend[38] != nil {
		t.Fatalf("trend: %v", h.Trend)
	}
	if !eq(h.Adherence, 4.0/6) {
		t.Fatalf("adherence: %v", *h.Adherence)
	}

	// A year before anything started.
	h, err = s.History(ctx, 2025, date(t, "2026-09-23"))
	if err != nil {
		t.Fatal(err)
	}
	if h.Start != "2024-12-30" || h.Weeks != 52 || len(h.Trend) != 52 || len(h.Habits) != 0 || h.Adherence != nil {
		t.Fatalf("2025: %+v", h)
	}
}
