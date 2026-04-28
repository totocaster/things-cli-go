# Roadmap

## Now

- Keep the scaffold runnable and tested.
- Preserve `th` branding and macOS-only release wiring.
- Use default text output with `--json` for scripts.
- Keep `doctor`, `config`, `completion`, and `version` useful while the Things commands are built.

## Next

- Implement the AppleScript client.
- Add MVP write commands: `add`, `rename`, `notes`, `complete`, `cancel`, `delete`, `schedule`, `deadline`, and `show`.
- Add focused tests around CLI validation and AppleScript runner calls.
- Improve `doctor` with an opt-in Automation permission check.

## Later

- Add `get`, `list`, and `search`.
- Add optional read-only SQLite adapter for fast exports.
- Add fuzzy matching only behind explicit user intent.
- Add checklist support after AppleScript coverage is confirmed.
- Add Homebrew packaging after the command contract stabilizes.
