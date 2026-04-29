package things

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
	"time"
)

func TestSQLiteClientReadsBuiltInListsAndGet(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 28, 9, 0, 0, 0, time.Local)
	path := newSQLiteTestDatabase(t, now)
	client := NewSQLiteClient(func() (string, error) { return path, nil }, func() time.Time { return now })

	today, err := client.ListTodos(context.Background(), "Today")
	if err != nil {
		t.Fatalf("ListTodos Today returned error: %v", err)
	}
	assertTodoIDs(t, today, []string{"a-today", "b-today-done", "due-today"})

	anytime, err := client.ListTodos(context.Background(), "Anytime")
	if err != nil {
		t.Fatalf("ListTodos Anytime returned error: %v", err)
	}
	assertTodoIDs(t, anytime, []string{"a-today", "b-today-done", "due-today", "c-anytime"})

	upcoming, err := client.ListTodos(context.Background(), "Upcoming")
	if err != nil {
		t.Fatalf("ListTodos Upcoming returned error: %v", err)
	}
	assertTodoIDs(t, upcoming, []string{"d-upcoming"})

	someday, err := client.ListTodos(context.Background(), "Someday")
	if err != nil {
		t.Fatalf("ListTodos Someday returned error: %v", err)
	}
	assertTodoIDs(t, someday, []string{"e-someday"})

	logbook, err := client.ListTodos(context.Background(), "Logbook")
	if err != nil {
		t.Fatalf("ListTodos Logbook returned error: %v", err)
	}
	assertTodoIDs(t, logbook, []string{"p-done", "old-done", "canceled-alpha"})

	todo, err := client.GetTodo(context.Background(), "a-today")
	if err != nil {
		t.Fatalf("GetTodo returned error: %v", err)
	}
	if todo.Status != "open" || todo.Name != "Alpha today" || todo.Notes != "note text" {
		t.Fatalf("unexpected todo %#v", todo)
	}
	if !reflect.DeepEqual(todo.TagNames, []string{"Errand", "Work"}) {
		t.Fatalf("unexpected tags %#v", todo.TagNames)
	}
	if todo.CreationDate == nil || todo.CreationDate.Format("2006-01-02") != "2026-04-27" {
		t.Fatalf("unexpected creation date %#v", todo.CreationDate)
	}
	if todo.DueDate == nil || todo.DueDate.Format("2006-01-02") != "2026-04-29" {
		t.Fatalf("unexpected due date %#v", todo.DueDate)
	}
	if todo.ActivationDate == nil || todo.ActivationDate.Format("2006-01-02") != "2026-04-28" {
		t.Fatalf("unexpected activation date %#v", todo.ActivationDate)
	}
}

func TestSQLiteClientSearchProjectsAndAreas(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 28, 9, 0, 0, 0, time.Local)
	path := newSQLiteTestDatabase(t, now)
	client := NewSQLiteClient(func() (string, error) { return path, nil }, func() time.Time { return now })

	search, err := client.SearchTodos(context.Background(), "alpha")
	if err != nil {
		t.Fatalf("SearchTodos returned error: %v", err)
	}
	assertTodoIDs(t, search, []string{"a-today", "c-anytime"})

	tagSearch, err := client.SearchTodos(context.Background(), "errand")
	if err != nil {
		t.Fatalf("SearchTodos tag query returned error: %v", err)
	}
	assertTodoIDs(t, tagSearch, []string{"a-today"})

	projects, err := client.ListProjects(context.Background())
	if err != nil {
		t.Fatalf("ListProjects returned error: %v", err)
	}
	if len(projects) != 1 || projects[0].ID != "p-open" || projects[0].Status != "open" {
		t.Fatalf("unexpected projects %#v", projects)
	}

	areas, err := client.ListAreas(context.Background())
	if err != nil {
		t.Fatalf("ListAreas returned error: %v", err)
	}
	if len(areas) != 1 || areas[0].ID != "area-visible" {
		t.Fatalf("unexpected areas %#v", areas)
	}
	if !reflect.DeepEqual(areas[0].TagNames, []string{"Work"}) {
		t.Fatalf("unexpected area tags %#v", areas[0].TagNames)
	}
}

func TestThingsDateEncoding(t *testing.T) {
	t.Parallel()

	date := time.Date(2026, time.April, 28, 22, 30, 0, 0, time.Local)
	encoded := encodeThingsDate(date)

	decoded, err := decodeThingsDate(sql.NullInt64{Int64: encoded, Valid: true})
	if err != nil {
		t.Fatalf("decodeThingsDate returned error: %v", err)
	}
	if decoded == nil || decoded.Format("2006-01-02") != "2026-04-28" {
		t.Fatalf("unexpected decoded date %#v", decoded)
	}
}

func assertTodoIDs(t *testing.T, todos []Todo, want []string) {
	t.Helper()

	got := make([]string, 0, len(todos))
	for _, todo := range todos {
		got = append(got, todo.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected todo IDs %#v, want %#v", got, want)
	}
}

func newSQLiteTestDatabase(t *testing.T, now time.Time) string {
	t.Helper()

	path := t.TempDir() + "/main.sqlite"
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite test database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Fatalf("close sqlite test database: %v", err)
		}
	})

	mustExec(t, db, `
CREATE TABLE TMTask (
  uuid TEXT PRIMARY KEY,
  creationDate REAL,
  userModificationDate REAL,
  type INTEGER,
  status INTEGER,
  stopDate REAL,
  trashed INTEGER,
  title TEXT,
  notes TEXT,
  start INTEGER,
  startDate INTEGER,
  deadline INTEGER,
  "index" INTEGER,
  todayIndex INTEGER,
  area TEXT,
  project TEXT,
  heading TEXT
);
CREATE TABLE TMTag (
  uuid TEXT PRIMARY KEY,
  title TEXT,
  shortcut TEXT,
  usedDate REAL,
  parent TEXT,
  "index" INTEGER
);
CREATE TABLE TMTaskTag (
  tasks TEXT NOT NULL,
  tags TEXT NOT NULL
);
CREATE TABLE TMArea (
  uuid TEXT PRIMARY KEY,
  title TEXT,
  visible INTEGER,
  "index" INTEGER
);
CREATE TABLE TMAreaTag (
  areas TEXT NOT NULL,
  tags TEXT NOT NULL
);
CREATE TABLE TMSettings (
  uuid TEXT PRIMARY KEY,
  manualLogDate REAL
);`)

	today := encodeThingsDate(now)
	tomorrow := encodeThingsDate(now.AddDate(0, 0, 1))
	oldDate := encodeThingsDate(now.AddDate(0, 0, -1))
	created := float64(time.Date(2026, time.April, 27, 10, 0, 0, 0, time.Local).Unix())
	modified := float64(time.Date(2026, time.April, 28, 10, 0, 0, 0, time.Local).Unix())
	logDate := modified
	unloggedStop := modified + 3600

	mustExec(t, db, `INSERT INTO TMTag (uuid, title, "index") VALUES (?, ?, ?)`, "tag-work", "Work", 10)
	mustExec(t, db, `INSERT INTO TMTag (uuid, title, "index") VALUES (?, ?, ?)`, "tag-errand", "Errand", -10)
	mustExec(t, db, `INSERT INTO TMSettings (uuid, manualLogDate) VALUES (?, ?)`, "settings", logDate)

	insertTask := func(id string, taskType int, status int, stopDate any, trashed int, title string, notes string, start int, startDate any, deadline any, index int, todayIndex int, project string) {
		t.Helper()
		mustExec(t, db, `
INSERT INTO TMTask (
  uuid, creationDate, userModificationDate, type, status, stopDate, trashed, title, notes,
  start, startDate, deadline, "index", todayIndex, area, project, heading
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, '')`,
			id, created, modified, taskType, status, stopDate, trashed, title, notes,
			start, startDate, deadline, index, todayIndex, project)
	}

	insertTask("a-today", 0, 0, nil, 0, "Alpha today", "note text", 1, today, tomorrow, -30, -30, "")
	insertTask("b-today-done", 0, 3, unloggedStop, 0, "Done today", "", 1, today, nil, -20, 0, "")
	insertTask("c-anytime", 0, 0, nil, 0, "Alpha anytime", "", 1, nil, nil, 10, 0, "")
	insertTask("due-today", 0, 0, nil, 0, "Due today", "", 2, today, nil, 0, 0, "")
	insertTask("d-upcoming", 0, 0, nil, 0, "Future task", "", 2, tomorrow, nil, 0, 0, "")
	insertTask("e-someday", 0, 0, nil, 0, "Someday task", "", 2, nil, nil, 0, 0, "")
	insertTask("old-done", 0, 3, modified-200, 0, "Old done", "", 1, oldDate, nil, -100, 0, "")
	insertTask("nested-alpha", 0, 0, nil, 0, "Alpha nested", "", 1, nil, nil, -200, 0, "p-open")
	insertTask("canceled-alpha", 0, 2, modified-300, 0, "Alpha canceled", "", 1, nil, nil, -300, 0, "")
	insertTask("p-open", 1, 0, nil, 0, "Project One", "", 1, nil, tomorrow, -1, 0, "")
	insertTask("p-done", 1, 3, modified-100, 0, "Project Done", "", 1, nil, nil, -2, 0, "")

	mustExec(t, db, `INSERT INTO TMTaskTag (tasks, tags) VALUES (?, ?)`, "a-today", "tag-work")
	mustExec(t, db, `INSERT INTO TMTaskTag (tasks, tags) VALUES (?, ?)`, "a-today", "tag-errand")
	mustExec(t, db, `INSERT INTO TMArea (uuid, title, visible, "index") VALUES (?, ?, ?, ?)`, "area-visible", "Home", 1, 0)
	mustExec(t, db, `INSERT INTO TMArea (uuid, title, visible, "index") VALUES (?, ?, ?, ?)`, "area-hidden", "Hidden", 0, -1)
	mustExec(t, db, `INSERT INTO TMAreaTag (areas, tags) VALUES (?, ?)`, "area-visible", "tag-work")

	return path
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("exec sqlite test query: %v", err)
	}
}
