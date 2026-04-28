# Guidelines

This file is the behavior contract for `th`.

## CLI Behavior

- Follow [clig.dev](https://clig.dev/) unless the Things domain gives a stronger reason.
- Default to concise human-readable text.
- Offer `--json` for structured output.
- Offer `--quiet` for mutating commands when scripts only need the exit code.
- Keep success output quiet and predictable.
- When a command changes Things state, print what changed.
- Send errors to stderr and return non-zero exit codes.
- Include examples in `--help` for any command that is not obvious.
- Ship shell completion from day one.

## Things Automation

- Use read-only SQLite access for read commands.
- Use AppleScript through `osascript` for Things mutations.
- Pass all user input through AppleScript `argv`; do not concatenate task titles, notes, tags, IDs, or dates into script bodies.
- Treat direct SQLite access as read-only.
- Do not rely on hidden or private AppleScript dictionary members for stable behavior.
- Be explicit about date semantics: scheduled/start date is `--when`; Things deadline is `--deadline`.

## Command Design

- Keep command construction in `internal/cli/`.
- Prefer one file per command or tightly related command group.
- Use `RunE` so errors propagate cleanly.
- Avoid global state outside injected runtime or explicit constructors.
- Add new dependencies through `internal/app.Runtime` or command constructors so tests stay easy.

## Config Design

- Use XDG-aware config paths by default.
- Expose a command that tells users where config lives.
- Keep the app usable without config for normal task operations.
- If secrets are ever persisted, use restrictive file permissions.

## Repository Hygiene

- `README.md` explains the current public contract.
- `docs/architecture.md` explains how the code is organized.
- `docs/guidelines.md` explains repository rules and CLI behavior expectations.
- `docs/roadmap.md` tracks upcoming work.
- `CHANGELOG.md` tracks notable changes.
- `AGENTS.md` tells coding agents how to behave inside the repo.
- Commits use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) headers.

## Quality Bar

- Add tests for user-visible behavior.
- Run `make check` before merge.
- Run `make test-race` for changes touching shared behavior, command plumbing, parsing, or AppleScript client code.
- Keep lint passing in CI.
- Pin tool versions when the latest release can change behavior unexpectedly.
- Keep release paths current when binary names or entrypoints change.
- Keep Homebrew tap publishing aligned with `.goreleaser.yml` and `RELEASE_SETUP.md`.

## Primary References

- [Things AppleScript Commands](https://culturedcode.com/things/support/articles/4562654/)
- [Things AppleScript Guide](https://culturedcode.com/things/download/Things3AppleScriptGuide.pdf)
- [clig.dev](https://clig.dev/)
- [Cobra command structure](https://cobra.dev/docs/how-to-guides/working-with-commands/)
- [Cobra shell completion](https://cobra.dev/docs/how-to-guides/shell-completion/)
- [GoReleaser GitHub Actions](https://goreleaser.com/ci/actions/)
