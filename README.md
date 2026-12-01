# Neon Bastion — Tower Defense Incremental

A standalone Windows desktop game (Go + Ebitengine). No browser, no installer: just run `NeonBastion.exe`.

## Play
- Build towers beside the path; kills earn credits; unspent credits earn interest each wave.
- Click a tower to open its **control ring**: upgrade, MAX, sell, change targeting.
- Every 10th wave an **Overlord** arrives and drops Cores.
- **Ascend** (from wave 10) or fall to earn **Cores**, then spend them in the **Research Matrix**:
  a radial skill tree for permanent upgrades, new towers, abilities, faster speeds and automation.
- Unlock harder sectors (x2.5 / x6 Core rewards) by reaching wave 30.

Keys: `1-7` towers, `Shift` place many, `U` upgrade, `T` target, `Del` sell, `Space` next wave,
`A` auto-wave, `F` speed, `P` pause, `Q` orbital strike, `E` overclock, `M` music, `Esc` menu.

Progress autosaves to `%APPDATA%\NeonBastion\save.json`.

## Build from source
Requires Go 1.22+. From any OS:

    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o NeonBastion.exe .

`rsrc_windows_amd64.syso` embeds the icon and version info (made with go-winres).
