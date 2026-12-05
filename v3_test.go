package main

import (
	"encoding/json"
	"testing"
)

func TestDraftRespectsModuleRequirements(t *testing.T) {
	m := newMeta()
	w := NewWorld(m, 0, func(Sfx) {})
	for i := 0; i < 200; i++ {
		for _, id := range w.rollDraft() {
			if len(perkDef(id).Req) > 0 {
				t.Fatalf("drafted %s without its modules equipped", id)
			}
		}
	}
	m.Mods["orbit"], m.Mods["chain"] = 1, 1
	m.Equip = []string{"orbit", "chain"}
	w = NewWorld(m, 0, func(Sfx) {})
	for i := 0; i < 300; i++ {
		for _, id := range w.rollDraft() {
			if id == "f_tesla" {
				t.Fatalf("fusion offered before any module boost was drafted")
			}
		}
	}
	w.perks["m_chain"] = 1
	seen := false
	for i := 0; i < 400 && !seen; i++ {
		for _, id := range w.rollDraft() {
			if id == "f_tesla" {
				seen = true
			}
		}
	}
	if !seen {
		t.Fatalf("Tesla Blades fusion never offered with orbit+chain equipped")
	}
}

func TestDraftCardsAreDistinctAndFirstHasOffense(t *testing.T) {
	for k := 0; k < 100; k++ {
		w := NewWorld(newMeta(), 0, func(Sfx) {})
		d := w.rollDraft()
		if len(d) != 3 {
			t.Fatalf("expected 3 cards, got %d", len(d))
		}
		set := map[string]bool{}
		off := false
		for _, id := range d {
			if set[id] {
				t.Fatalf("duplicate card %s", id)
			}
			set[id] = true
			off = off || perkDef(id).Tag == TagOff
		}
		if !off {
			t.Fatalf("first draft had no offensive card: %v", d)
		}
	}
}

func TestPickAppliesAndCapsStacks(t *testing.T) {
	w := NewWorld(newMeta(), 0, func(Sfx) {})
	base := w.dmg()
	w.drafting, w.draft = true, []string{"heavy"}
	w.pick(0)
	if w.dmg() <= base {
		t.Fatalf("Heavy Caliber did not raise damage")
	}
	w.perks["heavy"] = perkDef("heavy").Max
	if w.perkEligible(perkDef("heavy")) {
		t.Fatalf("maxed perk still eligible")
	}
}

func TestEquipSlots(t *testing.T) {
	m := newMeta()
	for _, d := range modDefs {
		m.Mods[d.ID] = 1
	}
	for _, d := range modDefs {
		m.ToggleEquip(d.ID)
	}
	if len(m.Equipped()) != m.ModSlots() {
		t.Fatalf("equipped %d, slots %d", len(m.Equipped()), m.ModSlots())
	}
	w := NewWorld(m, 0, func(Sfx) {})
	on := 0
	for _, d := range modDefs {
		if w.modLv(d.ID) > 0 {
			on++
		}
	}
	if on != m.ModSlots() {
		t.Fatalf("world sees %d active modules, want %d", on, m.ModSlots())
	}
}

func TestRunSaveRoundTrip(t *testing.T) {
	m := newMeta()
	w := NewWorld(m, 0, func(Sfx) {})
	w.perks["pierce"] = 2
	w.perkLog = []string{"pierce", "pierce"}
	w.wave = 12
	w.od = 0.5
	w.drafting, w.draft = true, []string{"heavy", "rapid", "bounty"}
	b, _ := json.Marshal(w.ToSave())
	var rs RunSave
	if err := json.Unmarshal(b, &rs); err != nil {
		t.Fatal(err)
	}
	w2 := LoadWorld(m, &rs, func(Sfx) {})
	if w2.perk("pierce") != 2 || w2.wave != 12 || w2.seed != w.seed || !w2.drafting || len(w2.draft) != 3 {
		t.Fatalf("run state lost: perks=%v wave=%d drafting=%v", w2.perks, w2.wave, w2.drafting)
	}
}

func TestMilestonesAwardOnce(t *testing.T) {
	m := newMeta()
	m.Best[0] = 12
	got := checkMilestones(m, nil)
	if len(got) != 2 || m.Cores != 15 {
		t.Fatalf("expected wave 5 and 10 milestones (+15), got %d (+%v)", len(got), m.Cores)
	}
	if len(checkMilestones(m, nil)) != 0 {
		t.Fatalf("milestones awarded twice")
	}
}

func TestWavesDifferBetweenRuns(t *testing.T) {
	a := NewWorld(newMeta(), 0, func(Sfx) {})
	b := NewWorld(newMeta(), 0, func(Sfx) {})
	same := true
	for n := 8; n < 20; n++ {
		qa, qb := a.buildWave(n), b.buildWave(n)
		if len(qa) != len(qb) {
			same = false
			break
		}
		for i := range qa {
			if qa[i].Kind != qb[i].Kind {
				same = false
			}
		}
	}
	if same {
		t.Fatalf("two runs produced identical waves 8-19")
	}
}

func TestOverdrive(t *testing.T) {
	w := testWorld()
	if w.ActivateOD() {
		t.Fatalf("overdrive fired without charge")
	}
	w.od = 1
	r := w.fireRate()
	if !w.ActivateOD() || w.fireRate() <= r {
		t.Fatalf("overdrive did not boost fire rate")
	}
}

func TestV2SaveMigrationEquipsModules(t *testing.T) {
	m := newMeta()
	m.Version = 2
	m.Ach = nil
	m.Mods = map[string]int{"orbit": 3, "nova": 1}
	b, _ := json.Marshal(m)
	m2 := newMeta()
	_ = json.Unmarshal(b, m2)
	m2.Equip = nil
	m2.Version = 2
	// replicate loadMeta's migration
	if m2.Ach == nil {
		m2.Ach = map[string]bool{}
	}
	m2.Version = 3
	for _, d := range modDefs {
		if m2.Mod(d.ID) > 0 && len(m2.Equip) < m2.ModSlots() {
			m2.Equip = append(m2.Equip, d.ID)
		}
	}
	if len(m2.Equipped()) != 2 {
		t.Fatalf("migration should equip owned modules, got %v", m2.Equipped())
	}
}

func TestBossMusic(t *testing.T) {
	m := makeBossMusic()
	if len(m) < sampleRate*10 {
		t.Fatalf("boss loop too short: %d samples", len(m))
	}
	peak, energy := 0.0, 0.0
	for _, v := range m {
		if v > peak {
			peak = v
		}
		if -v > peak {
			peak = -v
		}
		energy += v * v
	}
	if peak > 1 || peak < 0.3 || energy/float64(len(m)) < 0.001 {
		t.Fatalf("boss loop level wrong: peak %.2f rms %.4f", peak, energy/float64(len(m)))
	}
}

func TestStrike(t *testing.T) {
	w := testWorld()
	e := addEnemy(w, TowerPos.Add(Vec{150, 0}), 1e9)
	if !w.CallStrike(e.Pos) {
		t.Fatalf("strike should be ready at run start")
	}
	if w.CallStrike(e.Pos) {
		t.Fatalf("strike fired twice without cooldown")
	}
	for i := 0; i < 60; i++ {
		w.updateStrike()
	}
	if e.HP >= 1e9 || w.dmgBy[SrcStrike] <= 0 {
		t.Fatalf("strike did no damage")
	}
	if w.CallStrike(Vec{ArenaW + 50, 300}) {
		t.Fatalf("strike outside the arena accepted")
	}
}

func TestCacheCollect(t *testing.T) {
	w := testWorld()
	w.caches = []*Cache{{Pos: Vec{200, 300}, Vel: Vec{10, 0}}}
	if w.CollectCache(Vec{600, 600}) != -1 {
		t.Fatalf("collected a cache far from the click")
	}
	if k := w.CollectCache(Vec{205, 300}); k < 0 || w.cacheGot != 1 {
		t.Fatalf("cache not collected")
	}
	w.updateCaches()
	if len(w.caches) != 0 {
		t.Fatalf("collected cache still on the field")
	}
}

func TestBreakpoints(t *testing.T) {
	w := testWorld()
	a := w.statAt(UDamage, 24)
	b := w.statAt(UDamage, 25)
	if b/a < breakFactor {
		t.Fatalf("level 25 should jump by the breakpoint (x%.2f)", b/a)
	}
}

func TestMenuMusicNotSilent(t *testing.T) {
	m := makeMusic()
	e := 0.0
	for _, v := range m {
		e += v * v
	}
	if len(m) < sampleRate*10 || e/float64(len(m)) < 0.0005 {
		t.Fatalf("menu music empty or silent (len %d, rms %.5f)", len(m), e/float64(len(m)))
	}
}

func TestDailyIsDeterministic(t *testing.T) {
	m := newMeta()
	a := NewDailyWorld(m, "2026-12-04", func(Sfx) {})
	b := NewDailyWorld(m, "2026-12-04", func(Sfx) {})
	c := NewDailyWorld(m, "2026-12-05", func(Sfx) {})
	if a.seed != b.seed || a.prot != b.prot {
		t.Fatalf("same day produced different dailies")
	}
	if a.seed == c.seed {
		t.Fatalf("different days share a seed")
	}
	n := 0
	for _, on := range a.prot {
		if on {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("daily should have 2 protocols, has %d", n)
	}
}

func TestFrames(t *testing.T) {
	w := testWorld()
	d0, r0, g0 := w.dmg(), w.fireRate(), w.rng_()
	if !w.SetFrame(FrSiege) {
		t.Fatalf("could not switch to Siege")
	}
	if w.SetFrame(FrRapid) {
		t.Fatalf("switched again while reconfiguring")
	}
	for i := 0; i < 120; i++ {
		w.updateFrame()
	}
	if w.dmg() <= d0 || w.fireRate() >= r0 || w.rng_() <= g0 {
		t.Fatalf("Siege should trade fire rate for damage and range")
	}
	w.SetFrame(FrBulwark)
	for i := 0; i < 120; i++ {
		w.updateFrame()
	}
	w.hp = w.maxHP()
	before := w.hp
	w.hurt(100)
	taken := before - w.hp
	w.frameID = FrBalanced
	w.hp = w.maxHP()
	w.hurt(100)
	if taken >= before-w.hp {
		t.Fatalf("Bulwark should reduce damage taken")
	}
}

func TestWipeKeepsSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	g := &Game{meta: newMeta(), snd: &Sound{}}
	g.meta.Cores = 999
	g.meta.Ws["w_dmg"] = 7
	g.meta.Mods["orbit"] = 4
	g.meta.Best[0] = 40
	g.meta.Set.Master = 0.33
	g.meta.Set.LargeText = true
	g.scene = SceneGame
	g.w = NewWorld(g.meta, 0, func(Sfx) {})
	g.wipeData()
	m := g.meta
	if m.Cores != 0 || m.W("w_dmg") != 0 || m.Mod("orbit") != 0 || m.Best[0] != 0 || m.Run != nil {
		t.Fatalf("progress survived the wipe: %+v", m)
	}
	if m.Set.Master != 0.33 || !m.Set.LargeText {
		t.Fatalf("settings were not kept")
	}
	if g.scene != SceneTitle || g.w != nil {
		t.Fatalf("wipe should return to the title screen")
	}
	if loaded := loadMeta(); loaded.Cores != 0 || loaded.Set.Master != 0.33 {
		t.Fatalf("wipe was not saved to disk")
	}
}
