package main

import "testing"

// Every module must describe itself at every level it can reach.
func TestModStatsCoverAllModules(t *testing.T) {
	for _, d := range modDefs {
		for lv := 1; lv <= d.Max; lv++ {
			st := modStats(d.ID, lv)
			if len(st) == 0 {
				t.Fatalf("%s has no stats at level %d", d.ID, lv)
			}
			for _, s := range st {
				if s.Label == "" || s.Value == "" {
					t.Fatalf("%s level %d has an empty stat", d.ID, lv)
				}
			}
		}
	}
}

// The cooldown shown on cards must be the one the simulation uses.
func TestModCooldownMatchesCard(t *testing.T) {
	m := newMeta()
	w := NewWorld(m, 0, func(Sfx) {})
	for id, f := range modCDs {
		m.Mods[id] = 7
		w.equip[id] = true
		_, mx := w.ModCooldown(id)
		if mx != f(7) {
			t.Fatalf("%s cooldown mismatch", id)
		}
		if got := modStats(id, 7)[0].Value; got != secs(f(7)) {
			t.Fatalf("%s card shows %s, sim uses %s", id, got, secs(f(7)))
		}
	}
}
