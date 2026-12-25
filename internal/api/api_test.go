package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/agusespa/loom/internal/store"
)

func newServer(t *testing.T, now string) http.Handler {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	// Workout 3, dance 4 and writing 4 a week, from well before these
	// November tests.
	for _, h := range []store.HabitInput{{Name: "Workout", Target: 3}, {Name: "Dance", Target: 4}, {Name: "Writing", Target: 4}} {
		if _, err := s.CreateHabit(context.Background(), h, time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
	}
	loc, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		t.Fatal(err)
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", now, loc)
	if err != nil {
		t.Fatal(err)
	}
	static := fstest.MapFS{
		"index.html":            {Data: []byte("<html>loom</html>")},
		"_app/immutable/app.js": {Data: []byte("app")},
		"service-worker.js":     {Data: []byte("sw")},
	}
	return New(s, static, Clock{Loc: loc, DayStart: 5 * time.Hour, Now: func() time.Time { return at }})
}

func do(t *testing.T, h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestWriteThenReadWeek(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	for _, w := range []struct{ url, body string }{
		{"/api/days/2026-11-16/workout", `{"status":"done"}`},
		{"/api/days/2026-11-18/workout", `{"status":"planned"}`},
		{"/api/days/2026-11-21/writing", `{"status":"done"}`},
	} {
		if rec := do(t, h, "PUT", w.url, w.body); rec.Code != 200 {
			t.Fatalf("PUT %s: %d %s", w.url, rec.Code, rec.Body)
		}
	}

	rec := do(t, h, "GET", "/api/week", "")
	if rec.Code != 200 {
		t.Fatalf("week: %d %s", rec.Code, rec.Body)
	}
	var week struct {
		Start, End, Today string
		Habits            []struct {
			Key  string
			Done int
			Days []struct{ Status *string }
		}
		Summary struct{ Done, Missed int }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &week); err != nil {
		t.Fatal(err)
	}
	if week.Start != "2026-11-16" || week.End != "2026-11-22" || week.Today != "2026-11-21" {
		t.Fatalf("dates: %s..%s today %s", week.Start, week.End, week.Today)
	}
	// Saturday, with Saturday and Sunday left: workout 1 of 3 (none missed yet),
	// dance 0 of 4 (2 missed), writing 1 of 4 done today (2 missed).
	if week.Summary.Done != 2 || week.Summary.Missed != 4 {
		t.Fatalf("counts: %+v %+v", week.Habits[0], week.Summary)
	}
}

func TestHistory(t *testing.T) {
	h := newServer(t, "2026-11-18 12:00")
	do(t, h, "PUT", "/api/days/2026-11-16/workout", `{"status":"done"}`)
	rec := do(t, h, "GET", "/api/history", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"year":2026`) ||
		!strings.Contains(rec.Body.String(), `"days":["2026-11-16"]`) || !strings.Contains(rec.Body.String(), `"today":"2026-11-18"`) {
		t.Fatalf("this year: %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, "GET", "/api/history?year=2025", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"habits":[]`) {
		t.Fatalf("2025: %d %s", rec.Code, rec.Body)
	}
	for _, year := range []string{"2027", "26", "x"} {
		if rec := do(t, h, "GET", "/api/history?year="+year, ""); rec.Code != 400 {
			t.Fatalf("year %s: %d", year, rec.Code)
		}
	}
}

func TestHabitCRUD(t *testing.T) {
	h := newServer(t, "2026-11-18 12:00")
	rec := do(t, h, "POST", "/api/habits", `{"name":"Guitar","target":3,"usual_days":["fri"]}`)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"key":"guitar","name":"Guitar","position":4,"target":3,"usual_days":["fri"],"since":"2026-11-18"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	// Friday is planned at once.
	rec = do(t, h, "GET", "/api/days?status=planned", "")
	if !strings.Contains(rec.Body.String(), `{"date":"2026-11-20","habit":"guitar","status":"planned"}`) {
		t.Fatalf("planned: %s", rec.Body)
	}
	if rec := do(t, h, "PUT", "/api/habits/guitar", `{"name":"Guitar","target":4,"usual_days":[],"archived":false}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"target":4`) {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	for _, tc := range []struct {
		method, url, body string
		code              int
	}{
		{"POST", "/api/habits", `{"name":"Guitar","target":0}`, 400},
		{"POST", "/api/habits", `{"name":"Guitar","target":3,"unknown":true}`, 400},
		{"PUT", "/api/habits/juggling", `{"name":"Juggling","target":3}`, 404},
		{"PUT", "/api/habit-order", `{"keys":["guitar","workout","dance","writing"]}`, 204},
		{"PUT", "/api/habit-order", `{"keys":["guitar"]}`, 400},
		{"DELETE", "/api/habits/guitar", "", 204},
		{"DELETE", "/api/habits/guitar", "", 404},
	} {
		if rec := do(t, h, tc.method, tc.url, tc.body); rec.Code != tc.code {
			t.Fatalf("%s %s %s: %d %s", tc.method, tc.url, tc.body, rec.Code, rec.Body)
		}
	}
	rec = do(t, h, "GET", "/api/habits", "")
	if strings.Contains(rec.Body.String(), "guitar") || !strings.Contains(rec.Body.String(), `"key":"workout","name":"Workout","position":2`) {
		t.Fatalf("habits: %s", rec.Body)
	}
}

func TestGoalCRUD(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	rec := do(t, h, "POST", "/api/goals", `{"horizon":"short_term","name":"Bench 100 kg","priority":"high","due":"2027-03-31","progress":0.5}`)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"id":1,"horizon":"short_term","name":"Bench 100 kg","priority":"high","due":"2027-03-31"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	rec = do(t, h, "PUT", "/api/goals/1", `{"horizon":"short_term","name":"Bench 90 kg","results":[{"year":2026,"outcome":"achieved"}],"closed":true}`)
	if rec.Code != 200 {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	want := `{"goals":[{"id":1,"horizon":"short_term","name":"Bench 90 kg","priority":null,"due":null,"year":2027,"closed_on":"2026-11-21","results":[{"year":2026,"outcome":"achieved"}],` +
		`"progress":0.5,"history":[{"date":"2026-11-21","progress":0.5}]}],"today":"2026-11-21","year":2026}`
	if rec = do(t, h, "GET", "/api/goals", ""); strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if rec = do(t, h, "DELETE", "/api/goals/1", ""); rec.Code != 204 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec = do(t, h, "GET", "/api/goals", ""); !strings.Contains(rec.Body.String(), `"goals":[]`) {
		t.Fatalf("after delete: %s", rec.Body)
	}
}

func TestSphereCheckIn(t *testing.T) {
	h := newServer(t, "2026-12-01 02:00") // still 30 November's tracker day
	do(t, h, "PUT", "/api/days/2026-11-29/workout", `{"status":"done"}`)
	for _, step := range []struct {
		method, url, body string
		want              int
	}{
		{"POST", "/api/spheres/health/activities", `{"name":"Stretch"}`, 201},
		{"POST", "/api/spheres/health/activities", `{"name":"Gym"}`, 201},
		{"POST", "/api/spheres/health/activities", `{"name":"Swim"}`, 201},
		{"PUT", "/api/activities/2", `{"name":"Train","habit":"workout"}`, 204},
		{"DELETE", "/api/activities/3", "", 204},
		{"POST", "/api/spheres/health/visions", `{"text":"Fit"}`, 201},
		{"POST", "/api/spheres/health/visions", `{"text":"Slim"}`, 201},
		{"PUT", "/api/visions/1", `{"text":"Full of energy"}`, 204},
		{"DELETE", "/api/visions/2", "", 204},
		{"POST", "/api/spheres/health/visions", `{"id":2,"text":"Slim"}`, 201},
		{"DELETE", "/api/visions/2", "", 204},
		{"PUT", "/api/spheres/health", `{"score":7,"focus":"too_little","improve":"Sleep earlier","activities":[{"id":1,"amount":"little"}]}`, 200},
	} {
		if rec := do(t, h, step.method, step.url, step.body); rec.Code != step.want {
			t.Fatalf("%s %s: %d %s", step.method, step.url, rec.Code, rec.Body)
		}
	}
	rec := do(t, h, "GET", "/api/spheres", "")
	for _, want := range []string{
		`{"key":"health","name":"Health","about":"Body, sleep, food and exercise","visions":[{"id":1,"text":"Full of energy"}],"check_ins":[{"date":"2026-11-30","score":7,"focus":"too_little","improve":"Sleep earlier"}],` +
			`"activities":[{"id":1,"name":"Stretch","habit":null,"days":null,"answers":[{"date":"2026-11-30","amount":"little"}]},` +
			`{"id":2,"name":"Train","habit":"workout","days":1,"answers":[]}]}`,
		`"visions":[],"check_ins":[],"activities":[]`,
		`"today":"2026-11-30"`,
	} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("list: want %s in %s", want, rec.Body)
		}
	}
}

func TestConditionalDayWrites(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	write := func(method, url, body string) (applied bool, status *string) {
		t.Helper()
		rec := do(t, h, method, url, body)
		if rec.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, url, rec.Code, rec.Body)
		}
		var res struct {
			Applied bool
			Status  *string
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		return res.Applied, res.Status
	}

	// Done logged by hand survives a plan made only for blank days.
	write("PUT", "/api/days/2026-11-20/dance", `{"status":"done"}`)
	if ok, st := write("PUT", "/api/days/2026-11-20/dance?if=blank", `{"status":"planned"}`); ok || *st != "done" {
		t.Fatalf("plan over done: %v %v", ok, st)
	}

	// Plans that lapsed before today can be found and cleared.
	write("PUT", "/api/days/2026-11-19/workout?if=blank", `{"status":"planned"}`)
	write("PUT", "/api/days/2026-11-21/workout?if=blank", `{"status":"planned"}`)
	rec := do(t, h, "GET", "/api/days?status=planned&before=2026-11-21", "")
	var list struct {
		Days []struct{ Date, Habit, Status string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Days) != 1 || list.Days[0].Date != "2026-11-19" || list.Days[0].Habit != "workout" {
		t.Fatalf("planned: %s", rec.Body)
	}
	if ok, st := write("PUT", "/api/days/2026-11-19/workout?if=planned", `{"status":null}`); !ok || st != nil {
		t.Fatalf("clear planned: %v %v", ok, st)
	}

	// DELETE clears a day too.
	if ok, st := write("DELETE", "/api/days/2026-11-20/dance", ""); !ok || st != nil {
		t.Fatalf("delete: %v %v", ok, st)
	}
}

func TestWriteSource(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	do(t, h, "PUT", "/api/days/2026-11-20/workout", `{"status":"planned"}`) // n8n: no browser headers
	req := httptest.NewRequest("PUT", "/api/days/2026-11-21/workout", strings.NewReader(`{"status":"done"}`))
	req.Header.Set("Sec-Fetch-Site", "same-origin") // the PWA
	h.ServeHTTP(httptest.NewRecorder(), req)

	rec := do(t, h, "GET", "/api/week", "")
	var week struct {
		Habits []struct {
			Days []struct{ Source *string }
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &week); err != nil {
		t.Fatal(err)
	}
	days := week.Habits[0].Days
	if *days[4].Source != "n8n" || *days[5].Source != "app" || days[6].Source != nil {
		t.Fatalf("sources: %s", rec.Body)
	}
	// Clients can't claim a source.
	if rec := do(t, h, "PUT", "/api/days/2026-11-19/workout", `{"status":"done","source":"app"}`); rec.Code != 400 {
		t.Fatalf("source in body: %d", rec.Code)
	}
}

func TestTrackerDayStartsAtFive(t *testing.T) {
	// 03:00 on Monday is still Sunday's tracker day, so the week is the previous one.
	h := newServer(t, "2026-11-23 03:00")
	rec := do(t, h, "GET", "/api/week", "")
	var week struct{ Start, Today string }
	_ = json.Unmarshal(rec.Body.Bytes(), &week)
	if week.Today != "2026-11-22" || week.Start != "2026-11-16" {
		t.Fatalf("got today %s start %s", week.Today, week.Start)
	}
}

func TestErrors(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	for _, tc := range []struct {
		method, url, body string
		want              int
	}{
		{"PUT", "/api/days/2026-11-16/juggling", `{"status":"done"}`, 404},
		{"PUT", "/api/days/2026-11-16/workout", `{"status":"Done"}`, 400},
		{"PUT", "/api/days/2026-11-16/workout", `{"stauts":"done"}`, 400},
		{"PUT", "/api/days/2026-11-16/workout", `{"status":"done","note":"Upper-body"}`, 400},
		{"PUT", "/api/days/2026-11-16/meditation", `{"status":"done"}`, 404},
		{"PUT", "/api/days/2026-11-16/workout?if=empty", `{"status":"done"}`, 400},
		{"GET", "/api/days", "", 400},
		{"GET", "/api/days?status=planned&before=today", "", 400},
		{"POST", "/api/goals", `{"horizon":"someday","name":"G"}`, 400},
		{"POST", "/api/goals", `{"horizon":"perennial","name":"G","url":"https://x"}`, 400},
		{"PUT", "/api/goals/99", `{"horizon":"perennial","name":"G"}`, 404},
		{"PUT", "/api/goals/short_term", `{"goals":[]}`, 404},
		{"DELETE", "/api/goals/99", "", 404},
		{"PUT", "/api/spheres/home", `{"score":5,"focus":"right"}`, 404},
		{"PUT", "/api/spheres/health", `{"focus":"right"}`, 400},
		{"PUT", "/api/spheres/health", `{"score":5,"focus":"right","activities":[{"id":9,"amount":"none"}]}`, 404},
		{"POST", "/api/spheres/home/visions", `{"text":"Tidy"}`, 404},
		{"POST", "/api/spheres/health/visions", `{}`, 400},
		{"PUT", "/api/visions/9", `{"text":"Fit"}`, 404},
		{"DELETE", "/api/visions/fit", "", 404},
		{"POST", "/api/spheres/home/activities", `{"name":"Clean"}`, 404},
		{"POST", "/api/spheres/health/activities", `{"name":"Yoga","habit":"yoga"}`, 404},
		{"PUT", "/api/activities/9", `{"name":"Run"}`, 404},
		{"DELETE", "/api/activities/run", "", 404},
		{"PUT", "/api/spheres/health", `{"score":5,"focus":"right","date":"2026-10-01"}`, 400},
		{"GET", "/api/week?start=2026-11-17", "", 400},
		{"GET", "/api/nope", "", 404},
	} {
		if rec := do(t, h, tc.method, tc.url, tc.body); rec.Code != tc.want {
			t.Errorf("%s %s: got %d want %d (%s)", tc.method, tc.url, rec.Code, tc.want, rec.Body)
		}
	}
}

func TestCrossSiteWriteRefused(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	req := httptest.NewRequest("PUT", "/api/days/2026-11-16/workout", strings.NewReader(`{"status":"done"}`))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestStatic(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	if rec := do(t, h, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "loom") {
		t.Fatalf("index: %d", rec.Code)
	}
	// Unknown paths get the SPA shell, so client routes work on reload.
	if rec := do(t, h, "GET", "/somewhere", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "loom") {
		t.Fatalf("fallback: %d", rec.Code)
	}
	rec := do(t, h, "GET", "/_app/immutable/app.js", "")
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("immutable: %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	rec = do(t, h, "GET", "/service-worker.js", "")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("service worker: %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if rec := do(t, h, "POST", "/", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post: %d", rec.Code)
	}
}
