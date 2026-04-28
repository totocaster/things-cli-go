# Architecture

## Goals

- Keep the binary entrypoint minimal.
- Keep Cobra command setup separate from Things automation logic.
- Use Things 3 AppleScript for mutations and avoid direct database writes.
- Keep command code testable with fake runners and in-memory output buffers.

## Layers

### `cmd/th`

Owns process startup, build metadata injection, and exit-code handling.

### `internal/app`

Holds runtime dependencies such as stdout, stderr, current time, config directory resolution, and build metadata.

### `internal/cli`

Owns Cobra command construction. Each command lives in its own file and receives dependencies through `app.Runtime` or explicit constructors.

### `internal/things`

Owns the Things 3 domain model, client interface, AppleScript runner, and future AppleScript client implementation. All dynamic user input should pass through `osascript` argv.

### `internal/config`

Contains config location and initialization helpers. Most commands should work without config.

### `internal/output`

Keeps text and JSON rendering logic small and consistent.

### `internal/paths`

Resolves XDG-style config paths without mixing OS path logic into commands.

## Testing Strategy

- Command tests instantiate `app.Runtime` with in-memory buffers and temporary directories.
- AppleScript client tests use a fake `things.ScriptRunner`.
- Default tests do not launch Things or require macOS Automation permission.
- Live integration tests, when added, should be opt-in and clearly marked.
