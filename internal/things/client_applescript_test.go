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
