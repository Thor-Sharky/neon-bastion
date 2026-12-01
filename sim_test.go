package main

import (
	"math"
	"testing"
)

// greedy bot used for balance checks
func runBot(m *Meta, sector int, maxWave int) (int, float64) {
	w := NewWorld(m, sector, func(Sfx) {})
	m.AutoWave = true
	kinds := []TowerKind{TBlaster, TCannon, TBlaster, TFrost}
	if m.Has("laser") {
		kinds = append(kinds, TLaser)
	}
	if m.Has("tesla") {
		kinds = append(kinds, TTesla)
	}
	if m.Has("rail") {
		kinds = append(kinds, TRail)
	}
	// candidate cells sorted by path coverage
	type cell struct{ x, y, cov int }
	var cells []cell
	for x := 0; x < GridW; x++ {
		for y := 0; y < GridH; y++ {
			if w.blocked[x][y] {
				continue
			}
			c := 0
			for d := 0.0; d < w.pathLen; d += 12 {
				if w.posAt(d).Dist(gridCenter(x, y)) < 2.7*Tile {
					c++
				}
			}
			cells = append(cells, cell{x, y, c})
		}
	}
	for i := range cells {
		for j := i + 1; j < len(cells); j++ {
			if cells[j].cov > cells[i].cov {
				cells[i], cells[j] = cells[j], cells[i]
			}
		}
	}
	steps := 0
	for !w.over && w.wave < maxWave && steps < 60*60*120 {
		steps++
		if steps%30 == 0 {
			for {
				nb := len(w.towers)
				var cheapest *Tower
				cc := math.Inf(1)
				for _, t := range w.towers {
					if c := w.upgradeCost(t); c < cc {
						cc, cheapest = c, t
					}
				}
				k := kinds[nb%len(kinds)]
				bc := w.buildCost(k)
				if nb < 40 && (cheapest == nil || bc < cc*1.2) {
					if w.gold < bc {
						break
					}
					placed := false
					for _, c := range cells {
						if w.CanPlace(c.x, c.y) {
							w.Place(k, c.x, c.y)
							placed = true
							break
						}
					}
					if !placed {
						break
					}
				} else if cheapest != nil && w.gold >= cc {
					w.Upgrade(cheapest)
				} else {
					break
				}
			}
		}
		w.Step()
	}
	return w.wave, w.PendingCores()
}

func TestBalance(t *testing.T) {
	m := newMeta()
	for run := 0; run < 12; run++ {
		wave, cores := runBot(m, 0, 400)
		m.Cores += cores
		t.Logf("run %d: wave %d, cores +%v (bank %v) levels=%v", run, wave, cores, m.Cores, m.Levels)
		// spend: cheapest affordable upgrades
		for {
			bi := -1
			bc := math.Inf(1)
			for i, d := range metaDefs {
				l := m.L(d.ID)
				if d.Max > 0 && l >= d.Max {
					continue
				}
				if d.ID == "skip" || d.ID == "speed3" || d.ID == "speed5" || d.ID == "orbital" || d.ID == "overclock" || d.ID == "autoupg" {
					continue
				}
				if c := metaCost(d, l); c < bc {
					bc, bi = c, i
				}
			}
			if bi < 0 || m.Cores < bc {
				break
			}
			m.Cores -= bc
			m.Levels[metaDefs[bi].ID]++
		}
	}
}
