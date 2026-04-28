# Release Setup

This project includes GitHub Actions plus GoReleaser for tagged releases.

## Required Secrets

- `GITHUB_TOKEN` is provided by GitHub Actions and publishes release artifacts to `totocaster/things-cli-go`.
- `HOMEBREW_TAP_TOKEN` must be a separate token with contents write access to `totocaster/homebrew-tap`.

## Release Checklist

1. Confirm the command contract in `README.md`.
2. Review `CHANGELOG.md`, `docs/roadmap.md`, and release notes for public-facing language.
3. Confirm `HOMEBREW_TAP_TOKEN` can write to `totocaster/homebrew-tap`.
4. Run the local release checks.
5. After the workflow completes, verify GitHub release assets and the Homebrew cask update.

## Cut a Release

```bash
git status
make check
make test-race
make release-check
make release-snapshot
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

The release workflow at `.github/workflows/release.yml` publishes GitHub release artifacts and updates the Homebrew cask in `totocaster/homebrew-tap`.

```bash
brew install --cask totocaster/tap/th
```

## Platform

`th` is macOS-only because Things 3 automation depends on Things3.app and `osascript`. GoReleaser is configured for Darwin amd64 and arm64.
