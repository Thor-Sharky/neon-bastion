package main

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestSoak plays chaotic random runs on every tier and checks for crashes,
// NaN/Inf values, stuck drafts and runaway entity counts.
func TestSoak(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for tier := 0; tier < len(tierDefs); tier++ {
		m := newMeta()
		for _, d := range modDefs {
			m.Mods[d.ID] = 1 + r.Intn(20)
		}
		m.Ach = map[string]bool{"m_mods3": true, "m_t2": true, "m_mods8": true}
		for _, d := range wsDefs {
			m.Ws[d.ID] = r.Intn(15)
		}
		for i := range m.Proto {
			m.Proto[i] = r.Intn(3) == 0
		}
		perm := r.Perm(len(modDefs))
		for _, i := range perm[:m.ModSlots()] {
			m.Equip = append(m.Equip, modDefs[i].ID)
		}
		w := NewWorld(m, tier, func(Sfx) {})
		w.cash = 1e6 * math.Pow(10, float64(tier))
		draftSteps := 0
		for step := 0; step < 60*60*12; step++ {
			if w.drafting {
				draftSteps++
				if r.Intn(4) == 0 {
					w.reroll()
				}
				if len(w.draft) > 0 {
					w.pick(r.Intn(len(w.draft)))
				} else {
					w.pick(0)
				}
				if draftSteps > 10 {
					t.Fatalf("tier %d: draft stuck open", tier)
				}
			} else {
				draftSteps = 0
			}
			switch r.Intn(40) {
			case 0:
				w.Buy(Upg(r.Intn(int(NumUpg))), 1+r.Intn(5))
			case 1:
				w.ActivateOD()
			case 2:
				w.CallStrike(Vec{r.Float64() * ArenaW, ArenaY + r.Float64()*ArenaH})
			case 3:
				w.SetFrame(r.Intn(NumFrame))
			case 4:
				for _, c := range w.caches {
					w.CollectCache(c.Pos)
				}
			case 5:
				w.meta.TargetMode = r.Intn(NumTgt)
			}
			w.Step()
			if w.over { // keep the run going: this test hunts crashes, not balance
				w.over = false
				w.hp = w.maxHP()
			}
			if bad(w.hp) || bad(w.cash) || bad(w.dmgDealt) || bad(w.od) {
				t.Fatalf("tier %d wave %d: non-finite state hp=%v cash=%v", tier, w.wave, w.hp, w.cash)
			}
			if len(w.enemies) > 3000 || len(w.projs) > 5000 || len(w.parts) > 2000 {
				t.Fatalf("tier %d: runaway entities e=%d p=%d parts=%d", tier, len(w.enemies), len(w.projs), len(w.parts))
			}
			for _, e := range w.enemies {
				if bad(e.HP) || bad(e.Pos.X) || bad(e.Pos.Y) {
					t.Fatalf("tier %d: enemy with non-finite state %+v", tier, *e)
				}
			}
		}
		t.Logf("tier %d: reached wave %d, %d kills, %d perks", tier, w.wave, w.kills, len(w.perkLog))
		// the run must survive a save/load round trip at any point
		b, _ := json.Marshal(w.ToSave())
		var rs RunSave
		if err := json.Unmarshal(b, &rs); err != nil {
			t.Fatal(err)
		}
		_ = LoadWorld(m, &rs, func(Sfx) {})
	}
}

func bad(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) }

// A corrupted save file must never crash the game; it falls back to a fresh profile.
func TestCorruptSave(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	p := savePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	for _, junk := range []string{"{not json", `{"Best":"x"}`, `{"Tier":99,"Set":{"Res":42},"Run":{"Levels":[1,2]}}`, ""} {
		_ = os.WriteFile(p, []byte(junk), 0o644)
		m := loadMeta()
		if m == nil || m.Tier < 0 || m.Tier >= len(tierDefs) || m.Set.Res < 0 || m.Set.Res >= len(resolutions) || m.Run != nil {
			t.Fatalf("bad profile from junk %q: %+v", junk, m)
		}
	}
}
