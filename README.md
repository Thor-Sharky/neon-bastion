# Neon Bastion — Incremental Tower Defense

One tower. Endless waves. Exponential upgrades.
A standalone Windows desktop game (Go + Ebitengine). Download the latest `NeonBastion-vX.Y.Z.exe` from [Releases](https://github.com/Thor-Sharky/neon-bastion/releases). Every version stays available there.

![Game](build/screenshot-game.png)

| Overclock draft | Run report |
|---|---|
| ![Draft](build/screenshot-draft.png) | ![Report](build/screenshot-results.png) |
| **Tiers and Protocols** | **Records** |
| ![Tiers](build/screenshot-tiers.png) | ![Records](build/screenshot-records.png) |
| **Workshop** | **Key remapping** |
| ![Workshop](build/screenshot-workshop.png) | ![Controls](build/screenshot-controls.png) |

## How it plays
- **One tower** sits in the middle of the arena and fires automatically.
- **Cash** from kills buys in-run upgrades across three tabs (Attack, Defense, Utility).
  Buy x1, x10, x100 or MAX at a time.
- **Overclocks**: after waves 3 and 6, then every 5th wave, draft 1 of 3 cards. There are
  40 cards across common, rare and epic rarities. They stack, change how the tower behaves,
  boost equipped modules, and open paths to six two-module **fusions**.
  You can reroll a draft.
- **Overdrive** (`E`): destroying enemies charges a gauge. Unleash it for a burst of
  fire rate, damage and piercing bolts.
- **Orbital Strike** (click in the arena, or `S`): an aimed blast on a cooldown that stuns
  what it hits.
- **Tower Frames** (`C`): switch between Siege, Rapid, Bulwark and Balanced mid-run.
  Each one trades a strength for a weakness, and switching takes a short reconfigure.
- **Supply caches** drift across the arena. Click one before it escapes for cash, a reroll,
  Overdrive, Frenzy or a free strike.
- **Breakpoints**: every 25 levels of Damage, Health and Regeneration multiply that stat by 1.25.
- **Every run is different**:
  - waves are randomized each run, with themed waves (swarm, rush, armored, elite, phase)
  - nine enemy types, including Splitters, Bombers and Phasers
  - elites with affixes (hasted, regenerating, shielded, splitting)
  - three bosses with telegraphed mechanics:
    - **Overlord** summons swarms
    - **Juggernaut** charges the hull
    - **Warden** raises a damage barrier
- When the tower falls (or you end the run) you earn **Cores** for the **Command Hub**:
  - **Workshop**: permanent boosts, draft rerolls, rarity luck, Overdrive coils, Auto-Buy,
    Auto-Draft, and 2x/3x/5x speed.
  - **Modules**: eight abilities that upgrade to MK 20. Equip a **loadout** of 2 to 5,
    with extra slots earned through milestones.
  - **Tiers**: six tiers. Reach wave 25 to unlock the next. Each tier adds a rule
    and pays more Cores.
  - **Protocols**: optional handicaps (tougher enemies, a brittle hull, blind drafts, and more)
    for up to +180% Cores.
  - **Daily Ops**: a fixed seed and two protocols per day, +50% cores, best wave tracked.
  - **Records**: 27 milestones with Core rewards, and a codex of every Overclock you've found.
- **An ending** waits on Tier 6. After it, the waves keep coming.
- Hover any enemy for a tooltip explaining it.
- The **run report** shows damage by source, the Overclocks you took, what destroyed you,
  and a tip for next time.
- **Settings**:
  - master, music and effects volume
  - resolution (720p to 1440p), fullscreen (F11) and VSync
  - glow, scanlines, screen shake, damage numbers, reduce flashing, large text, colour-blind palette and an FPS counter
  - **controls**: rebind every action
  - **wipe save data**: hold to confirm; your settings are kept

Default keys (rebindable): `1/2/3` tabs or draft cards, `E` Overdrive, `S` or click for Orbital Strike, `C` cycle Frame, `R` reroll, `Q` buy amount, `T` targeting,
`Space` pause, `F` speed, `Esc` menu, `F11` fullscreen.

Controllers with a standard layout work too: the stick moves a cursor, and A/B/X/Y map to
click, Overdrive, Frame and Strike.

Progress autosaves to `%APPDATA%\NeonBastion\save2.json`.

## Design review
`docs/REVIEW.md` holds a critical review of the game, scored against a rubric built from
professional review methodology and genre research. It covers the v2.6.0 baseline that
motivated the v3 revamp, and a re-review of v3.0.0.

## Art and audio
All in-game art is true pixel art on one grid:
- **Sprites and floor:** every sprite and the arena floor are drawn at native resolution from a
  46-colour master palette by `tools/pixelart.py`. Run `python3 tools/pixelart.py --sheet` to
  regenerate them and write `build/sprite-sheet.png`.
- **Rendering:** the arena is drawn into a half-resolution buffer and upscaled exactly 2x.
  Rotations are precomputed with RotSprite, transparency is ordered-dithered, and bloom is
  posterized.
- **Research:** the design reasoning and audits are in `docs/PIXEL_ART.md`.
- **Fonts:** Silkscreen (labels) and Tiny5 (body text) in `assets/fonts/`, both on strict pixel grids
  and both under the SIL Open Font License.
- **Audio:** the music and most sound effects in `assets/audio/` were generated with ElevenLabs.
  The boss and menu tracks are synthesized in `audio.go`.

![Sprites](build/sprite-sheet.png)

![Animation frames](build/sprite-animations.png)

## Build from source
Requires Go 1.22+. From any OS:

    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o build/NeonBastion.exe .

`rsrc_windows_amd64.syso` embeds the icon and version info (made with go-winres).
`go test -run TestBalance -v .` runs a bot through repeated prestige runs (drafting, Overdrive, tiers,
milestones) to check the progression curve. Set `NB_RUNS` to change how many runs it plays.
