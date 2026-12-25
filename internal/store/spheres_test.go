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
		{"2026-12-25", "health", CheckInInput{7, FocusRight, " Sleep earlier "}},
		{"2026-11-30", "health", CheckInInput{5, FocusTooLittle, ""}},
		{"2026-12-31", "health", CheckInInput{8, FocusTooMuch, "Rest more"}}, // replaces the 25th's
		{"2027-01-01", "health", CheckInInput{6, FocusRight, ""}},
		{"2026-12-25", "love", CheckInInput{3, FocusTooLittle, ""}},
	} {
		if _, err := s.PutCheckIn(ctx, step.sphere, step.in, date(t, step.day)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.Spheres(ctx)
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
		"no score":     {0, FocusRight, ""},
		"score 11":     {11, FocusRight, ""},
		"no focus":     {5, "", ""},
		"bad focus":    {5, "enough", ""},
		"long improve": {5, FocusRight, strings.Repeat("é", 201)},
	} {
		var verr *ValidationError
		if _, err := s.PutCheckIn(ctx, "mind", in, today); !errors.As(err, &verr) {
			t.Errorf("%s: want validation error, got %v", name, err)
		}
	}
	if _, err := s.PutCheckIn(ctx, "mind", CheckInInput{5, FocusRight, strings.Repeat("é", 200)}, today); err != nil {
		t.Errorf("200 characters: %v", err)
	}
	if _, err := s.PutCheckIn(ctx, "home", CheckInInput{5, FocusRight, ""}, today); !errors.Is(err, ErrSphereNotFound) {
		t.Errorf("unknown sphere: %v", err)
	}
}
