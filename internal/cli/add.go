package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/totocaster/things-cli-go/internal/app"
	"github.com/totocaster/things-cli-go/internal/output"
	"github.com/totocaster/things-cli-go/internal/things"
)

type addOptions struct {
	notes    string
	tags     []string
	today    bool
	when     string
	deadline string
	list     string
	project  string
	area     string
}

func newAddCmd(runtime app.Runtime, root *rootOptions) *cobra.Command {
	options := &addOptions{}

	cmd := &cobra.Command{
		Use:     "add <title>",
		Short:   "Create a Things to-do",
		Args:    cobra.ExactArgs(1),
		Example: "  th add \"Buy milk\"\n  th add \"Buy milk\" --today\n  th add \"Buy milk\" --when 2026-04-29 --deadline 2026-05-01\n  th add \"Buy milk\" --tag Errand --tag Home",
		RunE: func(cmd *cobra.Command, args []string) error {
			input, err := options.input(args[0], runtime.Now())
			if err != nil {
				return newExitError(2, err)
			}

			if runtime.Things == nil {
				return errors.New("things client is not configured")
			}

			todo, err := runtime.Things.AddTodo(cmd.Context(), input)
			if err != nil {
				return err
			}

			if root.json {
				return output.JSON(runtime.Stdout, todo)
			}
			if root.quiet {
				return nil
			}

			return output.Line(runtime.Stdout, "created todo %s", todo.ID)
		},
	}

	cmd.Flags().StringVar(&options.notes, "notes", "", "Set notes on the new to-do")
	cmd.Flags().StringArrayVar(&options.tags, "tag", nil, "Assign a tag; repeat or comma-separate")
	cmd.Flags().BoolVar(&options.today, "today", false, "Schedule the to-do for today")
	cmd.Flags().StringVar(&options.when, "when", "", "Schedule date in YYYY-MM-DD")
	cmd.Flags().StringVar(&options.deadline, "deadline", "", "Deadline date in YYYY-MM-DD")
	cmd.Flags().StringVar(&options.list, "list", "", "Create in a built-in Things list")
	cmd.Flags().StringVar(&options.project, "project", "", "Create in a project by ID")
	cmd.Flags().StringVar(&options.area, "area", "", "Create in an area by ID")

	return cmd
}

func (o addOptions) input(title string, now time.Time) (things.AddTodoInput, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return things.AddTodoInput{}, errors.New("title cannot be empty")
	}

	if o.today && o.when != "" {
		return things.AddTodoInput{}, errors.New("--today and --when cannot be used together")
	}

	targets := countNonEmpty(o.list, o.project, o.area)
	if targets > 1 {
		return things.AddTodoInput{}, errors.New("--list, --project, and --area are mutually exclusive")
	}

	var when *time.Time
	if o.today {
		today := dateOnly(now)
		when = &today
	}
	if o.when != "" {
		parsed, err := parseCLIDate(o.when)
		if err != nil {
			return things.AddTodoInput{}, fmt.Errorf("invalid --when date %q; use YYYY-MM-DD", o.when)
		}
		when = &parsed
	}

	var deadline *time.Time
	if o.deadline != "" {
		parsed, err := parseCLIDate(o.deadline)
		if err != nil {
			return things.AddTodoInput{}, fmt.Errorf("invalid --deadline date %q; use YYYY-MM-DD", o.deadline)
		}
		deadline = &parsed
	}

	list, err := normalizeList(o.list)
	if err != nil {
		return things.AddTodoInput{}, err
	}

	return things.AddTodoInput{
		Name:      title,
		Notes:     o.notes,
		TagNames:  normalizeTags(o.tags),
		List:      list,
		ProjectID: strings.TrimSpace(o.project),
		AreaID:    strings.TrimSpace(o.area),
		When:      when,
		Due:       deadline,
	}, nil
}

func parseCLIDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func normalizeTags(values []string) []string {
	var tags []string
	for _, value := range values {
		for _, tag := range strings.Split(value, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

func normalizeList(value string) (string, error) {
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
	default:
		return "", fmt.Errorf("unsupported list %q; use inbox, today, anytime, upcoming, or someday", value)
	}
}

func countNonEmpty(values ...string) int {
	count := 0
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			count++
		}
	}
	return count
}
