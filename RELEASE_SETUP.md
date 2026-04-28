# Release Setup

This project includes GitHub Actions plus GoReleaser for tagged releases.

## Required Secrets

- `GITHUB_TOKEN` is provided by GitHub Actions and publishes release artifacts to `totocaster/things-cli-go`.
- `HOMEBREW_TAP_TOKEN` must be a separate token with contents write access to `totocaster/homebrew-tap`.

## Before First Release

1. Confirm the repository URL and badge URLs are final.
2. Confirm the command contract in `README.md`.
3. Review `CHANGELOG.md` and `docs/roadmap.md`.
4. Confirm `HOMEBREW_TAP_TOKEN` can write to `totocaster/homebrew-tap`.
5. Run the local release checks.

## Cut a Release

```bash
git status
make check
make test-race
make release-check
make release-snapshot
git tag -a v0.1.0 -m "Initial release"
git push origin v0.1.0
```

The release workflow at `.github/workflows/release.yml` publishes GitHub release artifacts and updates the Homebrew cask in `totocaster/homebrew-tap`.

```bash
brew install --cask totocaster/tap/th
```

## Platform

`th` is macOS-only because Things 3 automation depends on Things3.app and `osascript`. GoReleaser is configured for Darwin amd64 and arm64.
