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

---

# Re-review: Neon Bastion v3.0.0 ("The Overclock Update")

*Same rubric and method: a full autopilot playthrough of every new screen, the balance bot over 16–24 prestige runs (it now drafts, uses Overdrive, equips modules, climbs tiers and earns milestones), and a source read.*

## What changed, measured against the v2.6.0 criticisms

| v2.6.0 problem | v3.0.0 answer | Fixed? |
|---|---|---|
| No decisions; buying the cheapest upgrade is best | Overclock drafts (37 cards, rarities, stacking, rerolls), a module loadout with limited slots, Protocols | **Yes**: every run asks for 6 to 15 picks with real tradeoffs (Glass Cannon, Heavy Caliber) |
| Every run has identical waves | Waves seeded per run, 5 wave themes, elites with 4 affixes, a shuffled boss order | **Yes** (a test now enforces it) |
| Nothing to *do* in the arena | Overdrive, an active ability with charge and timing | **Partly**: one verb, but a meaningful one (save it for a Juggernaut charge) |
| Bosses are big grunts | Overlord (summons), Juggernaut (telegraphed charge), Warden (barrier phases) | **Yes** |
| Wall then cliff (waves 4–12, then 66) | Rebuilt scaling curves, early wave clears, softer opening | **Yes**: the first bot run reaches wave 7–11, then progress climbs gradually |
| Hour-plus late runs | Late enemy damage scales, so an over-built tower can't become immortal | **Mostly**: runs last 3–25 minutes, though late Tier 6 runs creep toward 28 minutes |
| Tiers only multiply HP | Each tier adds a rule; each new tier takes about 3–6 runs | **Yes** |
| No goals | 24 milestones, a next-goal HUD line, Records tab, Overclock codex | **Yes** |
| Deaths teach nothing | Run report: damage by source, what destroyed you, perks taken, a concrete tip | **Yes** |
| Wall-of-text onboarding | Contextual first-run tips and a rewritten manual | **Yes** |

## Scores

| # | Category | Weight | v2.6.0 | v3.0.0 | Points |
|---|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 6 | 7.5 | 15.0 |
| 2 | Depth, choices and challenge | 15 | 3 | 7 | 10.5 |
| 3 | Onboarding, readability, UI/UX | 12 | 6 | 7 | 8.4 |
| 4 | Progression, pacing, reward cadence | 10 | 4 | 7 | 7.0 |
| 5 | Polish, performance, stability | 10 | 7 | 7 | 7.0 |
| 6 | Presentation | 10 | 7 | 7 | 7.0 |
| 7 | Content, variety, replayability | 8 | 2 | 7 | 5.6 |
| 8 | Originality and identity | 7 | 3 | 5.5 | 3.9 |
| 9 | Respect for time | 5 | 6 | 7.5 | 3.8 |
| 10 | Accessibility (−3, still no remapping) | 3 | 3 | 4 | 0.3 |
| | **Total** | | **48** | | **68 / 100: "Okay", on the edge of "Good"** |

**Verdict:** It's now a game with an identity. *One tower, a draft of Overclocks, and module fusions to hunt for* is a hook you can say in one sentence. The genre peers it borrows lessons from (Vampire Survivors, Brotato, Nodebuster) are well digested rather than copied: no characters, no shops, no skill tree. I'd now recommend it to someone who likes The Tower but wants runs that play differently. I'd still put Nodebuster ahead on pure feel.

## What still holds it back (honest list)
- **Presentation gaps:** Splitters, Bombers, Phasers and the three bosses are recoloured versions of existing sprites, not new art. There's still one music track, with no boss variation.
- **Accessibility:** no key remapping and no text scaling. Much of the hub uses the 8px pixel font, which is small at 720p.
- **Some draft picks are obvious:** fusions are almost always correct when offered, and economy cards lose value late in a run.
- **Late endgame:** on Tier 6, runs slowly lengthen past 25 minutes. A soft cap or an "Apex" scoring mode would help.
- **One verb:** Overdrive is a good start. A second, different active ability would deepen the moment-to-moment play.
- **Not verified on Windows hardware here:** the build cross-compiles and the Linux build was exercised, but the .exe itself couldn't be run in this environment.

---

# Re-review: v3.1.0 ("Strike, Sound & Sprites")

This pass targeted the v3.0.0 "still holds it back" list:

| v3.0.0 weakness | v3.1.0 answer |
|---|---|
| New enemies and bosses were recoloured sprites | Dedicated pixel art for Splitter, Bomber, Phaser, Juggernaut and Warden, in the house style |
| One music track, no boss variation | A synthesized boss track crossfades in during boss fights |
| No key remapping (−3 penalty) | Full remapping in Settings > Controls, with conflict swapping and reset |
| Only one verb (Overdrive) | **Orbital Strike**: an aimed, mouse-driven blast with a stun. It adds positional skill to a genre that's usually hands-off, and comes with three Overclocks and a workshop line |
| Fusions were "always pick" lucky draws | Fusions are now a **build path**: draft a module boost to open them |
| No ending | Wave 50 on Tier 6 ends with "The Bastion Endures" and credits, then endless play |

| # | Category | Weight | v3.0.0 | v3.1.0 | Points |
|---|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 7.5 | 8 | 16.0 |
| 2 | Depth, choices and challenge | 15 | 7 | 7.5 | 11.3 |
| 3 | Onboarding, readability, UI/UX | 12 | 7 | 7 | 8.4 |
| 4 | Progression, pacing, reward cadence | 10 | 7 | 7.5 | 7.5 |
| 5 | Polish, performance, stability | 10 | 7 | 7 | 7.0 |
| 6 | Presentation | 10 | 7 | 8 | 8.0 |
| 7 | Content, variety, replayability | 8 | 7 | 7.5 | 6.0 |
| 8 | Originality and identity | 7 | 5.5 | 6 | 4.2 |
| 9 | Respect for time | 5 | 7.5 | 8 | 4.0 |
| 10 | Accessibility (penalty removed) | 3 | 4 | 6 | 1.8 |
| | **Total** | | **68** | | **74 / 100: "Good"** |

**Still open:**
- Much of the hub uses 8px text, and there's no text-size option.
- In-run decisions between drafts are mostly "buy upgrades", with no events or risk-reward moments.
- Only the boss track is new music, and the main loop never changes.
- The .exe still hasn't been run on Windows hardware here.

---

# Re-review: v3.2.0 ("Caches, Breakpoints & Large Text")

| v3.1.0 weakness | v3.2.0 answer |
|---|---|
| 8px text in the hub, no text-size option | **Large Text** setting with a taller, more legible face. Layouts measure with the same font, so alignment holds |
| Between drafts, a run was mostly "buy upgrades" | **Supply caches** give a reason to watch and click the arena throughout a run, with honest random rewards and no dark patterns. **Breakpoints** turn buying into planning (push Damage to 50 for x1.25, or spread out?) |
| Late runs crept upward forever | A soft cap after wave 60 keeps the bot's endgame plateau at waves 70–80 and 26–29 minutes |

Balance-bot curve (it now plays like an attentive player): first run about wave 7–11; the ending (Tier 6, wave 50) around run 13; endgame runs of about 26–29 minutes.

| # | Category | Weight | v3.1.0 | v3.2.0 | Points |
|---|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 8 | 8.5 | 17.0 |
| 2 | Depth, choices and challenge | 15 | 7.5 | 8 | 12.0 |
| 3 | Onboarding, readability, UI/UX | 12 | 7 | 7.5 | 9.0 |
| 4 | Progression, pacing, reward cadence | 10 | 7.5 | 8 | 8.0 |
| 5 | Polish, performance, stability | 10 | 7 | 7 | 7.0 |
| 6 | Presentation | 10 | 8 | 8 | 8.0 |
| 7 | Content, variety, replayability | 8 | 7.5 | 8 | 6.4 |
| 8 | Originality and identity | 7 | 6 | 6.5 | 4.6 |
| 9 | Respect for time | 5 | 8 | 8 | 4.0 |
| 10 | Accessibility | 3 | 6 | 7.5 | 2.3 |
| | **Total** | | **74** | | **78 / 100: "Good"** |

**Still open:**
- No colour-blind palette option. Affixes use pips and rings as well as colour, but the
  damage-source bars rely on colour alone.
- The main music loop never changes outside boss fights.
- The 4-card Wide Band and Auto-Draft unlocks are late, so early drafts can feel samey
  across runs.
- Polish can't go higher until the .exe has been run on Windows hardware.

---

# Re-review: v3.3.0 ("Daily Ops, Tooltips & Accessibility")

| v3.2.0 weakness | v3.3.0 answer |
|---|---|
| Damage-source bars and HP colours rely on red/green | **Colour-blind palette** (orange/blue), plus a glyph for each elite affix |
| The main loop music never changes | Three tracks with crossfades: calm menu, battle, and the boss track |
| "Why did that happen?" on a busy field | **Enemy tooltips** explain every enemy, affix and boss mechanic in place |
| Replayability beyond a personal best | **Daily Ops**: a shared daily seed with fixed protocols, giving a reason to come back each day |
| Performance unproven under load | Benchmark: ~3µs per simulation step on a crowded Tier 6 field. Rendering is the only real cost, and particles are capped |

| # | Category | Weight | v3.2.0 | v3.3.0 | Points |
|---|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 8.5 | 8.5 | 17.0 |
| 2 | Depth, choices and challenge | 15 | 8 | 8 | 12.0 |
| 3 | Onboarding, readability, UI/UX | 12 | 7.5 | 8 | 9.6 |
| 4 | Progression, pacing, reward cadence | 10 | 8 | 8 | 8.0 |
| 5 | Polish, performance, stability | 10 | 7 | 7.5 | 7.5 |
| 6 | Presentation | 10 | 8 | 8.5 | 8.5 |
| 7 | Content, variety, replayability | 8 | 8 | 8.5 | 6.8 |
| 8 | Originality and identity | 7 | 6.5 | 6.5 | 4.6 |
| 9 | Respect for time | 5 | 8 | 8 | 4.0 |
| 10 | Accessibility | 3 | 7.5 | 8.5 | 2.6 |
| | **Total** | | **78** | | **81 / 100: "Great"** |

**Still open:**
- **Originality** is the weakest category. The systems are well executed but familiar
  (drafts, a meta tree, tiers). A signature mechanic tied to the "one tower" fantasy would
  lift it.
- The **in-run upgrade panel** is still a long list of rows. It's clear, but it's the
  least exciting screen in the game.
- **Polish** is capped until the Windows build is run on real hardware.

---

# Re-review: v3.4.0 ("Tower Frames")

**The originality gap.** v3.3.0's weakest category was originality: its systems were familiar.
Tower Frames fix that. In single-tower incrementals the tower is normally a fixed stat block,
and the player only ever makes it bigger. Here the tower reshapes itself for the threat on the
field, and the 1.5-second reconfigure makes every switch a commitment.

**How Frames work with other systems:**
- **Juggernaut charges:** go Bulwark for the impact, then Siege for the burst.
- **Bomber rush waves:** go Bulwark.
- **Swarm waves:** go Rapid.
- **Adaptive Frame:** this Overclock rewards switching often.

Taken together, the game now has its own one-sentence hook: *a shape-shifting tower, drafted
Overclocks with fusion paths, and two aimed or timed abilities*. No genre peer I researched
has that combination.

The live DPS readout answers the research finding that players need to see what each upgrade
does.

| # | Category | Weight | v3.3.0 | v3.4.0 | Points |
|---|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 8.5 | 9 | 18.0 |
| 2 | Depth, choices and challenge | 15 | 8 | 8.5 | 12.8 |
| 3 | Onboarding, readability, UI/UX | 12 | 8 | 8 | 9.6 |
| 4 | Progression, pacing, reward cadence | 10 | 8 | 8 | 8.0 |
| 5 | Polish, performance, stability | 10 | 7.5 | 7.5 | 7.5 |
| 6 | Presentation | 10 | 8.5 | 8.5 | 8.5 |
| 7 | Content, variety, replayability | 8 | 8.5 | 8.5 | 6.8 |
| 8 | Originality and identity | 7 | 6.5 | 7.5 | 5.3 |
| 9 | Respect for time | 5 | 8 | 8 | 4.0 |
| 10 | Accessibility | 3 | 8.5 | 8.5 | 2.6 |
| | **Total** | | **81** | | **83 / 100: "Great"** |

**Why it isn't higher (and what the ceiling is in this environment):**
- **Polish (7.5):** I couldn't run the Windows build on real hardware or play it with a
  mouse for hours, and a reviewer would. A real playtest would surface feel issues no bot or
  screenshot can.
- **Presentation (8.5):** the core art is the owner's. The new sprites are procedural
  stand-ins in a matching style. One music track is an ElevenLabs recording; the other two
  are synthesized. With ElevenLabs blocked by a payment issue, better generated audio and art
  aren't available right now.
- **Content (8.5):** one arena and nine enemy types. Reviewers of Bounty of One and
  Thronefall knock exactly that.
- A 90+ score ("masterpiece / genre-defining") needs human playtesting rounds and
  hand-made content, which iteration in this environment can't replace.

---

# Re-review: v3.5.0 ("Hardening & Arenas")

- **Polish:** a chaos soak test across all tiers, a corrupt-save test and the v3.3.0
  benchmark now back the stability claims with evidence. Polish rises from 7.5 to 8.
  It stays capped there until the Windows build is run on real hardware.
- **Presentation and content:** tier-coloured arenas add visual progression. It's a small
  gain, scored within presentation's existing 8.5.

| # | Category | Weight | Score | Points |
|---|---|---|---|---|
| 1 | Core loop and game feel | 20 | 9 | 18.0 |
| 2 | Depth, choices and challenge | 15 | 8.5 | 12.8 |
| 3 | Onboarding, readability, UI/UX | 12 | 8 | 9.6 |
| 4 | Progression, pacing, reward cadence | 10 | 8 | 8.0 |
| 5 | Polish, performance, stability | 10 | 8 | 8.0 |
| 6 | Presentation | 10 | 8.5 | 8.5 |
| 7 | Content, variety, replayability | 8 | 8.5 | 6.8 |
| 8 | Originality and identity | 7 | 7.5 | 5.3 |
| 9 | Respect for time | 5 | 8 | 4.0 |
| 10 | Accessibility | 3 | 8.5 | 2.6 |
| | **Total** | | | **84 / 100: "Great"** |

## Score history

| Version | Score | Headline change |
|---|---|---|
| v2.6.0 | 48 | Baseline: no decisions, identical waves |
| v3.0.0 | 68 | Overclock drafts, Overdrive, loadouts, varied runs, goals |
| v3.1.0 | 74 | Orbital Strike, new art, boss music, ending, remapping |
| v3.2.0 | 78 | Supply caches, breakpoints, large text, balance pass |
| v3.3.0 | 81 | Daily Ops, tooltips, menu music, colour-blind palette |
| v3.4.0 | 83 | Tower Frames, the signature mechanic; DPS readout |
| v3.5.0 | **84** | Soak/corruption tests, tier arenas |

## What it would take to go higher
The remaining points mostly need things an automated environment can't supply:
- **Real playtesting.** Hours with a mouse on the Windows build, then tuning feel, difficulty
  spikes and readability against what players actually do. This is the biggest remaining lever
  for core loop, depth and polish.
- **Hand-made content.** More arenas with their own layouts or hazards, more enemy art,
  and a full original soundtrack instead of one recorded track plus two synthesized ones.
  ElevenLabs is currently blocked by a payment issue on the account.
- **Accessibility at the platform level.** Controller support and screen-reader-friendly menus.

---

# Addendum: v3.6.0 (controller support)

Controller support closes one of the three items listed under "what it would take to go higher".
Accessibility rises from 8.5 to 9 (+0.15 points), so the total stays at **84 / 100**. It hasn't
been tested on a physical controller in this environment.

The remaining gap to 100 is the same as before: real human playtesting on Windows hardware,
and hand-made content (arenas, art and a full soundtrack). Neither can be produced honestly
by automated iteration here.
