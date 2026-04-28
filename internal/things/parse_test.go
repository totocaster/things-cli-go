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
