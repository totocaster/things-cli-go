# Implementation Plan

## Name

Use `th` as the binary name.

Reasoning:

- It directly abbreviates Things.
- It is very fast to type.
- It keeps commands readable: `th add`, `th today`, `th complete`.
- The Go module remains `github.com/totocaster/things-go`, so the repository name stays descriptive.

Alternates considered: `t3`, `thing`, `things`, `tg`. `th` is shortest without tying the CLI to a major version.

## Research Notes

- Things 3 exposes AppleScript objects for `to do`, `project`, `area`, `tag`, `list`, and `selected to do`.
- The local `/Applications/Things3.app` scripting definition exposes writable to-do fields including `name`, `notes`, `due date`, `completion date`, `cancellation date`, `status`, `tag names`, `project`, and `area`. It exposes read-only `id`, `creation date`, `modification date`, and `activation date`.
- Things provides `move`, `schedule`, `show`, `edit`, `empty trash`, and Quick Entry AppleScript commands.
- Deleting a to-do through AppleScript moves it to Trash.
- `due date` is the deadline. Scheduling/start dates should use the `schedule ... for date` command.
- Direct SQLite writes are out of scope. Future SQLite use must be read-only.

Primary references:

- [Things AppleScript Commands](https://culturedcode.com/things/support/articles/4562654/)
- [Things AppleScript Guide PDF](https://culturedcode.com/things/download/Things3AppleScriptGuide.pdf)
- [Command Line Interface Guidelines](https://clig.dev/)

## CLI UX Rules

- Text output is default. Use `--json` for structured output.
- Mutating commands print one concise success line, for example `created todo <id>`.
- Errors go to stderr, use non-zero exit codes, and should tell the user what to do next.
- IDs are the primary stable handle in v1. Title search can be added later as an explicit command or flag.
- Use repeated flags for repeated values: `--tag Home --tag Errand`.
- Prefer Things vocabulary where it prevents ambiguity:
  - `--when` means scheduled/start date.
  - `--deadline` means Things' due date.
  - `deadline` has `due` as an alias later if useful.
- Destructive commands require `--yes` or interactive confirmation.
- Add `--dry-run`, `--quiet`, and `--no-input` when the first destructive or bulk commands land.

## Proposed Command Contract

### Create

```bash
th add "Buy milk"
th add "Buy milk" --today
th add "Buy milk" --when 2026-04-29
th add "Buy milk" --deadline 2026-05-01
th add "Buy milk" --notes "2%"
th add "Buy milk" --tag Errand --tag Home
th add "Buy milk" --project <project-id>
th add "Buy milk" --area <area-id>
th add "Buy milk" --edit
```

### Read

```bash
th get <id>
th list inbox
th list today
th list anytime
th list upcoming
th list someday
th list projects
th list areas
th search "milk"
```

Aliases worth considering after MVP:

```bash
th today
th inbox
```

### Update

```bash
th rename <id> "New title"
th notes <id> --set "New notes"
th tag <id> --set Home --set Errand
th tag <id> --clear
th deadline <id> 2026-05-01
th schedule <id> 2026-04-29
th schedule <id> none
th move <id> --list today
th move <id> --project <project-id>
th move <id> --area <area-id>
th complete <id>
th cancel <id>
th reopen <id>
th show <id>
th edit <id>
```

### Delete

```bash
th delete <id>
th delete <id> --yes
th trash empty
th trash empty --yes
```

## Implementation Milestones

### 1. Foundation

- Scaffold from the Go CLI template.
- Rename binary to `th` and module to `github.com/totocaster/things-go`.
- Keep `doctor`, `config`, `completion`, and `version`.
- Add `internal/things` model, client interface, and AppleScript runner.
- Keep default text output and add `--json`.

Status: complete.

### 2. AppleScript Client MVP

- Implement `AppleScriptClient` under `internal/things`.
- Use `osascript -e` with `on run argv` for every script.
- Pass all user input as argv. Never interpolate task names, notes, tags, or IDs into the script body.
- Implement:
  - `AddTodo` - complete
  - `RenameTodo` - complete
  - `SetNotes` - complete
  - `CompleteTodo` - complete
  - `CancelTodo` - complete
  - `ScheduleTodo` - complete
  - `SetDeadline` - complete
  - `DeleteTodo` - complete
  - `ShowTodo` - complete
- Build AppleScript date values from numeric year/month/day components, not locale-sensitive date strings.

### 3. CLI MVP

- Add commands:
  - `add` - complete
  - `rename` - complete
  - `notes` - complete
  - `complete` - complete
  - `cancel` - complete
  - `delete` - complete
  - `move` - complete
  - `schedule` - complete, including `none`
  - `deadline` - complete, including `none`
  - `show` - complete
- Add focused command tests for parsing, validation, JSON/text output, and exit codes.
- Add script-construction tests using a fake `ScriptRunner`.

### 4. Read Commands

- Add AppleScript-backed `get` and `list today` - complete.
- Use a stable internal serializer for AppleScript results - complete for to-dos.
- Add `--json` output for scripts - complete for `get` and to-do lists.
- Add `list inbox`, `list anytime`, `list upcoming`, and `list someday` - complete.
- Add `list projects` and `list areas` - complete.
- Add `search` - complete.

### 5. Reliability

- Detect and explain missing Things 3, missing `osascript`, invalid dates, missing IDs, missing lists, and denied Automation permission.
- Add `doctor` checks that can safely validate Automation permission after the first AppleScript client exists.
- Require `--yes` for destructive commands. Interactive confirmation is still deferred.
- Add `trash empty` - complete.
- Add `schedule <id> none` and `deadline <id> none` - complete.

### 6. Later

- Add optional read-only SQLite adapter for fast list/export commands.
- Add fuzzy title search only as an explicit opt-in path.
- Add checklist support after AppleScript support is validated.
- Add Homebrew packaging after the command contract stabilizes.
