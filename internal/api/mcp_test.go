package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/agusespa/loom/internal/store"
)

// tunnelTransport sends a public Host, as cloudflared does when it connects
// to the app.
type tunnelTransport struct{}

func (tunnelTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Host = "loom.example.com"
	return http.DefaultTransport.RoundTrip(r)
}

func mcpSession(t *testing.T, h http.Handler) *mcp.ClientSession {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   srv.URL + "/mcp",
		HTTPClient: &http.Client{Transport: tunnelTransport{}},
		MaxRetries: -1,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call runs a tool and decodes its structured result into out. It returns the
// error text when the tool reports an error.
func call(t *testing.T, cs *mcp.ClientSession, name string, args any, out any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		var msgs []string
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				msgs = append(msgs, tc.Text)
			}
		}
		return strings.Join(msgs, " ")
	}
	if out != nil {
		b, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s: decode %s: %v", name, b, err)
		}
	}
	return ""
}

func TestMCPTools(t *testing.T) {
	h := newServer(t, "2026-11-21 12:00")
	cs := mcpSession(t, h)

	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		writes := tool.Name == "set_day" || tool.Name == "clear_day" || tool.Name == "set_goal_progress"
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint == writes {
			t.Errorf("%s: read-only hint wrong", tool.Name)
		}
	}
	slices.Sort(names)
	if want := []string{"clear_day", "get_week", "list_days", "list_goals", "list_habits", "set_day", "set_goal_progress"}; !slices.Equal(names, want) {
		t.Fatalf("tools = %v", names)
	}

	var habits habitList
	if msg := call(t, cs, "list_habits", map[string]any{}, &habits); msg != "" || len(habits.Habits) != 3 || habits.Habits[0].Key != "workout" {
		t.Fatalf("list_habits: %q %+v", msg, habits)
	}

	var set dayResult
	if msg := call(t, cs, "set_day", map[string]any{"date": "2026-11-20", "habit": "workout", "status": "planned"}, &set); msg != "" || !set.Applied || *set.Status != "planned" {
		t.Fatalf("set_day: %q %+v", msg, set)
	}
	// only_if leaves a day alone when its status isn't one of those listed.
	if msg := call(t, cs, "set_day", map[string]any{"date": "2026-11-20", "habit": "workout", "status": "done", "only_if": []string{"blank"}}, &set); msg != "" || set.Applied || *set.Status != "planned" {
		t.Fatalf("set_day only_if: %q %+v", msg, set)
	}
	call(t, cs, "set_day", map[string]any{"date": "2026-11-21", "habit": "writing", "status": "done"}, nil)

	var planned dayList
	if msg := call(t, cs, "list_days", map[string]any{"status": "planned", "before": "2026-11-21"}, &planned); msg != "" ||
		!slices.Equal(planned.Days, []store.DayEntry{{Date: "2026-11-20", Habit: "workout", Status: "planned"}}) {
		t.Fatalf("list_days: %q %+v", msg, planned)
	}

	do(t, h, "POST", "/api/goals", `{"horizon":"perennial","name":"Fluent Portuguese"}`)
	var goal store.Goal
	if msg := call(t, cs, "set_goal_progress", map[string]any{"id": 1, "progress": 0.4}, &goal); msg != "" || goal.Progress == nil || *goal.Progress != 0.4 {
		t.Fatalf("set_goal_progress: %q %+v", msg, goal)
	}
	var goals goalList
	if msg := call(t, cs, "list_goals", map[string]any{}, &goals); msg != "" || goals.Today != "2026-11-21" ||
		len(goals.Goals) != 1 || !slices.Equal(goals.Goals[0].History, []store.ProgressEntry{{Date: "2026-11-21", Progress: 0.4}}) {
		t.Fatalf("list_goals: %q %+v", msg, goals)
	}

	// The current week by default, with the assistant's writes as the user's.
	var week struct {
		Start  string `json:"start"`
		Today  string `json:"today"`
		Habits []struct {
			Key  string      `json:"key"`
			Days []store.Day `json:"days"`
		} `json:"habits"`
	}
	if msg := call(t, cs, "get_week", map[string]any{}, &week); msg != "" || week.Start != "2026-11-16" || week.Today != "2026-11-21" {
		t.Fatalf("get_week: %q %+v", msg, week)
	}
	if d := week.Habits[0].Days[4]; d.Status == nil || *d.Source != store.SourceApp {
		t.Fatalf("Friday's workout = %+v", d)
	}
	if msg := call(t, cs, "get_week", map[string]any{"date": "2026-11-12"}, &week); msg != "" || week.Start != "2026-11-09" {
		t.Fatalf("get_week by date: %q %+v", msg, week)
	}

	var cleared dayResult
	if msg := call(t, cs, "clear_day", map[string]any{"date": "2026-11-20", "habit": "workout"}, &cleared); msg != "" || !cleared.Applied || cleared.Status != nil {
		t.Fatalf("clear_day: %q %+v", msg, cleared)
	}

	// Errors come back to the model as tool errors it can act on.
	cases := map[string]struct {
		tool string
		args any
		want string
	}{
		"unknown goal":      {"set_goal_progress", map[string]any{"id": 9, "progress": 0.4}, "list_goals"},
		"progress over 1":   {"set_goal_progress", map[string]any{"id": 1, "progress": 40}, "between 0 and 1"},
		"unknown habit":     {"set_day", map[string]any{"date": "2026-11-20", "habit": "yoga", "status": "done"}, "list_habits"},
		"unknown status":    {"set_day", map[string]any{"date": "2026-11-20", "habit": "writing", "status": "unknown"}, "status"},
		"bad status":        {"set_day", map[string]any{"date": "2026-11-20", "habit": "workout", "status": "skipped"}, "status"},
		"bad condition":     {"set_day", map[string]any{"date": "2026-11-20", "habit": "workout", "status": "done", "only_if": []string{"empty"}}, "condition"},
		"bad date":          {"clear_day", map[string]any{"date": "2026-02-30", "habit": "workout"}, "not a real date"},
		"bad week date":     {"get_week", map[string]any{"date": "21/11"}, "YYYY-MM-DD"},
		"bad list status":   {"list_days", map[string]any{"status": "blank"}, "status"},
		"misspelt argument": {"set_day", map[string]any{"date": "2026-11-20", "habit": "workout", "state": "done"}, "state"},
	}
	for name, c := range cases {
		if msg := call(t, cs, c.tool, c.args, nil); !strings.Contains(msg, c.want) {
			t.Errorf("%s: error %q, want it to mention %q", name, msg, c.want)
		}
	}
}
