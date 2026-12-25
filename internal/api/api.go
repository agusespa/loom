// Package api serves the write API (n8n and the app), the week endpoint the
// app reads, the MCP server at /mcp and the embedded frontend.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/agusespa/loom/internal/store"
)

const maxBody = 1 << 20

// Clock says which tracker day it is. The tracker day starts at DayStart
// (05:00 by default), so a workout synced at 01:00 still counts for the day before.
type Clock struct {
	Loc      *time.Location
	DayStart time.Duration
	Now      func() time.Time // nil means time.Now
}

// Today returns the current tracker day as a UTC midnight.
func (c Clock) Today() time.Time {
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	t := now().In(c.Loc).Add(-c.DayStart)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// New returns the HTTP handler. static is the built frontend (may be empty).
//
// The app has no login of its own. From outside it is reached only through
// Cloudflare Access, which is what protects edits made in the app; n8n calls
// it over the Docker network. Requests that
// change data are refused when a browser marks them as coming from another
// site, so a page you visit can't use your Access session to edit data.
func New(s *store.Store, static fs.FS, clock Clock) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/week", weekHandler(s, clock))
	mux.Handle("GET /api/history", historyHandler(s, clock))
	mux.Handle("GET /api/habits", habitsHandler(s, clock))
	mux.Handle("POST /api/habits", createHabitHandler(s, clock))
	mux.Handle("PUT /api/habits/{key}", updateHabitHandler(s, clock))
	mux.Handle("DELETE /api/habits/{key}", deleteHabitHandler(s))
	mux.Handle("PUT /api/habit-order", reorderHabitsHandler(s))
	mux.Handle("GET /api/days", daysHandler(s))
	mux.Handle("PUT /api/days/{date}/{habit}", putDayHandler(s))
	mux.Handle("DELETE /api/days/{date}/{habit}", deleteDayHandler(s))
	mux.Handle("GET /api/goals", goalsHandler(s, clock))
	mux.Handle("POST /api/goals", createGoalHandler(s, clock))
	mux.Handle("PUT /api/goals/{id}", updateGoalHandler(s, clock))
	mux.Handle("DELETE /api/goals/{id}", deleteGoalHandler(s))
	mux.Handle("GET /api/spheres", spheresHandler(s, clock))
	mux.Handle("PUT /api/spheres/{key}", putCheckInHandler(s, clock))
	mux.Handle("POST /api/spheres/{key}/visions", createVisionHandler(s))
	mux.Handle("PUT /api/visions/{id}", updateVisionHandler(s))
	mux.Handle("DELETE /api/visions/{id}", deleteVisionHandler(s))
	mux.Handle("POST /api/spheres/{key}/activities", createActivityHandler(s))
	mux.Handle("PUT /api/activities/{id}", updateActivityHandler(s))
	mux.Handle("DELETE /api/activities/{id}", deleteActivityHandler(s))
	mux.Handle("/mcp", newMCPHandler(s, clock))
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.Ready(ctx); err != nil {
			log.Printf("readiness: %v", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		jsonError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", staticHandler(static))

	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		jsonError(w, http.StatusForbidden, "cross-origin request refused")
	}))
	return csrf.Handler(mux)
}

// GET /api/week?start=YYYY-MM-DD (a Monday). Without start: the current week.
func weekHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		today := clock.Today()
		var monday time.Time
		if q := r.URL.Query().Get("start"); q != "" {
			t, err := time.Parse(time.DateOnly, q)
			if err != nil || t.Weekday() != time.Monday {
				jsonError(w, http.StatusBadRequest, "start must be a Monday as YYYY-MM-DD")
				return
			}
			monday = t
		} else {
			monday = mondayOf(today)
		}
		week, err := s.Week(r.Context(), monday, today)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			*store.Week
			Today string `json:"today"`
		}{week, today.Format(time.DateOnly)})
	}
}

// mondayOf returns the Monday starting day's week.
func mondayOf(day time.Time) time.Time {
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

// GET /api/history?year=YYYY. Without year: the current one.
func historyHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		today := clock.Today()
		current := store.YearOf(today)
		year := current
		if q := r.URL.Query().Get("year"); q != "" {
			t, err := time.Parse("2006", q)
			if err != nil || t.Year() > current {
				jsonError(w, http.StatusBadRequest, "year must be this year or an earlier one, as YYYY")
				return
			}
			year = t.Year()
		}
		history, err := s.History(r.Context(), year, today)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			*store.History
			Today string `json:"today"`
		}{history, today.Format(time.DateOnly)})
	}
}

func habitsHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		habits, err := s.Habits(r.Context(), clock.Today())
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"habits": habits})
	}
}

// POST /api/habits {"name": "Guitar", "target": 3, "usual_days": ["tue", "thu", "sat"]}
// adds a habit, counted from today. Its key, made from the name, is in the answer.
func createHabitHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in store.HabitInput
		if !decode(w, r, &in) {
			return
		}
		h, err := s.CreateHabit(r.Context(), in, clock.Today())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, h)
	}
}

// PUT /api/habits/{key} {"name": "Guitar", "target": 4, "usual_days": [], "archived": false}
// changes a habit. A new target applies from this week on.
func updateHabitHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in store.HabitInput
		if !decode(w, r, &in) {
			return
		}
		h, err := s.UpdateHabit(r.Context(), r.PathValue("key"), in, clock.Today())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, h)
	}
}

// DELETE /api/habits/{key} removes a habit and its days.
func deleteHabitHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.DeleteHabit(r.Context(), r.PathValue("key")); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// PUT /api/habit-order {"keys": ["workout", "guitar", ...]} names every habit once, in order.
func reorderHabitsHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Keys []string `json:"keys"`
		}
		if !decode(w, r, &body) {
			return
		}
		if err := s.ReorderHabits(r.Context(), body.Keys); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// source tells corrections made in the PWA from n8n's writes. Browsers mark
// every fetch with Sec-Fetch-Site, and requests from outside come through
// Cloudflare Access, which adds the signed-in user; n8n's calls over the
// Docker network carry neither.
func source(r *http.Request) string {
	if r.Header.Get("Sec-Fetch-Site") != "" || r.Header.Get("Cf-Access-Authenticated-User-Email") != "" {
		return store.SourceApp
	}
	return store.SourceN8n
}

// GET /api/days?status=planned&before=YYYY-MM-DD lists logged days, oldest first.
func daysHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		days, err := s.Days(r.Context(), q.Get("status"), q.Get("before"))
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"days": days})
	}
}

// dayResult answers writes to a day. Applied is false when an ?if= condition
// didn't hold; Status is then the day's unchanged status.
type dayResult struct {
	Date    string  `json:"date"`
	Habit   string  `json:"habit"`
	Status  *string `json:"status"`
	Applied bool    `json:"applied"`
}

// PUT /api/days/{date}/{habit}[?if=blank,planned] {"status": "done"} (or "planned")
// A null status clears the day. With ?if= the write only happens when the
// day's current status is one of those listed (blank meaning none).
func putDayHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Status *string `json:"status"`
		}
		if !decode(w, r, &body) {
			return
		}
		d := store.Day{Date: r.PathValue("date"), Status: body.Status}
		var onlyIf []string
		if q := r.URL.Query().Get("if"); q != "" {
			onlyIf = strings.Split(q, ",")
		}
		writeDay(w, r, s, d, onlyIf)
	}
}

// DELETE /api/days/{date}/{habit} clears the day, like PUT with a null status.
func deleteDayHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeDay(w, r, s, store.Day{Date: r.PathValue("date")}, nil)
	}
}

func writeDay(w http.ResponseWriter, r *http.Request, s *store.Store, d store.Day, onlyIf []string) {
	habit := r.PathValue("habit")
	applied, current, err := s.PutDay(r.Context(), habit, d, source(r), onlyIf...)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dayResult{Date: d.Date, Habit: habit, Status: current, Applied: applied})
}

// goalList is every goal, closed ones included. Open goals whose year is
// before Year, the year being planned, are due a result for it.
type goalList struct {
	Goals []store.Goal `json:"goals"`
	Today string       `json:"today"`
	Year  int          `json:"year"`
}

func listGoals(ctx context.Context, s *store.Store, clock Clock) (goalList, error) {
	goals, err := s.Goals(ctx)
	today := clock.Today()
	return goalList{goals, today.Format(time.DateOnly), store.PlanningYear(today)}, err
}

func goalsHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		goals, err := listGoals(r.Context(), s, clock)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, goals)
	}
}

// POST /api/goals {"horizon": "short_term", "name": "Bench 100 kg", "priority": "high",
// "due": "2027-03-31", "progress": 0.5} adds a goal. horizon is short_term (which
// may have a "due") or perennial.
func createGoalHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in store.GoalInput
		if !decode(w, r, &in) {
			return
		}
		g, err := s.CreateGoal(r.Context(), in, clock.Today())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, g)
	}
}

// PUT /api/goals/{id} changes a goal. Priority and due are cleared when left
// out; progress, results and closed stay as they are. "results" is the whole
// list, [{"year": 2026, "outcome": "partly"}], and "closed" needs at least one.
func updateGoalHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := goalID(w, r)
		if !ok {
			return
		}
		var in store.GoalInput
		if !decode(w, r, &in) {
			return
		}
		g, err := s.UpdateGoal(r.Context(), id, in, clock.Today())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, g)
	}
}

// DELETE /api/goals/{id} removes a goal with its results and progress history.
func deleteGoalHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := goalID(w, r)
		if !ok {
			return
		}
		if err := s.DeleteGoal(r.Context(), id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func goalID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeStoreError(w, store.ErrGoalNotFound)
		return 0, false
	}
	return id, true
}

// GET /api/spheres lists every sphere of life with its visions, its monthly
// check-ins and its activities.
func spheresHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		today := clock.Today()
		spheres, err := s.Spheres(r.Context(), today)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"spheres": spheres, "today": today.Format(time.DateOnly)})
	}
}

// PUT /api/spheres/{key} {"score": 7, "focus": "too_little", "improve": "Sleep earlier",
// "activities": [{"id": 1, "amount": "little"}]} is the sphere's check-in for
// this month, replacing the one it has. focus is too_little, right or
// too_much; amount is none, little or regular.
func putCheckInHandler(s *store.Store, clock Clock) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in store.CheckInInput
		if !decode(w, r, &in) {
			return
		}
		c, err := s.PutCheckIn(r.Context(), r.PathValue("key"), in, clock.Today())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, c)
	}
}

// POST /api/spheres/{key}/visions {"text": "I'm full of energy"} adds a
// statement of the life you want in a sphere. With the id of a deleted one it
// goes back where it was.
func createVisionHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			visionInput
			ID int64 `json:"id"`
		}
		if !decode(w, r, &in) {
			return
		}
		id, err := s.CreateVision(r.Context(), r.PathValue("key"), in.Text, in.ID)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
	}
}

// PUT /api/visions/{id} {"text": "..."} rewrites a vision.
func updateVisionHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := visionID(w, r)
		if !ok {
			return
		}
		var in visionInput
		if !decode(w, r, &in) {
			return
		}
		if err := s.UpdateVision(r.Context(), id, in.Text); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// DELETE /api/visions/{id} removes a vision.
func deleteVisionHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := visionID(w, r)
		if !ok {
			return
		}
		if err := s.DeleteVision(r.Context(), id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type visionInput struct {
	Text string `json:"text"`
}

func visionID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeStoreError(w, store.ErrVisionNotFound)
		return 0, false
	}
	return id, true
}

// POST /api/spheres/{key}/activities {"name": "Dance", "habit": "dance"} adds
// something you do for a sphere. habit may be left out.
func createActivityHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in store.ActivityInput
		if !decode(w, r, &in) {
			return
		}
		id, err := s.CreateActivity(r.Context(), r.PathValue("key"), in)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
	}
}

// PUT /api/activities/{id} renames an activity and sets its habit, none when
// it's left out.
func updateActivityHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := activityID(w, r)
		if !ok {
			return
		}
		var in store.ActivityInput
		if !decode(w, r, &in) {
			return
		}
		if err := s.UpdateActivity(r.Context(), id, in); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// DELETE /api/activities/{id} removes an activity with its answers.
func deleteActivityHandler(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := activityID(w, r)
		if !ok {
			return
		}
		if err := s.DeleteActivity(r.Context(), id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func activityID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeStoreError(w, store.ErrActivityNotFound)
		return 0, false
	}
	return id, true
}

// ---------- helpers ----------

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func writeStoreError(w http.ResponseWriter, err error) {
	var verr *store.ValidationError
	switch {
	case errors.As(err, &verr):
		jsonError(w, http.StatusBadRequest, verr.Error())
	case errors.Is(err, store.ErrNotFound):
		jsonError(w, http.StatusNotFound, "unknown habit")
	case errors.Is(err, store.ErrGoalNotFound):
		jsonError(w, http.StatusNotFound, "unknown goal")
	case errors.Is(err, store.ErrSphereNotFound):
		jsonError(w, http.StatusNotFound, "unknown sphere")
	case errors.Is(err, store.ErrVisionNotFound):
		jsonError(w, http.StatusNotFound, "unknown vision")
	case errors.Is(err, store.ErrActivityNotFound):
		jsonError(w, http.StatusNotFound, "unknown activity")
	default:
		serverError(w, err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	jsonError(w, http.StatusInternalServerError, "internal error")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// staticHandler serves the SPA: existing files as-is, everything else index.html.
func staticHandler(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" {
			if st, err := fs.Stat(static, p); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "_app/immutable/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(static, "index.html")
		if err != nil {
			http.Error(w, "frontend not built", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}
