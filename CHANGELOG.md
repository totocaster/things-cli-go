# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-04-29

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
- Added `th inbox` and `th today` shortcuts for common lists.
- Added `th due` as an alias for `th deadline`.
- Added global `--quiet`/`-q` for mutating commands.
- Added GoReleaser Homebrew cask publishing for `totocaster/homebrew-tap`.
- Added CI release snapshot validation and stronger release workflow checks.
- Added a read-only SQLite Things client for fast read commands.
- Added `th logbook` and `th list logbook` for logged Things items.

### Fixed

- Fixed deadline clearing so `deadline <id> none` deletes the Things due date.
- Fixed empty JSON read results so list-style commands return `[]` instead of `null`.

### Changed

- Switched default CLI output to text with `--json` for structured output.
- Switched read-only commands from AppleScript reads to direct read-only Things database reads.
- Changed list-style text output to include each item's Things status.
- Changed read-only list filtering to respect Things Logbook membership via the local log date.
- Configured macOS-only release targets.
- Aligned module and release URLs with `totocaster/things-cli-go`.
