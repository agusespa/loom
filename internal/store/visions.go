package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

// ErrVisionNotFound means there is no such vision.
var ErrVisionNotFound = errors.New("vision not found")

const maxVision = 120

// Vision is one statement of the life you want in a sphere.
type Vision struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

func checkVision(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxVision {
		return "", invalid("vision must be 1-%d characters", maxVision)
	}
	return text, nil
}

// CreateVision adds a vision to the end of a sphere's list. To put a deleted
// one back in its old place, pass the id it had; 0, or an id that has been
// taken since, gets a new one.
func (s *Store) CreateVision(ctx context.Context, sphere, text string, id int64) (int64, error) {
	if !knownSphere(sphere) {
		return 0, ErrSphereNotFound
	}
	text, err := checkVision(text)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO sphere_visions (id, sphere, text) VALUES (
			(SELECT ?1 WHERE ?1 > 0 AND NOT EXISTS (SELECT 1 FROM sphere_visions WHERE id = ?1)), ?2, ?3)`,
		id, sphere, text)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateVision rewrites a vision.
func (s *Store) UpdateVision(ctx context.Context, id int64, text string) error {
	text, err := checkVision(text)
	if err != nil {
		return err
	}
	return changedVision(s.db.ExecContext(ctx, "UPDATE sphere_visions SET text = ? WHERE id = ?", text, id))
}

// DeleteVision removes a vision.
func (s *Store) DeleteVision(ctx context.Context, id int64) error {
	return changedVision(s.db.ExecContext(ctx, "DELETE FROM sphere_visions WHERE id = ?", id))
}

func changedVision(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return ErrVisionNotFound
}

// visions returns each sphere's visions, in the order they were added.
func (s *Store) visions(ctx context.Context) (map[string][]Vision, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, sphere, text FROM sphere_visions ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	bySphere := map[string][]Vision{}
	for rows.Next() {
		var sphere string
		var v Vision
		if err := rows.Scan(&v.ID, &sphere, &v.Text); err != nil {
			return nil, err
		}
		bySphere[sphere] = append(bySphere[sphere], v)
	}
	return bySphere, rows.Err()
}
