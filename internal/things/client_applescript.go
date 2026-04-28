package things

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// AppleScriptClient controls Things 3 through its supported AppleScript API.
type AppleScriptClient struct {
	runner ScriptRunner
}

// NewAppleScriptClient creates a Things client backed by osascript.
func NewAppleScriptClient(runner ScriptRunner) *AppleScriptClient {
	return &AppleScriptClient{runner: runner}
}

// AddTodo creates a Things to-do and returns the ID reported by Things.
func (c *AppleScriptClient) AddTodo(ctx context.Context, input AddTodoInput) (Todo, error) {
	if c.runner == nil {
		return Todo{}, errors.New("missing AppleScript runner")
	}

	args := []string{
		input.Name,
		input.Notes,
		strings.Join(input.TagNames, ", "),
		input.List,
		input.ProjectID,
		input.AreaID,
	}
	args = append(args, dateArgs(input.When)...)
	args = append(args, dateArgs(input.Due)...)

	id, err := c.runner.RunAppleScript(ctx, addTodoScript, args...)
	if err != nil {
		return Todo{}, err
	}

	id = strings.TrimSpace(id)
	if id == "" {
		return Todo{}, errors.New("things did not return a to-do ID")
	}

	return Todo{
		ID:             id,
		Name:           input.Name,
		Notes:          input.Notes,
		Status:         "open",
		TagNames:       input.TagNames,
		DueDate:        input.Due,
		ActivationDate: input.When,
	}, nil
}

// GetTodo returns one Things to-do by ID.
func (c *AppleScriptClient) GetTodo(ctx context.Context, id string) (Todo, error) {
	out, err := c.runOutput(ctx, getTodoScript, id)
	if err != nil {
		return Todo{}, err
	}

	return parseTodo(out)
}

// ListTodos returns to-dos from a built-in Things list.
func (c *AppleScriptClient) ListTodos(ctx context.Context, list string) ([]Todo, error) {
	out, err := c.runOutput(ctx, listTodosScript, list)
	if err != nil {
		return nil, err
	}

	return parseTodos(out)
}

// SearchTodos returns to-dos matching a query in Things.
func (c *AppleScriptClient) SearchTodos(ctx context.Context, query string) ([]Todo, error) {
	out, err := c.runOutput(ctx, searchTodosScript, query)
	if err != nil {
		return nil, err
	}

	return parseTodos(out)
}

// ListProjects returns Things projects.
func (c *AppleScriptClient) ListProjects(ctx context.Context) ([]Project, error) {
	out, err := c.runOutput(ctx, listProjectsScript)
	if err != nil {
		return nil, err
	}

	return parseProjects(out)
}

// ListAreas returns Things areas.
func (c *AppleScriptClient) ListAreas(ctx context.Context) ([]Area, error) {
	out, err := c.runOutput(ctx, listAreasScript)
	if err != nil {
		return nil, err
	}

	return parseAreas(out)
}

// RenameTodo replaces the title of a Things to-do.
func (c *AppleScriptClient) RenameTodo(ctx context.Context, id string, name string) error {
	return c.run(ctx, renameTodoScript, id, name)
}

// SetNotes replaces the notes on a Things to-do.
func (c *AppleScriptClient) SetNotes(ctx context.Context, id string, notes string) error {
	return c.run(ctx, setNotesScript, id, notes)
}

// CompleteTodo marks a Things to-do as completed.
func (c *AppleScriptClient) CompleteTodo(ctx context.Context, id string) error {
	return c.run(ctx, completeTodoScript, id)
}

// CancelTodo marks a Things to-do as canceled.
func (c *AppleScriptClient) CancelTodo(ctx context.Context, id string) error {
	return c.run(ctx, cancelTodoScript, id)
}

// ScheduleTodo schedules a Things to-do for a date.
func (c *AppleScriptClient) ScheduleTodo(ctx context.Context, id string, date time.Time) error {
	return c.run(ctx, scheduleTodoScript, append([]string{id}, dateArgs(&date)...)...)
}

// ClearSchedule removes the scheduled date from a Things to-do.
func (c *AppleScriptClient) ClearSchedule(ctx context.Context, id string) error {
	return c.run(ctx, clearScheduleScript, id)
}

// SetDeadline sets the deadline on a Things to-do.
func (c *AppleScriptClient) SetDeadline(ctx context.Context, id string, date time.Time) error {
	return c.run(ctx, setDeadlineScript, append([]string{id}, dateArgs(&date)...)...)
}

// ClearDeadline removes the deadline from a Things to-do.
func (c *AppleScriptClient) ClearDeadline(ctx context.Context, id string) error {
	return c.run(ctx, clearDeadlineScript, id)
}

// MoveTodo moves a Things to-do to another list, project, or area.
func (c *AppleScriptClient) MoveTodo(ctx context.Context, id string, input MoveTodoInput) error {
	return c.run(ctx, moveTodoScript, id, input.List, input.ProjectID, input.AreaID)
}

// DeleteTodo moves a Things to-do to Trash.
func (c *AppleScriptClient) DeleteTodo(ctx context.Context, id string) error {
	return c.run(ctx, deleteTodoScript, id)
}

// EmptyTrash permanently empties Things Trash.
func (c *AppleScriptClient) EmptyTrash(ctx context.Context) error {
	return c.run(ctx, emptyTrashScript)
}

// ShowTodo reveals a Things to-do in the app.
func (c *AppleScriptClient) ShowTodo(ctx context.Context, id string) error {
	return c.run(ctx, showTodoScript, id)
}

func (c *AppleScriptClient) run(ctx context.Context, script string, args ...string) error {
	_, err := c.runOutput(ctx, script, args...)
	return err
}

func (c *AppleScriptClient) runOutput(ctx context.Context, script string, args ...string) (string, error) {
	if c.runner == nil {
		return "", errors.New("missing AppleScript runner")
	}

	return c.runner.RunAppleScript(ctx, script, args...)
}

func dateArgs(date *time.Time) []string {
	if date == nil {
		return []string{"", "", ""}
	}

	year, month, day := date.Date()
	return []string{
		fmt.Sprintf("%d", year),
		fmt.Sprintf("%d", int(month)),
		fmt.Sprintf("%d", day),
	}
}

const addTodoScript = `
on run argv
  set taskTitle to item 1 of argv
  set taskNotes to item 2 of argv
  set taskTags to item 3 of argv
  set targetList to item 4 of argv
  set targetProjectID to item 5 of argv
  set targetAreaID to item 6 of argv
  set whenYear to item 7 of argv
  set whenMonth to item 8 of argv
  set whenDay to item 9 of argv
  set dueYear to item 10 of argv
  set dueMonth to item 11 of argv
  set dueDay to item 12 of argv

  tell application "Things3"
    if targetProjectID is not "" then
      tell project id targetProjectID
        set newToDo to make new to do with properties {name:taskTitle}
      end tell
    else if targetAreaID is not "" then
      tell area id targetAreaID
        set newToDo to make new to do with properties {name:taskTitle}
      end tell
    else if targetList is not "" then
      tell list targetList
        set newToDo to make new to do with properties {name:taskTitle}
      end tell
    else
      set newToDo to make new to do with properties {name:taskTitle}
    end if

    if taskNotes is not "" then set notes of newToDo to taskNotes
    if taskTags is not "" then set tag names of newToDo to taskTags

    if dueYear is not "" then
      set dueValue to current date
      set year of dueValue to (dueYear as integer)
      set month of dueValue to (dueMonth as integer)
      set day of dueValue to (dueDay as integer)
      set time of dueValue to 0
      set due date of newToDo to dueValue
    end if

    if whenYear is not "" then
      set whenValue to current date
      set year of whenValue to (whenYear as integer)
      set month of whenValue to (whenMonth as integer)
      set day of whenValue to (whenDay as integer)
      set time of whenValue to 0
      schedule newToDo for whenValue
    end if

    return id of newToDo
  end tell
end run
`

const getTodoScript = todoEncoderScript + `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    set selectedToDo to to do id taskID
  end tell
  return encodeToDo(selectedToDo)
end run
`

const listTodosScript = todoEncoderScript + `
on run argv
  set listName to item 1 of argv
  set recordSeparator to ASCII character 30
  set encodedToDos to {}

  tell application "Things3"
    repeat with selectedToDo in to dos of list listName
      set end of encodedToDos to my encodeToDo(selectedToDo)
    end repeat
  end tell

  set previousDelimiters to AppleScript's text item delimiters
  set AppleScript's text item delimiters to recordSeparator
  set encodedText to encodedToDos as text
  set AppleScript's text item delimiters to previousDelimiters
  return encodedText
end run
`

const searchTodosScript = todoEncoderScript + `
on run argv
  set queryText to item 1 of argv
  set recordSeparator to ASCII character 30
  set encodedToDos to {}

  tell application "Things3"
    repeat with selectedToDo in to dos
      ignoring case
        if (name of selectedToDo contains queryText) or (notes of selectedToDo contains queryText) or (tag names of selectedToDo contains queryText) then
          set end of encodedToDos to my encodeToDo(selectedToDo)
        end if
      end ignoring
    end repeat
  end tell

  set previousDelimiters to AppleScript's text item delimiters
  set AppleScript's text item delimiters to recordSeparator
  set encodedText to encodedToDos as text
  set AppleScript's text item delimiters to previousDelimiters
  return encodedText
end run
`

const listProjectsScript = todoEncoderScript + `
on run argv
  set recordSeparator to ASCII character 30
  set encodedProjects to {}

  tell application "Things3"
    repeat with selectedProject in projects
      set end of encodedProjects to my encodeToDo(selectedProject)
    end repeat
  end tell

  set previousDelimiters to AppleScript's text item delimiters
  set AppleScript's text item delimiters to recordSeparator
  set encodedText to encodedProjects as text
  set AppleScript's text item delimiters to previousDelimiters
  return encodedText
end run
`

const listAreasScript = areaEncoderScript + `
on run argv
  set recordSeparator to ASCII character 30
  set encodedAreas to {}

  tell application "Things3"
    repeat with selectedArea in areas
      set end of encodedAreas to my encodeArea(selectedArea)
    end repeat
  end tell

  set previousDelimiters to AppleScript's text item delimiters
  set AppleScript's text item delimiters to recordSeparator
  set encodedText to encodedAreas as text
  set AppleScript's text item delimiters to previousDelimiters
  return encodedText
end run
`

const todoEncoderScript = `
on encodeToDo(selectedToDo)
  set fieldSeparator to ASCII character 31
  tell application "Things3"
    set tagText to tag names of selectedToDo
    set noteText to notes of selectedToDo
    set dueText to my encodeDate(due date of selectedToDo)
    set activationText to my encodeDate(activation date of selectedToDo)
    set creationText to my encodeDate(creation date of selectedToDo)
    set modificationText to my encodeDate(modification date of selectedToDo)
    return (id of selectedToDo as text) & fieldSeparator & ¬
      (name of selectedToDo as text) & fieldSeparator & ¬
      noteText & fieldSeparator & ¬
      (status of selectedToDo as text) & fieldSeparator & ¬
      tagText & fieldSeparator & ¬
      creationText & fieldSeparator & ¬
      modificationText & fieldSeparator & ¬
      dueText & fieldSeparator & ¬
      activationText
  end tell
end encodeToDo

on encodeDate(dateValue)
  if dateValue is missing value then return ""
  return (year of dateValue as integer as text) & "-" & ¬
    my pad2(month of dateValue as integer) & "-" & ¬
    my pad2(day of dateValue as integer)
end encodeDate

on pad2(numberValue)
  set textValue to numberValue as integer as text
  if length of textValue is 1 then return "0" & textValue
  return textValue
end pad2
`

const areaEncoderScript = `
on encodeArea(selectedArea)
  set fieldSeparator to ASCII character 31
  tell application "Things3"
    return (id of selectedArea as text) & fieldSeparator & ¬
      (name of selectedArea as text) & fieldSeparator & ¬
      (tag names of selectedArea as text)
  end tell
end encodeArea
`

const renameTodoScript = `
on run argv
  set taskID to item 1 of argv
  set taskTitle to item 2 of argv
  tell application "Things3"
    set name of to do id taskID to taskTitle
  end tell
end run
`

const setNotesScript = `
on run argv
  set taskID to item 1 of argv
  set taskNotes to item 2 of argv
  tell application "Things3"
    set notes of to do id taskID to taskNotes
  end tell
end run
`

const completeTodoScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    set status of to do id taskID to completed
  end tell
end run
`

const cancelTodoScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    set status of to do id taskID to canceled
  end tell
end run
`

const scheduleTodoScript = `
on run argv
  set taskID to item 1 of argv
  set whenYear to item 2 of argv
  set whenMonth to item 3 of argv
  set whenDay to item 4 of argv
  tell application "Things3"
    set whenValue to current date
    set year of whenValue to (whenYear as integer)
    set month of whenValue to (whenMonth as integer)
    set day of whenValue to (whenDay as integer)
    set time of whenValue to 0
    schedule to do id taskID for whenValue
  end tell
end run
`

const setDeadlineScript = `
on run argv
  set taskID to item 1 of argv
  set dueYear to item 2 of argv
  set dueMonth to item 3 of argv
  set dueDay to item 4 of argv
  tell application "Things3"
    set dueValue to current date
    set year of dueValue to (dueYear as integer)
    set month of dueValue to (dueMonth as integer)
    set day of dueValue to (dueDay as integer)
    set time of dueValue to 0
    set due date of to do id taskID to dueValue
  end tell
end run
`

const clearScheduleScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    move to do id taskID to list "Anytime"
  end tell
end run
`

const clearDeadlineScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    delete due date of to do id taskID
  end tell
end run
`

const deleteTodoScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    delete to do id taskID
  end tell
end run
`

const moveTodoScript = `
on run argv
  set taskID to item 1 of argv
  set targetList to item 2 of argv
  set targetProjectID to item 3 of argv
  set targetAreaID to item 4 of argv

  tell application "Things3"
    set selectedToDo to to do id taskID
    if targetProjectID is not "" then
      set project of selectedToDo to project id targetProjectID
    else if targetAreaID is not "" then
      set area of selectedToDo to area id targetAreaID
    else
      move selectedToDo to list targetList
    end if
  end tell
end run
`

const emptyTrashScript = `
on run argv
  tell application "Things3"
    empty trash
  end tell
end run
`

const showTodoScript = `
on run argv
  set taskID to item 1 of argv
  tell application "Things3"
    show to do id taskID
  end tell
end run
`
