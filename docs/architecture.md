# Architecture

## Goals

- Keep the binary entrypoint minimal.
- Keep Cobra command setup separate from Things automation logic.
- Use read-only Things SQLite access for reads and Things 3 AppleScript for mutations.
- Avoid direct database writes.
- Keep command code testable with fake runners and in-memory output buffers.

## Layers

### `cmd/th`

Owns process startup, build metadata injection, and exit-code handling.

### `internal/app`

Holds runtime dependencies such as stdout, stderr, current time, config directory resolution, and build metadata.

### `internal/cli`

Owns Cobra command construction, argument validation, output selection, and exit-code friendly errors. Commands receive dependencies through `app.Runtime` or explicit constructors.

### `internal/things`

Owns the Things 3 domain model, client interface, read-only SQLite client, AppleScript runner, AppleScript client, and parser for AppleScript read output. The default runtime uses a hybrid client: reads go to the local Things database and mutations go through AppleScript. Dynamic user input passed to AppleScript is passed through `osascript` argv instead of being interpolated into AppleScript source.

### `internal/config`

Contains config location and initialization helpers. Most commands should work without config.

### `internal/output`

Keeps text and JSON rendering logic small and consistent.

### `internal/paths`

Resolves XDG-style config paths without mixing OS path logic into commands.

## Testing Strategy

- Command tests instantiate `app.Runtime` with in-memory buffers and temporary directories.
- AppleScript client tests use a fake `things.ScriptRunner`.
- SQLite client tests use an isolated temporary database with the subset of Things schema needed by read commands.
- Default tests do not launch Things or require macOS Automation permission.
- Live Things validation is manual today. Any automated live integration suite should be opt-in, clearly marked, and avoid destructive global actions such as emptying Things Trash unless explicitly requested.
