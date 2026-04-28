package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/totocaster/things-cli-go/internal/things"
)

func TestAddText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		addTodo: things.Todo{
			ID:     "todo-id-123",
			Name:   "Buy milk",
			Status: "open",
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{
		"add",
		" Buy milk ",
		"--today",
		"--deadline",
		"2026-05-01",
		"--notes",
		"2%",
		"--tag",
		"Errand, Home",
		"--list",
		"inbox",
	})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "created todo todo-id-123" {
		t.Fatalf("unexpected output %q", got)
	}

	if client.addInput.Name != "Buy milk" {
		t.Fatalf("unexpected title %q", client.addInput.Name)
	}
	if client.addInput.Notes != "2%" {
		t.Fatalf("unexpected notes %q", client.addInput.Notes)
	}
	if got := strings.Join(client.addInput.TagNames, ","); got != "Errand,Home" {
		t.Fatalf("unexpected tags %q", got)
	}
	if client.addInput.List != "Inbox" {
		t.Fatalf("unexpected list %q", client.addInput.List)
	}
	if client.addInput.When == nil || client.addInput.When.Format("2006-01-02") != "2026-03-11" {
		t.Fatalf("unexpected scheduled date %#v", client.addInput.When)
	}
	if client.addInput.Due == nil || client.addInput.Due.Format("2006-01-02") != "2026-05-01" {
		t.Fatalf("unexpected deadline %#v", client.addInput.Due)
	}
}

func TestAddJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		addTodo: things.Todo{
			ID:     "todo-id-456",
			Name:   "Buy bread",
			Status: "open",
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"add", "Buy bread", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var todo things.Todo
	if err := json.Unmarshal(rt.stdout.Bytes(), &todo); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}

	if todo.ID != "todo-id-456" {
		t.Fatalf("unexpected todo ID %q", todo.ID)
	}
}

func TestAddQuietSuppressesTextOutput(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{
		addTodo: things.Todo{
			ID:     "todo-id-789",
			Name:   "Buy tea",
			Status: "open",
		},
	}

	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"add", "Buy tea", "--quiet"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.addInput.Name != "Buy tea" {
		t.Fatalf("unexpected title %q", client.addInput.Name)
	}
}

func TestAddRejectsConflictingScheduleFlags(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"add", "Buy milk", "--today", "--when", "2026-04-29"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "--today and --when") {
		t.Fatalf("unexpected error %q", err)
	}

	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("expected exit error, got %T", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("unexpected exit code %d", exitErr.ExitCode())
	}
}

func TestAddRejectsInvalidDate(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"add", "Buy milk", "--deadline", "tomorrow"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "invalid --deadline date") {
		t.Fatalf("unexpected error %q", err)
	}
}

type fakeThingsClient struct {
	addInput things.AddTodoInput
	addTodo  things.Todo
	addErr   error
	getID    string
	getTodo  things.Todo
	listName string
	listTodo []things.Todo
	query    string
	search   []things.Todo
	projects []things.Project
	areas    []things.Area
	action   string
	id       string
	text     string
	date     time.Time
	move     things.MoveTodoInput
	err      error
}

func (f *fakeThingsClient) AddTodo(ctx context.Context, input things.AddTodoInput) (things.Todo, error) {
	f.addInput = input
	if f.addErr != nil {
		return things.Todo{}, f.addErr
	}
	return f.addTodo, nil
}

func (f *fakeThingsClient) GetTodo(ctx context.Context, id string) (things.Todo, error) {
	f.getID = id
	if f.err != nil {
		return things.Todo{}, f.err
	}
	return f.getTodo, nil
}

func (f *fakeThingsClient) ListTodos(ctx context.Context, list string) ([]things.Todo, error) {
	f.listName = list
	if f.err != nil {
		return nil, f.err
	}
	return f.listTodo, nil
}

func (f *fakeThingsClient) SearchTodos(ctx context.Context, query string) ([]things.Todo, error) {
	f.query = query
	if f.err != nil {
		return nil, f.err
	}
	return f.search, nil
}

func (f *fakeThingsClient) ListProjects(ctx context.Context) ([]things.Project, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.projects, nil
}

func (f *fakeThingsClient) ListAreas(ctx context.Context) ([]things.Area, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.areas, nil
}

func (f *fakeThingsClient) RenameTodo(ctx context.Context, id string, name string) error {
	f.action = "rename"
	f.id = id
	f.text = name
	return f.err
}

func (f *fakeThingsClient) SetNotes(ctx context.Context, id string, notes string) error {
	f.action = "notes"
	f.id = id
	f.text = notes
	return f.err
}

func (f *fakeThingsClient) CompleteTodo(ctx context.Context, id string) error {
	f.action = "complete"
	f.id = id
	return f.err
}

func (f *fakeThingsClient) CancelTodo(ctx context.Context, id string) error {
	f.action = "cancel"
	f.id = id
	return f.err
}

func (f *fakeThingsClient) ScheduleTodo(ctx context.Context, id string, date time.Time) error {
	f.action = "schedule"
	f.id = id
	f.date = date
	return f.err
}

func (f *fakeThingsClient) ClearSchedule(ctx context.Context, id string) error {
	f.action = "clear_schedule"
	f.id = id
	return f.err
}

func (f *fakeThingsClient) SetDeadline(ctx context.Context, id string, date time.Time) error {
	f.action = "deadline"
	f.id = id
	f.date = date
	return f.err
}

func (f *fakeThingsClient) ClearDeadline(ctx context.Context, id string) error {
	f.action = "clear_deadline"
	f.id = id
	return f.err
}

func (f *fakeThingsClient) MoveTodo(ctx context.Context, id string, input things.MoveTodoInput) error {
	f.action = "move"
	f.id = id
	f.move = input
	return f.err
}

func (f *fakeThingsClient) DeleteTodo(ctx context.Context, id string) error {
	f.action = "delete"
	f.id = id
	return f.err
}

func (f *fakeThingsClient) EmptyTrash(ctx context.Context) error {
	f.action = "empty_trash"
	return f.err
}

func (f *fakeThingsClient) ShowTodo(ctx context.Context, id string) error {
	f.action = "show"
	f.id = id
	return f.err
}
