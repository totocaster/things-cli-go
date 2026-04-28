package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestDoctorJSON(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"doctor", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var response doctorResponse
	if err := json.Unmarshal(rt.stdout.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}

	if response.ConfigExists {
		t.Fatal("expected config file to be absent")
	}
}

func TestDoctorCheckAutomationJSON(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	called := false
	rt.runtime.AutomationCheck = func(ctx context.Context) error {
		called = true
		return nil
	}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"doctor", "--check-automation", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var response doctorResponse
	if err := json.Unmarshal(rt.stdout.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if !called {
		t.Fatal("expected automation check to be called")
	}
	if response.AutomationPermission != "ok" {
		t.Fatalf("unexpected automation permission %q", response.AutomationPermission)
	}
}

func TestDoctorCheckAutomationTextFailure(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.AutomationCheck = func(ctx context.Context) error {
		return errors.New("not authorized")
	}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"doctor", "--check-automation"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := rt.stdout.String(); !strings.Contains(got, "automation_permission: failed (not authorized)") {
		t.Fatalf("unexpected output %q", got)
	}
}
