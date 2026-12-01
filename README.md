# Neon Bastion — Incremental Tower Defense

One tower. Endless waves. Exponential upgrades.
A standalone Windows desktop game (Go + Ebitengine). Download the latest `NeonBastion-vX.Y.Z.exe` from [Releases](https://github.com/Thor-Sharky/neon-bastion/releases). Every version stays available there.

![Game](build/screenshot-game.png)

## How it plays
- **One tower** sits in the middle of the arena and fires automatically.
- **Cash** from kills buys in-run upgrades across three tabs:
  - **Attack**: damage, attack speed, crit chance and factor, range, multishot, ricochet
  - **Defense**: health, regeneration, armor, thorns, lifesteal, knockback
  - **Utility**: cash bonus, wave income, interest, core yield, free upgrades
  - Buy x1, x10, x100 or MAX at a time.
- **Waves never stop**, and every 10th wave an **Overlord** boss drops Cores.
- When the tower falls (or you end the run) you earn **Cores** for the **Command Hub**:
  - **Workshop**: permanent stat boosts, cheaper upgrades, starting cash, Auto-Buy, 2x/3x/5x speed
  - **Modules**: unlockable abilities that upgrade to MK 20. Orbital Blades, Arc Discharge,
    Cryo Nova, Swarm Missiles, Shockwave, Aegis Shield, Death Ray, Singularity.
  - **Tiers**: six difficulty tiers (reach wave 25 to unlock the next) with up to x100 Core rewards.
- **Settings**: master/music/effects volume, resolution (720p to 1440p), fullscreen (F11), VSync,
  glow, scanlines, screen shake, damage numbers, FPS counter.

Keys: `1/2/3` tabs, `Q` buy amount, `Space` pause, `F` speed, `Esc` menu, `F11` fullscreen.

Progress autosaves to `%APPDATA%\NeonBastion\save2.json`.

## Art and audio
Pixel-art sprites and the arena floor in `assets/sprites/` were supplied by the project owner.
Fonts in `assets/fonts/` are Silkscreen and Pixelify Sans under the SIL Open Font License.
The music and sound effects in `assets/audio/` were generated with ElevenLabs and are embedded
in the executable. Any missing file falls back to built-in synthesized sounds.

## Build from source
Requires Go 1.22+. From any OS:

    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o build/NeonBastion.exe .

`rsrc_windows_amd64.syso` embeds the icon and version info (made with go-winres).
`go test -run TestBalance -v .` runs a bot through 15 prestige runs to check the progression curve.
