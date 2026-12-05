package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

type Settings struct {
	Master     float64
	Music      float64
	Sfx        float64
	Res        int
	Fullscreen bool
	VSync      bool
	Shake      bool
	DmgNums    bool
	Glow       bool
	Scan       bool
	ShowFPS    bool
	NoFlash    bool
	Keys       map[string]int
	LargeText  bool
	CBPalette  bool
	TextV2     bool // set once Large Text became the default (v4.2.16)
}

func defaultSettings() Settings {
	return Settings{Master: 0.8, Music: 0.6, Sfx: 0.8, Res: 0, VSync: true, Shake: true, DmgNums: true, Glow: true, Scan: false, LargeText: true, TextV2: true}
}

var resolutions = [][2]int{{1280, 720}, {1600, 900}, {1920, 1080}, {2560, 1440}}

type RunSave struct {
	Tier      int
	Wave      int
	Cash      float64
	Kills     int
	Cores     float64
	Levels    []int
	Seed      int64
	Perks     map[string]int
	PerkLog   []string
	Draft     []string
	Rerolls   int
	Proto     [NumProto]bool
	OD        float64
	Time      float64
	BossKills int
	DmgBy     []float64
	Daily     string
}

type Meta struct {
	Version    int
	Cores      float64
	CoresTotal float64
	Ws         map[string]int
	Mods       map[string]int // 0 = locked, n = level n
	Tier       int
	Best       []int
	Runs       int
	Kills      int
	SeenHelp   bool
	AutoBuy    bool
	AutoTab    [3]bool
	Speed      int
	TargetMode int
	Set        Settings
	Run        *RunSave

	// v3
	Equip      []string        // equipped modules (limited slots)
	Ach        map[string]bool // milestones earned
	Proto      [NumProto]bool  // protocols selected for the next run
	AutoDraft  bool
	BossKills  int
	PerksTaken int
	ODUses     int
	Fusions    map[string]bool
	Seen       map[string]bool // overclocks discovered
	Tips       int             // onboarding tips already shown (bitmask)
	BestAny    int
	PlayTime   float64
	Won        bool
	Caches     int
	DailyBest  map[string]int
	FrameSwaps int
}

func newMeta() *Meta {
	return &Meta{Version: 3, Ach: map[string]bool{}, Fusions: map[string]bool{}, Seen: map[string]bool{}, AutoDraft: true, Ws: map[string]int{}, Mods: map[string]int{}, Best: make([]int, len(tierDefs)), Set: defaultSettings(), Speed: 1, AutoTab: [3]bool{true, true, false}}
}

// ModSlots is how many modules can be equipped at once.
func (m *Meta) ModSlots() int {
	n := 2
	for _, id := range []string{"m_mods3", "m_t2", "m_mods8"} {
		if m.Ach[id] {
			n++
		}
	}
	return n
}

func (m *Meta) RerollBonus() int {
	if m.Ach["m_perks100"] {
		return 1
	}
	return 0
}

func (m *Meta) IsEquipped(id string) bool {
	for _, e := range m.Equip {
		if e == id {
			return true
		}
	}
	return false
}

// Equipped returns the equipped, unlocked modules (trimmed to the slot count).
func (m *Meta) Equipped() []string {
	var out []string
	for _, id := range m.Equip {
		if m.Mod(id) > 0 && len(out) < m.ModSlots() {
			out = append(out, id)
		}
	}
	return out
}

// ToggleEquip equips or unequips a module; returns false if no slot is free.
func (m *Meta) ToggleEquip(id string) bool {
	for i, e := range m.Equip {
		if e == id {
			m.Equip = append(m.Equip[:i], m.Equip[i+1:]...)
			return true
		}
	}
	if len(m.Equipped()) >= m.ModSlots() {
		return false
	}
	m.Equip = append(m.Equipped(), id)
	return true
}

func (m *Meta) W(id string) int    { return m.Ws[id] }
func (m *Meta) Has(id string) bool { return m.Ws[id] > 0 }
func (m *Meta) Mod(id string) int  { return m.Mods[id] }

func (m *Meta) DmgMul() float64   { return math.Pow(1.12, float64(m.W("w_dmg"))) }
func (m *Meta) HPMul() float64    { return math.Pow(1.12, float64(m.W("w_hp"))) }
func (m *Meta) RegenMul() float64 { return math.Pow(1.15, float64(m.W("w_regen"))) }
func (m *Meta) CashMul() float64  { return 1 + 0.1*float64(m.W("w_cash")) }
func (m *Meta) CoreMul() float64  { return 1 + 0.1*float64(m.W("w_cores")) }
func (m *Meta) CostMul() float64  { return 1 - 0.02*float64(m.W("w_disc")) }
func (m *Meta) StartCash() float64 {
	l := float64(m.W("w_start"))
	return math.Floor(45*math.Pow(1.4, l) + 15*l)
}

func (m *Meta) MaxSpeed() int {
	switch {
	case m.Has("w_speed5"):
		return 5
	case m.Has("w_speed3"):
		return 3
	case m.Has("w_speed2"):
		return 2
	}
	return 1
}

func (m *Meta) TierUnlocked(t int) bool {
	return t == 0 || m.Best[t-1] >= TierUnlockWave
}

func savePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "NeonBastion", "save2.json")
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
	if m.Ws == nil {
		m.Ws = map[string]int{}
	}
	if m.Mods == nil {
		m.Mods = map[string]int{}
	}
	for len(m.Best) < len(tierDefs) {
		m.Best = append(m.Best, 0)
	}
	if m.Tier < 0 || m.Tier >= len(tierDefs) {
		m.Tier = 0
	}
	if !m.Set.TextV2 {
		// 2x labels became the default with the pixel-grid pass; older saves opt in once
		m.Set.LargeText, m.Set.TextV2 = true, true
	}
	if m.Set.Res < 0 || m.Set.Res >= len(resolutions) {
		m.Set.Res = 0
	}
	if m.Speed < 1 {
		m.Speed = 1
	}
	if m.Run != nil && len(m.Run.Levels) != int(NumUpg) {
		m.Run = nil
	}
	if m.Ach == nil {
		m.Ach = map[string]bool{}
	}
	if m.Fusions == nil {
		m.Fusions = map[string]bool{}
	}
	if m.Seen == nil {
		m.Seen = map[string]bool{}
	}
	if m.Version < 3 {
		// v2 -> v3: every module used to be always on. Equip the strongest ones.
		m.Version = 3
		m.AutoDraft = true
		m.Run = nil
		for _, d := range modDefs {
			if m.Mod(d.ID) > 0 && len(m.Equip) < m.ModSlots() {
				m.Equip = append(m.Equip, d.ID)
			}
		}
	}
	for _, b := range m.Best {
		m.BestAny = max(m.BestAny, b)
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
