# Release Setup

This project includes GitHub Actions plus GoReleaser for tagged releases.

## Before First Release

1. Confirm the repository URL and badge URLs are final.
2. Confirm the command contract in `README.md`.
3. Review `CHANGELOG.md` and `docs/roadmap.md`.
4. Decide whether to add downstream packaging such as Homebrew.
5. Run the local release checks.

## Cut a Release

```bash
git status
make check
make test-race
git tag -a v0.1.0 -m "Initial release"
git push origin v0.1.0
```

The release workflow at `.github/workflows/release.yml` publishes artifacts automatically.

For a local GoReleaser dry run, install GoReleaser and run:

```bash
make release-snapshot
```

## Platform

`th` is macOS-only because Things 3 automation depends on Things3.app and `osascript`. GoReleaser is configured for Darwin amd64 and arm64.
