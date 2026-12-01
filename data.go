package main

import (
	"image/color"
	"math"
)

// ---------- Towers ----------

type TowerKind int

const (
	TBlaster TowerKind = iota
	TCannon
	TFrost
	TLaser
	TTesla
	TMint
	TRail
	NumTowers
)

type TowerDef struct {
	Name   string
	Desc   string
	Cost   float64
	Dmg    float64
	Rate   float64 // shots per second
	Range  float64 // in tiles
	Col    color.RGBA
	Unlock string // meta unlock id required ("" = always available)
}

var towerDefs = [NumTowers]TowerDef{
	TBlaster: {"Blaster", "Fast homing bolts.\nReliable all-rounder.", 50, 6, 3.0, 2.7, color.RGBA{60, 230, 255, 255}, ""},
	TCannon:  {"Mortar", "Slow explosive shells.\nSplash damage.", 120, 20, 0.75, 3.1, color.RGBA{255, 150, 50, 255}, ""},
	TFrost:   {"Cryo", "Freezing pulse hits all\nin range and slows them.", 100, 3, 1.1, 2.3, color.RGBA{150, 200, 255, 255}, ""},
	TLaser:   {"Lancer", "Continuous beam that ramps\nup to 5x. Ignores armor.", 260, 28, 1, 3.3, color.RGBA{255, 70, 220, 255}, "laser"},
	TTesla:   {"Arc Coil", "Lightning chains between\nmultiple enemies.", 300, 26, 0.9, 2.8, color.RGBA{255, 240, 90, 255}, "tesla"},
	TMint:    {"Mint", "Prints gold after every\nwave. Scales with level.", 220, 0, 0, 1.4, color.RGBA{120, 255, 140, 255}, "mint"},
	TRail:    {"Railgun", "Piercing hypervelocity slug.\nHuge range. Ignores armor.", 450, 160, 0.33, 7.5, color.RGBA{255, 80, 80, 255}, "rail"},
}

// ---------- Enemies ----------

type EnemyKind int

const (
	EDrone EnemyKind = iota
	EDart
	EBrute
	ESwarm
	ESplitter
	EShard // splitter child
	EBoss
)

type EnemyDef struct {
	Name  string
	HP    float64
	Speed float64 // tiles / s
	Gold  float64
	Armor float64 // fraction of damage blocked
	Size  float64 // px radius
	Sides int     // shape
	Col   color.RGBA
}

var enemyDefs = map[EnemyKind]EnemyDef{
	EDrone:    {"Drone", 20, 1.6, 4, 0, 11, 0, color.RGBA{255, 70, 90, 255}},
	EDart:     {"Dart", 11, 3.0, 4, 0, 10, 3, color.RGBA{110, 255, 120, 255}},
	EBrute:    {"Brute", 85, 0.95, 9, 0.5, 15, 4, color.RGBA{190, 110, 255, 255}},
	ESwarm:    {"Swarmling", 6, 2.3, 1.2, 0, 7, 0, color.RGBA{255, 200, 80, 255}},
	ESplitter: {"Splitter", 42, 1.4, 5, 0, 13, 6, color.RGBA{80, 255, 230, 255}},
	EShard:    {"Shard", 12, 2.0, 1.5, 0, 8, 6, color.RGBA{80, 255, 230, 255}},
	EBoss:     {"Overlord", 750, 0.65, 120, 0.25, 26, 8, color.RGBA{255, 50, 50, 255}},
}

// ---------- Sectors ----------

type Sector struct {
	Name     string
	Way      [][2]int
	HPMul    float64
	GoldMul  float64
	CoreMul  float64
	UnlockAt int // best wave required on previous sector
	Accent   color.RGBA
}

var sectors = []Sector{
	{"Sector I  -  Circuit", [][2]int{{-1, 2}, {4, 2}, {4, 11}, {9, 11}, {9, 2}, {14, 2}, {14, 11}, {18, 11}, {18, 6}}, 1, 1, 1, 0, color.RGBA{40, 140, 255, 255}},
	{"Sector II  -  Spiral", [][2]int{{-1, 1}, {17, 1}, {17, 12}, {2, 12}, {2, 4}, {13, 4}, {13, 9}, {7, 9}}, 3, 2, 2.5, 30, color.RGBA{200, 60, 255, 255}},
	{"Sector III  -  Breach", [][2]int{{10, -1}, {10, 3}, {2, 3}, {2, 7}, {17, 7}, {17, 11}, {10, 11}}, 10, 4, 6, 30, color.RGBA{255, 70, 70, 255}},
}

// ---------- Meta upgrades (Research Lab) ----------

type MetaDef struct {
	ID     string
	Name   string
	Desc   string
	Base   float64
	Growth float64
	Max    int // 0 = infinite; 1 = one-time unlock
}

var metaDefs = []MetaDef{
	{"dmg", "Firepower", "+12% tower damage (compounding)", 1, 1.32, 0},
	{"rate", "Cyclers", "+5% attack speed", 2, 1.45, 20},
	{"gold", "Salvage", "+10% gold from kills (compounding)", 1, 1.38, 0},
	{"start", "Treasury", "More starting gold", 1, 1.5, 25},
	{"lives", "Hull Plating", "+3 starting lives", 2, 1.6, 10},
	{"interest", "Banking", "+1% interest on gold each wave", 3, 1.7, 8},
	{"range", "Optics", "+4% tower range", 3, 1.6, 10},
	{"crit", "Precision", "+3% chance to crit for 3x damage", 4, 1.5, 15},
	{"cost", "Logistics", "-4% tower & upgrade costs", 5, 1.7, 10},
	{"skip", "Head Start", "Begin runs 5 waves later (with gold)", 12, 2.1, 10},
	{"laser", "Unlock: Lancer", "Ramping armor-piercing beam", 5, 1, 1},
	{"speed3", "Unlock: 3x Speed", "Faster simulation", 6, 1, 1},
	{"tesla", "Unlock: Arc Coil", "Chain lightning tower", 12, 1, 1},
	{"orbital", "Unlock: Orbital Strike", "Active ability [Q]: nuke an area", 15, 1, 1},
	{"mint", "Unlock: Mint", "Gold printing tower", 20, 1, 1},
	{"autoupg", "Unlock: Auto-Upgrader", "Automatically spends gold on upgrades", 25, 1, 1},
	{"overclock", "Unlock: Overclock", "Active ability [E]: double fire rate", 30, 1, 1},
	{"rail", "Unlock: Railgun", "Piercing long range sniper", 35, 1, 1},
	{"speed5", "Unlock: 5x Speed", "Even faster simulation", 45, 1, 1},
	{"cores", "Core Synthesis", "+15% cores earned (compounding)", 20, 1.9, 0},
}

func metaCost(d MetaDef, lvl int) float64 {
	return math.Floor(d.Base * math.Pow(d.Growth, float64(lvl)))
}

// ---------- Scaling ----------

func hpScale(wave int) float64 {
	n := float64(wave - 1)
	return math.Pow(1.118, n) * (1 + 0.03*n)
}

func goldScale(wave int) float64 {
	n := float64(wave - 1)
	return math.Pow(1.072, n)
}

func coresForWave(wave int, sector int) float64 {
	if wave < 5 {
		return 0
	}
	return math.Floor(math.Pow(float64(wave)/4, 1.5) * sectors[sector].CoreMul)
}

func rankFor(kills int) int {
	th := []int{15, 60, 200, 600, 1800, 5000}
	r := 0
	for _, t := range th {
		if kills >= t {
			r++
		}
	}
	return r
}
