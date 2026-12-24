package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func addGoal(t *testing.T, s *Store, in GoalInput, today string) Goal {
	t.Helper()
	g, err := s.CreateGoal(context.Background(), in, date(t, today))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGoalsAreOrderedAndDeleted(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	for _, in := range []GoalInput{
		{Horizon: HorizonPerennial, Name: "No priority"},
		{Horizon: HorizonShortTerm, Name: "Low", Priority: ptr("low"), Due: ptr("2026-12-01")},
		{Horizon: HorizonPerennial, Name: "High, further", Priority: ptr("high"), Progress: ptr(0.6)},
		{Horizon: HorizonPerennial, Name: "High, nearer", Priority: ptr("high"), Progress: ptr(0.2)},
		{Horizon: HorizonShortTerm, Name: " High, due ", Priority: ptr("high"), Due: ptr("2027-03-31")},
	} {
		addGoal(t, s, in, "2026-11-16")
	}
	names := func() (names []string) {
		goals, err := s.Goals(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range goals {
			names = append(names, g.Name)
		}
		return names
	}
	want := []string{"High, due", "High, nearer", "High, further", "Low", "No priority"}
	if got := names(); !slices.Equal(got, want) {
		t.Fatalf("order: %q", got)
	}

	if err := s.DeleteGoal(ctx, 3); err != nil {
		t.Fatal(err)
	}
	if got := names(); slices.Contains(got, "High, further") || len(got) != 4 {
		t.Fatalf("after delete: %q", got)
	}
	var left int
	if err := s.db.QueryRow("SELECT count(*) FROM goal_progress WHERE goal = 3").Scan(&left); err != nil || left != 0 {
		t.Fatalf("history left: %d %v", left, err)
	}
	if err := s.DeleteGoal(ctx, 3); !errors.Is(err, ErrGoalNotFound) {
		t.Fatalf("delete again: %v", err)
	}
}

func TestGoalProgressHistory(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	in := GoalInput{Horizon: HorizonPerennial, Name: "Portuguese"}
	g := addGoal(t, s, in, "2026-11-16")
	if g.Progress != nil || len(g.History) != 0 {
		t.Fatalf("new goal has progress: %+v", g)
	}
	for _, step := range []struct {
		day      string
		progress float64
	}{{"2026-11-16", 0.2}, {"2026-11-16", 0.3}, {"2026-11-20", 0.3}, {"2026-11-25", 0.5}} {
		var err error
		if g, err = s.SetGoalProgress(ctx, g.ID, step.progress, date(t, step.day)); err != nil {
			t.Fatal(err)
		}
	}
	// One value a day, and only when it changed.
	want := []ProgressEntry{{"2026-11-16", 0.3}, {"2026-11-25", 0.5}}
	if !slices.Equal(g.History, want) || *g.Progress != 0.5 {
		t.Fatalf("history: %+v", g)
	}
	// Taking a change back the same day leaves no trace.
	if g, _ = s.SetGoalProgress(ctx, g.ID, 0.3, date(t, "2026-11-25")); !slices.Equal(g.History, want[:1]) {
		t.Fatalf("after undo: %+v", g)
	}
	// An edit without progress keeps it.
	in.Name = "Fluent Portuguese"
	g, err := s.UpdateGoal(ctx, g.ID, in, date(t, "2026-11-26"))
	if err != nil || g.Name != "Fluent Portuguese" || *g.Progress != 0.3 {
		t.Fatalf("edit: %+v %v", g, err)
	}

	var verr *ValidationError
	if _, err := s.SetGoalProgress(ctx, g.ID, 30, date(t, "2026-11-26")); !errors.As(err, &verr) {
		t.Fatalf("progress 30: %v", err)
	}
	if _, err := s.SetGoalProgress(ctx, 99, 0.3, date(t, "2026-11-26")); !errors.Is(err, ErrGoalNotFound) {
		t.Fatalf("unknown goal: %v", err)
	}
	if _, err := s.UpdateGoal(ctx, 99, in, date(t, "2026-11-26")); !errors.Is(err, ErrGoalNotFound) {
		t.Fatalf("unknown goal: %v", err)
	}
}

func TestPlanningYear(t *testing.T) {
	for day, want := range map[string]int{"2026-12-14": 2026, "2026-12-15": 2027, "2027-01-01": 2027, "2028-12-14": 2028, "2028-12-15": 2029} {
		if got := PlanningYear(date(t, day)); got != want {
			t.Errorf("%s: %d, want %d", day, got, want)
		}
	}
}

func TestGoalYearByYear(t *testing.T) {
	s := open(t)
	in := GoalInput{Horizon: HorizonPerennial, Name: "Portuguese"}
	g := addGoal(t, s, in, "2026-12-24")
	if g.Year != 2027 {
		t.Fatalf("added in late December for %d", g.Year)
	}
	update := func(results []YearResult, closed *bool, day string) Goal {
		t.Helper()
		in.Closed, in.Results = closed, nil
		if results != nil {
			in.Results = &results
		}
		got, err := s.UpdateGoal(context.Background(), g.ID, in, date(t, day))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Reviewed late, in January, and carried on.
	first := []YearResult{{2027, OutcomePartly}}
	if got := update(first, nil, "2028-01-05"); got.Year != 2028 || got.ClosedOn != nil || !slices.Equal(got.Results, first) {
		t.Fatalf("carried on: %+v", got)
	}
	// An edit that leaves results out keeps them.
	if got := update(nil, nil, "2028-02-01"); !slices.Equal(got.Results, first) {
		t.Fatalf("results lost: %+v", got)
	}
	// Let go in the next review, again in January: it ended with its year.
	both := []YearResult{{2027, OutcomePartly}, {2028, OutcomeMissed}}
	if got := update(both, ptr(true), "2029-01-02"); got.ClosedOn == nil || *got.ClosedOn != "2028-12-31" {
		t.Fatalf("closed: %+v", got)
	}
	// Correcting a result leaves it closed the same day.
	both[1].Outcome = OutcomeAchieved
	if got := update(both, nil, "2029-03-01"); *got.ClosedOn != "2028-12-31" || got.Results[1].Outcome != OutcomeAchieved {
		t.Fatalf("corrected: %+v", got)
	}
	// Taken up again years later, only from then on.
	if got := update(nil, ptr(false), "2031-05-01"); got.ClosedOn != nil || got.Year != 2031 || len(got.Results) != 2 {
		t.Fatalf("taken up again: %+v", got)
	}
}

func TestReopenGoalClosedThisYear(t *testing.T) {
	s := open(t)
	in := GoalInput{Horizon: HorizonShortTerm, Name: "Song", Results: &[]YearResult{{2027, OutcomeAchieved}}, Closed: ptr(true)}
	g := addGoal(t, s, in, "2027-12-20")
	if *g.ClosedOn != "2027-12-20" {
		t.Fatalf("closed on %s", *g.ClosedOn)
	}
	// Goals from before the review still get this year's.
	if _, err := s.db.Exec("UPDATE goals SET from_year = 2027"); err != nil {
		t.Fatal(err)
	}
	in.Results, in.Closed = &[]YearResult{}, ptr(false)
	g, err := s.UpdateGoal(context.Background(), g.ID, in, date(t, "2027-12-21"))
	if err != nil || g.ClosedOn != nil || g.Year != 2027 {
		t.Fatalf("reopened: %+v %v", g, err)
	}

	var verr *ValidationError
	in.Closed = ptr(true)
	if _, err := s.UpdateGoal(context.Background(), g.ID, in, date(t, "2027-12-21")); !errors.As(err, &verr) {
		t.Fatalf("closed without a result: %v", err)
	}
	// The refused write changed nothing.
	if goals, _ := s.Goals(context.Background()); goals[0].ClosedOn != nil {
		t.Fatalf("after refusal: %+v", goals[0])
	}
}

func TestGoalValidation(t *testing.T) {
	s := open(t)
	for name, in := range map[string]GoalInput{
		"no name":           {Horizon: HorizonPerennial, Name: " "},
		"bad horizon":       {Horizon: "someday", Name: "G"},
		"perennial due":     {Horizon: HorizonPerennial, Name: "G", Due: ptr("2027-03-31")},
		"bad due":           {Horizon: HorizonShortTerm, Name: "G", Due: ptr("2027-02-31")},
		"bad priority":      {Horizon: HorizonPerennial, Name: "G", Priority: ptr("urgent")},
		"bad outcome":       {Horizon: HorizonPerennial, Name: "G", Results: &[]YearResult{{2026, "failed"}}},
		"future result":     {Horizon: HorizonPerennial, Name: "G", Results: &[]YearResult{{2027, OutcomeMissed}}},
		"two in a year":     {Horizon: HorizonPerennial, Name: "G", Results: &[]YearResult{{2025, OutcomeMissed}, {2025, OutcomePartly}}},
		"closed, no result": {Horizon: HorizonPerennial, Name: "G", Closed: ptr(true)},
		"progress over 1":   {Horizon: HorizonPerennial, Name: "G", Progress: ptr(92.0)},
	} {
		var verr *ValidationError
		if _, err := s.CreateGoal(context.Background(), in, date(t, "2026-11-16")); !errors.As(err, &verr) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
}

func TestMigrateKeepsNotionGoals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loom.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// 1795262400000 is 2026-11-21 12:00 UTC, 1798113600000 2026-12-24.
	if _, err := db.Exec(initialSchema + `
		INSERT INTO goals (id, list, name, type, priority, progress, due, url, synced_at) VALUES
			('a', 'short_term', 'Song', 'Outcome', 2, 0, '2027-03-27', 'https://x', 1795262400000),
			('b', 'perennial', 'Portuguese', NULL, 1, 0.4, NULL, 'https://x', 1795262400000),
			('c', 'perennial', 'Untracked', NULL, NULL, NULL, '2027-01-01', 'https://x', 1798113600000);
		PRAGMA user_version = 1;`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	goals, err := s.Goals(context.Background())
	if err != nil || len(goals) != 3 {
		t.Fatalf("goals: %+v %v", goals, err)
	}
	portuguese, song, untracked := goals[0], goals[1], goals[2]
	if portuguese.Horizon != HorizonPerennial || *portuguese.Priority != "high" ||
		!slices.Equal(portuguese.History, []ProgressEntry{{"2026-11-21", 0.4}}) {
		t.Errorf("portuguese: %+v", portuguese)
	}
	if song.Horizon != HorizonShortTerm || *song.Due != "2027-03-27" || *song.Progress != 0 || song.ClosedOn != nil || song.Year != 2026 {
		t.Errorf("song: %+v", song)
	}
	if untracked.Progress != nil || untracked.Due != nil || untracked.Year != 2027 {
		t.Errorf("untracked: %+v", untracked)
	}
}
