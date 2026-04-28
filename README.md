# th

[![CI](https://img.shields.io/github/actions/workflow/status/totocaster/things-cli-go/ci.yml?branch=main&label=CI)](https://github.com/totocaster/things-cli-go/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/totocaster/things-cli-go)](https://go.dev/)
[![License](https://img.shields.io/github/license/totocaster/things-cli-go)](LICENSE)

`th` is a short macOS CLI for managing Things 3 tasks from the terminal.

The repository is scaffolded from [`totocaster/cli-app-go-template`](https://github.com/totocaster/cli-app-go-template) and customized for Things 3. `th` uses Things' AppleScript automation interface through `osascript`; it does not write directly to Things' database.

## Requirements

- macOS with Things 3 available to AppleScript as `Things3`.
- `osascript` on `PATH`.
- Go for local development.

Run `th doctor` to check local paths. Run `th doctor --check-automation` when you want an explicit read-only macOS Automation permission check.

## Build

```bash
make build
./bin/th --help
```

To install from source into `~/.local/bin`:

```bash
make install
```

After the first tagged release publishes the Homebrew tap cask:

```bash
brew install --cask totocaster/tap/th
```

## Commands

```text
th add <title> [--notes <text>] [--tag <name>] [--today|--when YYYY-MM-DD] [--deadline YYYY-MM-DD]
th add <title> [--list inbox|today|anytime|upcoming|someday | --project <id> | --area <id>]

th get <id>
th list inbox|today|anytime|upcoming|someday|projects|areas
th inbox
th today
th search <query>

th rename <id> <title>
th notes <id> --set <text>
th schedule <id> YYYY-MM-DD
th schedule <id> none
th deadline <id> YYYY-MM-DD
th deadline <id> none
th due <id> YYYY-MM-DD
th due <id> none
th move <id> --list inbox|today|anytime|someday
th move <id> --project <project-id>
th move <id> --area <area-id>
th complete <id>
th cancel <id>
th show <id>

th delete <id> --yes
th trash empty --yes

th doctor
th doctor --check-automation
th config path|template|init
th completion bash|zsh|fish|powershell
th version
```

Text output is the default. Add the global `--json` flag for structured output:

```bash
th list today --json
th delete <id> --yes --json
```

Add `--quiet` or `-q` to suppress success output from mutating commands when you only need the exit code. JSON output still wins when `--json` is set.

Destructive commands require `--yes`. `th delete` moves a to-do to Things Trash. `th trash empty --yes` permanently empties the entire Things Trash.

## Development

```bash
make check
make test-race
```

`make check` runs formatting, module tidying, unit tests, build, and non-mutating CLI smoke checks. Run `make lint` too when `golangci-lint` is installed.

When GoReleaser is installed, release checks are:

```bash
make release-check
make release-snapshot
```

## Repository

```text
cmd/th/             binary entrypoint
internal/app/       runtime dependencies and build info
internal/cli/       Cobra commands
internal/config/    config path and template helpers
internal/output/    JSON/text helpers
internal/paths/     XDG-aware path resolution
internal/things/    Things 3 domain model and AppleScript boundary
docs/               architecture, guidelines, and roadmap
.github/workflows/  CI and release automation
```

See [docs/architecture.md](docs/architecture.md), [docs/guidelines.md](docs/guidelines.md), and [docs/roadmap.md](docs/roadmap.md) for contributor-facing design notes.

## License

MIT
