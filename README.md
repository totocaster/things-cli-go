# th

[![CI](https://img.shields.io/github/actions/workflow/status/totocaster/things-go/ci.yml?branch=main&label=CI)](https://github.com/totocaster/things-go/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/totocaster/things-go)](https://go.dev/)
[![License](https://img.shields.io/github/license/totocaster/things-go)](LICENSE)

`th` is a short macOS CLI for managing Things 3 tasks from the terminal.

The repository is scaffolded from [`totocaster/cli-app-go-template`](https://github.com/totocaster/cli-app-go-template) and customized for Things 3:

- Cobra command layout under `cmd/` and `internal/`
- Human-readable output by default, with `--json` for scripts
- XDG-style config path handling
- Tests, linting, CI, and GoReleaser wiring
- Initial `internal/things` domain model and AppleScript runner

## Current Command Set

```text
th add <title>
th rename <id> <title>
th notes <id> --set <text>
th schedule <id> <date>
th schedule <id> none
th deadline <id> <date>
th deadline <id> none
th move <id> --list today
th move <id> --project <project-id>
th move <id> --area <area-id>
th complete <id>
th cancel <id>
th delete <id> --yes
th trash empty --yes
th show <id>
th get <id>
th list inbox|today|anytime|upcoming|someday|projects|areas
th search <query>
th doctor
th doctor --check-automation
th config path|template|init
th completion bash|zsh|fish|powershell
th version
```

Read [docs/implementation-plan.md](docs/implementation-plan.md) for the CLI UX and staged build plan.

## Development Commands

```bash
go mod tidy
make fmt
make test
make build
./bin/th doctor
```

## Project Structure

```text
cmd/th/             binary entrypoint
internal/app/       runtime dependencies and build info
internal/cli/       Cobra commands
internal/config/    config path and template helpers
internal/output/    JSON/text helpers
internal/paths/     XDG-aware path resolution
internal/things/    Things 3 domain model and AppleScript boundary
docs/               design notes, status, roadmap, and implementation plan
.github/workflows/  CI and release automation
```

## Automation Strategy

Writes go through Things 3 AppleScript via `osascript`, so the Things UI, cache, sync metadata, and internal state stay consistent. Direct SQLite writes are out of scope. A read-only SQLite adapter may be added later for fast exports.

## License

MIT
