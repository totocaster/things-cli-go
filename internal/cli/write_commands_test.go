package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenameText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"rename", " todo-id-1 ", "Buy oat milk"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "renamed todo todo-id-1" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "rename" || client.id != "todo-id-1" || client.text != "Buy oat milk" {
		t.Fatalf("unexpected client call action=%q id=%q text=%q", client.action, client.id, client.text)
	}
}

func TestNotesRequiresSetFlag(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"notes", "todo-id-1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "missing required --set") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestCompleteJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"complete", "todo-id-1", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var response actionResponse
	if err := json.Unmarshal(rt.stdout.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if response.ID != "todo-id-1" || response.Action != "completed" {
		t.Fatalf("unexpected response %#v", response)
	}
	if client.action != "complete" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestQuietSuppressesTextSuccessOutput(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"complete", "todo-id-1", "--quiet"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "complete" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestQuietDoesNotSuppressJSONOutput(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"complete", "todo-id-1", "--json", "--quiet"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var response actionResponse
	if err := json.Unmarshal(rt.stdout.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if response.ID != "todo-id-1" || response.Action != "completed" {
		t.Fatalf("unexpected response %#v", response)
	}
}

func TestScheduleParsesDate(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"schedule", "todo-id-1", "2026-04-29"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "scheduled todo todo-id-1 for 2026-04-29" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "schedule" || client.date.Format("2006-01-02") != "2026-04-29" {
		t.Fatalf("unexpected client call action=%q date=%v", client.action, client.date)
	}
}

func TestScheduleNoneClearsSchedule(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"schedule", "todo-id-1", "none"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "cleared schedule for todo todo-id-1" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "clear_schedule" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestDeadlineRejectsInvalidDate(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"deadline", "todo-id-1", "tomorrow"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "invalid date") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestDeadlineNoneClearsDeadlineJSON(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"deadline", "todo-id-1", "none", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	var response actionResponse
	if err := json.Unmarshal(rt.stdout.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if response.ID != "todo-id-1" || response.Action != "deadline_cleared" || response.Date != "" {
		t.Fatalf("unexpected response %#v", response)
	}
	if client.action != "clear_deadline" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestDueAliasClearsDeadline(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"due", "todo-id-1", "clear"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "cleared deadline for todo todo-id-1" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "clear_deadline" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestDeleteRequiresYes(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"delete", "todo-id-1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "delete requires --yes") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestMoveToList(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"move", "todo-id-1", "--list", "today"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "moved todo todo-id-1" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "move" || client.move.List != "Today" {
		t.Fatalf("unexpected client call action=%q move=%#v", client.action, client.move)
	}
}

func TestMoveRequiresOneTarget(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"move", "todo-id-1", "--list", "today", "--area", "area-id-1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestMoveRejectsUpcomingList(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"move", "todo-id-1", "--list", "upcoming"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "unsupported move list") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestDeleteWithYes(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"delete", "todo-id-1", "--yes"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "moved todo todo-id-1 to trash" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "delete" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}

func TestTrashEmptyRequiresYes(t *testing.T) {
	t.Parallel()

	rt := newTestRuntime(t)
	rt.runtime.Things = &fakeThingsClient{}

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"trash", "empty"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected command to fail")
	}
	if !strings.Contains(err.Error(), "trash empty requires --yes") {
		t.Fatalf("unexpected error %q", err)
	}
}

func TestTrashEmptyWithYes(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"trash", "empty", "--yes"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "emptied trash" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "empty_trash" {
		t.Fatalf("unexpected client action %q", client.action)
	}
}

func TestShowText(t *testing.T) {
	t.Parallel()

	client := &fakeThingsClient{}
	rt := newTestRuntime(t)
	rt.runtime.Things = client

	cmd := newRootCmd(rt.runtime)
	cmd.SetArgs([]string{"show", "todo-id-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if got := strings.TrimSpace(rt.stdout.String()); got != "showed todo todo-id-1" {
		t.Fatalf("unexpected output %q", got)
	}
	if client.action != "show" || client.id != "todo-id-1" {
		t.Fatalf("unexpected client call action=%q id=%q", client.action, client.id)
	}
}
