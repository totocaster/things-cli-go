package app

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/totocaster/things-cli-go/internal/paths"
	"github.com/totocaster/things-cli-go/internal/things"
)

// Runtime carries the process dependencies a command needs to execute.
type Runtime struct {
	Stdout          io.Writer
	Stderr          io.Writer
	Now             func() time.Time
	ConfigDir       func() (string, error)
	AutomationCheck func(context.Context) error
	Things          things.Client
	Build           BuildInfo
}

// DefaultRuntime wires the real process dependencies for the CLI.
func DefaultRuntime(build BuildInfo) Runtime {
	now := time.Now
	appleScriptClient := things.NewAppleScriptClient(things.RunnerFunc(things.RunAppleScript))

	return Runtime{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Now:    now,
		ConfigDir: func() (string, error) {
			return paths.ConfigDir(build.Binary)
		},
		AutomationCheck: func(ctx context.Context) error {
			_, err := things.RunAppleScript(ctx, `tell application "Things3" to return id`)
			return err
		},
		Things: things.NewHybridClient(
			things.NewSQLiteClient(things.DefaultSQLiteDatabasePath, now),
			appleScriptClient,
		),
		Build: build,
	}
}
