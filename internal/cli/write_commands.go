package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-go/internal/app"
	"github.com/totocaster/things-go/internal/output"
	"github.com/totocaster/things-go/internal/things"
)

type actionResponse struct {
	ID     string `json:"id"`
	Action string `json:"action"`
	Date   string `json:"date,omitempty"`
}

func newRenameCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:     "rename <id> <title>",
		Short:   "Rename a Things to-do",
		Args:    cobra.ExactArgs(2),
		Example: "  th rename JLMPABC123 \"Buy oat milk\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}
			title := strings.TrimSpace(args[1])
			if title == "" {
				return newExitError(2, errors.New("title cannot be empty"))
			}

			if err := client.RenameTodo(cmd.Context(), id, title); err != nil {
				return err
			}
			return writeAction(runtime, root, actionResponse{ID: id, Action: "renamed"}, "renamed todo %s", id)
		},
	}
}

func newNotesCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	var notes string

	cmd := &cobra.Command{
		Use:     "notes <id> --set <text>",
		Short:   "Replace notes on a Things to-do",
		Args:    cobra.ExactArgs(1),
		Example: "  th notes JLMPABC123 --set \"Remember 2%\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			if !cmd.Flags().Changed("set") {
				return newExitError(2, errors.New("missing required --set"))
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			if err := client.SetNotes(cmd.Context(), id, notes); err != nil {
				return err
			}
			return writeAction(runtime, root, actionResponse{ID: id, Action: "updated_notes"}, "updated notes for todo %s", id)
		},
	}

	cmd.Flags().StringVar(&notes, "set", "", "Replacement notes text")
	return cmd
}

func newCompleteCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return simpleIDCommand(runtime, root, simpleIDCommandOptions{
		use:     "complete <id>",
		short:   "Mark a Things to-do as completed",
		example: "  th complete JLMPABC123",
		action:  "completed",
		text:    "completed todo %s",
		run: func(ctx commandContext, id string) error {
			return ctx.client.CompleteTodo(ctx.cmd.Context(), id)
		},
	})
}

func newCancelCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return simpleIDCommand(runtime, root, simpleIDCommandOptions{
		use:     "cancel <id>",
		short:   "Mark a Things to-do as canceled",
		example: "  th cancel JLMPABC123",
		action:  "canceled",
		text:    "canceled todo %s",
		run: func(ctx commandContext, id string) error {
			return ctx.client.CancelTodo(ctx.cmd.Context(), id)
		},
	})
}

func newScheduleCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return dateCommand(runtime, root, dateCommandOptions{
		use:     "schedule <id> <date>",
		short:   "Schedule a Things to-do",
		example: "  th schedule JLMPABC123 2026-04-29",
		action:  "scheduled",
		text:    "scheduled todo %s for %s",
		run: func(ctx commandContext, id string, date time.Time) error {
			return ctx.client.ScheduleTodo(ctx.cmd.Context(), id, date)
		},
	})
}

func newDeadlineCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return dateCommand(runtime, root, dateCommandOptions{
		use:     "deadline <id> <date>",
		short:   "Set a Things to-do deadline",
		example: "  th deadline JLMPABC123 2026-05-01",
		action:  "deadline_set",
		text:    "set deadline for todo %s to %s",
		run: func(ctx commandContext, id string, date time.Time) error {
			return ctx.client.SetDeadline(ctx.cmd.Context(), id, date)
		},
	})
}

func newDeleteCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:     "delete <id>",
		Short:   "Move a Things to-do to the Trash",
		Args:    cobra.ExactArgs(1),
		Example: "  th delete JLMPABC123 --yes",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}
			if !yes {
				return newExitError(2, errors.New("delete requires --yes"))
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			if err := client.DeleteTodo(cmd.Context(), id); err != nil {
				return err
			}
			return writeAction(runtime, root, actionResponse{ID: id, Action: "moved_to_trash"}, "moved todo %s to trash", id)
		},
	}

	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm moving the to-do to Trash")
	return cmd
}

func newShowCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return simpleIDCommand(runtime, root, simpleIDCommandOptions{
		use:     "show <id>",
		short:   "Reveal a Things to-do in the app",
		example: "  th show JLMPABC123",
		action:  "shown",
		text:    "showed todo %s",
		run: func(ctx commandContext, id string) error {
			return ctx.client.ShowTodo(ctx.cmd.Context(), id)
		},
	})
}

type commandContext struct {
	cmd    *cobra.Command
	client things.Client
}

type simpleIDCommandOptions struct {
	use     string
	short   string
	example string
	action  string
	text    string
	run     func(commandContext, string) error
}

func simpleIDCommand(runtime app.Runtime, root *rootOptions, options simpleIDCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:     options.use,
		Short:   options.short,
		Args:    cobra.ExactArgs(1),
		Example: options.example,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			if err := options.run(commandContext{cmd: cmd, client: client}, id); err != nil {
				return err
			}
			return writeAction(runtime, root, actionResponse{ID: id, Action: options.action}, options.text, id)
		},
	}
}

type dateCommandOptions struct {
	use     string
	short   string
	example string
	action  string
	text    string
	run     func(commandContext, string, time.Time) error
}

func dateCommand(runtime app.Runtime, root *rootOptions, options dateCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:     options.use,
		Short:   options.short,
		Args:    cobra.ExactArgs(2),
		Example: options.example,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			date, err := parseCLIDate(args[1])
			if err != nil {
				return newExitError(2, fmt.Errorf("invalid date %q; use YYYY-MM-DD", args[1]))
			}

			if err := options.run(commandContext{cmd: cmd, client: client}, id, date); err != nil {
				return err
			}

			dateText := date.Format("2006-01-02")
			return writeAction(
				runtime,
				root,
				actionResponse{ID: id, Action: options.action, Date: dateText},
				options.text,
				id,
				dateText,
			)
		},
	}
}

func requireThingsClient(runtime app.Runtime) (things.Client, error) {
	if runtime.Things == nil {
		return nil, errors.New("Things client is not configured")
	}
	return runtime.Things, nil
}

func cleanID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", errors.New("id cannot be empty")
	}
	return id, nil
}

func writeAction(runtime app.Runtime, root *rootOptions, response actionResponse, format string, args ...any) error {
	if root.json {
		return output.JSON(runtime.Stdout, response)
	}
	return output.Line(runtime.Stdout, format, args...)
}
