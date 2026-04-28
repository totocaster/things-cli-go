package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-go/internal/app"
	"github.com/totocaster/things-go/internal/output"
	"github.com/totocaster/things-go/internal/things"
)

func newGetCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:     "get <id>",
		Short:   "Show one Things to-do",
		Args:    cobra.ExactArgs(1),
		Example: "  th get JLMPABC123\n  th get JLMPABC123 --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			id, err := cleanID(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			todo, err := client.GetTodo(cmd.Context(), id)
			if err != nil {
				return err
			}

			if root.json {
				return output.JSON(runtime.Stdout, todo)
			}

			return writeTodo(runtime, todo)
		},
	}
}

func newListCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:     "list <inbox|today|anytime|upcoming|someday>",
		Short:   "List Things to-dos",
		Args:    cobra.ExactArgs(1),
		Example: "  th list today\n  th list inbox --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			list, err := normalizeList(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			todos, err := client.ListTodos(cmd.Context(), list)
			if err != nil {
				return err
			}

			if root.json {
				return output.JSON(runtime.Stdout, todos)
			}

			for _, todo := range todos {
				if err := writeTodoLine(runtime, todo); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func writeTodo(runtime app.Runtime, todo things.Todo) error {
	if err := writeTodoLine(runtime, todo); err != nil {
		return err
	}
	if todo.Status != "" {
		if err := output.Line(runtime.Stdout, "status: %s", todo.Status); err != nil {
			return err
		}
	}
	if len(todo.TagNames) > 0 {
		if err := output.Line(runtime.Stdout, "tags: %s", strings.Join(todo.TagNames, ", ")); err != nil {
			return err
		}
	}
	if todo.ActivationDate != nil {
		if err := output.Line(runtime.Stdout, "when: %s", todo.ActivationDate.Format("2006-01-02")); err != nil {
			return err
		}
	}
	if todo.DueDate != nil {
		if err := output.Line(runtime.Stdout, "deadline: %s", todo.DueDate.Format("2006-01-02")); err != nil {
			return err
		}
	}
	if todo.Notes != "" {
		if err := output.Line(runtime.Stdout, "notes:"); err != nil {
			return err
		}
		return output.Raw(runtime.Stdout, todo.Notes+"\n")
	}
	return nil
}

func writeTodoLine(runtime app.Runtime, todo things.Todo) error {
	return output.Line(runtime.Stdout, "%s\t%s", todo.ID, todo.Name)
}
