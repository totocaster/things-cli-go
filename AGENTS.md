# th Agent Notes

This repository builds `th`, a macOS CLI for managing Things 3 tasks through Things' supported AppleScript automation.

## Read First

Before making changes, review:

1. `README.md`
2. `docs/guidelines.md`
3. `docs/architecture.md`
4. `docs/roadmap.md`

## External References

Use these resources when shaping behavior:

- [Things AppleScript Commands](https://culturedcode.com/things/support/articles/4562654/)
- [Things AppleScript Guide](https://culturedcode.com/things/download/Things3AppleScriptGuide.pdf)
- [Command Line Interface Guidelines](https://clig.dev/)
- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/)
- [Go module layout](https://go.dev/doc/modules/layout)
- [Cobra command structure](https://cobra.dev/docs/how-to-guides/working-with-commands/)
- [Cobra shell completion](https://cobra.dev/docs/how-to-guides/shell-completion/)
- [GoReleaser GitHub Actions docs](https://goreleaser.com/ci/actions/)

## Standing Rules

1. Follow `clig.dev`: useful help, script-friendly stdout, actionable stderr, and clear exit codes.
2. Keep default output human-readable. Use `--json` for structured output.
3. Use Things AppleScript through `osascript` for Things operations.
4. Never write directly to the Things SQLite database.
5. Pass all dynamic user input to AppleScript through `argv`. Do not interpolate titles, notes, tags, IDs, or dates into script bodies.
6. Keep command construction modular under `internal/cli/`.
7. Keep Things domain logic under `internal/things/`.
8. Add or update tests for every behavior change. Run `make check` before handing work back.
9. Update `README.md`, `docs/roadmap.md`, and `CHANGELOG.md` whenever the user-facing contract changes.
10. Keep release automation aligned with the binary name, command path, and macOS-only support.
11. Use Conventional Commits for every commit header, for example `feat(cli): add add command` or `fix(things): preserve AppleScript argv`.
12. Add a short commit body when the reason is not obvious from the staged diff.

## Commit Ceremony

Before creating a commit:

1. Review the staged diff and ensure the commit is one logical change.
2. Run `make check`. If `golangci-lint` is installed, run `make lint` too.
3. Update docs that changed the public contract, workflow, or repo rules.

When writing the commit:

1. Use a Conventional Commits header: `<type>[optional scope]: <description>`.
2. Add a body when it clarifies the reason for the change.
3. Add a footer only when needed, for example `BREAKING CHANGE:` or issue references.

## Release Ritual

When preparing a release:

1. Confirm `make check` and `make test-race` pass locally.
2. Confirm `make release-check` and `make release-snapshot` pass when GoReleaser is installed.
3. Review `README.md`, `CHANGELOG.md`, and `RELEASE_SETUP.md`.
4. Tag with `vX.Y.Z`.
5. Push the tag and watch `.github/workflows/release.yml`.
6. Verify GitHub release assets and the Homebrew cask update.
