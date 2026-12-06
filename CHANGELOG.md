# Changelog

## v4.2.130
- The tower (base, core, turret) is rendered one value step brighter, so the focal point has a clear light/dark split.
- The turret's sensor eye is redrawn unrotated on the art grid as a clean cyan gem (free rotation broke it into a red/cyan checker).

## v4.2.129
- Kill debris flies off in the dead unit's own colour (crimson chips from grunts, green from splitters...) before cooling to grey, so each death reads as that enemy breaking apart.

## v4.2.128
- Kill explosions get an irregular, lobed fireball silhouette and a shockwave broken into arcs, instead of concentric circles and a perfect ring.

## v4.2.127
- Runners trail two solid, darker afterimage silhouettes on the art grid, so their speed reads at a glance.

## v4.2.126
- The 11px coin sprite is shifted by one pixel so its 2x corner lands on an even pixel: a full-arena 2x2 scan now finds no art off the grid (only the intentional UI-grid text labels).

## v4.2.125
- Cash pickup orbs draw at exactly 2x on even pixels, like every other sprite (the last art element off the pixel grid).
- The help screen lists C for cycling the tower frame.

## v4.2.124
- Second QA pass, grid fixes: the incoming-strike inner ring is drawn as 2-art-px dots, bullet and missile orbs are snapped art-pixel blocks instead of anti-aliased circles, and the tooltip's leader dots sit on even pixels.
- "SAVE & CLOSE" reads "SAVE / CLOSE" (the pixel font's ampersand looked like a dollar sign), and the NEXT GOAL ticker also hides behind the settings screen.

## v4.2.123
- Grid fixes from a QA pass: the arena/panel divider and the orbital-strike beam now sit on the 2px grid as solid pixels.
- The module button reads ACTIVE (fits with even padding), the NEXT GOAL ticker hides under modals, and an elite's badge tether starts outside its floor diamond instead of crossing it.

## v4.2.122
- Bosses push small units off their hull twice as fast, so a unit walking in beside a Juggernaut never stays stacked on it.

## v4.2.121
- Splitter pods drop their loose dark shadow pixels, and the phaser's blink charge shows short ticks pointing at the unit instead of floating squares.

## v4.2.120
- The reticle's red centre tick sits on the 2px art grid and hides during a hit flash, so the flash stays a clean white silhouette (the "red pixels inside the flash" were the tick).

## v4.2.119
- Health bars sit in a solid dark rim with an empty track, so the fill reads as a fraction (the old translucent backing dithered away).

## v4.2.118
- Supply caches are deep amber, leaving saturated yellow to bombers and fast elites.
- A damage number leaves quickly once its unit dies instead of floating alone.

## v4.2.117
- Side-facing grunts are built from their own side view with one clean leg per side, instead of a rotated stack of leg strokes that read as a red smear.

## v4.2.116
- The range ring's dots are a brighter teal, and floor-grid ripples are blue-grey, so the range edge no longer dissolves into the ripple.
- Juggernaut lane cross-bars are one value step brighter so the lane reads at 1x.

## v4.2.115
- Damage numbers and callouts no longer draw over the results screen or other modals.
- Overdrive arcs sit on a radius inside the orbital blades' orbit instead of crossing them.
- Only strongly excited floor-grid nodes show, so faint ones no longer read as loose cyan specks.

## v4.2.114
- Hot kill embers keep a yellow top-left core, cooling to orange and dark red.
- The Juggernaut wind-up ring sits outside its full hull footprint and health bar as it tightens.

## v4.2.113
- Grunt walk: the hull dips on each contact frame and the thighs swing with the stride, so the cycle reads as stepping.
- Runner: the spine rolls a pixel toward the lifting wing as it banks.

## v4.2.112
- Elite floor diamonds are back to the full affix colour: the dimmed version snapped to grey and read like the white reticle.

## v4.2.111
- The shield gauge arc gets an ice-blue outer highlight, so it reads apart from the bulwark's own blues.
- Mite legs take a 2px stride.

## v4.2.110
- The tooltip's dotted leader leaves a gap where it passes over another unit, so it never seems to point at the wrong one.

## v4.2.109
- Splitters squash wide and stretch tall by 2px each way as their pods sway, so the cycle reads at play scale.

## v4.2.108
- An elite that shows its affix badge draws its floor diamond at a dimmer value, so the markers on one unit no longer compete.

## v4.2.107
- Grunt hulls are back to their full value range (the darker hull flattened their shading).
- Health bars sit a clear art pixel above each sprite's top edge.
- Units keep further from the cache octagon, so nothing merges with its frame.

## v4.2.106
- The bomber's dark hazard band now actually shows (it sits above the core instead of under the core's glow).
- Juggernaut lane edges are a desaturated salmon, apart from crimson grunts.
- The boss warning rule steps aside while a unit crosses it.

## v4.2.105
- Bombers are pushed to bright yellow-gold with a dark band across the wings, so they read apart from orange gunners at a glance.

## v4.2.104
- Grunt hulls are one value darker, so packed grunts keep their edges and the red cores pop.
- The strike-aim crosshair is pale magenta-white, leaving violet to phaser cores and the strike ring itself.

## v4.2.103
- Grunt legs get a knee bridge, so side facings stay joined at full stride instead of breaking into dashes.
- Elite tooltips skip the flavour line, so the panel is three lines.

## v4.2.102
- Enemy tooltip puts hull and shield on one line, so the panel is shorter and covers less of the lane.
- Grunt legs sweep a 3px stride; the runner hull is one more step brighter so the smallest unit holds on the floor.

## v4.2.101
- Spawn warp-in pips and the shield badge's shine are ice blue: no stray pure-white pixels outside the reticle and hit flashes.
- Juggernaut lane edges are 1 art px, so the units inside stay louder than the lane.

## v4.2.100
- Boss footprints cover their square hulls' corners, so units no longer overlap the Juggernaut.

## v4.2.99
- The bulwark's bevel spark is ice blue and the gunner's muzzle flash pale orange: white stays reserved for the reticle and hit flashes.
- Explosions have two satellite puffs off one side of the main puff, and embers are whole shaded clusters centred on the blast (no lone pixels).

## v4.2.98
- White is reserved for the reticle and hit flashes: the Juggernaut wind-up ring is salmon and red, and the tooltip leader is slate.
- A hit flash covers the whole unit, glowing core included.
- The strike-aim crosshair uses the strike ring's saturated violet.

## v4.2.97
- Grunt legs are one solid tone per leg: edge shading had split each 2px block into a light and a dark dash, which read as scratches side-on.

## v4.2.96
- Juggernaut lane edges are warning red, flashing to salmon; pure white is kept for the target reticle and hit flashes.

## v4.2.95
- Grunt legs are hull-coloured, joined to the shell at the hip, with one bend and a 2px shin sweep; rear legs one value darker.
- Juggernaut lane cross-bars drop to a low value under the units.
- The tooltip leader uses an even 1-on 1-off art-pixel rhythm.

## v4.2.94
- Floor vignette steps the outermost plates down one value as whole plates: no dither grain behind units.
- Mites are compact scuttlers with two thick legs per side and a gentle squash.
- Kill embers are shaded 3x3 clusters (orange with a dark-red lower right) with gaps between them.
- Neighbouring elites fan their badges out instead of crossing tethers.

## v4.2.93
- Grunt legs redrawn as two clean legs per side, each a staircase of two 2x2 blocks with a 1px gap from the shell, stepping in turn.

## v4.2.92
- Grunt shins are 2px thick, so legs read as limbs rather than hairs.
- The tooltip weighs covering any unit far above walking a little further, so it no longer sits over a neighbour.
- Elite floor diamonds are 1 art px, lighter than the unit they frame.
- Explosion frame 2 no longer has its own ring; the gold shockwave is the next beat.

## v4.2.91
- The bulwark's glint is a 2x2 spark running along its lit bevels instead of a diagonal line across the plate.
- Grunt rear legs are a value step darker, giving the horde depth.

## v4.2.90
- Explosions build from one dominant central puff plus three half-size satellites, so the fireball has a shape instead of a lumpy blob.
- Runner and phaser hulls are one ramp step brighter so the small grey units hold on the dark floor.

## v4.2.89
- The CACHE label takes whichever side of the crate is free of units, elite diamonds and badges, and waits when both are busy.
- The fireball frame has a full value ramp (white, pale gold, orange, red-orange rim), so overlapping blasts keep their edges.
- The bulwark glint is a 2px-wide short band.

## v4.2.88
- Grunt legs are angled shins from a knee pixel at staggered reaches, so side facings show legs, not rows of dashes.
- Elite badges keep clear of the CACHE label; elite floor diamonds step aside inside the Juggernaut's lane.
- The bulwark glint is a short 3px specular band instead of a scratch across the face.

## v4.2.87
- Removed the fresh-scorch glow disc, whose partial alpha went through the dither pass as a red/grey checker blob.
- Grunt feet are 2x2 stubs with a 1px gap from the hull, so turned facings show separate feet instead of streaks.
- Orbital blade hub is a grey rivet (no white ring with a dark pupil).
- A tooltip that must overlap stays 85% opaque, with lighter body text.

## v4.2.86
- Hit flash is a solid white frame: the 60% flash was dithered into a broken checker over the sprite.
- Blast and pulse rings are rings of art-pixel dots instead of anti-aliased hairlines.
- Overdrive arcs are shaded, with a dark outer edge and a bright leading pixel.
- Runner wing lights blink fully on and off; the bulwark glint sweeps across all 8 frames.
- Blade hub is smaller (3x3) inside a dark collar; embers stay on a tighter radius with no outer specks.

## v4.2.85
- Grunts walk on three 2px leg stubs per side that step in alternating tripods.
- Runner wings tuck in as they lift, so the bank changes the silhouette.
- Orbital blades are 15x15 art-px saw discs with a hub collar and eight raked teeth: they read as saws at play scale.

## v4.2.84
- Strike-aim crosshair: bright violet 2-art-px ticks with a dark outline and a centre dot.
- Damage numbers hide under the hovered tooltip instead of being sliced by its edge.
- Kill embers are a few rounded 4px clusters cooling outward, not confetti.
- When every span of the boss warning would cover a unit, the plate steps back to the bare rule after its first moment.

## v4.2.83
- Bulwark core iris opens from 4px to 8px in step with its sliding plates.
- Runner wing lights chase with the bank: the lifting wing's strip runs hot.

## v4.2.82
- Enemy tooltip searches a grid of nearby slots (counting caches as cover) and never jumps across the arena; it only turns see-through on a real overlap. Brighter leader and body text.
- Orbital blade hub is solid steel with a single dark pivot dot (no crosshair look).
- Elite floor diamonds draw above the Juggernaut lane; damage numbers get solid, wider plates.

## v4.2.81
- Elites are marked by a floor diamond in their affix colour under the sprite; L-corners now belong only to the target reticle.
- The strike-aim cursor is a violet crosshair instead of corner brackets.
- The enemy tooltip draws a dotted leader to the unit it describes.
- Orbital blades are solid steel saw discs, lit top-left, with six raked cyan teeth that turn as they spin.

## v4.2.80
- Explosions are 1.5x larger with a 2-art-px gold shockwave ring that sits clear of the fireball.
- Shield badge: a navy plate with a light-blue shield, so it no longer merges into the blue gauge arc.
- Mite legs step 1px at a time and splitter pods sway and breathe instead of a jumpy orbit.
- The Juggernaut lane uses half as many cross-bars, dimmed, so units inside stay legible.

## v4.2.79
- Enemy tooltip scores every slot by how much unit area it would cover (plus distance) and takes the best, so it stays near the hovered unit on open floor.
- Shielded elites drop the blue corner marks while the shield gauge arc frames them; the shield badge glyph is a solid shield with a white shine.
- Explosion embers are 2px clusters on an orange-to-red ramp with a hot centre, not faint red specks.
- Grunt claws get an inward-hooked tip and a shorter inner prong; mites squash in one pose family without popping.

## v4.2.78
- Grunt pincers rebuilt from 2px-wide blocks, so side facings no longer break into 1px hairs mid-stride.
- Phasers are neutral steel with violet lights; royal blue is reserved for shields.
- The tower core no longer free-rotates (rotation broke it into checker noise).
- When no clear spot exists, the enemy tooltip turns see-through instead of hiding a unit.

## v4.2.77
- Explosions: the fireball opens into a hot ring around a white core with a thin shockwave, then breaks into scattered embers (no flat red clumps).
- Damage numbers stay centred over the unit they belong to while it moves.
- Enemy tooltip avoids every unit's full drawn footprint and tries farther spots before covering anything.
- The overdrive ring hides during the Juggernaut's charge instead of dimming to an olive arc.
- Mites stretch 1px and squash 3px as they walk; the shield badge is a solid shield with a white crest.

## v4.2.76

**Seventy-fifth independent review pass** (scored v4.2.75 at 79/100). Fixes:
- The tower loses its dim damaged-hull arc, which read as an off-centre artifact. The top bar shows hull.
- Elite badges keep a wider margin from neighbouring units, so they never sit beside a same-coloured unit.
- The target reticle uses 1-art-px corners just outside the sprite, so it never hides small units.
- Runners wear an indigo-grey hull with green lights, apart from the acid-green splitters.
- Mites squash 2 px as their legs push.

## v4.2.75

**Seventy-fourth independent review pass** (scored v4.2.74 at 81/100). Fixes:
- Elite badges are compact: 5x5 glyphs on a smaller diamond plate, so five badges no longer clutter a scene.
- The Juggernaut's charge lane gets an outlined end cap where it stops.
- The boss warning plate slides along its rule to the clearest span instead of printing text over a unit.
- Gunners wear an orange hull, clearly hostile and apart from the tower's steel.

## v4.2.74

**Seventy-third independent review pass** (scored v4.2.73 at 80.3/100). Fixes:
- Elite badges sit out along the diagonal past the corner L mark, so all four marks stay visible. The tether is 3 art px in a darker shade of the affix colour so it reads against the floor.
- The boss warning plate turns see-through while a unit is under it.
- Gunners get a hostile red keel, so they never read as a friendly turret.

## v4.2.73

**Seventy-second independent review pass** (scored v4.2.72 at 75/100). Fixes:
- The charge lane's edges are continuous again, with a dark outline, and drawn on the layer under the sprites. The lane reads as one shape and units sit on top of it, which settles both earlier review requests.
- Badge tethers are 2 art px, visible at 1x.
- The supply-cache frame is an octagon, so diamonds mean "elite" only.
- Bomber wings beat deeper (4 px), and the bulwark's travelling glint is brighter.

## v4.2.72

**Seventy-first independent review pass** (scored v4.2.71 at 77.5/100). Fixes:
- Each elite badge touches its owner's corner and is tied to the hull by a 1-art-px tether in the affix colour, so ownership is clear in a crowd.
- During a boss wind-up, badges of units inside the charge lane wait; their corner marks stay.
- The split affix is salmon, apart from the gold supply-cache diamond.
- Deeper animation poses: the grunt lurches up to 2 px, bulwark plates slide 2 px, and the runner banks with a 4 px wing swing.
- Grunts get brighter mid-tones and highlights for value contrast at 1x.

## v4.2.71

**Seventieth independent review pass** (scored v4.2.70 at 80/100). Fixes:
- Elite pips are L-shaped corner marks in the affix colour, opening toward the unit. Square dots read as stray bolts.
- The hit flash is shorter, with a longer cooldown, so units never sit grey and colourless.
- The charge lane's cross-bars are solid 2 art px red at a tighter spacing, so the march reads.

## v4.2.70

**Sixty-ninth independent review pass** (scored v4.2.69 at 76/100). Fixes:
- The charge lane's edges are drawn in short segments that break wherever a unit sits on them.
- Overdrive is cyan-white (power ring, shock ring, sparks, callout). Yellow already means cache, coins and fast elites.
- Grunts use a deeper crimson hull, apart from the magenta mites.
- Damage numbers nudge at most once, so they stay close to their target.

## v4.2.69

**Sixty-eighth independent review pass** (scored v4.2.68 at 73.5/100). Fixes:
- Bulwark cores and armour lights are steel-blue instead of violet, so the many bulwarks no longer flood the arena with the strike colour.
- Enemy tooltips use a neutral frame instead of the unit's colour.

## v4.2.68

**Sixty-seventh independent review pass** (scored v4.2.67 at 80.3/100). Fixes:
- The orbital-strike ring and aim brackets are a clear violet, so the aim cursor no longer reads as an empty white selection box.
- Bulwarks wear an indigo-grey hull, leaving saturated violet for strikes and the UI.
- An elite's top pips sit clear of its health-bar row.

## v4.2.67

**Sixty-sixth independent review pass** (scored v4.2.66 at 80.3/100). Fixes:
- Orbital blades are 11x11 saw rings: a steel ring with off-set cyan teeth and a white hub. They read as spinning blades at native size, not as a "+".
- The floor vignette uses only the sparse dither levels, so no mesh shows in the corners.
- The gunner's hull dips 1 px on its firing frame, and its side pods flare orange on recoil, so the whole body reacts, not just the barrel.

## v4.2.66

**Fixes for the open review notes** (v4.2.64 scored 80.3/100):
- The orbital-strike ring and aim brackets are pale violet-white, apart from the magenta mites.
- Orbital blades are larger 11x11 shurikens with a light core.
- The floor vignette is a smooth 4x4 Bayer falloff, so it reads as fading light instead of a grating texture.
- Gunners get two more frames: a 2 px barrel recoil with a muzzle flash right after each shot, then a settle frame.

## v4.2.65

**Sixty-fifth independent review pass** (scored v4.2.64 at 80.3/100). Fixes:
- Shielded elites place their badge outside the shield gauge arc instead of on it.

## v4.2.64

**Sixty-fourth independent review pass** (scored v4.2.63 at 81/100). Fixes:
- Elite pips and badges are placed from the sprite's tight footprint, not the padded separation radius, so they hug their unit instead of floating loose.

## v4.2.63

**Sixty-third independent review pass** (scored v4.2.62 at 80.3/100). Fixes:
- Damage numbers are centred above the hull bar, so they never land on a corner badge.
- An elite's footprint in the separation pass includes its pips and shield arc, so neighbours keep clear of its marks.

## v4.2.62

**Sixty-second independent review pass** (scored v4.2.61 at 80.3/100). Fixes:
- Damage numbers spawn up-left of their target, away from the badge's usual top-right corner.
- The charge lane's cross-bars stop where a unit sits, and the lane ends a ring-width short of the tower.
- The incoming-strike ring is hot pink-white, apart from the magenta mites.
- Supply caches are obstacles in the separation pass, so units slide off the gold frame.
- Splitter pods get one near-white hot specular pixel each.

## v4.2.61

**Sixty-first independent review pass** (scored v4.2.60 at 78.8/100). Fixes:
- The charge lane has no fill: red cross-bars march toward the hull between its white edges, so units inside keep their rims and silhouettes.
- The floor vignette is a graded ordered-dither falloff (full, 75%, 50%, 25%) instead of a hard checker band.
- Splitter pods get a hard top-left specular cluster and a darker bottom-right core.

## v4.2.60

**Sixtieth independent review pass** (scored v4.2.59 at 80.3/100). Fixes:
- The floor drops its sparse teal circuit dashes, which read as stray specks.
- Cooled debris is culled sooner, so no lone grey pixels linger.
- Supply caches are gold (frame, label and crate light). Green now means health.
- Elite badges are clamped inside the arena.

## v4.2.59

**Fifty-ninth independent review pass** (scored v4.2.58 at 81.1/100, tying the best). Fixes:
- The charge lane's edges are always visible, pale pink flashing to white, and the fill is lighter so units and hit sparks inside stay readable.
- The shield affix is royal blue, a hue no other signal uses, and the shield gauge gets a dark under-stroke.
- Gunners are one shade brighter on the dark floor.
- Fading particles are culled before they linger as lone specks.

## v4.2.58

**Fifty-eighth independent review pass** (scored v4.2.57 at 80/100). Fixes:
- Fixed elite corner pips being hidden under square hulls: they now draw in the late badge pass, just outside the sprite's corners, with a dark rim.
- Frost pips are plain cyan with no white centre, so they no longer read as stray specks.
- The charge-lane fill is lighter, so units inside it keep their contrast.

## v4.2.57

**Fifty-seventh independent review pass** (scored v4.2.56 at 80/100). Fixes:
- Turned facings no longer carry rotated highlight marks. Rim pixels painted for the top-left light were ending up on the wrong side.
- The elite shield gauge is centred on the hull and sweeps symmetrically from the top. Elite pips get a dark rim so they read as marks, not specks.
- Callouts wait while a unit is underneath instead of covering it.

## v4.2.56

**Fifty-sixth independent review pass** (scored v4.2.55 at 80.3/100). Fixes:
- Title-screen stars start on even pixels, exactly on the 2px grid.
- The shield glyph has a flat top, straight sides and a V point. The rounded blob read as a keyhole.
- Badge corners sit clear of the unit's health bar and the target reticle.
- The Juggernaut's charge lane stops short of the tower's hull and blades.

## v4.2.55

**Fifty-fifth independent review pass** (scored v4.2.54 at 78.3/100). Fixes:
- Elite pips hug the hull's corners, framing the unit instead of floating like stray shots.
- The charge lane is a saturated warning red, not a muddy wine.
- Title-screen stars are 2x2 on the 2px grid.
- Splitters and runners use a saturated acid-green hull instead of washed-out sage.

## v4.2.54

**Fifty-fourth independent review pass** (scored v4.2.53 at 78.3/100). Fixes:
- Elite badges try all four corners and take the first clear of other units and supply caches, so a badge never hides a unit or a crate.
- The bolt glyph is a proper lightning bolt with a diagonal break and a point. It read as an "S".
- The supply-cache frame is 2 art px thick so it survives combat noise.
- The Juggernaut's charge lane is a warning-red wash under the units instead of a lavender band that read as a selection highlight.

## v4.2.53

**Fifty-third independent review pass** (scored v4.2.52 at 77/100). Fixes:
- Callouts keep full colour when a unit is under them; they were dimming to khaki.
- Enemy health bars use stepped, saturated colours (green, amber, red). The smooth blend landed on muddy olive and grey that read as "disabled".
- The shield affix is a saturated ice-blue, apart from the white reticle and spawn pips.

## v4.2.52

**Fifty-second independent review pass** (scored v4.2.51 at 80.3/100). Fixes:
- The incoming-strike ring stays at full brightness during boss charges. A lethal telegraph should never be the dimmest thing on screen.
- The regen badge shows a heart. A cross on green matched the supply cache.
- Shield elites use crisp ice-blue white, and their gauge is a solid 2 art px arc. Pale grey read as a disabled state.

## v4.2.51

**Fifty-first independent review pass** (scored v4.2.50 at 80.3/100). Fixes:
- Elite pips sit outside the shield arc, and the arc is a step dimmer, so a shielded elite's pips read as a set. The badge moves further out.
- Bosses draw above ground units, so nothing hides a boss's hull.
- The draft screen loses its hazard stripe, which stopped abruptly at the panel edge.
- The incoming-strike ring is a constant bright magenta.

## v4.2.50

**Fiftieth independent review pass** (scored v4.2.49 at 78.3/100). Fixes:
- The regen, shield and split glyphs are bold dark strokes on a larger diamond plate. Filled glyphs left the badges looking hollow.
- Badges draw above the target reticle and flip to the owner's top-left when a neighbour occupies the top-right.
- Shielded elites keep their diagonal pips alongside the shield gauge.

## v4.2.49

**Forty-ninth independent review pass** (scored v4.2.48 at 79.3/100). Fixes:
- Elite badges are drawn in their own pass after every sprite, so a neighbour never covers them. They always sit at the unit's top-right.
- The fast affix glyph is a bold lightning bolt instead of diagonal hatching that read as a striped ticket.

## v4.2.48

**Forty-eighth independent review pass** (scored v4.2.47 at 79.3/100). Fixes:
- Elite badges are diamond plates in the affix colour with a dark rim. The square plate read as a chat icon.
- Bosses join the separation pass: they hold their line and small units slide off them, so nothing sits on the Juggernaut.
- Contact shadows are softer (30%), so big hovering clusters no longer cast a hole-like blob.

## v4.2.47

**Forty-seventh independent review pass** (scored v4.2.46 at 78/100). Fixes:
- Pre-shaded facings: every enemy and boss that turns is rendered separately for each quarter-turn, with its geometry rotated before shading. The light stays top-left on every facing instead of turning with the sprite (300 new frames).
- Elite badges are an affix-coloured plate with a dark rim and a dark glyph. The white plate read as a speech bubble.

## v4.2.46

**Forty-sixth independent review pass** (scored v4.2.45 at 81.1/100, tying the best). Fixes:
- Unit separation uses each sprite's drawn footprint, so big hulls like bulwarks no longer stack into one mass.
- Tooltip placement tries the right-hand side first, and when no spot is fully clear it still never lands on the hovered unit.

## v4.2.45

**Forty-fifth independent review pass** (scored v4.2.44 at 80/100). Fixes:
- The tooltip's avoidance box uses each sprite's real width plus its badge, so it never covers a big elite's marks.
- Elite marks are four diagonal 2x2 pips in the affix colour, a shape no other overlay uses. Short arcs echoed the overdrive arcs.
- The Juggernaut's charge lane is a band as wide as the boss: a faint fill always, with bright edges that flash. The wind-up ring sits just outside its silhouette.
- Small units keep a full rim-width apart.

## v4.2.44

**Forty-fourth independent review pass** (scored v4.2.43 at 75/100). Fixes:
- Fixed elite affix badges being hidden under large sprites (the bulwark covered its own badge). Badges now anchor outside each sprite's real footprint.
- The CACHE label moves under its crate when a unit is above it.
- The separation push covers rims and marks.
- The cash counter flashes white instead of growing, so it stays on the font grid and inside its widget.
- Phaser blinks throw sparks instead of a hollow ring that looked like a marker.

## v4.2.43

**Forty-third independent review pass** (scored v4.2.42 at 80.3/100). Fixes:
- Overlapping small enemies get a soft push apart, so packs stay readable. The balance bot is unchanged.
- The boss warning no longer lingers under modals such as the run report.
- Enemy tooltips show shield values for shielded units.
- The incoming-strike ring is 2 art px thick. Damage-number plates are firmer.

## v4.2.42

**Forty-second independent review pass** (scored v4.2.41 at 79.5/100). Fixes:
- When the boss enters at the top, the warning pins to the arena's bottom edge, clear of the lanes.
- Callouts drop their backing plate while a unit is underneath, so the unit stays visible.
- The tooltip's avoidance box includes the hovered elite's arcs and badge.
- The dithered light pool around the tower is gone; it read as a screen-door mesh at 2x. The edge vignette stays.
- Orbital blades have a brighter steel body.

## v4.2.41

**Forty-first independent review pass** (scored v4.2.40 at 77.5/100). Fixes:
- The boss warning is a 2 px rule across the arena with a compact text plate. No band hides the lane.
- The shield affix is pale silver instead of blue, outside the cyan family of range dots and blades.
- The Juggernaut's wind-up ring stays tight around the boss. The flashing lane is the main telegraph.
- Enemy tooltips also steer clear of other nearby units, trying seven placements before settling.

## v4.2.40

**Fortieth independent review pass** (scored v4.2.39 at 78.3/100). Fixes:
- The boss warning is one slim 40 px line (title plus hint) with hazard ticks only on its edges.
- Elite bracket arcs are 2 art px thick, and affix badges sit on a dark plate so they never read as debris.
- The bulwark and gunner core pulse is much stronger.
- Damage numbers spawn up and to the side, clear of the reticle corners.

## v4.2.39

**Thirty-ninth independent review pass** (scored v4.2.38 at 80.3/100). Fixes:
- One live hit ring per spot, so crits and ricochets no longer stack rings over their target.
- The Juggernaut's charge lane is a solid flashing band, the only solid overlay, so it never blends into the dotted ones. The range edge also hides during an incoming strike.
- Bombers wear an amber hull, apart from crimson grunts. Kill sparks burn orange-white.
- The bulwark's corner plates slide 1 px open and shut. The mite's body squashes as its legs push.
- Orbital blades get a longer cyan leading edge.

## v4.2.38

**Thirty-eighth independent review pass** (scored v4.2.37 at 80.3/100). Fixes:
- The boss warning banner drops to the bottom of the arena while the boss enters through the top, so its arrival is never hidden.
- The bulwark and the mite get 8-frame cycles: tread links scroll and armour lights chase over 8 steps, and the mite walks with alternating tripods over a 2 px stride.
- Splitters and runners use a sickly olive hull, away from the tower's steel and teal.
- The target reticle is white with a red inner tick, so it stays visible against red-cored grunts.

## v4.2.37

**Thirty-seventh independent review pass** (scored v4.2.36 at 75.3/100). Fixes:
- Grid fix: every heading that used the 8px pixel font at 24px (3 screen px per font pixel, off the 2px grid) now renders at 32px (4x). This covers banners, callouts and menu titles.
- The enemy tooltip's origin snaps to the 2px grid, so its text lines up with the arena pixels underneath.
- Grunts, bombers' kin and mites use a cleaner magenta-red hull ramp instead of muddy mauve.

## v4.2.36

**Thirty-sixth independent review pass** (scored v4.2.35 at 79.5/100). Fixes:
- The floor has depth: a dithered dark vignette on the outer plates and a faint light pool around the tower, baked in palette steps on the art grid.
- Orbital blades have a steel hub instead of a white one. The bright centre read as a "+".
- Damage plates are lighter and nudge off neighbouring units.
- Explosions end on the hard flash frames. The two soft smoke frames read as mud.

## v4.2.35

**Thirty-fifth independent review pass** (scored v4.2.34 at 71.8/100). Fixes:
- Orbital blades are solid 9x9 shurikens with 2 px arms, a white hub, cyan tips and a dark rim.
- Splitters are teal pods with red slit eyes, apart from the mauve grunts they often overlap.
- The supply-cache marker is always a diamond that pulses in size. It no longer rotates through square and bracket shapes.
- Scorch marks are sparse rings of ash pixels instead of dark discs that read as holes in the floor.
- Mite legs are 2 px thick, so their stride no longer flickers as noise.

## v4.2.34

**Thirty-fourth independent review pass** (scored v4.2.33 at 80.5/100). Fixes:
- The splitter has a hostile rust hull with red slit eyes. A pale body with red crosses read as a health pickup.
- The supply cache's diamond outline draws under units.
- The boss banner fill is fainter, so units in the strip under it stay readable.
- The range edge is evenly spaced single art pixels at fixed angular steps, with no uneven dashes that look like debris.

## v4.2.33

**Thirty-third independent review pass** (scored v4.2.32 at 78/100). Fixes:
- Splitter cores are hostile red. With cyan cores, the steel pods read as the tower's own hardware.
- Debris pieces are capped at 1-2 art px, so kills no longer look like static.
- The tower's damaged-hull arc is quieter than the threats around it.
- Enemy tooltips are fully opaque, so nothing ghosts through them.

## v4.2.32

**Thirty-second independent review pass** (scored v4.2.31 at 81/100, tying the best). Fixes:
- Every enemy gets a 1-art-pixel dark rim, so units overlapping in a pack stay separate shapes.
- The runner's bank swings 3 px, so it reads at native scale.
- The title grid drops the rows that bunched into moire at the horizon.

## v4.2.31

**Polish from the thirty-first review** (scored v4.2.30 at 78.3/100). Fixes:
- Damage numbers sit on a dark backing plate, so they never merge with crates or effect rings.
- Runners bank: one wing lifts while the other dips, then they swap.
- Grunts and mites get a bright top-left rim pixel.
- The orbital-strike ring dims while a boss charge winds up.
- Fixed a damaged boss's name label being drawn into the half-resolution world buffer, which made it twice the size and placed it away from the boss. The banner and tooltip already name the boss.

## v4.2.30

**Thirtieth independent review pass** (scored v4.2.29 at 78.3/100). Fixes:
- No more "ELITE DOWN" popup. It collided with damage numbers in the hottest spot, and the burst and pay-out already say it.
- Orbital blades have a steel body with cyan hook tips, so they no longer join the white and cyan "stars".
- Splitter cores are cyan, and supply caches are supply green, moving both off the warm band that belongs to bombers and explosions.
- Effect rings vanish before they fade into ghostly grey circles.

## v4.2.29

**Twenty-ninth independent review pass** (scored v4.2.28 at 79.5/100). Fixes:
- Enemy tooltips keep clear of the tower as well as the hovered unit.
- Overdrive has its own hot yellow-white: the power ring, shock ring, sparks and callout. Orange belongs to bombers and the cache.
- Orbital blades are bigger 9x9 pinwheels with thick hubs and hooked cyan tips.
- All debris (sparks and hull chips) glows orange, then cools to single grey art pixels. Pink or red clumps no longer pass for mites.
- The phaser keeps one core shape while its arms spin. Mites stride with alternating 2 px leg pairs.

## v4.2.28

**Twenty-eighth independent review pass** (scored v4.2.27 at 81.1/100). Fixes:
- The boss charge telegraph pulses white and hot red, a pair no buff uses. Overdrive arcs dim while a charge winds up.
- Kill sparks burn orange, then cool to grey ash, so warm specks never pass for small enemies.
- Orbital blades are hooked pinwheels with cyan tips and a smear pixel trailing on the orbit, so they read as spinning blades and not "+" marks.
- The splitter and phaser spins get in-between frames: 8 frames each (15 degrees and 11.25 degrees per frame, still seamless loops).

## v4.2.27

**Twenty-seventh independent review pass** (scored v4.2.26 at 73.8/100). Fixes:
- The target reticle hugs the target's hitbox, so it frames one unit and never a whole pack.
- Bosses have one aura ring instead of three stacked rings.
- The range edge hides while a boss charge winds up, leaving the field to the telegraph.
- Overdrive ring segments are 2 art px thick, matching the sprite outlines.
- The strike-aim cursor hides while you hover an enemy, so it can't be mistaken for an elite mark.

## v4.2.26

**Twenty-sixth independent review pass** (scored v4.2.25 at 76/100). Fixes:
- Orbital blades are 7x7 pixel shurikens that turn in 90-degree steps on the art grid. Drawn arcs came out as blobs and needles.
- The Juggernaut's wind-up ring is orange-white, so red stays for enemies and the target reticle.
- The strike-aim cursor is four pale-magenta L brackets, a shape no other marker uses.

## v4.2.25

**Twenty-fifth independent review pass** (scored v4.2.24 at 77.5/100). Fixes:
- The per-unit crown pips on elites are removed. In packs those coloured triplets read as confetti.
- Orbital blades are pale-ice crescents with a thick leading edge and a darker tail. Bright cyan now means only the tower and its shots.

## v4.2.24

**Twenty-fourth independent review pass** (scored v4.2.23 at 78.3/100). Fixes:
- In an elite pack, only the first elite draws brackets, shield gauge and badge, unless another member is the current target.
- Orbital strikes use magenta (impact ring) and white (aim ticks), so cyan belongs to the tower. The range edge drops to a low teal.
- Orbital blades are crescent arcs along the orbit with a white leading edge, so they no longer look like pointers.
- The next-goal line hides when a unit is near it, like the other arena widgets.

## v4.2.23

**Twenty-third independent review pass** (scored v4.2.22 at 74/100). Fixes:
- Sparks, shards and effect rings draw on the sprite layer under living units, so overdrive and kill effects never bury a pack.
- Orbital blades are solid with a white core, no trail line. The hollow arrowheads looked like mouse cursors.
- Arena HUD widgets hide with a wider margin around units near their edges.

## v4.2.22

**Twenty-second independent review pass** (scored v4.2.21 at 77.5/100). Fixes:
- The range edge is a ring of regular 3-pixel dashes, so it no longer blends into background dust.
- All explosion frames draw on the sprite layer under living units, the flash frame included.
- The segmented power ring only appears in overdrive. At rest it read as a second hull gauge.

## v4.2.21

**Twenty-first independent review pass** (scored v4.2.20 at 81/100, the best so far). Fixes:
- The tower's hull arc only appears once it is damaged, and the range edge uses sparser dots, so the tower reads as an object instead of a ring diagram.
- Kill bursts draw under living units.
- Bosses face 4 ways too, which keeps the Juggernaut's hand-built planes crisp. Its charge dash still points along its true line.
- Elite brackets are shared across wider clusters.
- Grunt pincers reach further and its exhaust flame cycles in length.

## v4.2.20

**Twentieth independent review pass** (scored v4.2.19 at 72.6/100). Fixes:
- Small enemies face 4 ways (90-degree steps), so their sprites are never resampled and every pixel cluster stays intact. Bosses keep 8 facings.
- The range edge uses a mid-teal palette step, leaving bright cyan for interactive markers.
- Damage numbers spawn above the target reticle instead of on the target.
- The bulwark's core glow spills onto its socket rim.
- The Juggernaut gains bright tread links, hull seams and rivets.

## v4.2.19

**Nineteenth independent review pass** (scored v4.2.18 at 73.8/100). Fixes:
- Crit numbers stay at the 2x font size and stand out by colour. The 3x size was off the pixel grid.
- The boss warning banner is see-through, so the boss stays visible as it enters. The charge wind-up ring uses bright red 2-art-px dots.
- Arena HUD widgets also hide while you hover an enemy under them, so tooltips never half-cover a widget.
- The bulwark gets lit upper and left bevels and deep lower and right bevels. Splitter pods get a top-left specular rim and breathe in and out on their own phases as they orbit.

## v4.2.18

**Longer animation cycles for the lead enemies.**
- Grunts, runners and bombers have 6-frame cycles instead of 4.
- Grunt pincers reach open and snap shut while the hull lurches 1 px.
- Runner wings flare and fold.
- The bomber's fuse spark runs the full spine as its wings flex.
- Engine flames follow longer length cycles.

## v4.2.17

**Eighteenth independent review pass** (scored v4.2.16 at 73.1/100). Fixes:
- Enemy facings snap to 8 directions (45-degree RotSprite steps). Arbitrary angles were shredding pixel clusters. Runners weave sideways instead of rotating.
- Spawn markers are white converging pips, so they no longer copy the cyan strike-aim cursor.
- Radar blips are removed: they lingered as empty rings around blinking phasers.
- Affix badges sit at a fixed offset just off each unit's top-right corner.
- The shield gauge is capped at about 200 degrees, leaving a wide gap.
- Kill sparks stay bright longer before cooling.

## v4.2.16

**Seventeenth independent review pass** (scored v4.2.15 at 72.7/100). Fixes:
- Large Text is now the default, so every small label renders in the 2x pixel font. Existing saves switch over once, and the toggle stays in Settings for anyone who prefers the compact 1x labels.
- Phaser charge and enemy warp-in show four closing pixel ticks instead of hollow rings that looked like strike markers.
- Kill shards are filled art-pixel chips instead of hollow chevrons that looked like tiny enemies.
- The elite shield gauge is capped at 240 degrees with a clear gap.
- Enemy tooltips move to a free corner so they never cover the unit they describe.

## v4.2.15

**Sixteenth independent review pass** (scored v4.2.14 at 75/100). Fixes:
- The incoming-strike telegraph has a dotted impact edge, a shrinking inner ring and a white centre cross, so it reads as an impact and not an empty target.
- The elite shield gauge is an open arc (at most 270 degrees), so it never closes into a target-like circle.
- Overdrive activation fires one shock ring and fewer sparks, instead of three stacked rings around the tower.
- Supply caches draw under enemies, so a crate never hides a unit.
- Hub module cards and draft cards use 2x text for headers, stat rows, notes and rarity/tag labels.

## v4.2.14

**Fifteenth independent review pass** (scored v4.2.13 at about 76/100, the best so far). Fixes:
- Overdrive recolours the tower's power ring orange instead of adding three more arcs around the tower.
- The Juggernaut's charge lane is white, so it never blends into red kill debris.
- The strike aiming cursor is four corner ticks without a ring, so it no longer reads as an empty target.
- A shielded elite's shield gauge replaces its brackets. Same-affix clusters share one badge.
- Enemy tooltip body text uses the 2x pixel font (Tiny5 16). The run report's overclock list uses the same caps font as its stats.
- Callouts wait while the boss warning is on screen, then show one at a time.

## v4.2.13

**Fourteenth independent review pass** (scored v4.2.12 at 71.1/100). Fixes:
- Bulwark frames are rebuilt: the treads are fully exposed and their links scroll 1 px per frame, with a glint sweeping across the armour.
- The splitter's three pods orbit 30 degrees per frame (a seamless 120-degree loop) instead of the whole sprite being rotated at runtime.
- In dense elite packs, only one set of bracket arcs draws per cluster. Each unit keeps its own badge.
- The Juggernaut's charge wind-up is a tightening dotted ring instead of a thick solid arc across the arena.
- Arena labels use 2x type (the arena's pixel size): the next goal, the cache label and the boss hint. The run report's stats, damage sources, rewards and tip are also 2x.

## v4.2.12

**Thirteenth independent review pass** (scored v4.2.11 at 69.5/100). Fixes:
- The targeted unit drops its elite bracket arcs because the reticle already frames it. Only its affix badge stays.
- Phasers get a blue-violet hull, so purple no longer covers the bulwark, phasers and tower arcs at once.
- The draft modal dims the upgrade panel and top bar along with the arena.

## v4.2.11

**Twelfth independent review pass** (scored v4.2.10 at 72.6/100). Fixes:
- The grunt is redrawn as a crab drone: a pointed hull, a recessed core plate and two pincers that snap open and shut across its 4 frames. The noisy blob texture is gone.
- The bulwark's plum hull is 15-20% darker, so it no longer outshines the tower.
- The elite shield gauge sits on the bracket radius, and frost shows as four orbiting ice pips instead of a full ring, so elite packs stay readable.
- Zero-value popups are dropped. Combat texts hide behind the draft modal.
- Arena HUD widgets hide fully while a unit is under them instead of leaving faint ghosts.

## v4.2.10

**Eleventh independent review pass** (scored v4.2.9 at 73.8/100, the best so far). Fixes:
- Bombers, the big threat, get a hot orange hull. Mites get a bright magenta hull. The red family no longer covers three enemy types.
- Kill explosions are smaller (12 and 24 art px) and faster (0.05s frames), so a dying unit never reads as a burning live one.
- Secondary body text is brighter, for better contrast on navy panels.

## v4.2.9

**Tenth independent review pass** (scored v4.2.8 at 69/100). Fixes:
- Overdrive bolts are hot white-cyan instead of orange, so player fire never shares enemy reds.
- Warm sparks cool to ember brown instead of crimson.
- Small combat texts get a 1-art-pixel dark outline and stagger upward off each other, damage numbers included.
- Arena HUD widgets fade almost fully (12%) when a unit is under them.
- Mites are brighter (one ramp step on body, head and legs).

## v4.2.8

**Ninth independent review pass** (scored v4.2.7 at 72.6/100). Fixes:
- Elites are marked with two short bracket arcs instead of a full ring, so packs of elites don't tangle.
- Grunts, bombers and mites use a lighter crimson-mauve hull that stands apart from explosion oranges.
- The boss warning banner slides away after about 1.2 seconds instead of covering the top of the arena.
- One kill burst per spot: overlapping explosion puffs no longer stack into mush.
- HUD widgets fade further (28%) over units. Enemy tooltips open on the side away from the tower.

## v4.2.7

**Eighth independent review pass** (scored v4.2.6 at 71.8/100). Fixes:
- Damage numbers near each other merge into one rising total, so stacked hits no longer pile up as overlapping figures. Numbers never print over the tower.
- While the boss warning banner is up, only the newest announcement shows beside it.
- Flying cash orbs are smaller so they don't cover enemies.

## v4.2.6

**Seventh independent review pass** (scored v4.2.5 at 71/100). Fixes:
- Elite affix tags (">>", "+", "SH", "x2") are now 7x7 pixel badges: chevrons, cross, shield and split.
- The module dials in the bottom-left show quarter-scale module icons instead of two-letter codes. Module and fusion overclock chips show their module icon, with a fusion pip.
- Particle sparks are chunky art-pixel squares that cool from white through the colour to dark red, then dissolve through the dither band.
- Floating numbers are spaced by their real text width, so neighbouring hits never print as one string.
- While the boss warning banner is up, overclock chips and tutorial tips stay hidden.
- Bulwark and gunner cores pulse between two brightness values.

## v4.2.5

**Sixth independent review pass** (scored v4.2.4 at 68.8/100). Fixes:
- Enemy families have their own hull colours: rust for grunts, bombers and mites; plum for bulwarks and phasers; slate for runners and splitters. The palette gains three 5-step hull ramps.
- The hit flash is a short 60% flash with a cooldown, so units under constant fire no longer turn into white blobs.
- Bulwarks stay axis-aligned instead of rotating their square hull off the pixel grid.
- 27 overclocks get 11x11 pixel pictograms in place of letter initials, on draft cards and the in-run chips. Module overclocks and fusions show their module icons in the chips.
- The title's perspective grid uses solid palette steps, with stepped 2x2 rays.
- Small texts near announcements are hidden more widely.

## v4.2.4

**Fifth independent review pass** (scored v4.2.3 at 67/100). Fixes:
- The milestone toast now sits in the arena's top strip, never over upgrade buttons. It waits for the wave banner and fades with the arena HUD.
- The tutorial tip hides while an enemy tooltip is open. Tooltips flip above the cursor instead of landing on the bottom HUD.
- The range edge is a regular ring of pixel dots in the accent colour (it read as floor scratches before).
- Field-grid ripples show as single-pixel node sparks instead of a second line mesh.
- Enemy motion: tanks and splitters settle on their treads, runners bank, bombers bob and flash faster as their fuse nears the hull.
- Floating numbers nudge apart, cap at three per spot and never hide behind announcements.

## v4.2.3

**Fourth independent review pass**, focused on composition in busy moments.

### Readability
- **Arena HUD fades over units:** the Frame buttons, module dials, Overdrive and Strike
  gauges, Overclock chips and tutorial tips drop to 40% opacity whenever an enemy is
  underneath, so no unit is ever hidden behind the HUD.
- **Milestone toasts** moved into the right-hand panel and never cover the arena.
- **Announcements** sit in a tight band just under the warning strip, two at most.
- **Floor:** the radar sweep's diagonal streaks are gone, and leftover field-grid ghosts are
  suppressed.
- **Orbital Strike telegraph:** a theme-coloured ring with a short late beam instead of a
  glaring white ring and a full-height line.
- **Shield affix glyph:** now reads `SH` instead of the cryptic `[]`.

### Effects
- **Kill bursts** use fewer stray specks, so overlapping explosions no longer turn into
  confetti.

### Animation
- **Tank:** side armour plates breathe in and out, so its silhouette changes.
- **Runner:** stronger wing flex.
- **Bomber:** its core keeps one shape and pulses in value only.

## v4.2.2

**Third independent review pass.**

### Readability
- **Announcements** ("OVERDRIVE!", Overclock names) sit in a fixed band of slots under the
  wave banner, each on a solid backing strip, and are drawn above everything else. They never
  stack on the tower or on each other.
- **Milestone toasts** wait while you're reading an enemy tooltip.
- **Field grid:** it now appears only when impacts ripple it. At rest, the hex floor is the
  only line system.

### Effects
- **Explosions** have small white-hot cores and gold and orange falloff instead of flat white
  blobs. Only the flash frame feeds the glow.

### Animation
- **Bomber:** its core squashes and stretches, and a fuse spark runs down its spine.
- **Runner:** its wings shimmer in flight.
- **Tank:** brighter tread ticks, so the scrolling reads.

### UI
- **Run report:** stat labels are brighter.

## v4.2.1

**Second independent review pass.** The reviewer's score rose from 54.6 to 72/100. These are
the fixes for what it still found.

### Readability
- **Floating text:** callouts now draw above cash orbs and explosions, and pop out instead of
  fading through dark, muddy colours. Crit numbers are bigger.
- **Tooltips** stay clear of the milestone toast, and toasts pop in and out cleanly.
- **Enemy status rings** (elite, shield) draw *under* the sprites, so bodies stay readable in
  clusters.
- **Boss warning banner** is slimmer, sits at the arena's top edge and covers less of the field.
- **Floor:** the bevels are one step quieter.

### Art
- **Bomber:** its wings flex as it dives, and its exhaust flame pulses harder, so the
  animation is motion, not just colour.

### UI
- **Locked modules:** their icons are easier to see in the Command Hub.
- **Run report:** the Overclock list uses the larger pixel body font in two columns.

## v4.2.0

**Independent review pass.** A fresh reviewer that hadn't seen the art scored it 54.6/100 and
listed its flaws. This release fixes them.

### Art
- **Metal palette:** the ramp is now properly hue-shifted, with cool violet shadows and warm
  highlights.
- **Lighting:** stronger top-left directional shading, with two steps on large forms. The
  bosses no longer read as pillow-shaded.
- **Floor:** one value step darker, so every enemy hull clearly stands out from it.
- **Animations now move, not just pulse:**
  - phaser arms spin
  - splitter pods breathe outward
  - grunt pods flicker their exhaust
  - the tank's side treads scroll
  - the gunner's charge keeps one hue
- **Tower base:** brighter armour panels and a flat recessed turret socket.
- **Rotations:** the precomputed rotations get an orphan-pixel touch-up pass (the standard
  RotSprite cleanup).

### Effects and readability
- **Translucent effects** use a single clean 50% checkerboard instead of a speckled gradient.
- **Floating text:** repeats merge ("ELITE DOWN x3"), at most two announcements show at once,
  and they stack instead of overlapping.
- **Milestone toasts** moved to the bottom of the arena, away from the action. Tips wait while
  a toast is showing.
- **Field grid:** the Overdrive warp is calmer, and the resting grid is nearly invisible.
- **Title and hub:** no more smooth blur glow, and the title's perspective floor is snapped to
  the 2px grid.
- **Upgrade rows:** level labels are brighter.

## v4.1.4

### Art cleanup
- **Full grid inspection:** every enemy, boss and tower sprite was dumped as a pixel grid and
  inspected.
- **Edge outlines:** sprites now carry a 1px canvas pad, so shapes touching their edge (runner
  and bomber wingtips, tank sides) get a proper outline instead of a cut-off edge.
- **Tank:** the core housing has its clashing seam pixels hand-fixed.

## v4.1.3

### Art cleanup
- **Orphan-pixel cleanup** on every sprite: hull pixels left isolated by the shading passes now
  take their neighbours' value, the standard hand-cleanup rule from pixel-art critique.
- **Hand pixel fixes:** the generator supports hand-placed row overrides (`HAND` in
  `tools/pixelart.py`). The grunt, the most common enemy, has its lower-hull shading
  hand-cleaned into continuous bands.

## v4.1.2

### Animation
- **Gunners show anticipation tied to gameplay:** their barrel-charge frames follow the real
  shot timer, so the charge peaks just as they fire.
- **The Juggernaut** rears back two art pixels and shudders during its warning, then leaves a
  dithered smear trail while charging.

### Fixes
- **Large Text mode:** module-card footnotes no longer run off the card, and level tags no
  longer collide with long module names.

## v4.1.1

### Visual fixes
- Hovering units (grunt, gunner, phaser, Overlord, Warden) now bob one art pixel in time with
  their animation while their shadow stays put, so they read as floating instead of sliding.

## v4.1.0

**Animation & Type**: the follow-up to the pixel remake.

### New
- **4-frame animation cycles for every enemy and boss:**
  - Mites scuttle on a tripod gait.
  - Runners and bombers flicker their engine flames.
  - Grunt pods blink alternately.
  - Tank lights chase around the hull.
  - Gunners charge the barrel.
  - Splitter pods pulse in sequence.
  - The phaser crystal turns.
  - The Juggernaut scrolls its treads and flares its vents.
  - The Warden cycles its emitters.
  - The Overlord runs chase lights around its ring.

  Each frame is pre-rotated with RotSprite.
- **One pixel-grid type system:** body text now uses **Tiny5** (SIL OFL), a strict 5px pixel
  font with lowercase. It renders at 2x2 screen pixels per font pixel, exactly like the world
  art. Pixelify Sans, which isn't on a pixel grid, has been removed. Large Text mode uses
  Tiny5 too.
- **Selective outlines:** sprite rims on the lit top-left side use a lighter metal step
  instead of near-black, so forms read with more depth.

## v4.0.1

### Visual fixes
- **Palette lock:** the sprite and effects layers now pass through a palette-snap shader, so
  every arena pixel uses the 46-colour master palette. Only the posterized bloom bands add
  blended hues. Unique colours in a calm arena scene dropped from about 7,300 to about 80.
- **Slowed enemies:** they now show a frost ring with ice pips instead of an off-palette tint.
- **Floor:** the arena floor stays palette-pure; each tier's colour lives in the field grid.
- **Scanlines** are now off by default for a crisper image. You can still turn them on in
  Settings.

## v4.0.0

**The Pixel Remake**: every in-game asset redrawn on a true pixel grid. This is a visual
rework, so it's a major version.

Driven by the pixel-art research and audit in `docs/PIXEL_ART.md`. The art score went from
47 to about 85/100.

### Art
- **All sprites redrawn** at native resolution on an exact grid from one 46-colour,
  hue-shifted master palette:
  - all 11 enemies and bosses
  - the tower base, turret, core and armour plates
  - bolts, coins and supply caches
  - the arena floor
- Each sprite has top-left lighting, plane shading, neon accents with pixel halos,
  specular glints and 1px outlines. The generator is `tools/pixelart.py`.
- Every colour in the game is snapped to the same palette.

### Rendering
- **One pixel grid:** the arena renders into a half-resolution buffer and upscales exactly
  2x with nearest sampling. Every sprite, shape, particle and overlay snaps to it.
- **Crisp rotation:** sprites are pre-rotated into 32 angles with RotSprite instead of being
  resampled.
- **Pixel effects:**
  - ordered-dither transparency
  - low-resolution bloom posterized into hard bands
  - stepped particles

### Animation and feedback
- Two-frame idle pulses on every enemy; bombers blink fast.
- A 2-frame white hit flash.
- Six-frame pixel explosions on kills, with multi-burst boss deaths.
- Scorch decals with embers that fade in steps.

### Readability
- The tower is decluttered to a power ring and a hull arc. Tower Frames now recolour the
  turret's conduits instead of adding a ring.
- Enemies are lighter than the floor and pass a greyscale check.
- Mites are bigger than bolts.
- The field-grid ripple is calmer.

### Removed
- The previous pseudo-pixel sprite set, which had no consistent grid and thousands of
  colours per sprite.

## v3.7.0

### New
- **Wipe Save Data** in Settings: resets all progress (cores, workshop, modules, tiers,
  milestones, records and any run in progress) and returns to the title screen. You must
  hold the confirm button for 1.5 seconds, so it can't happen by accident. Your audio,
  display and control settings are kept.

## v3.6.0

**Controller Support**

### New
- **Gamepad support** for any controller with a standard layout (Xbox, PlayStation or similar):
  - The left stick or d-pad drives a cursor that works on every screen. Hold RT for precision.
  - **A** clicks.
  - **B** fires Overdrive.
  - **X** cycles tower Frames.
  - **Y** fires the Orbital Strike at the cursor, or rerolls during a draft.
  - **LB/RB** switch upgrade tabs.
  - **Start** opens the menu.
  - Moving the real mouse hands control straight back to it.
- The How to Play screen lists the controller buttons.

Note: the mapping uses Ebitengine's standard gamepad layout. It hasn't been tested on a
physical controller yet.

## v3.5.0

**Hardening & Arenas**

### New
- **Tier arenas**: each tier tints the arena floor and the reactive grid with its own colour,
  so climbing tiers looks as different as it plays.

### Stability
- New **soak test**: chaotic random runs on all six tiers (random buys, strikes, Frames,
  drafts, rerolls, caches, targeting modes) for 12 simulated minutes each. It checks for
  crashes, NaN/Inf values, stuck drafts, runaway entity counts and save/load round trips.
- New **corrupt save test**: junk or out-of-range save files always fall back safely instead
  of crashing.

## v3.4.0

**Tower Frames**: a signature mechanic built around the one-tower fantasy.

### New
- **Tower Frames**: reconfigure your tower mid-run (press `C` to cycle, or click a Frame
  button at the bottom-left).
  - **Siege**: x1.7 damage, x0.6 fire rate, +25% range. For bosses and gunners.
  - **Rapid**: x0.55 damage, x1.8 fire rate, -15% range. For swarms.
  - **Bulwark**: +25% armor, x2 regen, +3x thorns, slower fire, shorter range.
    For when bombers and rushes reach the hull.
  - **Balanced**: no modifiers.
  - Switching takes a 1.5s reconfigure, with fire rate halved during it, so timing a
    switch is a skill.
  - The turret tint and an orbiting ring show the active Frame. Hover a button for details.
- New Overclock: **Adaptive Frame** (each switch gives +30% damage for 4s).
- New milestone: **Shapeshifter** (switch Frames 50 times).
- **Live DPS readout** above the Frame buttons, so every upgrade's effect is visible.
- Frame cycling is rebindable in Settings > Controls.

## v3.3.0

**Daily Ops, Tooltips & Accessibility**

### New
- **Daily Ops**: every day has one fixed seed and two fixed protocols, so everyone gets
  the same waves and the same draft luck. It plays one tier below your best, pays +50% cores,
  and records your best wave for the day. Start it from the Command Hub.
- **Enemy tooltips**: hover any enemy to see its name, what it does, its elite affix and
  its remaining hull.
- **Menu music**: the title and hub now have their own calmer track. Menu, battle and boss
  music crossfade smoothly.
- **Colour-blind palette** setting: swaps the red/green signals for orange/blue.
- Elite affixes now have their own glyph (`>>` `+` `[]` `x2`), so they don't rely on colour.

### Fixed
- The breakpoint label showed "x1.2" instead of "x1.25".

### Tech
- Added a late-game benchmark: a full Tier 6 field (300 enemies, every module, piercing
  and chaining Overclocks) simulates in about 3µs per step, leaving huge headroom at 5x speed.

## v3.2.0

**Caches, Breakpoints & Large Text**

### New
- **Supply caches**: from wave 3, a cache sometimes drifts across the arena. Your tower
  ignores it, so click it before it escapes. Each cache gives one reward:
  - a cash windfall
  - +1 reroll
  - +50% Overdrive
  - Frenzy (+50% damage for 15s)
  - an instant Orbital Strike recharge

  A new milestone, *Scavenger*, is earned for collecting 25 caches.
- **Breakpoints**: every 25 levels of Damage, Health and Regeneration multiply that stat
  by 1.25. The upgrade row shows the next breakpoint, so pushing a stat to its next
  breakpoint is a real plan rather than always buying the cheapest upgrade.
- **Large Text** setting: swaps the smallest pixel labels for a taller, more legible font.

### Balance
- Tier curve smoothed (enemy HP x7 per tier, cores x2 per tier).
- A strong soft cap after wave 60 keeps endgame runs at about 25–30 minutes instead of
  stretching on forever.
- The balance bot now plays like a person: it collects about 70% of caches, aims Orbital
  Strikes at packs, and only moves up a tier once it reaches wave 30 on the current one.
  It reaches the ending at around run 13.

## v3.1.0

**Strike, Sound & Sprites**: the second pass from the v3.0.0 re-review.

### New
- **Orbital Strike**, an aimed active ability. Click anywhere in the arena (or press `S`
  at the cursor) to call down a blast that stuns regular enemies. It has a warning circle,
  a beam and an aiming reticle.
  - New workshop item: **Strike Uplink** (shorter cooldown, more damage).
  - Three new Overclocks:
    - **Cluster Strike**: extra impacts
    - **Rapid Uplink**: shorter cooldown
    - **Feedback Loop**: strikes charge Overdrive
- **Dedicated pixel art** for the Splitter, Bomber and Phaser, and for the Juggernaut and
  Warden bosses. They no longer reuse recoloured sprites. The Juggernaut turns its ram
  toward the hull when it charges.
- **Boss music**: a synthesized 140 BPM track crossfades in while a boss is on the field,
  then fades back out.
- **An ending**: reach wave 50 on Tier 6 for "The Bastion Endures", with credits.
  Endless play continues afterwards, and a new milestone pays 20,000 cores.
- **Key remapping**: Settings > Controls lets you rebind every action (Esc and F11 stay fixed).

### Changed
- **Fusions are now a build path.** A fusion is offered only after you draft a boost for
  one of its two modules, so working toward one is a real choice instead of a lucky draw.
- The next-goal line moved to the top-right of the arena. The Overdrive and Strike gauges
  share the bottom edge.
- The Records grid fits 25 milestones and 40 Overclocks.

## v3.0.0

**The Overclock Update** (rework)

A full design revamp, driven by a critical review of v2.6.0 (see `docs/REVIEW.md`).
The review found almost no decisions in a run, identical waves every run, a wall-then-cliff
difficulty curve and hour-long late runs. This update targets each of those.

### Decisions in every run
- **Overclock drafts**: after waves 3 and 6, then every 5th wave, pick 1 of 3 cards.
  - 37 Overclocks: offense, defense, economy, module boosts and **6 fusions**.
  - Fusions combine two equipped modules, e.g. Tesla Blades, Cryo Warheads, Prism Lance.
  - Cards come in common, rare and epic rarities and stack.
  - Rerolls are available. The first draft always offers an offensive card.
- **Overdrive** (`E` or the gauge): destroying enemies charges an active ability.
  It boosts fire rate and damage and makes bolts pierce.
- **Module loadout**: equip 2 to 5 modules instead of always running all of them.
  Extra slots are earned through milestones.

### Every run is different
- Waves are randomized per run, and themed waves appear: swarm, rush, armored, elite and phase storm.
- **New enemies**:
  - **Splitter** breaks into mites.
  - **Bomber** detonates on contact.
  - **Phaser** blinks forward.
- **Elites** with affixes: hasted, regenerating, shielded or splitting. They pay 4x cash.
- **Three bosses with telegraphed mechanics**:
  - **Overlord** summons swarms.
  - **Juggernaut** charges after a flashing warning lane.
  - **Warden** raises a damage barrier.
  - Each run shuffles the boss order.

### Goals and progression
- **Tiers add rules**: elites from wave 5, faster enemies, bigger waves, a boss every 5 waves,
  double elites. Tier multipliers and core payouts were rebalanced.
- **Protocols**: six optional handicaps for up to +180% cores.
- **24 milestones** with core rewards, module slots and a bonus reroll.
  A next-goal line on the HUD always shows what to aim for.
- **Records tab** with milestones and an Overclock codex.
- **Run report**: damage by source, Overclocks taken, what destroyed you, cash, a new-record
  marker and a concrete tip.
- New workshop items: Draft Uplink (rerolls), Signal Booster (rarity), Overdrive Coils,
  Wide Band (4-card drafts), Auto-Draft.

### Pacing and balance
- A wave ends early once the field is clear, so there is no more dead air.
- The difficulty curve was rebuilt so runs last about 3 to 25 minutes, without the old
  wall followed by a cliff (balance bot: first run about wave 7-11, then a new tier every 3-6 runs).
- Late-wave enemy damage now scales, so an over-built tower can no longer become immortal.
- Higher starting cash and a softer first wave.

### Feel, readability and accessibility
- Enemy shots now draw above the tower's own effects.
- Boss names appear over their health bars.
- New "Reduce Flashing" setting.
- Contextual tips on the first run replace the wall of text.
- The How to Play screen was rewritten.
- The boss wave no longer opens with the boss death sound.

### Saves
- v2 saves carry over: workshop and module levels are kept, and your owned modules are
  equipped automatically. An unfinished v2 run is discarded.

Every update is published as its own GitHub Release with a downloadable `NeonBastion.exe`:
https://github.com/Thor-Sharky/neon-bastion/releases

## v2.6.0
- Module cards in the Command Hub now list exactly what each module does: three stats per module (cooldown, damage, count, slow, shield size and so on), with the next upgrade's values shown in green beside the current ones. Locked modules preview what you get on unlock.
- A footnote on each card explains what the percentages mean (share of your tower's damage, or of your max hull for the shield).
- Module formulas now live in one place shared by the game and the cards, with tests that keep the numbers in sync.

## v2.5.0
Targeting system remastered.
- Target lock: the tower stays on one enemy until it dies or leaves range, instead of re-picking the nearest enemy every shot (it used to drop nearly dead enemies when another one walked closer).
- No overkill: every bolt in flight reserves its damage on its target. Once enough damage is on the way to kill an enemy, the tower moves to the next one instead of wasting shots. Multishot, Ricochet bounces and retargeting bolts follow the same rule.
- Targeting modes, switchable with the new TARGET bar in the upgrade panel or the T key: Closest, Weakest (finish enemies off), Strongest, Boss First (bosses, then gunners and tanks). The choice is saved.
- Lock-on reticle marks the tower's current target.
- Automated tests cover target lock, overkill prevention, damage reservation and every mode.

## v2.4.0
- Pixel-art interface to match the sprites: pixel fonts (Silkscreen for labels and numbers, Pixelify Sans for descriptions), panels and buttons with stepped pixel corners, hard edges and beveled highlight/shadow rows, and solid pixel corner studs.
- Text is snapped to whole pixels and to the font's 8px grid so it stays crisp.
- Fixed: the turret was firing out of its back. It now faces its target and fires alternately from its two front barrels.

## v2.3.0
- Switched to new pixel-art sprites for every enemy, the tower base, reactor core, turret, armor plates and credit coins, plus a pixel-art arena floor.
- The tower now fires pixel plasma bolts.
- Tower art scaled up to fit the landing pad; floor dimmed slightly so enemies stand out.

## v2.2.0
Art overhaul: real illustrated sprites instead of plain vector shapes.
- New hand-detailed top-down sprites (generated with ElevenLabs image models) for every enemy: scout drone, interceptor, bulwark tank, gunner, swarm mite and the Overlord boss. Enemies rotate to face the tower and cast drop shadows.
- The tower is now built from an armored hexagonal base, a glowing reactor core and a twin-barrel turret sprite; armor upgrades attach real armor plates around it.
- Illustrated sci-fi arena floor with a central landing pad under the tower; the reactive grid now sits subtly on top of it.
- Gold credit-chip coins fly into the cash counter; particles are now soft glowing light instead of flat dots.
- New typography: Orbitron for titles and big numbers, Rajdhani for all interface text (both SIL Open Font License).
- Title screen shows the actual tower art.
- Orbital Blades orbit further out to clear the bigger tower.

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
