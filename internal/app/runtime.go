package app

import (
	"io"
	"os"
	"time"

	"github.com/totocaster/things-go/internal/paths"
	"github.com/totocaster/things-go/internal/things"
)

// Runtime carries the process dependencies a command needs to execute.
type Runtime struct {
	Stdout    io.Writer
	Stderr    io.Writer
	Now       func() time.Time
	ConfigDir func() (string, error)
	Things    things.Client
	Build     BuildInfo
}

// DefaultRuntime wires the real process dependencies for the CLI.
func DefaultRuntime(build BuildInfo) Runtime {
	return Runtime{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Now:    time.Now,
		ConfigDir: func() (string, error) {
			return paths.ConfigDir(build.Binary)
		},
		Things: things.NewAppleScriptClient(things.RunnerFunc(things.RunAppleScript)),
		Build:  build,
	}
}
