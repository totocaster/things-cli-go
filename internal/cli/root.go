package cli

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-cli-go/internal/app"
)

type rootOptions struct {
	json  bool
	quiet bool
}

// Execute builds the root command and runs it with the provided runtime.
func Execute(ctx context.Context, runtime app.Runtime) error {
	cmd := newRootCmd(runtime)
	cmd.SetContext(ctx)
	return executeCommand(ctx, runtime, cmd)
}

func executeCommand(ctx context.Context, runtime app.Runtime, cmd *cobra.Command) error {
	err := cmd.ExecuteContext(ctx)
	if err == nil {
		return nil
	}

	code := exitCodeFor(err)
	if reportErr := reportError(runtime.Stderr, err, code, jsonRequested(cmd)); reportErr != nil {
		return newExitError(code, reportErr)
	}

	return newExitError(code, err)
}

func newRootCmd(runtime app.Runtime) *cobra.Command {
	options := &rootOptions{}

	cmd := &cobra.Command{
		Use:           runtime.Build.Binary,
		Short:         "Manage Things 3 tasks from the terminal",
		Long:          "th manages Things 3 tasks on macOS through the app's supported AppleScript automation interface.",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.SetOut(runtime.Stdout)
	cmd.SetErr(runtime.Stderr)
	cmd.PersistentFlags().BoolVar(&options.json, "json", false, "Render structured JSON output")
	cmd.PersistentFlags().BoolVarP(&options.quiet, "quiet", "q", false, "Suppress success output for mutating commands")

	cmd.AddCommand(
		newAddCmd(runtime, options),
		newRenameCmd(runtime, options),
		newNotesCmd(runtime, options),
		newCompleteCmd(runtime, options),
		newCancelCmd(runtime, options),
		newScheduleCmd(runtime, options),
		newDeadlineCmd(runtime, options),
		newMoveCmd(runtime, options),
		newDeleteCmd(runtime, options),
		newTrashCmd(runtime, options),
		newShowCmd(runtime, options),
		newGetCmd(runtime, options),
		newListCmd(runtime, options),
		newInboxCmd(runtime, options),
		newTodayCmd(runtime, options),
		newLogbookCmd(runtime, options),
		newSearchCmd(runtime, options),
		newDoctorCmd(runtime, options),
		newConfigCmd(runtime, options),
		newCompletionCmd(runtime),
		newVersionCmd(runtime, options),
	)

	return cmd
}

func jsonRequested(cmd *cobra.Command) bool {
	flag := cmd.Root().PersistentFlags().Lookup("json")
	if flag == nil {
		return false
	}
	return flag.Value.String() == "true"
}
