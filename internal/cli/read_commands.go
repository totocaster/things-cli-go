package cli

import (
	"errors"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-cli-go/internal/app"
	"github.com/totocaster/things-cli-go/internal/output"
	"github.com/totocaster/things-cli-go/internal/things"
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
		Use:     "list <inbox|today|anytime|upcoming|someday|logbook|projects|areas>",
		Short:   "List Things items",
		Args:    cobra.ExactArgs(1),
		Example: "  th list today\n  th list logbook\n  th list projects\n  th list inbox --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			switch strings.ToLower(strings.TrimSpace(args[0])) {
			case "projects":
				projects, err := client.ListProjects(cmd.Context())
				if err != nil {
					return err
				}
				return writeProjects(runtime, root, projects)
			case "areas":
				areas, err := client.ListAreas(cmd.Context())
				if err != nil {
					return err
				}
				return writeAreas(runtime, root, areas)
			}

			list, err := normalizeReadList(args[0])
			if err != nil {
				return newExitError(2, err)
			}

			todos, err := client.ListTodos(cmd.Context(), list)
			if err != nil {
				return err
			}

			return writeTodos(runtime, root, todos)
		},
	}
}

func newInboxCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return newBuiltInListCmd(runtime, root, builtInListCommandOptions{
		use:     "inbox",
		short:   "List Things Inbox to-dos",
		example: "  th inbox\n  th inbox --json",
		list:    "Inbox",
	})
}

func newTodayCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return newBuiltInListCmd(runtime, root, builtInListCommandOptions{
		use:     "today",
		short:   "List Things Today to-dos",
		example: "  th today\n  th today --json",
		list:    "Today",
	})
}

func newLogbookCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return newBuiltInListCmd(runtime, root, builtInListCommandOptions{
		use:     "logbook",
		short:   "List logged Things items",
		example: "  th logbook\n  th logbook --json",
		list:    "Logbook",
	})
}

type builtInListCommandOptions struct {
	use     string
	short   string
	example string
	list    string
}

func newBuiltInListCmd(runtime app.Runtime, root *rootOptions, options builtInListCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:     options.use,
		Short:   options.short,
		Args:    cobra.NoArgs,
		Example: options.example,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			todos, err := client.ListTodos(cmd.Context(), options.list)
			if err != nil {
				return err
			}

			return writeTodos(runtime, root, todos)
		},
	}
}

func newSearchCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:     "search <query>",
		Short:   "Search Things to-dos",
		Args:    cobra.ExactArgs(1),
		Example: "  th search milk\n  th search milk --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := requireThingsClient(runtime)
			if err != nil {
				return err
			}

			query := strings.TrimSpace(args[0])
			if query == "" {
				return newExitError(2, errors.New("query cannot be empty"))
			}

			todos, err := client.SearchTodos(cmd.Context(), query)
			if err != nil {
				return err
			}

			return writeTodos(runtime, root, todos)
		},
	}
}

func normalizeReadList(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	switch strings.ToLower(value) {
	case "inbox":
		return "Inbox", nil
	case "today":
		return "Today", nil
	case "anytime":
		return "Anytime", nil
	case "upcoming":
		return "Upcoming", nil
	case "someday":
		return "Someday", nil
	case "logbook":
		return "Logbook", nil
	default:
		return "", errors.New("unsupported list " + strconv.Quote(value) + "; use inbox, today, anytime, upcoming, someday, logbook, projects, or areas")
	}
}

func writeTodos(runtime app.Runtime, root *rootOptions, todos []things.Todo) error {
	if root.json {
		if todos == nil {
			todos = []things.Todo{}
		}
		return output.JSON(runtime.Stdout, todos)
	}

	for _, todo := range todos {
		if err := writeTodoListLine(runtime, todo); err != nil {
			return err
		}
	}
	return nil
}

func writeProjects(runtime app.Runtime, root *rootOptions, projects []things.Project) error {
	if root.json {
		if projects == nil {
			projects = []things.Project{}
		}
		return output.JSON(runtime.Stdout, projects)
	}

	for _, project := range projects {
		if err := writeProjectListLine(runtime, project); err != nil {
			return err
		}
	}
	return nil
}

func writeAreas(runtime app.Runtime, root *rootOptions, areas []things.Area) error {
	if root.json {
		if areas == nil {
			areas = []things.Area{}
		}
		return output.JSON(runtime.Stdout, areas)
	}

	for _, area := range areas {
		if err := writeAreaLine(runtime, area); err != nil {
			return err
		}
	}
	return nil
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

func writeTodoListLine(runtime app.Runtime, todo things.Todo) error {
	return output.Line(runtime.Stdout, "%s\t%s\t%s", todo.ID, displayStatus(todo.Status), todo.Name)
}

func writeProjectListLine(runtime app.Runtime, project things.Project) error {
	return output.Line(runtime.Stdout, "%s\t%s\t%s", project.ID, displayStatus(project.Status), project.Name)
}

func displayStatus(status string) string {
	status = strings.TrimSpace(status)
	if status == "" {
		return "unknown"
	}
	return status
}

func writeAreaLine(runtime app.Runtime, area things.Area) error {
	return output.Line(runtime.Stdout, "%s\t%s", area.ID, area.Name)
}
