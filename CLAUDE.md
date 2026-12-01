# Neon Bastion — project notes

Go + Ebitengine game shipped as a Windows `.exe`.

## Release rule (required for every change to the game)
Every update ships as a NEW version so older builds stay downloadable:
1. Bump `Version` in `version.go` (semver: PATCH for fixes, MINOR for features, MAJOR for reworks).
2. Add an entry at the top of `CHANGELOG.md`.
3. Rebuild: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o build/NeonBastion.exe .`
4. Commit, push `main`, tag `vX.Y.Z`, push the tag.
5. Create a GitHub Release for the tag (REST API: `gh api repos/Thor-Sharky/neon-bastion/releases`)
   and upload `build/NeonBastion.exe` as an asset named `NeonBastion-vX.Y.Z.exe`.
Never overwrite or delete an existing release.

## Testing
- `xvfb-run -a go test -run TestBalance -v .` checks progression with a bot.
- Screenshots: run the binary with `NB_SHOTS=<dir> NB_NOAUDIO=1` under xvfb (see `debug.go`).
