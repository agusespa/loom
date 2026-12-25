package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestCheckIns(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	for _, step := range []struct {
		day, sphere string
		in          CheckInInput
	}{
		{"2026-12-25", "health", CheckInInput{7, FocusRight, " Sleep earlier ", nil}},
		{"2026-11-30", "health", CheckInInput{5, FocusTooLittle, "", nil}},
		{"2026-12-31", "health", CheckInInput{8, FocusTooMuch, "Rest more", nil}}, // replaces the 25th's
		{"2027-01-01", "health", CheckInInput{6, FocusRight, "", nil}},
		{"2026-12-25", "love", CheckInInput{3, FocusTooLittle, "", nil}},
	} {
		if _, err := s.PutCheckIn(ctx, step.sphere, step.in, date(t, step.day)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.Spheres(ctx, date(t, "2027-01-01"))
	if err != nil || len(list) != 8 {
		t.Fatalf("spheres: %+v %v", list, err)
	}
	want := []CheckIn{
		{"2026-11-30", 5, FocusTooLittle, ""},
		{"2026-12-31", 8, FocusTooMuch, "Rest more"},
		{"2027-01-01", 6, FocusRight, ""},
	}
	if list[0].Key != "health" || !slices.Equal(list[0].CheckIns, want) {
		t.Errorf("health: %+v", list[0])
	}
	if list[1].CheckIns == nil || len(list[1].CheckIns) != 0 {
		t.Errorf("mind: %+v", list[1])
	}
	// The list handed out is a copy.
	if spheres[0].CheckIns != nil {
		t.Errorf("shared list changed: %+v", spheres[0])
	}
}

func TestCheckInValidation(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	today := date(t, "2026-12-25")
	for name, in := range map[string]CheckInInput{
		"no score":     {0, FocusRight, "", nil},
		"score 11":     {11, FocusRight, "", nil},
		"no focus":     {5, "", "", nil},
		"bad focus":    {5, "enough", "", nil},
		"long improve": {5, FocusRight, strings.Repeat("é", 201), nil},
	} {
		var verr *ValidationError
		if _, err := s.PutCheckIn(ctx, "mind", in, today); !errors.As(err, &verr) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
	if _, err := s.PutCheckIn(ctx, "mind", CheckInInput{5, FocusRight, strings.Repeat("é", 200), nil}, today); err != nil {
		t.Errorf("200 characters: %v", err)
	}
	if _, err := s.PutCheckIn(ctx, "home", CheckInInput{5, FocusRight, "", nil}, today); !errors.Is(err, ErrSphereNotFound) {
		t.Errorf("unknown sphere: %v", err)
	}
}

func TestVisions(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	mind := func() []Vision {
		t.Helper()
		list, err := s.Spheres(ctx, date(t, "2026-12-25"))
		if err != nil {
			t.Fatal(err)
		}
		if list[0].Visions == nil || len(list[0].Visions) != 0 {
			t.Errorf("health: %+v", list[0].Visions)
		}
		return list[1].Visions
	}
	long := strings.Repeat("é", 120)
	for _, text := range []string{" My mind is free ", long} {
		if _, err := s.CreateVision(ctx, "mind", text, 0); err != nil {
			t.Fatal(err)
		}
	}
	if got := mind(); !slices.Equal(got, []Vision{{1, "My mind is free"}, {2, long}}) {
		t.Errorf("added: %+v", got)
	}
	if err := s.UpdateVision(ctx, 1, "I am calm"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteVision(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if got := mind(); !slices.Equal(got, []Vision{{1, "I am calm"}}) {
		t.Errorf("changed: %+v", got)
	}

	// Put back, a deleted one returns to its place, unless its id was taken.
	for _, step := range []struct{ id, want int64 }{{0, 2}, {1, 3}} {
		if id, err := s.CreateVision(ctx, "mind", "Next", step.id); err != nil || id != step.want {
			t.Fatalf("create with id %d: %d %v", step.id, id, err)
		}
	}
	if err := s.DeleteVision(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateVision(ctx, "mind", "I am calm", 1); err != nil {
		t.Fatal(err)
	}
	if got := mind(); !slices.Equal(got, []Vision{{1, "I am calm"}, {2, "Next"}, {3, "Next"}}) {
		t.Errorf("put back: %+v", got)
	}

	var verr *ValidationError
	for _, text := range []string{" ", long + "é"} {
		if _, err := s.CreateVision(ctx, "mind", text, 0); !errors.As(err, &verr) {
			t.Errorf("create %q: %v", text, err)
		}
		if err := s.UpdateVision(ctx, 1, text); !errors.As(err, &verr) {
			t.Errorf("update %q: %v", text, err)
		}
	}
	if _, err := s.CreateVision(ctx, "home", "Tidy", 0); !errors.Is(err, ErrSphereNotFound) {
		t.Errorf("unknown sphere: %v", err)
	}
	if err := s.UpdateVision(ctx, 99, "X"); !errors.Is(err, ErrVisionNotFound) {
		t.Errorf("update unknown: %v", err)
	}
	if err := s.DeleteVision(ctx, 99); !errors.Is(err, ErrVisionNotFound) {
		t.Errorf("delete unknown: %v", err)
	}
}

func TestActivities(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	today := date(t, "2026-12-25")
	add := func(sphere, name string, habit *string) int64 {
		t.Helper()
		id, err := s.CreateActivity(ctx, sphere, ActivityInput{name, habit})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	write := add("creativity", " Write ", ptr("writing"))
	piano := add("creativity", "Play the piano", nil)
	call := add("family", "Call", nil)

	// 26 November to 25 December are the 30 days; plans don't count.
	for day, status := range map[string]string{
		"2026-11-25": "done", "2026-11-26": "done", "2026-12-25": "done", "2026-12-24": "planned", "2026-12-26": "done",
	} {
		if _, err := s.db.Exec("INSERT INTO habit_days VALUES (?, 'writing', ?, 'app', 1)", day, status); err != nil {
			t.Fatal(err)
		}
	}
	checkIn := func(day string, answers ...AnswerInput) error {
		_, err := s.PutCheckIn(ctx, "creativity", CheckInInput{5, FocusRight, "", answers}, date(t, day))
		return err
	}
	for _, c := range []struct{ day, amount string }{
		{"2026-11-20", AmountNone}, {"2026-12-20", AmountLittle}, {"2026-12-25", AmountRegular},
	} {
		if err := checkIn(c.day, AnswerInput{piano, c.amount}); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkIn("2026-12-25"); err != nil { // leaves the answers alone
		t.Fatal(err)
	}
	creativity := func() []Activity {
		t.Helper()
		list, err := s.Spheres(ctx, today)
		if err != nil {
			t.Fatal(err)
		}
		if list[0].Activities == nil {
			t.Fatal("health's activities are nil")
		}
		return list[4].Activities
	}
	got := creativity()
	if len(got) != 2 || got[0].Name != "Write" || *got[0].Habit != "writing" || *got[0].Days != 2 || got[1].Days != nil ||
		!slices.Equal(got[1].Answers, []Answer{{"2026-11-20", AmountNone}, {"2026-12-25", AmountRegular}}) {
		t.Fatalf("creativity: %+v", got)
	}

	// A refused answer saves nothing of the check-in.
	var verr *ValidationError
	if err := checkIn("2027-01-10", AnswerInput{piano, "often"}); !errors.As(err, &verr) {
		t.Errorf("bad amount: %v", err)
	}
	if err := checkIn("2027-01-10", AnswerInput{piano, AmountNone}, AnswerInput{call, AmountNone}); !errors.Is(err, ErrActivityNotFound) {
		t.Errorf("another sphere's activity: %v", err)
	}
	if got := creativity(); len(got[1].Answers) != 2 {
		t.Errorf("after refused check-ins: %+v", got[1])
	}

	if err := s.UpdateActivity(ctx, piano, ActivityInput{"Piano", ptr("dance")}); err != nil {
		t.Fatal(err)
	}
	if got := creativity(); got[1].Name != "Piano" || *got[1].Days != 0 || len(got[1].Answers) != 2 {
		t.Errorf("updated: %+v", got[1])
	}
	// Without its habit, an activity is asked about instead.
	if err := s.DeleteHabit(ctx, "writing"); err != nil {
		t.Fatal(err)
	}
	if got := creativity(); got[0].Habit != nil || got[0].Days != nil {
		t.Errorf("habit deleted: %+v", got[0])
	}
	if err := s.DeleteActivity(ctx, piano); err != nil {
		t.Fatal(err)
	}
	if got := creativity(); len(got) != 1 || got[0].ID != write {
		t.Errorf("deleted: %+v", got)
	}

	for name, in := range map[string]ActivityInput{"blank": {" ", nil}, "long": {strings.Repeat("é", 61), nil}} {
		if _, err := s.CreateActivity(ctx, "mind", in); !errors.As(err, &verr) {
			t.Errorf("%s name: %v", name, err)
		}
	}
	if _, err := s.CreateActivity(ctx, "home", ActivityInput{"Clean", nil}); !errors.Is(err, ErrSphereNotFound) {
		t.Errorf("unknown sphere: %v", err)
	}
	if _, err := s.CreateActivity(ctx, "mind", ActivityInput{"Yoga", ptr("yoga")}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown habit: %v", err)
	}
	if err := s.UpdateActivity(ctx, 99, ActivityInput{"X", nil}); !errors.Is(err, ErrActivityNotFound) {
		t.Errorf("update unknown: %v", err)
	}
	if err := s.DeleteActivity(ctx, 99); !errors.Is(err, ErrActivityNotFound) {
		t.Errorf("delete unknown: %v", err)
	}
}
