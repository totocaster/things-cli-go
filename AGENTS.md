# th Agent Notes

This repository builds `th`, a macOS CLI for managing Things 3 tasks through Things' supported AppleScript automation.

## Read First

Before making changes, review:

1. `README.md`
2. `docs/implementation-plan.md`
3. `docs/guidelines.md`
4. `docs/status.md`
5. `docs/roadmap.md`
6. `docs/architecture.md`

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
3. Use Things AppleScript through `osascript` for mutations.
4. Never write directly to the Things SQLite database.
5. Pass all dynamic user input to AppleScript through `argv`. Do not interpolate titles, notes, tags, IDs, or dates into script bodies.
6. Keep command construction modular under `internal/cli/`.
7. Keep Things domain logic under `internal/things/`.
8. Add or update tests for every behavior change. Run `make fmt test build` before handing work back.
9. Update `docs/status.md`, `docs/roadmap.md`, `README.md`, and `CHANGELOG.md` whenever the user-facing contract changes.
10. Keep release automation aligned with the binary name, command path, and macOS-only support.
11. Use Conventional Commits for every commit header, for example `feat(cli): add add command` or `fix(things): preserve AppleScript argv`.
12. Every commit must include a short body after the subject line.

## Commit Ceremony

Before creating a commit:

1. Review the staged diff and ensure the commit is one logical change.
2. Run `make fmt test build`. If `golangci-lint` is installed, run `make lint` too.
3. Update docs that changed the public contract, workflow, or repo rules.

When writing the commit:

1. Use a Conventional Commits header: `<type>[optional scope]: <description>`.
2. Add a blank line.
3. Add a short body of 1-3 concise sentences explaining the reason for the change.
4. Add a footer only when needed, for example `BREAKING CHANGE:` or issue references.

## Release Ritual

When preparing a release:

1. Confirm `make fmt test build` passes locally.
2. Review `docs/status.md` and `CHANGELOG.md`.
3. Tag with `vX.Y.Z`.
4. Push the tag and watch `.github/workflows/release.yml`.
5. Verify GitHub release assets and any downstream packaging enabled for the project.
