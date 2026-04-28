package things

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestAppleScriptClientAddTodoPassesUserInputAsArguments(t *testing.T) {
	t.Parallel()

	when := time.Date(2026, time.April, 29, 0, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	runner := &recordingRunner{output: "todo-id-123"}
	client := NewAppleScriptClient(runner)

	input := AddTodoInput{
		Name:      `Buy "milk"`,
		Notes:     "2%\nfrom the corner shop",
		TagNames:  []string{"Errand", "Home"},
		List:      "Inbox",
		ProjectID: "project-id",
		When:      &when,
		Due:       &deadline,
	}

	todo, err := client.AddTodo(context.Background(), input)
	if err != nil {
		t.Fatalf("AddTodo returned error: %v", err)
	}

	if todo.ID != "todo-id-123" {
		t.Fatalf("unexpected todo ID %q", todo.ID)
	}

	wantArgs := []string{
		`Buy "milk"`,
		"2%\nfrom the corner shop",
		"Errand, Home",
		"Inbox",
		"project-id",
		"",
		"2026",
		"4",
		"29",
		"2026",
		"5",
		"1",
	}
	if got := strings.Join(runner.args, "\x00"); got != strings.Join(wantArgs, "\x00") {
		t.Fatalf("unexpected args %#v", runner.args)
	}

	for _, userValue := range []string{input.Name, input.Notes, "Errand, Home", input.ProjectID} {
		if strings.Contains(runner.script, userValue) {
			t.Fatalf("script contains user input %q", userValue)
		}
	}
}

func TestAppleScriptClientAddTodoRejectsEmptyReturnedID(t *testing.T) {
	t.Parallel()

	client := NewAppleScriptClient(&recordingRunner{})

	_, err := client.AddTodo(context.Background(), AddTodoInput{Name: "Buy milk"})
	if err == nil {
		t.Fatal("expected AddTodo to fail")
	}
	if !strings.Contains(err.Error(), "did not return") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestAppleScriptClientMutationMethodsUseArguments(t *testing.T) {
	t.Parallel()

	date := time.Date(2026, time.April, 29, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		run        func(*AppleScriptClient) error
		wantArgs   []string
		wantScript string
	}{
		{
			name: "rename",
			run: func(client *AppleScriptClient) error {
				return client.RenameTodo(context.Background(), "todo-id-1", `Buy "oat" milk`)
			},
			wantArgs: []string{"todo-id-1", `Buy "oat" milk`},
		},
		{
			name: "notes",
			run: func(client *AppleScriptClient) error {
				return client.SetNotes(context.Background(), "todo-id-1", "Remember 2%")
			},
			wantArgs: []string{"todo-id-1", "Remember 2%"},
		},
		{
			name: "schedule",
			run: func(client *AppleScriptClient) error {
				return client.ScheduleTodo(context.Background(), "todo-id-1", date)
			},
			wantArgs: []string{"todo-id-1", "2026", "4", "29"},
		},
		{
			name: "clear schedule",
			run: func(client *AppleScriptClient) error {
				return client.ClearSchedule(context.Background(), "todo-id-1")
			},
			wantArgs: []string{"todo-id-1"},
		},
		{
			name: "deadline",
			run: func(client *AppleScriptClient) error {
				return client.SetDeadline(context.Background(), "todo-id-1", date)
			},
			wantArgs: []string{"todo-id-1", "2026", "4", "29"},
		},
		{
			name: "clear deadline",
			run: func(client *AppleScriptClient) error {
				return client.ClearDeadline(context.Background(), "todo-id-1")
			},
			wantArgs:   []string{"todo-id-1"},
			wantScript: "delete due date",
		},
		{
			name: "move",
			run: func(client *AppleScriptClient) error {
				return client.MoveTodo(context.Background(), "todo-id-1", MoveTodoInput{List: "Today"})
			},
			wantArgs: []string{"todo-id-1", "Today", "", ""},
		},
		{
			name: "delete",
			run: func(client *AppleScriptClient) error {
				return client.DeleteTodo(context.Background(), "todo-id-1")
			},
			wantArgs: []string{"todo-id-1"},
		},
		{
			name: "empty trash",
			run: func(client *AppleScriptClient) error {
				return client.EmptyTrash(context.Background())
			},
			wantArgs: nil,
		},
		{
			name: "show",
			run: func(client *AppleScriptClient) error {
				return client.ShowTodo(context.Background(), "todo-id-1")
			},
			wantArgs: []string{"todo-id-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			runner := &recordingRunner{output: "ok"}
			client := NewAppleScriptClient(runner)

			if err := tt.run(client); err != nil {
				t.Fatalf("method returned error: %v", err)
			}

			if got := strings.Join(runner.args, "\x00"); got != strings.Join(tt.wantArgs, "\x00") {
				t.Fatalf("unexpected args %#v", runner.args)
			}
			if tt.wantScript != "" && !strings.Contains(runner.script, tt.wantScript) {
				t.Fatalf("expected script to contain %q, got %q", tt.wantScript, runner.script)
			}
		})
	}
}

func TestAppleScriptClientGetAndListParseOutput(t *testing.T) {
	t.Parallel()

	encoded := "todo-id-1" + todoFieldSeparator + "Buy milk" + todoFieldSeparator + "" + todoFieldSeparator + "open" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + ""

	t.Run("get", func(t *testing.T) {
		t.Parallel()

		runner := &recordingRunner{output: encoded}
		client := NewAppleScriptClient(runner)

		todo, err := client.GetTodo(context.Background(), "todo-id-1")
		if err != nil {
			t.Fatalf("GetTodo returned error: %v", err)
		}

		if todo.ID != "todo-id-1" || runner.args[0] != "todo-id-1" {
			t.Fatalf("unexpected todo %#v args %#v", todo, runner.args)
		}
	})

	t.Run("list", func(t *testing.T) {
		t.Parallel()

		runner := &recordingRunner{output: encoded + todoRecordSeparator + encoded}
		client := NewAppleScriptClient(runner)

		todos, err := client.ListTodos(context.Background(), "Today")
		if err != nil {
			t.Fatalf("ListTodos returned error: %v", err)
		}

		if len(todos) != 2 || runner.args[0] != "Today" {
			t.Fatalf("unexpected todos %#v args %#v", todos, runner.args)
		}
	})
}

func TestAppleScriptClientProjectAreaAndSearchMethods(t *testing.T) {
	t.Parallel()

	encodedTodo := "todo-id-1" + todoFieldSeparator + "Buy milk" + todoFieldSeparator + "" + todoFieldSeparator + "open" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + ""
	encodedArea := "area-id-1" + todoFieldSeparator + "Home" + todoFieldSeparator + "Personal"

	t.Run("search", func(t *testing.T) {
		t.Parallel()

		runner := &recordingRunner{output: encodedTodo}
		client := NewAppleScriptClient(runner)

		todos, err := client.SearchTodos(context.Background(), "milk")
		if err != nil {
			t.Fatalf("SearchTodos returned error: %v", err)
		}

		if len(todos) != 1 || runner.args[0] != "milk" {
			t.Fatalf("unexpected todos %#v args %#v", todos, runner.args)
		}
		if strings.Contains(runner.script, "milk") {
			t.Fatal("search script contains query text")
		}
	})

	t.Run("projects", func(t *testing.T) {
		t.Parallel()

		runner := &recordingRunner{output: encodedTodo}
		client := NewAppleScriptClient(runner)

		projects, err := client.ListProjects(context.Background())
		if err != nil {
			t.Fatalf("ListProjects returned error: %v", err)
		}

		if len(projects) != 1 || projects[0].ID != "todo-id-1" || len(runner.args) != 0 {
			t.Fatalf("unexpected projects %#v args %#v", projects, runner.args)
		}
	})

	t.Run("areas", func(t *testing.T) {
		t.Parallel()

		runner := &recordingRunner{output: encodedArea}
		client := NewAppleScriptClient(runner)

		areas, err := client.ListAreas(context.Background())
		if err != nil {
			t.Fatalf("ListAreas returned error: %v", err)
		}

		if len(areas) != 1 || areas[0].ID != "area-id-1" || len(runner.args) != 0 {
			t.Fatalf("unexpected areas %#v args %#v", areas, runner.args)
		}
	})
}

type recordingRunner struct {
	script string
	args   []string
	output string
	err    error
}

func (r *recordingRunner) RunAppleScript(ctx context.Context, script string, args ...string) (string, error) {
	r.script = script
	r.args = append([]string(nil), args...)
	if r.err != nil {
		return "", r.err
	}
	return r.output, nil
}
