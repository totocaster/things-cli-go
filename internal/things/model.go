package things

import "time"

// Todo is the stable task shape emitted by CLI JSON output.
type Todo struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Notes            string     `json:"notes,omitempty"`
	Status           string     `json:"status"`
	TagNames         []string   `json:"tag_names,omitempty"`
	CreationDate     *time.Time `json:"creation_date,omitempty"`
	ModificationDate *time.Time `json:"modification_date,omitempty"`
	DueDate          *time.Time `json:"due_date,omitempty"`
	ActivationDate   *time.Time `json:"activation_date,omitempty"`
}

// Project is the stable project shape emitted by CLI JSON output.
type Project struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Notes            string     `json:"notes,omitempty"`
	Status           string     `json:"status"`
	TagNames         []string   `json:"tag_names,omitempty"`
	CreationDate     *time.Time `json:"creation_date,omitempty"`
	ModificationDate *time.Time `json:"modification_date,omitempty"`
	DueDate          *time.Time `json:"due_date,omitempty"`
}

// Area is the stable area shape emitted by CLI JSON output.
type Area struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	TagNames []string `json:"tag_names,omitempty"`
}

// AddTodoInput contains the user-supplied fields needed to create a to-do.
type AddTodoInput struct {
	Name      string
	Notes     string
	TagNames  []string
	List      string
	ProjectID string
	AreaID    string
	When      *time.Time
	Due       *time.Time
}

// MoveTodoInput describes where an existing to-do should be moved.
type MoveTodoInput struct {
	List      string
	ProjectID string
	AreaID    string
}
