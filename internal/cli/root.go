package cli

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-go/internal/app"
)

type rootOptions struct {
	json bool
}

// Execute builds the root command and runs it with the provided runtime.
func Execute(ctx context.Context, runtime app.Runtime) error {
	cmd := newRootCmd(runtime)
	cmd.SetContext(ctx)
	return cmd.ExecuteContext(ctx)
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

	cmd.AddCommand(
		newAddCmd(runtime, options),
		newRenameCmd(runtime, options),
		newNotesCmd(runtime, options),
		newCompleteCmd(runtime, options),
		newCancelCmd(runtime, options),
		newScheduleCmd(runtime, options),
		newDeadlineCmd(runtime, options),
		newDeleteCmd(runtime, options),
		newShowCmd(runtime, options),
		newGetCmd(runtime, options),
		newListCmd(runtime, options),
		newSearchCmd(runtime, options),
		newDoctorCmd(runtime, options),
		newConfigCmd(runtime, options),
		newCompletionCmd(runtime),
		newVersionCmd(runtime, options),
	)

	return cmd
}
