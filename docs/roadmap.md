# Roadmap

## Now

- Keep the current command contract stable and covered by tests.
- Keep read-only SQLite behavior aligned with Things list state, including active-list and Logbook membership.
- Keep non-mutating smoke checks current as commands change.
- Keep macOS-only release wiring aligned with the `th` binary.
- Verify the Homebrew cask after the first tagged release.

## Next

- Add interactive confirmation for destructive commands.
- Add an opt-in live Things integration test script for create, read, update, and delete flows.
- Decide whether macOS signing/notarization is needed for public cask installs.

## Later

- Add fuzzy matching only behind explicit user intent.
- Add checklist support after AppleScript coverage is confirmed.
- Add tag management commands if Things AppleScript behavior is stable enough for a clean CLI contract.
