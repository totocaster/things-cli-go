package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestExecuteReportsTextError(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"delete", "todo-id-1"})

	err := executeCommand(context.Background(), rt.runtime, cmd)
	if err == nil {
		t.Fatal("expected command to fail")
	}

	exitErr, ok := err.(interface{ ExitCode() int })
	if !ok {
		t.Fatalf("expected exit error, got %T", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("unexpected exit code %d", exitErr.ExitCode())
	}

	if got := strings.TrimSpace(rt.stderr.String()); got != "Error: delete requires --yes" {
		t.Fatalf("unexpected stderr %q", got)
	}
}

func TestExecuteReportsJSONError(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"delete", "todo-id-1", "--json"})

	err := executeCommand(context.Background(), rt.runtime, cmd)
	if err == nil {
		t.Fatal("expected command to fail")
	}

	var response errorResponse
	if decodeErr := json.Unmarshal(rt.stderr.Bytes(), &response); decodeErr != nil {
		t.Fatalf("failed to parse JSON stderr: %v", decodeErr)
	}
	if response.Error.Message != "delete requires --yes" {
		t.Fatalf("unexpected error message %q", response.Error.Message)
	}
	if response.Error.ExitCode != 2 {
		t.Fatalf("unexpected exit code %d", response.Error.ExitCode)
	}
}
