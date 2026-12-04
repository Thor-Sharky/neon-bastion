# Neon Bastion v2.6.0 — Critical Review

*Reviewed build: v2.6.0 (Linux build of the same source as the Windows .exe). Context: a full playthrough with the screenshot autopilot, 15 simulated prestige runs with the balance bot, and a read of the full source. The rubric below is built from published review policies (IGN, PC Gamer, Edge, VGC, Nintendo Life), design frameworks (MDA, Swink's* Game Feel*, Sid Meier's "interesting decisions", GMTK on fair difficulty, Koster's layered analysis), Steam-review research, and genre reviews of The Tower, Perfect Tower II, Nodebuster, Vampire Survivors, Brotato, Halls of Torment, Ball x Pit, Balatro, Hades and Antimatter Dimensions.*

## What it's trying to be

A single-tower incremental defense game. The fantasy is the **sensation** and **submission** kinds of fun from MDA, numbers going up while a fortress shreds swarms, with a light **challenge** layer from waves that scale. It wants to sit between The Tower (mobile) and Perfect Tower II on desktop, with a neon pixel-art identity.

## The short version

It looks the part and it feels good to shoot. But **it is a game with almost no decisions in it**. The balance bot buys whichever upgrade is cheapest and plays about as well as a person does. Every run plays out the same way, because wave layouts are seeded by wave number. Late runs last over an hour with nothing to decide. Genre peers that score well (Nodebuster, Vampire Survivors, Ball x Pit) all give the player a choice every 20–30 seconds. Neon Bastion gives one roughly every *few minutes*, and the right answer is always the same.

## Scores

| # | Category | Weight | Score /10 | Points |
|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 6 | 12.0 |
| 2 | Depth, choices and challenge | 15 | 3 | 4.5 |
| 3 | Onboarding, readability, UI/UX | 12 | 6 | 7.2 |
| 4 | Progression, pacing, reward cadence | 10 | 4 | 4.0 |
| 5 | Polish, performance, stability | 10 | 7 | 7.0 |
| 6 | Presentation (art and audio) | 10 | 7 | 7.0 |
| 7 | Content, variety, replayability | 8 | 2 | 1.6 |
| 8 | Originality and identity | 7 | 3 | 2.1 |
| 9 | Respect for time and value | 5 | 6 | 3.0 |
| 10 | Accessibility (−3 penalty: no key remapping) | 3 | 3 | 0.0 |
| | **Total** | | | **48 / 100: Mediocre / not yet recommended** |

Sanity check: *would I recommend this over The Tower or Nodebuster?* No. It beats The Tower on monetization (there is none) and on presentation. It loses to Nodebuster on cadence and to The Tower on depth. The number matches my gut.

## Criticism, category by category

### 1. Core loop and game feel — 6/10
- **Good:** Shots come from both barrels with recoil and a muzzle flash. Hits squash enemies, kills shatter into shards, and coins fly to the cash counter. The targeting lock-on and damage reservation mean no wasted shots. Each tick of the game *feels* responsive.
- **Bad:** There is nothing to *do* with that feel. Outside buying upgrades the mouse has no role in the arena. There's no ability, no timing, nothing to aim. Swink's test, "would you play this in a blank test level?", fails, because there's nothing to play.
- **Bad:** Upgrades change numbers, not behaviour. Damage 127 → 136 is invisible on screen. Nodebuster drew the same complaint ("no feedback on armor and damage upgrades").
- **Bad:** Late waves turn into particle soup. The tower's own glow, rings and blades sit on top of enemy shots. Threats should draw above the player's own effects.

### 2. Depth, choices and challenge — 3/10
- **Fatal:** *Buying the cheapest upgrade first plays about as well as anything.* None of the 18 in-run upgrades ever forces a tradeoff. Sid Meier's test, "is there a choice that depends on the situation?", fails for every purchase.
- Modules are not choices either. Every one you own is always active, so the meta collapses into "buy everything eventually".
- The four targeting modes barely matter because nothing on the field calls for one.
- Bosses are big grunts with a health bar. Nothing on the field tests a build, so no build can fail in an interesting way.
- When you die you don't learn anything. The results screen doesn't say *what* killed you or which part of your damage output fell short.

### 3. Onboarding, readability, UI/UX — 6/10
- **Good:** Upgrade rows show current > next values and a progress bar toward the cost. Module cards (v2.6.0) show exact stats. Hotkeys are well chosen.
- **Bad:** The first screen is a wall of text ("FIELD MANUAL"). Extra Credits and GMTK both argue for teaching in context. Nothing points the player at the Damage button on their first run.
- **Bad:** Weak or near-zero stats are presented with the same weight as core ones: "Ricochet 0% > 2%", "Knockback 1%", "Lifesteal 0.2%".
- **Bad:** There is no "next goal" anywhere. The game never answers *"why keep playing?"*
- The Hub has a lot of empty space. The Tiers tab is six nearly identical cards that differ only by a multiplier.

### 4. Progression, pacing, reward cadence — 4/10
Balance bot over 15 prestige runs:

| Run | Wave reached | Notes |
|---|---|---|
| 1–6 | 4, 7, 8, 9, 11, 12 | 2–5 minute deaths, about 2–18 cores each |
| 7 | **66** | sudden cliff: ~26 minutes |
| 15 | **195** | ~78 minutes in one run, with almost no decisions |

- A hard wall followed by a cliff is the classic incremental mistake: frustrating first, then a chore. Research suggests the first prestige should land at **15–20 minutes** of play and runs should last **8–15 minutes**.
- Waves are fixed at 24 seconds even when the screen is empty, so early waves are mostly waiting.
- The first module costs 10 cores. That's about three runs before anything new happens.
- The bot never picks a higher tier, because grinding tier 1 deeper is simply better. Tiers only multiply enemy HP; they add **no new rules**. Perfect Tower II reviews flag exactly this.

### 5. Polish, performance, stability — 7/10
- **Good:** A steady 60 FPS. Saves happen every wave and the write is atomic. It has resolution, fullscreen, vsync, volume sliders and pause anywhere. I found no crashes.
- **Bad:** The boss wave *starts* with the boss **death** sound. The service record shows "Cores earned 0" when cores came from older saves. Minor, but noticeable.

### 6. Presentation — 7/10
- **Good:** Hand-drawn pixel-art sprites, a pixel UI that matches, readable silhouettes, and a cohesive neon palette. The audio is real (ElevenLabs music and SFX).
- **Bad:** One looping music track, with no change in intensity for bosses. Six enemy types, mostly distinguished by colour. The tower's concentric rings get noisy.

### 7. Content, variety, replayability — 2/10
- **Fatal:** `buildWave` is seeded by wave number. **Every run has identical waves.**
- Six enemy types, one boss, no elites, no wave themes, no run modifiers, no achievements and no unlockable content beyond the modules.
- Once you've seen wave 30 you've seen the game.

### 8. Originality and identity — 3/10
Mechanically it's The Tower without that game's systems: one tower, workshop, waves and tiers. The neon look is a skin, not a hook. There's no single sentence that says what this game does that its peers don't.

### 9. Respect for time — 6/10
- **Good:** No monetization, unlockable 2x/3x/5x speed, end-and-collect at any time, and resumable runs.
- **Bad:** Hour-long late runs, and dead air at the end of every early wave.

### 10. Accessibility — 3/10 (−3)
- Adjustable speed and toggles for shake, glow and scanlines are good.
- There's no key remapping and no text scaling, and enemies are colour-coded.

## What needs to change, in priority order
1. **Put decisions in every run.** Add random *draft picks* with real tradeoffs, synergies and rarities, plus a reroll economy.
2. **Make modules a loadout.** Limit slots so the meta is a choice, and add **fusions** that reward pairing modules.
3. **Give the player a verb.** Add an active ability with charge and timing.
4. **Make runs differ.** Seed waves per run, add wave themes, elite affixes, new enemy behaviours and several bosses with telegraphed mechanics.
5. **Fix pacing.** Early waves should end as soon as they're cleared, there should be a reward in the first run, steeper late scaling so runs stay finite, and tiers that add rules and pay off.
6. **Add goals.** Milestones with rewards, an always-visible next goal, and optional difficulty protocols for players who want more risk and reward.
7. **Explain deaths.** A results screen that splits damage by source, lists perks taken and shows the next goal.
8. **Teach in context.** Short tips during the first run instead of a manual.
9. Fix the small things: the boss wave sound, upgrade bloat, threat readability, and effect toggles.

The revamp in v3.0.0 addresses each of these. See `CHANGELOG.md`, and see the re-review at the bottom of this file after the revamp.
