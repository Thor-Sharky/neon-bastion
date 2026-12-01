package main

import (
	"image/color"
	"math"
)

// ---------- In-run upgrades (bought with Cash) ----------

type Upg int

const (
	UDamage Upg = iota
	URate
	UCritC
	UCritF
	URange
	UMulti
	UBounce
	UHealth
	URegen
	UDefense
	UThorns
	ULifesteal
	UKnock
	UCash
	UWaveCash
	UInterest
	UCoreBonus
	UFree
	NumUpg
)

const (
	TabAttack = iota
	TabDefense
	TabUtility
)

type UpgDef struct {
	Name   string
	Tab    int
	Base   float64 // cost of level 0 -> 1
	Growth float64
	Max    int // 0 = unlimited
}

var upgDefs = [NumUpg]UpgDef{
	UDamage:    {"Damage", TabAttack, 8, 1.13, 0},
	URate:      {"Attack Speed", TabAttack, 12, 1.16, 80},
	UCritC:     {"Crit Chance", TabAttack, 30, 1.22, 40},
	UCritF:     {"Crit Factor", TabAttack, 40, 1.16, 0},
	URange:     {"Range", TabAttack, 25, 1.2, 40},
	UMulti:     {"Multishot", TabAttack, 60, 1.25, 30},
	UBounce:    {"Ricochet", TabAttack, 80, 1.25, 30},
	UHealth:    {"Health", TabDefense, 8, 1.13, 0},
	URegen:     {"Regeneration", TabDefense, 12, 1.14, 0},
	UDefense:   {"Armor", TabDefense, 30, 1.2, 60},
	UThorns:    {"Thorns", TabDefense, 50, 1.25, 30},
	ULifesteal: {"Lifesteal", TabDefense, 60, 1.24, 40},
	UKnock:     {"Knockback", TabDefense, 40, 1.22, 30},
	UCash:      {"Cash Bonus", TabUtility, 20, 1.18, 0},
	UWaveCash:  {"Wave Income", TabUtility, 25, 1.17, 0},
	UInterest:  {"Interest", TabUtility, 60, 1.3, 15},
	UCoreBonus: {"Core Yield", TabUtility, 80, 1.22, 50},
	UFree:      {"Free Upgrades", TabUtility, 100, 1.3, 25},
}

// ---------- Enemies ----------

type EnemyKind int

const (
	EGrunt EnemyKind = iota
	ERunner
	ETank
	EGunner
	ESwarm
	EBoss
)

type EnemyDef struct {
	Name  string
	HP    float64
	Dmg   float64
	Speed float64 // px/s
	Cash  float64
	Size  float64
	Sides int
	Col   color.RGBA
}

var enemyDefs = map[EnemyKind]EnemyDef{
	EGrunt:  {"Grunt", 14, 3, 44, 3, 11, 0, color.RGBA{255, 70, 90, 255}},
	ERunner: {"Runner", 8, 2, 95, 3, 9, 3, color.RGBA{110, 255, 120, 255}},
	ETank:   {"Bulwark", 60, 8, 28, 10, 16, 4, color.RGBA{190, 110, 255, 255}},
	EGunner: {"Gunner", 12, 3, 40, 5, 11, 5, color.RGBA{255, 200, 60, 255}},
	ESwarm:  {"Mite", 3, 0.8, 70, 1, 6, 0, color.RGBA{255, 140, 60, 255}},
	EBoss:   {"Overlord", 260, 10, 20, 150, 30, 8, color.RGBA{255, 50, 50, 255}},
}

// ---------- Modules (permanent abilities) ----------

type ModDef struct {
	ID     string
	Name   string
	Desc   string
	Unlock float64
	UpBase float64
	UpGrow float64
	Max    int
	Col    color.RGBA
}

var modDefs = []ModDef{
	{"orbit", "Orbital Blades", "Blades circle the tower,\nshredding anything close.", 10, 6, 1.50, 20, color.RGBA{60, 230, 255, 255}},
	{"chain", "Arc Discharge", "Hits may arc lightning\nto nearby enemies.", 20, 8, 1.50, 20, color.RGBA{255, 240, 90, 255}},
	{"nova", "Cryo Nova", "Periodic freezing pulse\nslows everything in range.", 30, 10, 1.50, 20, color.RGBA{150, 210, 255, 255}},
	{"missile", "Swarm Missiles", "Launches homing missiles\nthat explode on impact.", 50, 12, 1.53, 20, color.RGBA{255, 150, 50, 255}},
	{"shock", "Shockwave", "Massive blast that damages\nand hurls enemies back.", 80, 16, 1.55, 20, color.RGBA{255, 90, 200, 255}},
	{"shield", "Aegis Shield", "Regenerating energy shield\nabsorbs incoming damage.", 120, 20, 1.55, 20, color.RGBA{90, 255, 200, 255}},
	{"ray", "Death Ray", "A sweeping beam that\nannihilates all it touches.", 200, 28, 1.57, 20, color.RGBA{255, 60, 60, 255}},
	{"hole", "Singularity", "Collapses space, pulling\nenemies into a crushing well.", 320, 40, 1.60, 20, color.RGBA{180, 100, 255, 255}},
}

// ---------- Workshop (permanent upgrades) ----------

type WsDef struct {
	ID     string
	Name   string
	Desc   string
	Base   float64
	Growth float64
	Max    int // 0 inf, 1 one-time
}

var wsDefs = []WsDef{
	{"w_dmg", "Core Damage", "+12% base damage (compounding)", 1, 1.28, 0},
	{"w_hp", "Hull Mass", "+12% base health (compounding)", 1, 1.28, 0},
	{"w_rate", "Servo Motors", "+4% base attack speed", 2, 1.32, 25},
	{"w_regen", "Nanorepair", "+15% base regeneration (compounding)", 2, 1.3, 0},
	{"w_cash", "Salvage Ops", "+10% cash from all sources", 2, 1.32, 0},
	{"w_cores", "Core Refinery", "+10% cores earned", 4, 1.38, 0},
	{"w_disc", "Supply Lines", "-2% in-run upgrade costs", 4, 1.42, 25},
	{"w_start", "War Chest", "More starting cash", 2, 1.35, 30},
	{"w_free", "Veteran Crew", "Start runs with +2 Damage/Health levels", 6, 1.45, 25},
	{"w_crit", "Targeting AI", "+0.1 base crit factor", 3, 1.35, 30},
	{"w_range", "Long Optics", "+5 base range", 3, 1.4, 20},
	{"w_def", "Composite Plates", "+1% base armor", 4, 1.4, 20},
	{"w_speed2", "Unlock 2x Speed", "Faster simulation", 3, 1, 1},
	{"w_auto", "Unlock Auto-Buy", "Automatically buys upgrades", 30, 1, 1},
	{"w_speed3", "Unlock 3x Speed", "Even faster", 20, 1, 1},
	{"w_speed5", "Unlock 5x Speed", "Maximum overdrive", 80, 1, 1},
}

type TierDef struct {
	HPMul   float64
	CoreMul float64
	Col     color.RGBA
}

var tierDefs = []TierDef{
	{1, 1, color.RGBA{60, 180, 255, 255}},
	{4, 2.5, color.RGBA{90, 255, 160, 255}},
	{16, 6, color.RGBA{255, 210, 60, 255}},
	{64, 15, color.RGBA{255, 140, 50, 255}},
	{256, 40, color.RGBA{255, 70, 220, 255}},
	{1024, 100, color.RGBA{255, 50, 60, 255}},
}

const TierUnlockWave = 25

func geoCost(base, growth float64, lvl int) float64 {
	return math.Floor(base * math.Pow(growth, float64(lvl)))
}

// ---------- Wave scaling ----------

func hpScale(w int) float64 {
	n := float64(w - 1)
	return (1 + 0.2*n) * math.Pow(1.08, n)
}

func dmgScale(w int) float64 {
	n := float64(w - 1)
	return (1 + 0.12*n) * math.Pow(1.05, n)
}

func cashScale(w int) float64 {
	n := float64(w - 1)
	return (1 + 0.1*n) * math.Pow(1.05, n)
}
