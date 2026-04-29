package things

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // Register the SQLite database driver.
)

const (
	thingsGroupContainerID = "JLMPQHK86H.com.culturedcode.ThingsMac"
	thingsDatabaseBundle   = "Things Database.thingsdatabase"
)

// SQLiteClient reads Things data directly from the local Things database.
type SQLiteClient struct {
	databasePath func() (string, error)
	now          func() time.Time
}

// NewSQLiteClient creates a read-only Things database client.
func NewSQLiteClient(databasePath func() (string, error), now func() time.Time) *SQLiteClient {
	if now == nil {
		now = time.Now
	}
	return &SQLiteClient{databasePath: databasePath, now: now}
}

// DefaultSQLiteDatabasePath returns the active Things main.sqlite path.
func DefaultSQLiteDatabasePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}

	groupContainer := filepath.Join(home, "Library", "Group Containers", thingsGroupContainerID)
	patterns := []string{
		filepath.Join(groupContainer, "ThingsData-*", thingsDatabaseBundle, "main.sqlite"),
		filepath.Join(groupContainer, thingsDatabaseBundle, "main.sqlite"),
	}

	var bestPath string
	var bestModTime time.Time
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return "", fmt.Errorf("find Things database: %w", err)
		}
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil || info.IsDir() {
				continue
			}
			if bestPath == "" || info.ModTime().After(bestModTime) {
				bestPath = match
				bestModTime = info.ModTime()
			}
		}
	}

	if bestPath == "" {
		return "", errors.New("things database not found; open Things 3 once and try again")
	}
	return bestPath, nil
}

// GetTodo returns one Things to-do by ID.
func (c *SQLiteClient) GetTodo(ctx context.Context, id string) (Todo, error) {
	var todo Todo
	err := c.withConn(ctx, func(conn *sql.Conn) error {
		row := conn.QueryRowContext(ctx, sqliteTodoSelect+`
WHERE t.type = 0 AND t.uuid = ?`, id)

		var err error
		todo, err = scanSQLiteTodo(row)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, fmt.Errorf("things to-do %q not found", id)
	}
	if err != nil {
		return Todo{}, err
	}
	return todo, nil
}

// ListTodos returns to-dos from a built-in Things list.
func (c *SQLiteClient) ListTodos(ctx context.Context, list string) ([]Todo, error) {
	today := encodeThingsDate(c.now())

	var where string
	var orderBy string
	var args []any
	switch strings.ToLower(strings.TrimSpace(list)) {
	case "inbox":
		where = sqliteTopLevelTodoFilter + ` AND ` + sqliteUnloggedStatusFilter + ` AND t.start = 0`
		orderBy = `t."index", t.uuid`
	case "today":
		where = sqliteTopLevelTodoFilter + ` AND ` + sqliteUnloggedStatusFilter + ` AND (` +
			`(t.start = 1 AND t.startDate IS NOT NULL) OR ` +
			`(t.start = 2 AND t.startDate IS NOT NULL AND t.startDate <= ?) OR ` +
			`t.deadline = ?)`
		orderBy = `CASE WHEN t.todayIndex = 0 THEN 1 ELSE 0 END, t.todayIndex, t."index", t.uuid`
		args = append(args, today, today)
	case "anytime":
		where = sqliteTopLevelTodoFilter + ` AND ` + sqliteUnloggedStatusFilter + ` AND ` +
			`(t.start = 1 OR (t.start = 2 AND t.startDate IS NOT NULL AND t.startDate <= ?))`
		orderBy = `t."index", t.uuid`
		args = append(args, today)
	case "upcoming":
		where = sqliteTopLevelTodoFilter + ` AND ` + sqliteUnloggedStatusFilter + ` AND t.start = 2 AND t.startDate > ?`
		orderBy = `t.startDate, t."index", t.uuid`
		args = append(args, today)
	case "someday":
		where = sqliteTopLevelTodoFilter + ` AND ` + sqliteUnloggedStatusFilter + ` AND t.start = 2 AND t.startDate IS NULL`
		orderBy = `t."index", t.uuid`
	case "logbook":
		where = sqliteTopLevelItemFilter + ` AND t.type IN (0, 1) AND ` + sqliteLoggedStatusFilter
		orderBy = `t.stopDate DESC, t."index", t.uuid`
	default:
		return nil, fmt.Errorf("unsupported Things list %q", list)
	}

	return c.queryTodos(ctx, where, orderBy, args...)
}

// SearchTodos returns open top-level to-dos matching a query.
func (c *SQLiteClient) SearchTodos(ctx context.Context, query string) ([]Todo, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, nil
	}

	return c.queryTodos(ctx,
		sqliteTopLevelTodoFilter+` AND `+sqliteUnloggedStatusFilter+` AND (`+
			`instr(lower(coalesce(t.title, '')), ?) > 0 OR `+
			`instr(lower(coalesce(t.notes, '')), ?) > 0 OR `+
			`instr(lower(coalesce(ts.tag_names, '')), ?) > 0)`,
		`t.uuid`,
		query, query, query)
}

// ListProjects returns open Things projects.
func (c *SQLiteClient) ListProjects(ctx context.Context) ([]Project, error) {
	todos, err := c.queryTodos(ctx, `t.type = 1 AND t.status = 0 AND t.trashed = 0`, `t."index", t.uuid`)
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

// ListAreas returns visible Things areas.
func (c *SQLiteClient) ListAreas(ctx context.Context) ([]Area, error) {
	var areas []Area
	err := c.withConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, sqliteAreaSelect+`
WHERE a.visible = 1
ORDER BY a."index", a.uuid`)
		if err != nil {
			return err
		}

		for rows.Next() {
			var area Area
			var tagText string
			if err := rows.Scan(&area.ID, &area.Name, &tagText); err != nil {
				return closeRowsWithError(rows, err)
			}
			area.TagNames = parseTagNames(tagText)
			areas = append(areas, area)
		}
		if err := rows.Err(); err != nil {
			return closeRowsWithError(rows, err)
		}
		return rows.Close()
	})
	if err != nil {
		return nil, err
	}
	return areas, nil
}

func (c *SQLiteClient) queryTodos(ctx context.Context, where string, orderBy string, args ...any) ([]Todo, error) {
	var todos []Todo
	err := c.withConn(ctx, func(conn *sql.Conn) error {
		query := sqliteTodoSelect + `
WHERE ` + where + `
ORDER BY ` + orderBy

		rows, err := conn.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}

		for rows.Next() {
			todo, err := scanSQLiteTodo(rows)
			if err != nil {
				return closeRowsWithError(rows, err)
			}
			todos = append(todos, todo)
		}
		if err := rows.Err(); err != nil {
			return closeRowsWithError(rows, err)
		}
		return rows.Close()
	})
	if err != nil {
		return nil, err
	}
	return todos, nil
}

func (c *SQLiteClient) withConn(ctx context.Context, fn func(*sql.Conn) error) (err error) {
	if c.databasePath == nil {
		return errors.New("missing Things database path resolver")
	}

	path, err := c.databasePath()
	if err != nil {
		return err
	}

	db, err := sql.Open("sqlite", sqliteReadOnlyDSN(path))
	if err != nil {
		return fmt.Errorf("open Things database: %w", err)
	}
	db.SetMaxOpenConns(1)
	defer func() {
		err = errors.Join(err, db.Close())
	}()

	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("open Things database read-only: %w", err)
	}
	defer func() {
		err = errors.Join(err, conn.Close())
	}()

	if _, err := conn.ExecContext(ctx, `PRAGMA query_only = ON`); err != nil {
		return fmt.Errorf("enable read-only Things database connection: %w", err)
	}

	return fn(conn)
}

func closeRowsWithError(rows *sql.Rows, err error) error {
	return errors.Join(err, rows.Close())
}

type sqliteScanner interface {
	Scan(dest ...any) error
}

func scanSQLiteTodo(scanner sqliteScanner) (Todo, error) {
	var todo Todo
	var status int
	var tagText string
	var creationDate sql.NullFloat64
	var modificationDate sql.NullFloat64
	var dueDate sql.NullInt64
	var activationDate sql.NullInt64

	if err := scanner.Scan(
		&todo.ID,
		&todo.Name,
		&todo.Notes,
		&status,
		&tagText,
		&creationDate,
		&modificationDate,
		&dueDate,
		&activationDate,
	); err != nil {
		return Todo{}, err
	}

	var err error
	todo.Status = sqliteStatusName(status)
	todo.TagNames = parseTagNames(tagText)
	todo.CreationDate = decodeUnixTimestampDate(creationDate)
	todo.ModificationDate = decodeUnixTimestampDate(modificationDate)
	todo.DueDate, err = decodeThingsDate(dueDate)
	if err != nil {
		return Todo{}, fmt.Errorf("invalid due date: %w", err)
	}
	todo.ActivationDate, err = decodeThingsDate(activationDate)
	if err != nil {
		return Todo{}, fmt.Errorf("invalid activation date: %w", err)
	}

	return todo, nil
}

func sqliteStatusName(status int) string {
	switch status {
	case 0:
		return "open"
	case 2:
		return "canceled"
	case 3:
		return "completed"
	default:
		return fmt.Sprintf("unknown-%d", status)
	}
}

func sqliteReadOnlyDSN(path string) string {
	uri := url.URL{Scheme: "file", Path: path}
	values := uri.Query()
	values.Set("mode", "ro")
	uri.RawQuery = values.Encode()
	return uri.String()
}

func encodeThingsDate(date time.Time) int64 {
	year, month, day := date.In(time.Local).Date()
	return int64(year)<<16 | int64(month)<<12 | int64(day)<<7
}

func decodeThingsDate(value sql.NullInt64) (*time.Time, error) {
	if !value.Valid || value.Int64 == 0 {
		return nil, nil
	}

	year := int(value.Int64 >> 16)
	month := time.Month((value.Int64 >> 12) & 0xf)
	day := int((value.Int64 >> 7) & 0x1f)
	if year < 1 || month < time.January || month > time.December || day < 1 || day > 31 {
		return nil, fmt.Errorf("bad encoded date %d", value.Int64)
	}

	decoded := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if decoded.Year() != year || decoded.Month() != month || decoded.Day() != day {
		return nil, fmt.Errorf("bad encoded date %d", value.Int64)
	}
	return &decoded, nil
}

func decodeUnixTimestampDate(value sql.NullFloat64) *time.Time {
	if !value.Valid || value.Float64 == 0 {
		return nil
	}

	seconds, fraction := math.Modf(value.Float64)
	instant := time.Unix(int64(seconds), int64(fraction*1_000_000_000)).In(time.Local)
	year, month, day := instant.Date()
	decoded := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return &decoded
}

const sqliteLogDateExpression = `(SELECT coalesce(max(manualLogDate), 0) FROM TMSettings)`

const sqliteTopLevelItemFilter = `t.trashed = 0 AND coalesce(t.project, '') = '' AND coalesce(t.area, '') = '' AND coalesce(t.heading, '') = ''`

const sqliteTopLevelTodoFilter = `t.type = 0 AND ` + sqliteTopLevelItemFilter

const sqliteUnloggedStatusFilter = `(t.status = 0 OR (t.status IN (2, 3) AND (t.stopDate IS NULL OR t.stopDate > ` + sqliteLogDateExpression + `)))`

const sqliteLoggedStatusFilter = `t.status IN (2, 3) AND t.stopDate IS NOT NULL AND t.stopDate <= ` + sqliteLogDateExpression

const sqliteTodoSelect = `
WITH tag_summary AS (
  SELECT tasks, group_concat(title, ', ') AS tag_names
  FROM (
    SELECT tt.tasks, tag.title
    FROM TMTaskTag tt
    JOIN TMTag tag ON tag.uuid = tt.tags
    ORDER BY tt.tasks, tag."index", tag.title
  )
  GROUP BY tasks
)
SELECT
  t.uuid,
  coalesce(t.title, ''),
  coalesce(t.notes, ''),
  coalesce(t.status, 0),
  coalesce(ts.tag_names, ''),
  t.creationDate,
  t.userModificationDate,
  t.deadline,
  t.startDate
FROM TMTask t
LEFT JOIN tag_summary ts ON ts.tasks = t.uuid
`

const sqliteAreaSelect = `
WITH area_tag_summary AS (
  SELECT areas, group_concat(title, ', ') AS tag_names
  FROM (
    SELECT at.areas, tag.title
    FROM TMAreaTag at
    JOIN TMTag tag ON tag.uuid = at.tags
    ORDER BY at.areas, tag."index", tag.title
  )
  GROUP BY areas
)
SELECT
  a.uuid,
  coalesce(a.title, ''),
  coalesce(ats.tag_names, '')
FROM TMArea a
LEFT JOIN area_tag_summary ats ON ats.areas = a.uuid
`
