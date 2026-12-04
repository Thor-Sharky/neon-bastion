package main

import (
	"image/color"
	"math"
	"math/rand"
)

// Overclocks are perks drafted during a run: pick 1 of 3 cards every few waves.
// They change how the tower behaves, not just its numbers, and several of them
// combine with equipped modules (module boosts and two-module fusions).

const (
	RarCommon = iota
	RarRare
	RarEpic
)

var rarNames = []string{"COMMON", "RARE", "EPIC"}
var rarCols = []color.RGBA{{140, 200, 255, 255}, {120, 255, 170, 255}, {255, 110, 230, 255}}

const (
	TagOff = iota
	TagDef
	TagEco
	TagMod
	TagFusion
)

var tagNames = []string{"OFFENSE", "DEFENSE", "ECONOMY", "MODULE", "FUSION"}

type PerkDef struct {
	ID     string
	Name   string
	Desc   string
	Rarity int
	Tag    int
	Max    int
	Req    []string // modules that must be equipped
}

var perkDefs = []PerkDef{
	// offense
	{"heavy", "Heavy Caliber", "+25% damage,\n-8% attack speed", RarCommon, TagOff, 5, nil},
	{"rapid", "Hair Trigger", "+15% attack speed", RarCommon, TagOff, 5, nil},
	{"pierce", "Piercing Rounds", "Bolts pass through\n+1 enemy (60% dmg)", RarRare, TagOff, 3, nil},
	{"focus", "Focused Fire", "Each hit on the same\ntarget +5% dmg (max 6)", RarCommon, TagOff, 3, nil},
	{"salvo", "Salvo Protocol", "Every 8th shot fires\n2 extra bolts", RarRare, TagOff, 3, nil},
	{"overflow", "Overflow", "Overkill damage jumps\nto the nearest enemy", RarRare, TagOff, 2, nil},
	{"volatile", "Volatile Kills", "Kills explode for 25%\nof their max hull", RarRare, TagOff, 3, nil},
	{"critarc", "Critical Mass", "Crits arc lightning\nto 2 nearby enemies", RarRare, TagOff, 2, nil},
	{"execute", "Executioner", "Bolts destroy enemies\nbelow 12% hull", RarEpic, TagOff, 2, nil},
	{"slayer", "Giant Slayer", "+35% damage to\nbosses and elites", RarCommon, TagOff, 4, nil},
	{"sniper", "Long Barrel", "+12% range, +20% dmg\nto distant enemies", RarCommon, TagOff, 3, nil},
	{"glass", "Glass Cannon", "+50% damage,\n-30% max hull", RarEpic, TagOff, 2, nil},
	// defense
	{"fortify", "Reinforced Hull", "+25% max hull\nand repair fully", RarCommon, TagDef, 5, nil},
	{"nanoforge", "Nanoforge", "+60% regeneration", RarCommon, TagDef, 5, nil},
	{"barrier", "Last Stand", "Below 30% hull: gain a\n50% barrier (each wave)", RarRare, TagDef, 1, nil},
	{"spikes", "Reactive Armor", "Attackers take 200%\ntower damage per hit", RarCommon, TagDef, 3, nil},
	{"siphon", "Siphon", "Kills repair 0.5%\nof max hull", RarRare, TagDef, 3, nil},
	{"permafrost", "Permafrost Field", "Enemies within 140px\nare slowed 25%", RarRare, TagDef, 2, nil},
	// economy
	{"bounty", "Bounty Hunter", "+20% kill cash", RarCommon, TagEco, 5, nil},
	{"compound", "Compound Interest", "+4% interest,\ninterest cap x2", RarCommon, TagEco, 3, nil},
	{"market", "Black Market", "Upgrades cost\n12% less", RarCommon, TagEco, 3, nil},
	{"harvest", "Core Harvest", "+25% cores\nfrom this run", RarRare, TagEco, 4, nil},
	{"jackpot", "Jackpot", "4% of kills pay\n10x cash", RarRare, TagEco, 2, nil},
	// orbital strike
	{"p_cluster", "Cluster Strike", "Orbital Strike hits\n+2 more times", RarRare, TagOff, 2, nil},
	{"p_strikecd", "Rapid Uplink", "Orbital Strike\ncooldown -2s", RarCommon, TagOff, 3, nil},
	{"p_strikeod", "Feedback Loop", "Each Strike impact\ncharges Overdrive 15%", RarRare, TagOff, 2, nil},
	{"p_adapt", "Adaptive Frame", "Switching Frame gives\n+30% damage for 4s", RarRare, TagOff, 1, nil},
	// module boosts
	{"m_orbit", "Blade Storm", "Orbital Blades: +2\nblades, +50% damage", RarRare, TagMod, 2, []string{"orbit"}},
	{"m_chain", "Overcharge", "Arc Discharge: +15%\nchance, +2 jumps", RarRare, TagMod, 2, []string{"chain"}},
	{"m_nova", "Shatter Frost", "Slowed enemies take\n+30% damage", RarRare, TagMod, 2, []string{"nova"}},
	{"m_missile", "Cluster Warheads", "Missiles burst into\n3 bomblets", RarRare, TagMod, 2, []string{"missile"}},
	{"m_shock", "Aftershock", "Shockwave strikes\na second time", RarRare, TagMod, 1, []string{"shock"}},
	{"m_shield", "Capacitor", "Aegis +50% and refills\nat each wave start", RarRare, TagMod, 2, []string{"shield"}},
	{"m_ray", "Twin Beams", "Death Ray fires a\nsecond, opposite beam", RarRare, TagMod, 1, []string{"ray"}},
	{"m_hole", "Event Horizon", "Singularity lasts +2s,\nthen detonates", RarRare, TagMod, 1, []string{"hole"}},
	// fusions: need two specific modules equipped
	{"f_tesla", "Tesla Blades", "Every blade hit arcs\nlightning to 2 enemies", RarEpic, TagFusion, 1, []string{"orbit", "chain"}},
	{"f_frost", "Frostbite Blades", "Blades slow 50% and\ndeal +100% to slowed", RarEpic, TagFusion, 1, []string{"orbit", "nova"}},
	{"f_cryo", "Cryo Warheads", "Missile blasts freeze\nand grow 50% wider", RarEpic, TagFusion, 1, []string{"missile", "nova"}},
	{"f_prism", "Prism Lance", "Death Ray splits into\n3 beams, +50% damage", RarEpic, TagFusion, 1, []string{"ray", "chain"}},
	{"f_gravity", "Gravity Well", "Shockwaves also open a\nsingularity on the pack", RarEpic, TagFusion, 1, []string{"shock", "hole"}},
	{"f_aegis", "Retribution", "When the shield breaks,\nfire a free shockwave", RarEpic, TagFusion, 1, []string{"shield", "shock"}},
}

var perkIndex = map[string]int{}

// fusion paths: a fusion appears only after drafting a boost for one of its modules
var fusionPaths = map[string][]string{
	"f_tesla":   {"m_orbit", "m_chain"},
	"f_frost":   {"m_orbit", "m_nova"},
	"f_cryo":    {"m_missile", "m_nova"},
	"f_prism":   {"m_ray", "m_chain"},
	"f_gravity": {"m_shock", "m_hole"},
	"f_aegis":   {"m_shield", "m_shock"},
}

func init() {
	for i, p := range perkDefs {
		perkIndex[p.ID] = i
	}
}

func perkDef(id string) PerkDef { return perkDefs[perkIndex[id]] }

func perkCol(id string) color.RGBA {
	d := perkDef(id)
	if d.Tag == TagFusion {
		return rarCols[RarEpic]
	}
	switch d.Tag {
	case TagOff:
		return colBad
	case TagDef:
		return colGood
	case TagEco:
		return colGold
	}
	if len(d.Req) > 0 {
		for _, m := range modDefs {
			if m.ID == d.Req[0] {
				return m.Col
			}
		}
	}
	return colAccent
}

// abbreviation for compact HUD chips
func perkAbbr(id string) string {
	d := perkDef(id)
	n := []rune(d.Name)
	out := []rune{n[0]}
	for i := 1; i < len(n); i++ {
		if n[i-1] == ' ' {
			out = append(out, n[i])
			break
		}
	}
	if len(out) == 1 && len(n) > 1 {
		out = append(out, n[1])
	}
	return string(out)
}

func (w *World) perk(id string) int      { return w.perks[id] }
func (w *World) perkF(id string) float64 { return float64(w.perks[id]) }

// draftAfter reports whether clearing wave n earns an Overclock draft.
func draftAfter(n int) bool {
	if n <= 0 {
		return false
	}
	switch n {
	case 3, 6:
		return true
	}
	return n%5 == 0
}

func (w *World) draftSize() int {
	if w.proto(PrBlind) {
		return 2
	}
	if w.meta.Has("w_choice") {
		return 4
	}
	return 3
}

func (w *World) perkEligible(d PerkDef) bool {
	if d.Max > 0 && w.perks[d.ID] >= d.Max {
		return false
	}
	for _, r := range d.Req {
		if w.modLv(r) == 0 {
			return false
		}
	}
	if path := fusionPaths[d.ID]; len(path) > 0 {
		for _, p := range path {
			if w.perks[p] > 0 {
				return true
			}
		}
		return false
	}
	return true
}

// rollDraft picks distinct cards weighted by rarity. Fusions you qualify for are
// boosted, and the very first draft always contains an offensive card.
func (w *World) rollDraft() []string {
	r := w.rng
	luck := 0.08 * float64(w.meta.W("w_luck"))
	wRar := []float64{1, 0.42 + luck, 0.14 + luck*0.6}
	var pool []string
	var wt []float64
	for _, d := range perkDefs {
		if !w.perkEligible(d) {
			continue
		}
		x := wRar[d.Rarity]
		switch d.Tag {
		case TagFusion:
			x *= 2.5
		case TagMod:
			x *= 1.4
		}
		pool = append(pool, d.ID)
		wt = append(wt, x)
	}
	n := w.draftSize()
	var out []string
	for len(out) < n && len(pool) > 0 {
		tot := 0.0
		for _, x := range wt {
			tot += x
		}
		k := r.Float64() * tot
		i := 0
		for ; i < len(wt)-1; i++ {
			k -= wt[i]
			if k <= 0 {
				break
			}
		}
		out = append(out, pool[i])
		pool = append(pool[:i], pool[i+1:]...)
		wt = append(wt[:i], wt[i+1:]...)
	}
	if w.draftsDone == 0 && len(out) > 0 {
		hasOff := false
		for _, id := range out {
			if perkDef(id).Tag == TagOff {
				hasOff = true
			}
		}
		if !hasOff {
			offs := []string{"heavy", "rapid", "focus", "sniper"}
			out[0] = offs[r.Intn(len(offs))]
		}
	}
	return out
}

func (w *World) openDraft() {
	w.draft = w.rollDraft()
	if len(w.draft) == 0 {
		return
	}
	w.drafting = true
	w.draftT = 0
	w.sfx(SfxWave)
}

func (w *World) reroll() bool {
	if !w.drafting || w.rerolls <= 0 {
		return false
	}
	nd := w.rollDraft()
	if len(nd) == 0 {
		return false
	}
	w.rerolls--
	w.draft = nd
	w.draftT = 0
	return true
}

// pick applies a drafted Overclock.
func (w *World) pick(i int) {
	if w.drafting && len(w.draft) == 0 {
		w.drafting = false // nothing left to offer
		return
	}
	if !w.drafting || i < 0 || i >= len(w.draft) {
		return
	}
	id := w.draft[i]
	oldMax := w.maxHP()
	w.perks[id]++
	w.perkLog = append(w.perkLog, id)
	w.drafting = false
	w.draft = nil
	w.draftsDone++
	w.meta.PerksTaken++
	if w.meta.Seen == nil {
		w.meta.Seen = map[string]bool{}
	}
	w.meta.Seen[id] = true
	if perkDef(id).Tag == TagFusion {
		if w.meta.Fusions == nil {
			w.meta.Fusions = map[string]bool{}
		}
		w.meta.Fusions[id] = true
	}
	switch id {
	case "fortify":
		w.hp = w.maxHP()
	case "glass":
		w.hp = math.Min(w.hp, w.maxHP())
	default:
		if nm := w.maxHP(); nm > oldMax {
			w.hp += nm - oldMax
		}
	}
	if id == "m_shield" {
		w.shield = w.maxShield()
	}
	w.addText(TowerPos.Add(Vec{0, -70}), perkDef(id).Name+"!", perkCol(id), true)
	w.burst(TowerPos, perkCol(id), 40, 260, 3)
	w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.6, Max: 0.6, Size: 160, Col: perkCol(id), Ring: true})
	w.sfx(SfxUpgrade)
}

// autoPick chooses the highest-rarity card (used by Auto-Draft and the balance bot).
func (w *World) autoPick() {
	best, bs := 0, -1.0
	for i, id := range w.draft {
		d := perkDef(id)
		s := float64(d.Rarity)*10 + float64(5-d.Tag)
		if d.Tag == TagEco && w.wave > 20 {
			s -= 6
		}
		if s > bs {
			bs, best = s, i
		}
	}
	w.pick(best)
}

// ---------- simple seeded helpers ----------

func shuffledBosses(r *rand.Rand) []int {
	p := r.Perm(NumBoss)
	return p
}
