# Changelog

Every update is published as its own GitHub Release with a downloadable `NeonBastion.exe`:
https://github.com/Thor-Sharky/neon-bastion/releases

## v2.1.0
Visual overhaul focused on the battlefield.
- Reactive energy grid across the arena that ripples from shots, kills, explosions and abilities, gets pulled in by the Singularity, and turns red while a boss is alive.
- The tower visibly evolves as you upgrade: power rings at upgrade milestones, a core color that shifts with power, extra barrels for Multishot, armor plates for Armor, a regeneration pulse, longer barrels with Range, and a muzzle flash.
- Radar sweep across the tower's range that pings enemies it passes over.
- Enemies warp in when they spawn, squash when hit, leave afterimages when moving fast, and shatter into spinning shards on death. Bosses have a pulsing aura.
- Coins fly from kills into the cash counter, which counts up and pulses.
- Brief freeze and screen flash on boss kills; red warning glow at the screen edges when hull is low.
- Damage numbers pop in; projectiles have longer comet trails.
- Upgrade buttons show a progress bar toward affordability, a light sweep when affordable, and the row flashes on purchase.

## v2.0.0
- Reworked into a single-tower incremental defense game.
- In-run upgrades across Attack / Defense / Utility tabs with x1 / x10 / x100 / MAX buying and per-tab Auto-Buy.
- Command Hub between runs: Workshop permanent upgrades, 8 unlockable modules, 6 difficulty tiers.
- Settings screen: volume sliders, resolution, fullscreen, VSync, visual toggles, FPS counter.
- Music and sound effects generated with ElevenLabs, embedded in the executable.
- New save file (`save2.json`); v1 progress does not carry over.

## v1.0.0
- First release: multi-tower neon tower defense with a research skill tree, three sectors and prestige.
