package things

import (
	"context"
	"errors"
	"time"
)

// ReadClient describes Things read operations.
type ReadClient interface {
	GetTodo(ctx context.Context, id string) (Todo, error)
	ListTodos(ctx context.Context, list string) ([]Todo, error)
	SearchTodos(ctx context.Context, query string) ([]Todo, error)
	ListProjects(ctx context.Context) ([]Project, error)
	ListAreas(ctx context.Context) ([]Area, error)
}

// HybridClient routes read operations to one client and mutations to another.
type HybridClient struct {
	reads  ReadClient
	writes Client
}

// NewHybridClient creates a client with separate read and write backends.
func NewHybridClient(reads ReadClient, writes Client) *HybridClient {
	return &HybridClient{reads: reads, writes: writes}
}

// AddTodo creates a Things to-do.
func (c *HybridClient) AddTodo(ctx context.Context, input AddTodoInput) (Todo, error) {
	if c.writes == nil {
		return Todo{}, errors.New("missing Things write client")
	}
	return c.writes.AddTodo(ctx, input)
}

// GetTodo returns one Things to-do by ID.
func (c *HybridClient) GetTodo(ctx context.Context, id string) (Todo, error) {
	if c.reads == nil {
		return Todo{}, errors.New("missing Things read client")
	}
	return c.reads.GetTodo(ctx, id)
}

// ListTodos returns to-dos from a built-in Things list.
func (c *HybridClient) ListTodos(ctx context.Context, list string) ([]Todo, error) {
	if c.reads == nil {
		return nil, errors.New("missing Things read client")
	}
	return c.reads.ListTodos(ctx, list)
}

// SearchTodos returns to-dos matching a query in Things.
func (c *HybridClient) SearchTodos(ctx context.Context, query string) ([]Todo, error) {
	if c.reads == nil {
		return nil, errors.New("missing Things read client")
	}
	return c.reads.SearchTodos(ctx, query)
}

// ListProjects returns Things projects.
func (c *HybridClient) ListProjects(ctx context.Context) ([]Project, error) {
	if c.reads == nil {
		return nil, errors.New("missing Things read client")
	}
	return c.reads.ListProjects(ctx)
}

// ListAreas returns Things areas.
func (c *HybridClient) ListAreas(ctx context.Context) ([]Area, error) {
	if c.reads == nil {
		return nil, errors.New("missing Things read client")
	}
	return c.reads.ListAreas(ctx)
}

// RenameTodo replaces the title of a Things to-do.
func (c *HybridClient) RenameTodo(ctx context.Context, id string, name string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.RenameTodo(ctx, id, name)
}

// SetNotes replaces the notes on a Things to-do.
func (c *HybridClient) SetNotes(ctx context.Context, id string, notes string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.SetNotes(ctx, id, notes)
}

// CompleteTodo marks a Things to-do as completed.
func (c *HybridClient) CompleteTodo(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.CompleteTodo(ctx, id)
}

// CancelTodo marks a Things to-do as canceled.
func (c *HybridClient) CancelTodo(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.CancelTodo(ctx, id)
}

// ScheduleTodo schedules a Things to-do for a date.
func (c *HybridClient) ScheduleTodo(ctx context.Context, id string, date time.Time) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.ScheduleTodo(ctx, id, date)
}

// ClearSchedule removes the scheduled date from a Things to-do.
func (c *HybridClient) ClearSchedule(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.ClearSchedule(ctx, id)
}

// SetDeadline sets the deadline on a Things to-do.
func (c *HybridClient) SetDeadline(ctx context.Context, id string, date time.Time) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.SetDeadline(ctx, id, date)
}

// ClearDeadline removes the deadline from a Things to-do.
func (c *HybridClient) ClearDeadline(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.ClearDeadline(ctx, id)
}

// MoveTodo moves a Things to-do to another list, project, or area.
func (c *HybridClient) MoveTodo(ctx context.Context, id string, input MoveTodoInput) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.MoveTodo(ctx, id, input)
}

// DeleteTodo moves a Things to-do to Trash.
func (c *HybridClient) DeleteTodo(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.DeleteTodo(ctx, id)
}

// EmptyTrash permanently empties Things Trash.
func (c *HybridClient) EmptyTrash(ctx context.Context) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.EmptyTrash(ctx)
}

// ShowTodo reveals a Things to-do in the app.
func (c *HybridClient) ShowTodo(ctx context.Context, id string) error {
	if c.writes == nil {
		return errors.New("missing Things write client")
	}
	return c.writes.ShowTodo(ctx, id)
}
