# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Scaffolded `th` from the Go CLI template.
- Added `internal/things` model, client interface, AppleScript runner, and AppleScript client.
- Added `th add` with notes, tags, scheduling, deadlines, and target placement flags.
- Added write commands for rename, notes, complete, cancel, schedule, deadline, delete, and show.
- Added `get` and built-in `list` read commands backed by AppleScript output parsing.
- Added project, area, and search read commands.
- Added structured JSON stderr for errors when `--json` is set.
- Added `move` and `trash empty --yes`.
- Added opt-in `doctor --check-automation`.
- Added `schedule <id> none` and `deadline <id> none`.
- Added non-mutating `make smoke` checks and aggregate `make check`.

### Fixed

- Fixed deadline clearing so `deadline <id> none` deletes the Things due date.

### Changed

- Switched default CLI output to text with `--json` for structured output.
- Configured macOS-only release targets.
