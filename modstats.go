package main

import (
	"fmt"
	"math"
)

// Module formulas live here so the simulation and the Command Hub cards always agree.
// lv is the module level (1 = just unlocked).

func lvf(lv int) float64 { return float64(lv - 1) }

func orbitBlades(lv int) int       { return 2 + (lv-1)/4 }
func orbitDmg(lv int) float64      { return 0.6 * (1 + 0.15*lvf(lv)) }
func chainChance(lv int) float64   { return 0.1 + 0.02*lvf(lv) }
func chainJumps(lv int) int        { return 2 + lv/4 }
func chainDmg(lv int) float64      { return 0.6 * (1 + 0.1*lvf(lv)) }
func novaCD(lv int) float64        { return math.Max(5, 12-0.35*lvf(lv)) }
func novaSlow(lv int) float64      { return math.Min(0.8, 0.4+0.02*lvf(lv)) }
func novaDmg(lv int) float64       { return 1 + 0.2*lvf(lv) }
func missileCD(lv int) float64     { return math.Max(2.5, 7-0.22*lvf(lv)) }
func missileCount(lv int) int      { return 2 + (lv-1)/3 }
func missileDmg(lv int) float64    { return 1.6 * (1 + 0.2*lvf(lv)) }
func shockCD(lv int) float64       { return math.Max(7, 16-0.45*lvf(lv)) }
func shockDmg(lv int) float64      { return 3 * (1 + 0.25*lvf(lv)) }
func shieldFrac(lv int) float64    { return 0.2 + 0.03*lvf(lv) }
func rayCD(lv int) float64         { return math.Max(10, 22-0.6*lvf(lv)) }
func rayDPS(lv int) float64        { return 6 * (1 + 0.25*lvf(lv)) }
func holeCD(lv int) float64        { return math.Max(12, 26-0.7*lvf(lv)) }
func holeDPS(lv int) float64       { return 2.5 * (1 + 0.25*lvf(lv)) }

const (
	novaSlowDur  = 3.0
	shockKnock   = 90.0
	shieldDelay  = 4.0
	shieldRegen  = 0.12
	rayDur       = 3.0
	holeDur      = 4.0
	holeRadius   = 150.0
	missileSplah = 48.0
)

type ModStat struct {
	Label string
	Value string
}

func pct(v float64) string  { return fmt.Sprintf("%.0f%%", v*100) }
func secs(v float64) string { return fmt.Sprintf("%.1fs", v) }

// modStats describes exactly what a module does at level lv.
// Damage percentages are shares of the tower's current damage.
func modStats(id string, lv int) []ModStat {
	switch id {
	case "orbit":
		return []ModStat{{"Blades", fmt.Sprint(orbitBlades(lv))}, {"Blade damage", pct(orbitDmg(lv))}, {"Hits per enemy", "every 0.35s"}}
	case "chain":
		return []ModStat{{"Arc chance per hit", pct(chainChance(lv))}, {"Chain jumps", fmt.Sprint(chainJumps(lv))}, {"Arc dmg (of the hit)", pct(chainDmg(lv))}}
	case "nova":
		return []ModStat{{"Cooldown", secs(novaCD(lv))}, {fmt.Sprintf("Slow (%.0fs)", novaSlowDur), pct(novaSlow(lv))}, {"Pulse damage", pct(novaDmg(lv))}}
	case "missile":
		return []ModStat{{"Cooldown", secs(missileCD(lv))}, {"Missiles per volley", fmt.Sprint(missileCount(lv))}, {"Damage each", pct(missileDmg(lv))}}
	case "shock":
		return []ModStat{{"Cooldown", secs(shockCD(lv))}, {"Blast damage", pct(shockDmg(lv))}, {"Knockback", fmt.Sprintf("%.0fpx", shockKnock)}}
	case "shield":
		return []ModStat{{"Shield (of max hull)", pct(shieldFrac(lv))}, {"Recharge per second", pct(shieldRegen)}, {"Recharge delay", fmt.Sprintf("%.0fs", shieldDelay)}}
	case "ray":
		return []ModStat{{"Cooldown", secs(rayCD(lv))}, {"Beam damage per sec", pct(rayDPS(lv))}, {"Full sweep", fmt.Sprintf("%.0fs", rayDur)}}
	case "hole":
		return []ModStat{{"Cooldown", secs(holeCD(lv))}, {"Crush damage per sec", pct(holeDPS(lv))}, {"Pull radius", fmt.Sprintf("%.0fpx", holeRadius)}}
	}
	return nil
}

// modNote is a one-line footnote for the card.
func modNote(id string) string {
	switch id {
	case "shield":
		return "Absorbs damage before your hull"
	case "chain":
		return "Triggers on tower bolt hits"
	}
	return "Damage % = share of your tower's damage"
}
