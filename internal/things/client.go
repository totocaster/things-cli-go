package things

import (
	"context"
	"time"
)

// Client describes Things operations the CLI depends on.
type Client interface {
	AddTodo(ctx context.Context, input AddTodoInput) (Todo, error)
	GetTodo(ctx context.Context, id string) (Todo, error)
	ListTodos(ctx context.Context, list string) ([]Todo, error)
	SearchTodos(ctx context.Context, query string) ([]Todo, error)
	ListProjects(ctx context.Context) ([]Project, error)
	ListAreas(ctx context.Context) ([]Area, error)
	RenameTodo(ctx context.Context, id string, name string) error
	SetNotes(ctx context.Context, id string, notes string) error
	CompleteTodo(ctx context.Context, id string) error
	CancelTodo(ctx context.Context, id string) error
	ScheduleTodo(ctx context.Context, id string, date time.Time) error
	ClearSchedule(ctx context.Context, id string) error
	SetDeadline(ctx context.Context, id string, date time.Time) error
	ClearDeadline(ctx context.Context, id string) error
	MoveTodo(ctx context.Context, id string, input MoveTodoInput) error
	DeleteTodo(ctx context.Context, id string) error
	EmptyTrash(ctx context.Context) error
	ShowTodo(ctx context.Context, id string) error
}
