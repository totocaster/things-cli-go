package things

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// ScriptRunner runs an AppleScript program with positional arguments.
type ScriptRunner interface {
	RunAppleScript(ctx context.Context, script string, args ...string) (string, error)
}

// RunnerFunc adapts a function into a ScriptRunner.
type RunnerFunc func(ctx context.Context, script string, args ...string) (string, error)

// RunAppleScript calls f.
func (f RunnerFunc) RunAppleScript(ctx context.Context, script string, args ...string) (string, error) {
	return f(ctx, script, args...)
}

// RunAppleScript executes osascript and passes every dynamic value through argv.
func RunAppleScript(ctx context.Context, script string, args ...string) (string, error) {
	cmdArgs := append([]string{"-e", script}, args...)
	cmd := exec.CommandContext(ctx, "osascript", cmdArgs...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("osascript failed: %w: %s", err, strings.TrimSpace(string(out)))
	}

	return strings.TrimSpace(string(out)), nil
}
