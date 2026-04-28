package things

import (
	"fmt"
	"strings"
	"time"
)

const (
	todoFieldSeparator  = "\x1f"
	todoRecordSeparator = "\x1e"
)

func parseTodos(text string) ([]Todo, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}

	records := strings.Split(text, todoRecordSeparator)
	todos := make([]Todo, 0, len(records))
	for _, record := range records {
		todo, err := parseTodo(record)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, nil
}

func parseProjects(text string) ([]Project, error) {
	todos, err := parseTodos(text)
	if err != nil {
		return nil, err
	}

	projects := make([]Project, 0, len(todos))
	for _, todo := range todos {
		projects = append(projects, Project{
			ID:               todo.ID,
			Name:             todo.Name,
			Notes:            todo.Notes,
			Status:           todo.Status,
			TagNames:         todo.TagNames,
			CreationDate:     todo.CreationDate,
			ModificationDate: todo.ModificationDate,
			DueDate:          todo.DueDate,
		})
	}

	return projects, nil
}

func parseAreas(text string) ([]Area, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}

	records := strings.Split(text, todoRecordSeparator)
	areas := make([]Area, 0, len(records))
	for _, record := range records {
		area, err := parseArea(record)
		if err != nil {
			return nil, err
		}
		areas = append(areas, area)
	}

	return areas, nil
}

func parseTodo(text string) (Todo, error) {
	fields := strings.Split(text, todoFieldSeparator)
	if len(fields) != 9 {
		return Todo{}, fmt.Errorf("unexpected Things to-do output: got %d fields", len(fields))
	}

	creationDate, err := parseThingsDate(fields[5])
	if err != nil {
		return Todo{}, fmt.Errorf("invalid creation date: %w", err)
	}
	modificationDate, err := parseThingsDate(fields[6])
	if err != nil {
		return Todo{}, fmt.Errorf("invalid modification date: %w", err)
	}
	dueDate, err := parseThingsDate(fields[7])
	if err != nil {
		return Todo{}, fmt.Errorf("invalid due date: %w", err)
	}
	activationDate, err := parseThingsDate(fields[8])
	if err != nil {
		return Todo{}, fmt.Errorf("invalid activation date: %w", err)
	}

	return Todo{
		ID:               fields[0],
		Name:             fields[1],
		Notes:            fields[2],
		Status:           fields[3],
		TagNames:         parseTagNames(fields[4]),
		CreationDate:     creationDate,
		ModificationDate: modificationDate,
		DueDate:          dueDate,
		ActivationDate:   activationDate,
	}, nil
}

func parseArea(text string) (Area, error) {
	fields := strings.Split(text, todoFieldSeparator)
	if len(fields) != 3 {
		return Area{}, fmt.Errorf("unexpected Things area output: got %d fields", len(fields))
	}

	return Area{
		ID:       fields[0],
		Name:     fields[1],
		TagNames: parseTagNames(fields[2]),
	}, nil
}

func parseThingsDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseTagNames(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			tags = append(tags, part)
		}
	}
	return tags
}
