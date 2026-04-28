# Roadmap

## Now

- Keep the current command contract stable and covered by tests.
- Keep non-mutating smoke checks current as commands change.
- Keep macOS-only release wiring aligned with the `th` binary.

## Next

- Add interactive confirmation for destructive commands.
- Add an opt-in live Things integration test script for create, read, update, and delete flows.
- Add package-manager publishing after the repo identity and command contract are stable.

## Later

- Add optional read-only SQLite adapter for fast exports.
- Add fuzzy matching only behind explicit user intent.
- Add checklist support after AppleScript coverage is confirmed.
- Add tag management commands if Things AppleScript behavior is stable enough for a clean CLI contract.
