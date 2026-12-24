package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/agusespa/loom/internal/store"
)

const mcpInstructions = `Loom holds the user's habits, a status for each habit on each day, and their goals.

Dates are YYYY-MM-DD in the user's time zone. A tracker day starts at %02d:00 and runs until then the next morning, so something done after midnight belongs to the day before; get_week says which day is today. Weeks run Monday to Sunday.

Each habit has a weekly target: the days a week it should be done (7 is every day). A day can be done, planned (an intention, which counts neither way), or blank. Adherence is done / (done + missed): days done count up to the target, and a week's missed days are the part of its target it no longer has days left for. A habit's usual days are planned automatically each week. Archived habits keep their history but are left out of the week.

What you set counts as the user's own correction, as if they had tapped it in the app; automations only mark days done and never undo it. Habits are added and changed in the app.

A goal is short-term (often with a due date) or perennial, meaning ongoing. Each year it's worked on ends with a result, achieved, partly or missed, that the user gives it in a review from 15 December; it then carries on into the next year or is closed. Progress runs from 0 to 1 and its history is kept. You can record progress; goals are added, changed, reviewed and closed in the app.

Changes reach the user's phone on its next refresh.`

// newMCPHandler serves the Model Context Protocol at /mcp.
func newMCPHandler(s *store.Store, clock Clock) http.Handler {
	server := newMCPServer(s, clock)
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// The check rejects requests reaching a loopback address under another
		// host name, which is exactly how a cloudflared on the same machine
		// connects. The app is only exposed through Access instead.
		DisableLocalhostProtection: true,
		MaxRequestBodyBytes:        maxBody,
	})
}

type weekArgs struct {
	Date string `json:"date,omitempty" jsonschema:"any date in the week, YYYY-MM-DD; leave out for the current week"`
}

type daysArgs struct {
	Status string `json:"status" jsonschema:"planned or done"`
	Before string `json:"before,omitempty" jsonschema:"only days strictly before this date, YYYY-MM-DD; leave out for all"`
}

type setDayArgs struct {
	Date   string   `json:"date" jsonschema:"the tracker day, YYYY-MM-DD"`
	Habit  string   `json:"habit" jsonschema:"habit key from list_habits, e.g. workout"`
	Status string   `json:"status" jsonschema:"done, or planned to plan it"`
	OnlyIf []string `json:"only_if,omitempty" jsonschema:"set it only if the day's current status is one of these: blank (no status), planned or done; leave out to always set it"`
}

type dayArgs struct {
	Date  string `json:"date" jsonschema:"the tracker day, YYYY-MM-DD"`
	Habit string `json:"habit" jsonschema:"habit key from list_habits, e.g. workout"`
}

type goalProgressArgs struct {
	ID       int64   `json:"id" jsonschema:"goal id from list_goals"`
	Progress float64 `json:"progress" jsonschema:"how far along the goal is, from 0 to 1"`
}

type weekOut struct {
	*store.Week
	Today string `json:"today"`
}

type habitList struct {
	Habits []store.Habit `json:"habits"`
}

type dayList struct {
	Days []store.DayEntry `json:"days"`
}

func newMCPServer(s *store.Store, clock Clock) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "loom", Version: "1"}, &mcp.ServerOptions{
		Instructions: fmt.Sprintf(mcpInstructions, int(clock.DayStart.Hours())),
	})
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}

	mcp.AddTool(server, &mcp.Tool{
		Name:  "get_week",
		Title: "Get week",
		Description: "One week, Monday to Sunday, as the dashboard shows it: each habit's status on each day and who set it (app for the user, n8n for an automation), " +
			"each habit's target for the week, the week's done, missed and open counts toward the targets and adherence, last week's adherence, " +
			"and streaks and adherence over the last 8 weeks. today is the current tracker day.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in weekArgs) (*mcp.CallToolResult, weekOut, error) {
		today := clock.Today()
		day := today
		if in.Date != "" {
			t, err := time.Parse(time.DateOnly, in.Date)
			if err != nil {
				return nil, weekOut{}, errors.New("date must be YYYY-MM-DD")
			}
			day = t
		}
		week, err := s.Week(ctx, mondayOf(day), today)
		if err != nil {
			return nil, weekOut{}, toolError("get week", err)
		}
		return nil, weekOut{week, today.Format(time.DateOnly)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_habits",
		Title:       "List habits",
		Description: "Every habit in dashboard order, archived ones included, with its key, name, weekly target, usual days and the day it counts from.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, habitList, error) {
		habits, err := s.Habits(ctx, clock.Today())
		return nil, habitList{Habits: habits}, toolError("list habits", err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_days",
		Title:       "List days",
		Description: "Every day with the given status across all habits, oldest first, optionally only before a date (e.g. plans that lapsed before today).",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in daysArgs) (*mcp.CallToolResult, dayList, error) {
		days, err := s.Days(ctx, in.Status, in.Before)
		return nil, dayList{Days: days}, toolError("list days", err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "set_day",
		Title: "Set day",
		Description: "Set a habit's status on a day, replacing any status it had. With only_if it is set only when the current status is one of those; " +
			"applied then says whether it was. Returns the day's status afterwards.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in setDayArgs) (*mcp.CallToolResult, dayResult, error) {
		return writeDayTool(ctx, s, in.Habit, store.Day{Date: in.Date, Status: &in.Status}, in.OnlyIf)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "clear_day",
		Title:       "Clear day",
		Description: "Remove a habit's status on a day, leaving it blank.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in dayArgs) (*mcp.CallToolResult, dayResult, error) {
		return writeDayTool(ctx, s, in.Habit, store.Day{Date: in.Date}, nil)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:  "list_goals",
		Title: "List goals",
		Description: "Every goal, closed ones included, by priority and due date: its horizon (short_term or perennial), progress and how that changed over time, " +
			"its result for each past year, the year it's being worked on for, and the day it closed if it has. " +
			"today is the current tracker day and year the one being planned.",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, goalList, error) {
		goals, err := listGoals(ctx, s, clock)
		return nil, goals, toolError("list goals", err)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "set_goal_progress",
		Title:       "Set goal progress",
		Description: "Record a goal's progress as of today, replacing any other value from today. Earlier values are kept. Returns the goal afterwards.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in goalProgressArgs) (*mcp.CallToolResult, store.Goal, error) {
		g, err := s.SetGoalProgress(ctx, in.ID, in.Progress, clock.Today())
		if errors.Is(err, store.ErrGoalNotFound) {
			return nil, store.Goal{}, fmt.Errorf("no goal with id %d; list_goals gives the ids", in.ID)
		}
		return nil, g, toolError("set goal progress", err)
	})
	return server
}

// writeDayTool writes a day as the user: an assistant acts on their behalf,
// so its changes are corrections like taps in the app.
func writeDayTool(ctx context.Context, s *store.Store, habit string, d store.Day, onlyIf []string) (*mcp.CallToolResult, dayResult, error) {
	applied, current, err := s.PutDay(ctx, habit, d, store.SourceApp, onlyIf...)
	if errors.Is(err, store.ErrNotFound) {
		return nil, dayResult{}, fmt.Errorf("no habit with key %q; list_habits gives the keys", habit)
	}
	if err != nil {
		return nil, dayResult{}, toolError("write day", err)
	}
	return nil, dayResult{Date: d.Date, Habit: habit, Status: current, Applied: applied}, nil
}

// toolError passes validation errors to the model so it can correct its
// call, and hides internal ones.
func toolError(what string, err error) error {
	if err == nil {
		return nil
	}
	var verr *store.ValidationError
	if errors.As(err, &verr) {
		return err
	}
	log.Printf("mcp %s: %v", what, err)
	return errors.New("internal error")
}
