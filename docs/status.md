# Status

Last updated: 2026-04-28

## Goal

Build `th`, a short macOS CLI for managing Things 3 tasks through supported app automation APIs.

## Implemented

- Repository scaffolded from `totocaster/cli-app-go-template`.
- Binary renamed to `th`.
- Module path set to `github.com/totocaster/things-go`.
- Default text output with `--json` for structured output.
- Modular Cobra CLI under `cmd/` and `internal/`.
- Build metadata injection via ldflags.
- Current support commands:
  - `doctor`
  - `config path|template|init`
  - `completion`
  - `version`
- `doctor` reports Things app path, `osascript`, config path, and build metadata.
- `internal/things` includes the initial domain model, client interface, AppleScript runner, and AppleScript client for write operations.
- `th add` creates a to-do through the Things AppleScript client with notes, repeated tags, scheduled date, deadline, and target list/project/area options.
- Write commands implemented:
  - `rename`
  - `notes`
  - `complete`
  - `cancel`
  - `schedule`, including `none`
  - `deadline`, including `none`
  - `move`
  - `delete`
  - `trash empty`
  - `show`
- Read commands implemented:
  - `get`
  - `list inbox|today|anytime|upcoming|someday|projects|areas`
  - `search`
- JSON mode emits structured errors to stderr with an exit code field.
- `doctor --check-automation` runs an opt-in read-only AppleScript permission check.
- macOS-only GoReleaser targets.
- Unit tests for command behavior and path helpers.
- Repo docs:
  - `AGENTS.md`
  - `README.md`
  - `docs/guidelines.md`
  - `docs/architecture.md`
  - `docs/implementation-plan.md`
  - `docs/roadmap.md`
  - `CHANGELOG.md`
  - `RELEASE_SETUP.md`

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

## Verification Commands

```bash
go mod tidy
make fmt
make test
make build
./bin/th doctor
./bin/th doctor --json
./bin/th doctor --help
./bin/th add --help
./bin/th complete --help
./bin/th schedule --help
./bin/th deadline --help
./bin/th delete --help
./bin/th move --help
./bin/th trash empty --help
./bin/th get --help
./bin/th list --help
./bin/th search --help
./bin/th delete bogus
./bin/th delete bogus --json
```

## Known Follow-Up Work

- Add interactive confirmation for destructive commands.
- Add live Things validation notes or an opt-in integration test script.
- Add package-manager publishing only after the repo identity is stable.
