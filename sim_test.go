package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func runBot(m *Meta) (int, float64, *World) {
	w := NewWorld(m, m.Tier, func(Sfx) {})
	steps := 0
	for !w.over && steps < 60*60*45 {
		steps++
		if w.drafting {
			w.autoPick()
		}
		w.ActivateOD()
		if steps%30 == 0 {
			want := FrBalanced
			switch {
			case w.hp < w.maxHP()*0.4:
				want = FrBulwark
			case w.bossAlive():
				want = FrSiege
			case len(w.enemies) > 25:
				want = FrRapid
			}
			w.SetFrame(want)
		}
		for _, c := range w.caches {
			if c.Age > 1.5 && c.Age <= 1.5+dt && w.rng.Float64() < 0.7 {
				w.CollectCache(c.Pos)
			}
		}
		if w.StrikeReady() && len(w.enemies) > 3 {
			best, bn := w.enemies[0], 0
			for _, e := range w.enemies {
				c := 0
				for _, o := range w.enemies {
					if o.Pos.Dist(e.Pos) < strikeR {
						c++
					}
				}
				if c > bn {
					best, bn = e, c
				}
			}
			w.CallStrike(best.Pos)
		}
		if steps%30 == 0 {
			botBuy(w)
		}
		w.Step()
	}
	return w.wave, w.PendingCores(), w
}

func TestBalance(t *testing.T) {
	m := newMeta()
	for run := 0; run < nRuns(); run++ {
		wave, cores, w := runBot(m)
		m.Cores += cores
		m.Runs++
		ms := checkMilestones(m, w)
		fmt.Printf("run %2d: T%d wave %3d  %4.1f min  cores +%-6v miles %d  perks %d\n", run, m.Tier+1, wave, w.time/60, cores, len(ms), len(w.perkLog))
		_ = t
		if os.Getenv("NB_SRC") != "" {
			for k := 0; k < NumSrc; k++ {
				if w.dmgBy[k] > w.dmgDealt*0.03 {
					fmt.Printf("      %-16s %3.0f%%\n", srcNames[k], 100*w.dmgBy[k]/w.dmgDealt)
				}
			}
			fmt.Printf("      lv=%v ws_dmg=%d ws_hp=%d mods=%v\n", w.lv, m.W("w_dmg"), m.W("w_hp"), m.Mods)
		}
		// climb tiers: play the highest unlocked tier
		// move up a tier once the current one is comfortable (wave 30+)
		if m.Tier+1 < len(tierDefs) && m.TierUnlocked(m.Tier+1) && m.Best[m.Tier] >= 30 {
			m.Tier++
		}
		for {
			type opt struct {
				cost float64
				do   func()
			}
			var best *opt
			for _, d := range wsDefs {
				d := d
				l := m.W(d.ID)
				if d.Max > 0 && l >= d.Max {
					continue
				}
				if d.ID == "w_auto" || strings.HasPrefix(d.ID, "w_speed") {
					continue
				}
				c := geoCost(d.Base, d.Growth, l)
				if best == nil || c < best.cost {
					best = &opt{c, func() { m.Ws[d.ID]++ }}
				}
			}
			for _, d := range modDefs {
				d := d
				l := m.Mod(d.ID)
				var c float64
				if l == 0 {
					c = d.Unlock
				} else if l < d.Max {
					c = geoCost(d.UpBase, d.UpGrow, l-1)
				} else {
					continue
				}
				if best == nil || c < best.cost {
					best = &opt{c, func() { m.Mods[d.ID]++ }}
				}
			}
			if best == nil || m.Cores < best.cost {
				break
			}
			m.Cores -= best.cost
			best.do()
		}
		for _, d := range modDefs {
			if m.Mod(d.ID) > 0 && !m.IsEquipped(d.ID) {
				m.ToggleEquip(d.ID)
			}
		}
		checkMilestones(m, nil)
	}
}

func botBuy(w *World) {
	for {
		best := Upg(-1)
		bc := math.Inf(1)
		for u := Upg(0); u < NumUpg; u++ {
			if w.Maxed(u) {
				continue
			}
			c := w.UpgCost(u, w.lv[u])
			// weight core stats
			switch u {
			case UDamage, UHealth, URegen, URate:
				c *= 0.6
			case UCoreBonus, UFree, UInterest:
				c *= 3
			}
			if c < bc {
				bc, best = c, u
			}
		}
		if best < 0 || w.cash < w.UpgCost(best, w.lv[best]) {
			break
		}
		w.Buy(best, 1)
	}
}

func nRuns() int {
	if v := os.Getenv("NB_RUNS"); v != "" {
		n, _ := strconv.Atoi(v)
		return n
	}
	return 30
}
