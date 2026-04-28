# Contributing

## Development

```bash
go mod tidy
make fmt
make test
make build
```

Run `make lint` too when `golangci-lint` is installed.

## CLI Contract

- Default output is concise text.
- `--json` enables structured output for scripts.
- Errors go to stderr with non-zero exit codes.
- Mutating commands should print what changed.
- Destructive commands must require confirmation or `--yes`.

## Things Automation Contract

- Use AppleScript through `osascript` for mutations.
- Pass user input as AppleScript `argv`.
- Never concatenate unsanitized task data into AppleScript source.
- Do not write to Things' SQLite database.

## Tests

- Keep normal unit tests deterministic and non-interactive.
- Do not require Things 3 or Automation permission in the default suite.
- Use fake runners for AppleScript client tests.

## Commits

Use Conventional Commits:

```text
feat(cli): add add command

Add the first task creation command backed by the Things AppleScript client.
```
