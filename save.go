package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

type TowerSave struct {
	Kind  TowerKind
	GX    int
	GY    int
	Level int
	Spent float64
	Kills int
	Mode  int
}

type RunSave struct {
	Sector int
	Wave   int
	Gold   float64
	Lives  int
	Cores  float64
	Kills  int
	Towers []TowerSave
}

type Meta struct {
	Cores      float64
	Levels     map[string]int
	Best       []int
	TotalKills int
	Runs       int
	CoresTotal float64
	Music      bool
	Sfx        bool
	Sector     int
	SeenHelp   bool
	AutoWave   bool
	AutoUpg    bool
	Run        *RunSave
}

func newMeta() *Meta {
	return &Meta{Levels: map[string]int{}, Best: make([]int, len(sectors)), Music: true, Sfx: true}
}

func (m *Meta) L(id string) int { return m.Levels[id] }
func (m *Meta) Has(id string) bool {
	return id == "" || m.Levels[id] > 0
}

func (m *Meta) DmgMul() float64    { return math.Pow(1.12, float64(m.L("dmg"))) }
func (m *Meta) RateMul() float64   { return 1 + 0.05*float64(m.L("rate")) }
func (m *Meta) GoldMul() float64   { return math.Pow(1.10, float64(m.L("gold"))) }
func (m *Meta) RangeMul() float64  { return 1 + 0.04*float64(m.L("range")) }
func (m *Meta) Crit() float64      { return 0.03 * float64(m.L("crit")) }
func (m *Meta) CostMul() float64   { return 1 - 0.04*float64(m.L("cost")) }
func (m *Meta) Interest() float64  { return 0.02 + 0.01*float64(m.L("interest")) }
func (m *Meta) StartLives() int    { return 20 + 3*m.L("lives") }
func (m *Meta) StartWave() int     { return 1 + 5*m.L("skip") }
func (m *Meta) CoreMul() float64   { return math.Pow(1.15, float64(m.L("cores"))) }
func (m *Meta) StartGold() float64 { l := float64(m.L("start")); return 160*math.Pow(1.3, l) + 40*l }

func (m *Meta) SectorUnlocked(i int) bool {
	if i == 0 {
		return true
	}
	return m.Best[i-1] >= sectors[i].UnlockAt
}

func savePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "NeonBastion", "save.json")
}

func loadMeta() *Meta {
	m := newMeta()
	b, err := os.ReadFile(savePath())
	if err != nil {
		return m
	}
	if json.Unmarshal(b, m) != nil {
		return newMeta()
	}
	if m.Levels == nil {
		m.Levels = map[string]int{}
	}
	for len(m.Best) < len(sectors) {
		m.Best = append(m.Best, 0)
	}
	if m.Sector < 0 || m.Sector >= len(sectors) {
		m.Sector = 0
	}
	return m
}

func (m *Meta) Save() {
	p := savePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return
	}
	tmp := p + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, p)
	}
}
