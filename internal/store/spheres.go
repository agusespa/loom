package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrSphereNotFound means there is no such sphere.
var ErrSphereNotFound = errors.New("sphere not found")

// How much focus a sphere got.
const (
	FocusTooLittle = "too_little"
	FocusRight     = "right"
	FocusTooMuch   = "too_much"
)

const maxImprove = 200

// Sphere is a part of life, rated in a check-in once a month.
type Sphere struct {
	Key        string     `json:"key"`
	Name       string     `json:"name"`
	About      string     `json:"about"`      // what it covers
	Visions    []Vision   `json:"visions"`    // the life you want there, in the order added
	CheckIns   []CheckIn  `json:"check_ins"`  // oldest first, one a month at most
	Activities []Activity `json:"activities"` // what you do for it, in the order added
}

// CheckIn is how a sphere was going in one month.
type CheckIn struct {
	Date    string `json:"date"`    // the day it was last set
	Score   int    `json:"score"`   // 1-10
	Focus   string `json:"focus"`   // too_little, right or too_much
	Improve string `json:"improve"` // what would improve it most; may be empty
}

// CheckInInput is a check-in as the app sends it.
type CheckInInput struct {
	Score   int    `json:"score"`
	Focus   string `json:"focus"`
	Improve string `json:"improve"`
	// Activities says how much of each was done. Ones left out don't change.
	Activities []AnswerInput `json:"activities"`
}

// The spheres are fixed, in the order the app shows them. Adding one is safe:
// its history starts then. A key can't change once it has check-ins. The
// app's colors and icons for them are in web/src/lib/spheres.ts.
var spheres = []Sphere{
	{Key: "health", Name: "Health", About: "Body, sleep, food and exercise"},
	{Key: "mind", Name: "Mind", About: "Emotions, habits of thought, meditation and purpose"},
	{Key: "career", Name: "Career", About: "Work, learning and languages"},
	{Key: "finances", Name: "Finances", About: "Savings, investments and security"},
	{Key: "creativity", Name: "Creativity", About: "Writing, music and visual arts"},
	{Key: "love", Name: "Love", About: "Romantic relationship"},
	{Key: "family", Name: "Family", About: "Parents and siblings"},
	{Key: "friends", Name: "Friends and fun", About: "Friends, community, going out and trips"},
}

func knownSphere(key string) bool {
	return slices.ContainsFunc(spheres, func(sp Sphere) bool { return sp.Key == key })
}

// Spheres returns every sphere with its visions, check-ins and activities.
// today is the current tracker day, which habit days are counted up to.
func (s *Store) Spheres(ctx context.Context, today time.Time) ([]Sphere, error) {
	activities, err := s.activities(ctx, today)
	if err != nil {
		return nil, err
	}
	visions, err := s.visions(ctx)
	if err != nil {
		return nil, err
	}
	list := slices.Clone(spheres)
	index := map[string]int{}
	for i := range list {
		list[i].CheckIns = []CheckIn{}
		list[i].Visions = append([]Vision{}, visions[list[i].Key]...)
		list[i].Activities = append([]Activity{}, activities[list[i].Key]...)
		index[list[i].Key] = i
	}
	rows, err := s.db.QueryContext(ctx, "SELECT sphere, date, score, focus, improve FROM sphere_check_ins ORDER BY date")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key string
		var c CheckIn
		if err := rows.Scan(&key, &c.Date, &c.Score, &c.Focus, &c.Improve); err != nil {
			return nil, err
		}
		if i, ok := index[key]; ok {
			list[i].CheckIns = append(list[i].CheckIns, c)
		}
	}
	return list, rows.Err()
}

// PutCheckIn records how a sphere is going this month, replacing the month's
// earlier check-in if it has one. today is the current tracker day.
func (s *Store) PutCheckIn(ctx context.Context, sphere string, in CheckInInput, today time.Time) (CheckIn, error) {
	if !knownSphere(sphere) {
		return CheckIn{}, ErrSphereNotFound
	}
	if in.Score < 1 || in.Score > 10 {
		return CheckIn{}, invalid("score must be 1-10")
	}
	if !slices.Contains([]string{FocusTooLittle, FocusRight, FocusTooMuch}, in.Focus) {
		return CheckIn{}, invalid("focus must be too_little, right or too_much")
	}
	in.Improve = strings.TrimSpace(in.Improve)
	if utf8.RuneCountInString(in.Improve) > maxImprove {
		return CheckIn{}, invalid("improve must be at most %d characters", maxImprove)
	}
	c := CheckIn{Date: today.Format(time.DateOnly), Score: in.Score, Focus: in.Focus, Improve: in.Improve}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CheckIn{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := recordAnswers(ctx, tx, sphere, in.Activities, c.Date); err != nil {
		return CheckIn{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO sphere_check_ins (sphere, date, score, focus, improve) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (sphere, substr(date, 1, 7)) DO UPDATE SET
			date = excluded.date, score = excluded.score, focus = excluded.focus, improve = excluded.improve`,
		sphere, c.Date, c.Score, c.Focus, c.Improve)
	if err != nil {
		return CheckIn{}, err
	}
	return c, tx.Commit()
}
