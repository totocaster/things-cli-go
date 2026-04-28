package things

import "testing"

func TestParseTodo(t *testing.T) {
	t.Parallel()

	text := "todo-id-1" + todoFieldSeparator +
		"Buy milk" + todoFieldSeparator +
		"2%" + todoFieldSeparator +
		"open" + todoFieldSeparator +
		"Errand, Home" + todoFieldSeparator +
		"2026-04-01" + todoFieldSeparator +
		"2026-04-02" + todoFieldSeparator +
		"2026-05-01" + todoFieldSeparator +
		"2026-04-29"

	todo, err := parseTodo(text)
	if err != nil {
		t.Fatalf("parseTodo returned error: %v", err)
	}

	if todo.ID != "todo-id-1" || todo.Name != "Buy milk" || todo.Status != "open" {
		t.Fatalf("unexpected todo %#v", todo)
	}
	if len(todo.TagNames) != 2 || todo.TagNames[0] != "Errand" || todo.TagNames[1] != "Home" {
		t.Fatalf("unexpected tags %#v", todo.TagNames)
	}
	if todo.DueDate == nil || todo.DueDate.Format("2006-01-02") != "2026-05-01" {
		t.Fatalf("unexpected due date %#v", todo.DueDate)
	}
}

func TestParseTodos(t *testing.T) {
	t.Parallel()

	first := "todo-id-1" + todoFieldSeparator + "Buy milk" + todoFieldSeparator + "" + todoFieldSeparator + "open" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + ""
	second := "todo-id-2" + todoFieldSeparator + "Call Sam" + todoFieldSeparator + "" + todoFieldSeparator + "open" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + ""

	todos, err := parseTodos(first + todoRecordSeparator + second)
	if err != nil {
		t.Fatalf("parseTodos returned error: %v", err)
	}

	if len(todos) != 2 {
		t.Fatalf("unexpected todo count %d", len(todos))
	}
	if todos[1].ID != "todo-id-2" {
		t.Fatalf("unexpected second todo %#v", todos[1])
	}
}

func TestParseProjects(t *testing.T) {
	t.Parallel()

	record := "project-id-1" + todoFieldSeparator + "House" + todoFieldSeparator + "" + todoFieldSeparator + "open" + todoFieldSeparator + "Home" + todoFieldSeparator + "" + todoFieldSeparator + "" + todoFieldSeparator + "2026-05-01" + todoFieldSeparator + ""

	projects, err := parseProjects(record)
	if err != nil {
		t.Fatalf("parseProjects returned error: %v", err)
	}

	if len(projects) != 1 || projects[0].ID != "project-id-1" || projects[0].Name != "House" {
		t.Fatalf("unexpected projects %#v", projects)
	}
	if projects[0].DueDate == nil || projects[0].DueDate.Format("2006-01-02") != "2026-05-01" {
		t.Fatalf("unexpected project due date %#v", projects[0].DueDate)
	}
}

func TestParseAreas(t *testing.T) {
	t.Parallel()

	record := "area-id-1" + todoFieldSeparator + "Home" + todoFieldSeparator + "Personal, House"

	areas, err := parseAreas(record)
	if err != nil {
		t.Fatalf("parseAreas returned error: %v", err)
	}

	if len(areas) != 1 || areas[0].ID != "area-id-1" || areas[0].Name != "Home" {
		t.Fatalf("unexpected areas %#v", areas)
	}
	if len(areas[0].TagNames) != 2 || areas[0].TagNames[1] != "House" {
		t.Fatalf("unexpected area tags %#v", areas[0].TagNames)
	}
}
