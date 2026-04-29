package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/totocaster/things-cli-go/internal/things"
)

func TestGetText(t *testing.T) {
	t.Parallel()

	when := time.Date(2026, time.April, 29, 0, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	client := &fakeThingsClient{
		getTodo: things.Todo{
			ID:             "todo-id-1",
			Name:           "Buy milk",
			Notes:          "2%",
			Status:         "open",
			TagNames:       []string{"Errand", "Home"},
			ActivationDate: &when,
			DueDate:        &deadline,
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"get", " todo-id-1 "})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	output := rt.stdout.String()
	for _, want := range []string{
		"todo-id-1\tBuy milk",
		"status: open",
		"tags: Errand, Home",
		"when: 2026-04-29",
		"deadline: 2026-05-01",
		"notes:\n2%",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected output to contain %q, got %q", want, output)
		}
	}
	if client.getID != "todo-id-1" {
		t.Fatalf("unexpected get ID %q", client.getID)
	}
}

func TestListTodayText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Buy milk", Status: "open"},
			{ID: "todo-id-2", Name: "Call Sam", Status: "completed"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "today"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.listName != "Today" {
		t.Fatalf("unexpected list name %q", client.listName)
	}

	got := strings.TrimSpace(rt.stdout.String())
	want := "todo-id-1\topen\tBuy milk\ntodo-id-2\tcompleted\tCall Sam"
	if got != want {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestTodayShortcutText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Buy milk", Status: "open"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"today"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.listName != "Today" {
		t.Fatalf("unexpected list name %q", client.listName)
	}
	if got := strings.TrimSpace(rt.stdout.String()); got != "todo-id-1\topen\tBuy milk" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestLogbookShortcutText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Done item", Status: "completed"},
			{ID: "todo-id-2", Name: "Canceled item", Status: "canceled"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"logbook"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.listName != "Logbook" {
		t.Fatalf("unexpected list name %q", client.listName)
	}
	if got := strings.TrimSpace(rt.stdout.String()); got != "todo-id-1\tcompleted\tDone item\ntodo-id-2\tcanceled\tCanceled item" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestListLogbookText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Done item", Status: "completed"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "logbook"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.listName != "Logbook" {
		t.Fatalf("unexpected list name %q", client.listName)
	}
	if got := strings.TrimSpace(rt.stdout.String()); got != "todo-id-1\tcompleted\tDone item" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestInboxShortcutJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Process receipt", Status: "open"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"inbox", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.listName != "Inbox" {
		t.Fatalf("unexpected list name %q", client.listName)
	}

	var todos []things.Todo
	if err := json.Unmarshal(rt.stdout.Bytes(), &todos); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if len(todos) != 1 || todos[0].ID != "todo-id-1" {
		t.Fatalf("unexpected todos %#v", todos)
	}
}

func TestListJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		listTodo: []things.Todo{
			{ID: "todo-id-1", Name: "Buy milk", Status: "open"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "inbox", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var todos []things.Todo
	if err := json.Unmarshal(rt.stdout.Bytes(), &todos); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if len(todos) != 1 || todos[0].ID != "todo-id-1" {
		t.Fatalf("unexpected todos %#v", todos)
	}
}

func TestListEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "today", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestListProjectsText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		projects: []things.Project{
			{ID: "project-id-1", Name: "House", Status: "open"},
			{ID: "project-id-2", Name: "Work", Status: "open"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "projects"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	got := strings.TrimSpace(rt.stdout.String())
	want := "project-id-1\topen\tHouse\nproject-id-2\topen\tWork"
	if got != want {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestListProjectsEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "projects", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestTodayEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"today", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestInboxEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"inbox", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestListAreasJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		areas: []things.Area{
			{ID: "area-id-1", Name: "Home", TagNames: []string{"Personal"}},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "areas", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var areas []things.Area
	if err := json.Unmarshal(rt.stdout.Bytes(), &areas); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if len(areas) != 1 || areas[0].ID != "area-id-1" {
		t.Fatalf("unexpected areas %#v", areas)
	}
}

func TestListAreasEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "areas", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestSearchText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		search: []things.Todo{
			{ID: "todo-id-1", Name: "Buy milk", Status: "open"},
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"search", " milk "})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if client.query != "milk" {
		t.Fatalf("unexpected query %q", client.query)
	}
	if got := strings.TrimSpace(rt.stdout.String()); got != "todo-id-1\topen\tBuy milk" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestSearchEmptyJSONUsesArray(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"search", "missing", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "[]" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestSearchRejectsEmptyQuery(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"search", " "})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "query cannot be empty") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestListRejectsUnsupportedList(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"list", "missing"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "unsupported list") {
		t.Fatalf("unexpected error %q", err)
	}
}
