package main

import (
	"math"
	"strings"
	"testing"
)

func runBot(m *Meta) (int, float64) {
	w := NewWorld(m, m.Tier, func(Sfx) {})
	steps := 0
	for !w.over && steps < 60*60*90 {
		steps++
		if steps%30 == 0 {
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
		w.Step()
	}
	return w.wave, w.PendingCores()
}

func TestBalance(t *testing.T) {
	m := newMeta()
	for run := 0; run < 15; run++ {
		wave, cores := runBot(m)
		m.Cores += cores
		t.Logf("run %2d: wave %3d cores +%v  ws=%v mods=%v", run, wave, cores, m.Ws, m.Mods)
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
	}
}
