package main

// Milestones are permanent goals. Each pays cores once; a few also grant
// module slots or rerolls. w may be nil when checked from the Command Hub.

type MileDef struct {
	ID    string
	Name  string
	Desc  string
	Cores float64
	Bonus string
	Check func(m *Meta, w *World) bool
}

func waveOn(t, n int) func(m *Meta, w *World) bool {
	return func(m *Meta, w *World) bool { return len(m.Best) > t && m.Best[t] >= n }
}

func anyWave(n int) func(m *Meta, w *World) bool {
	return func(m *Meta, w *World) bool {
		for _, b := range m.Best {
			if b >= n {
				return true
			}
		}
		return false
	}
}

func modsOwned(m *Meta) int {
	n := 0
	for _, d := range modDefs {
		if m.Mod(d.ID) > 0 {
			n++
		}
	}
	return n
}

var mileDefs = []MileDef{
	{"w5", "First Contact", "Reach wave 5", 5, "", anyWave(5)},
	{"w10", "Holding the Line", "Reach wave 10", 10, "", anyWave(10)},
	{"boss1", "Giant Killer", "Destroy a boss", 15, "", func(m *Meta, w *World) bool { return m.BossKills >= 1 }},
	{"m_mods3", "Arsenal", "Unlock 3 modules", 20, "+1 MODULE SLOT", func(m *Meta, w *World) bool { return modsOwned(m) >= 3 }},
	{"w25", "Breakthrough", "Reach wave 25", 30, "", anyWave(25)},
	{"perks25", "Tinkerer", "Draft 25 Overclocks", 25, "", func(m *Meta, w *World) bool { return m.PerksTaken >= 25 }},
	{"fusion1", "Synergist", "Discover a fusion", 50, "", func(m *Meta, w *World) bool { return len(m.Fusions) >= 1 }},
	{"cache25", "Scavenger", "Collect 25 supply caches", 40, "", func(m *Meta, w *World) bool { return m.Caches >= 25 }},
	{"frames50", "Shapeshifter", "Switch tower Frames 50 times", 40, "", func(m *Meta, w *World) bool { return m.FrameSwaps >= 50 }},
	{"od25", "Redline", "Use Overdrive 25 times", 30, "", func(m *Meta, w *World) bool { return m.ODUses >= 25 }},
	{"flawless", "Untouchable", "Clear a boss wave with no hull damage", 40, "", func(m *Meta, w *World) bool { return w != nil && w.flawless > 0 }},
	{"m_t2", "New Frontier", "Reach wave 10 on Tier 2", 40, "+1 MODULE SLOT", waveOn(1, 10)},
	{"w50", "Bastion", "Reach wave 50", 80, "", anyWave(50)},
	{"bosses10", "Boss Hunter", "Destroy 10 bosses", 100, "", func(m *Meta, w *World) bool { return m.BossKills >= 10 }},
	{"kills10k", "Exterminator", "Destroy 10,000 enemies", 60, "", func(m *Meta, w *World) bool { return m.Kills >= 10000 }},
	{"m_perks100", "Overclocker", "Draft 100 Overclocks", 80, "+1 REROLL PER RUN", func(m *Meta, w *World) bool { return m.PerksTaken >= 100 }},
	{"t3", "Deep Space", "Reach wave 10 on Tier 3", 150, "", waveOn(2, 10)},
	{"proto3", "Masochist", "Reach wave 25 with 3+ protocols", 200, "", func(m *Meta, w *World) bool {
		if w == nil || w.wave < 25 {
			return false
		}
		n := 0
		for _, on := range w.prot {
			if on {
				n++
			}
		}
		return n >= 3
	}},
	{"glass", "All In", "Reach wave 30 holding 2 Glass Cannons", 120, "", func(m *Meta, w *World) bool { return w != nil && w.wave >= 30 && w.perk("glass") >= 2 }},
	{"m_mods8", "Full Arsenal", "Unlock all 8 modules", 250, "+1 MODULE SLOT", func(m *Meta, w *World) bool { return modsOwned(m) >= len(modDefs) }},
	{"t4", "Event Horizon", "Reach wave 10 on Tier 4", 500, "", waveOn(3, 10)},
	{"w100", "Unbreakable", "Reach wave 100", 300, "", anyWave(100)},
	{"kills100k", "Annihilator", "Destroy 100,000 enemies", 400, "", func(m *Meta, w *World) bool { return m.Kills >= 100000 }},
	{"fusion6", "Grand Unified", "Discover all 6 fusions", 600, "", func(m *Meta, w *World) bool { return len(m.Fusions) >= 6 }},
	{"t5", "Supernova", "Reach wave 10 on Tier 5", 1500, "", waveOn(4, 10)},
	{"t6", "Apex Predator", "Reach wave 10 on Tier 6", 5000, "", waveOn(5, 10)},
	{"victory", "The Bastion Endures", "Reach wave 50 on Tier 6", 20000, "THE ENDING", func(m *Meta, w *World) bool { return m.Won }},
}

// checkMilestones awards any newly reached milestones and returns them.
func checkMilestones(m *Meta, w *World) []MileDef {
	var out []MileDef
	for _, d := range mileDefs {
		if m.Ach[d.ID] || !d.Check(m, w) {
			continue
		}
		m.Ach[d.ID] = true
		m.Cores += d.Cores
		m.CoresTotal += d.Cores
		out = append(out, d)
	}
	return out
}

// nextMilestone is the first unearned milestone, for the "next goal" HUD line.
func nextMilestone(m *Meta) *MileDef {
	for i := range mileDefs {
		if !m.Ach[mileDefs[i].ID] {
			return &mileDefs[i]
		}
	}
	return nil
}

func milesDone(m *Meta) int {
	n := 0
	for _, d := range mileDefs {
		if m.Ach[d.ID] {
			n++
		}
	}
	return n
}
