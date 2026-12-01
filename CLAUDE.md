# Neon Bastion — project notes

Go + Ebitengine game shipped as a Windows `.exe`.

## Release rule (required for every change to the game)
Every update ships as a NEW version so older builds stay downloadable:
1. Bump `Version` in `version.go` (semver: PATCH for fixes, MINOR for features, MAJOR for reworks).
2. Add an entry at the top of `CHANGELOG.md`.
3. Optionally build locally to test: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o build/NeonBastion.exe .`
4. Commit and push `main`. The `Release` GitHub Actions workflow (.github/workflows/release.yml)
   sees the changed `version.go`, builds `NeonBastion-vX.Y.Z.exe`, creates tag `vX.Y.Z` and
   publishes the release with notes from CHANGELOG.md.
5. Check the run: `gh api "repos/Thor-Sharky/neon-bastion/actions/runs?per_page=3"`.
   Manual backfill: dispatch the workflow with inputs `ref` (FULL commit SHA) and `version`.
The workflow never overwrites an existing release; never delete one.

## Testing
- `xvfb-run -a go test -run TestBalance -v .` checks progression with a bot.
- Screenshots: run the binary with `NB_SHOTS=<dir> NB_NOAUDIO=1` under xvfb (see `debug.go`).
