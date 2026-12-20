// Package store keeps habit days and the goals copied from Notion in SQLite.
//
// Habits are managed in the app. Each is done on some days of the week toward
// a weekly target; days can be planned ahead, by hand or from the habit's
// usual days. n8n marks days done from other apps and copies goals in.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// ValidationError means the caller sent something malformed.
type ValidationError struct{ msg string }

func (e *ValidationError) Error() string { return e.msg }

func invalid(format string, args ...any) error {
	return &ValidationError{fmt.Sprintf(format, args...)}
}

// ErrNotFound means the named habit does not exist.
var ErrNotFound = errors.New("not found")

const (
	StatusPlanned = "planned"
	StatusDone    = "done"

	ListShortTerm = "short_term"
	ListPerennial = "perennial"

	maxText = 500
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type Store struct {
	db  *sql.DB
	now func() time.Time // for tests; nil means time.Now
}

// Open opens (creating if needed) the database at path and applies migrations.
func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Single user, light writes: one connection avoids SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) nowMs() int64 {
	if s.now != nil {
		return s.now().UnixMilli()
	}
	return time.Now().UnixMilli()
}

// Ready checks that the schema is there and the database accepts writes,
// without committing anything.
func (s *Store) Ready(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, "UPDATE habits SET position = position WHERE 0")
	return err
}

// The database enforces what it can on its own (types, formats, ranges), so a
// bad write is refused even if it gets past the Go checks. Rules that need
// another row, such as which target applies to a week, live in Go.
//
//go:embed schema.sql
var initialSchema string

var migrations = []string{initialSchema}

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	// Version numbers alone cannot distinguish unrelated database layouts.
	var id int
	if err := s.db.QueryRow("PRAGMA application_id").Scan(&id); err != nil {
		return err
	}
	if version == 0 {
		var occupied bool
		if err := s.db.QueryRow("SELECT EXISTS (SELECT 1 FROM sqlite_schema)").Scan(&occupied); err != nil {
			return err
		}
		if occupied || id != 0 {
			return errors.New("refusing to initialize a nonempty database")
		}
	} else if id != 0x4c4f4f4d {
		return errors.New("incompatible database: run scripts/import_loom.py on a backup and use the new database")
	}
	if version > len(migrations) {
		return fmt.Errorf("database schema version %d is newer than this build supports (%d)", version, len(migrations))
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// ---------- habit days ----------

// Day is one habit on one tracker day. A nil Status means nothing is logged.
type Day struct {
	Date   string  `json:"date"`
	Status *string `json:"status"`
	Source *string `json:"source"` // who set the status: SourceApp or SourceN8n
}

// Who set a day's status.
const (
	SourceApp  = "app"  // the user: in the app, or through an assistant
	SourceN8n  = "n8n"  // an automation
	SourceLoom = "loom" // a plan Loom made from the habit's usual days
)

// Blank stands for "no status" in PutDay conditions.
const Blank = "blank"

// PutDay sets one habit's status for one tracker day, recording who set it;
// a nil status clears it.
//
// When onlyIf is not empty the write happens only if the current status is
// one of them (Blank for none), checked and written atomically, so an
// automation can avoid undoing what was logged by hand. It reports whether the
// write happened and the status the day has afterwards.
func (s *Store) PutDay(ctx context.Context, habit string, d Day, source string, onlyIf ...string) (applied bool, current *string, err error) {
	if err := checkDate(d.Date); err != nil {
		return false, nil, err
	}
	if source != SourceApp && source != SourceN8n && source != SourceLoom {
		return false, nil, invalid("source must be app, n8n or loom")
	}
	if d.Status != nil && !isStatus(*d.Status) {
		return false, nil, invalid("status must be planned, done or null")
	}
	for _, c := range onlyIf {
		if c != Blank && !isStatus(c) {
			return false, nil, invalid("condition must be blank, planned or done")
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := habitExists(ctx, tx, habit); err != nil {
		return false, nil, err
	}

	err = tx.QueryRowContext(ctx, "SELECT status FROM habit_days WHERE date = ? AND habit = ?", d.Date, habit).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, nil, err
	}
	if len(onlyIf) > 0 {
		have := Blank
		if current != nil {
			have = *current
		}
		if !slices.Contains(onlyIf, have) {
			return false, current, nil
		}
	}

	if d.Status == nil {
		_, err = tx.ExecContext(ctx, "DELETE FROM habit_days WHERE date = ? AND habit = ?", d.Date, habit)
	} else {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO habit_days (date, habit, status, source, updated_at) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (date, habit) DO UPDATE SET
				status = excluded.status, source = excluded.source, updated_at = excluded.updated_at`,
			d.Date, habit, *d.Status, source, s.nowMs())
	}
	if err != nil {
		return false, nil, err
	}
	// Done before the habit's first day: it counts from then instead.
	if d.Status != nil && *d.Status == StatusDone {
		if _, err := tx.ExecContext(ctx, `
			UPDATE habit_targets SET since = ?1
			WHERE habit = ?2 AND since = (SELECT min(since) FROM habit_targets WHERE habit = ?2) AND since > ?1`,
			d.Date, habit); err != nil {
			return false, nil, err
		}
	}
	return true, d.Status, tx.Commit()
}

// DayEntry is a logged habit day, for listing across habits.
type DayEntry struct {
	Date   string `json:"date"`
	Habit  string `json:"habit"`
	Status string `json:"status"`
}

// Days lists logged days with the given status, oldest first. A non-empty
// before keeps only days strictly before it (say, plans that lapsed).
func (s *Store) Days(ctx context.Context, status, before string) ([]DayEntry, error) {
	if !isStatus(status) {
		return nil, invalid("status must be planned or done")
	}
	if before == "" {
		before = "9999-12-31"
	} else if err := checkDate(before); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.date, d.habit, d.status FROM habit_days d JOIN habits h ON h.key = d.habit
		WHERE d.status = ? AND d.date < ? ORDER BY d.date, h.position, d.habit`, status, before)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	days := []DayEntry{}
	for rows.Next() {
		var e DayEntry
		if err := rows.Scan(&e.Date, &e.Habit, &e.Status); err != nil {
			return nil, err
		}
		days = append(days, e)
	}
	return days, rows.Err()
}

func isStatus(s string) bool {
	return s == StatusPlanned || s == StatusDone
}

func checkDate(date string) error {
	if !dateRe.MatchString(date) {
		return invalid("date must be YYYY-MM-DD")
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return invalid("date %q is not a real date", date)
	}
	return nil
}

// ---------- goals ----------

// Goal is a read-only copy of a goal page in Notion. ID is the Notion page ID.
type Goal struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Type     *string  `json:"type"`
	Priority *string  `json:"priority"` // high, mid or low
	Progress *float64 `json:"progress"` // 0-1, as entered in Notion
	Due      *string  `json:"due"`
	URL      string   `json:"url"`
}

var priorities = map[string]int{"high": 1, "mid": 2, "low": 3}

// ReplaceGoals makes list hold exactly goals. Each list is replaced on its
// own, so a failed copy of one Notion database never empties the other.
func (s *Store) ReplaceGoals(ctx context.Context, list string, goals []Goal) error {
	if list != ListShortTerm && list != ListPerennial {
		return invalid("list must be short_term or perennial")
	}
	if len(goals) > 500 {
		return invalid("too many goals")
	}
	seen := map[string]bool{}
	for i, g := range goals {
		if g.ID == "" || len(g.ID) > 64 {
			return invalid("goal %d: id is required", i)
		}
		if seen[g.ID] {
			return invalid("goal %d: duplicate id %s", i, g.ID)
		}
		seen[g.ID] = true
		if strings.TrimSpace(g.Name) == "" || utf8.RuneCountInString(g.Name) > maxText {
			return invalid("goal %d: name must be 1-%d characters", i, maxText)
		}
		if !strings.HasPrefix(g.URL, "https://") || len(g.URL) > 1000 {
			return invalid("goal %d: url must be an https link", i)
		}
		if g.Priority != nil {
			if _, ok := priorities[*g.Priority]; !ok {
				return invalid("goal %d: priority must be high, mid, low or null", i)
			}
		}
		if g.Progress != nil && (math.IsNaN(*g.Progress) || *g.Progress < 0 || *g.Progress > 1) {
			return invalid("goal %d: progress must be between 0 and 1", i)
		}
		if g.Due != nil {
			if err := checkDate(*g.Due); err != nil {
				return invalid("goal %d: due must be YYYY-MM-DD", i)
			}
		}
		if g.Type != nil && utf8.RuneCountInString(*g.Type) > 40 {
			return invalid("goal %d: type is too long", i)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM goals WHERE list = ?", list); err != nil {
		return err
	}
	now := s.nowMs()
	for _, g := range goals {
		var prio *int
		if g.Priority != nil {
			p := priorities[*g.Priority]
			prio = &p
		}
		// ON CONFLICT: a goal moved between Notion databases keeps its page ID.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO goals (id, list, name, type, priority, progress, due, url, synced_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET list = excluded.list, name = excluded.name, type = excluded.type,
				priority = excluded.priority, progress = excluded.progress, due = excluded.due,
				url = excluded.url, synced_at = excluded.synced_at`,
			g.ID, list, strings.TrimSpace(g.Name), g.Type, prio, g.Progress, g.Due, g.URL, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Goals returns one list ordered like the Notion views: priority, then
// due date, then least progress first.
func (s *Store) Goals(ctx context.Context, list string) ([]Goal, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, type, priority, progress, due, url FROM goals WHERE list = ?
		ORDER BY priority IS NULL, priority, due IS NULL, due, progress, name`, list)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	names := map[int]string{1: "high", 2: "mid", 3: "low"}
	goals := []Goal{}
	for rows.Next() {
		var g Goal
		var prio *int
		if err := rows.Scan(&g.ID, &g.Name, &g.Type, &prio, &g.Progress, &g.Due, &g.URL); err != nil {
			return nil, err
		}
		if prio != nil {
			p := names[*prio]
			g.Priority = &p
		}
		goals = append(goals, g)
	}
	return goals, rows.Err()
}
