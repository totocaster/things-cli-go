# Contributing

## Development

```bash
make check
make test-race
```

Run `make lint` too when `golangci-lint` is installed.
Run `make release-check` and `make release-snapshot` too when GoReleaser is installed and release packaging changed.

## CLI Contract

- Default output is concise text.
- `--json` enables structured output for scripts.
- `--quiet` suppresses successful mutating text output when scripts only need the exit code.
- Errors go to stderr with non-zero exit codes.
- Mutating commands should print what changed.
- Destructive commands must require confirmation or `--yes`.

## Things Automation Contract

- Use read-only SQLite access for read commands.
- Use AppleScript through `osascript` for Things mutations.
- Pass user input as AppleScript `argv`.
- Never concatenate unsanitized task data into AppleScript source.
- Do not write to Things' SQLite database.

## Tests

- Keep normal unit tests deterministic and non-interactive.
- Do not require Things 3 or Automation permission in the default suite.
- Use fake runners for AppleScript client tests.
- Keep `make smoke` non-mutating.
- Make live Things checks opt-in and document any destructive behavior.

## Docs

- Keep `README.md` aligned with the generated CLI help and implemented commands.
- Keep `docs/architecture.md`, `docs/guidelines.md`, and `docs/roadmap.md` short and current.
- Update `CHANGELOG.md` for notable user-facing changes.

## Commits

Use Conventional Commits:

```text
feat(cli): add add command

Add the first task creation command backed by the Things AppleScript client.
```
