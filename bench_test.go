package main

import "testing"

// A crowded late-game field: every module equipped, ~300 enemies, many perks.
func benchWorld() *World {
	m := newMeta()
	for _, d := range modDefs {
		m.Mods[d.ID] = 15
	}
	m.Ach = map[string]bool{"m_mods3": true, "m_t2": true, "m_mods8": true}
	m.Equip = []string{"orbit", "chain", "missile", "hole", "ray"}
	w := NewWorld(m, 5, func(Sfx) {})
	w.cash = 1e30
	for i := 0; i < 60; i++ {
		w.Buy(UDamage, 1)
		w.Buy(URate, 1)
		w.Buy(UMulti, 1)
		w.Buy(UBounce, 1)
	}
	for _, p := range []string{"pierce", "volatile", "overflow", "salvo", "f_tesla", "critarc"} {
		w.perks[p] = 2
	}
	w.wave = 70
	for i := 0; i < 300; i++ {
		e := w.spawnAt(EGrunt, borderPoint(w.rng))
		e.HP, e.MaxHP = 1e40, 1e40
		e.Dmg = 0
	}
	return w
}

func BenchmarkLateStep(b *testing.B) {
	w := benchWorld()
	w.meta.Set.DmgNums = true
	for i := 0; i < 900; i++ {
		if w.drafting {
			w.autoPick()
		}
		w.Step()
		w.hp = w.maxHP()
		w.over = false
	}
	b.Logf("enemies=%d projs=%d parts=%d", len(w.enemies), len(w.projs), len(w.parts))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if w.drafting {
			w.autoPick()
		}
		w.Step()
		w.hp = w.maxHP()
	}
}
