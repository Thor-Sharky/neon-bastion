package main

import (
	"image/color"
	"math"
)

// Supply caches drift across the arena now and then. The tower ignores them:
// the player has to click one before it escapes to claim a random reward.

const (
	CacheCash = iota
	CacheReroll
	CacheOD
	CacheFrenzy
	CacheStrike
	NumCache
)

var cacheNames = []string{"CASH WINDFALL", "+1 REROLL", "OVERDRIVE +50%", "FRENZY: +50% DAMAGE 15s", "STRIKE RECHARGED"}

type Cache struct {
	Pos, Vel Vec
	Age      float64
	Dead     bool
}

const cacheR = 22.0

func (w *World) updateCaches() {
	if w.frenzyT > 0 {
		w.frenzyT -= dt
	}
	// at most one cache per wave, from wave 3, at a random moment
	if w.wave >= 3 && len(w.caches) == 0 && w.waveT > 4 && w.waveT < 4+dt*1.5 && w.rng.Float64() < 0.4 {
		start := borderPoint(w.rng)
		end := Vec{ArenaX + ArenaW - (start.X - ArenaX), ArenaY + ArenaH - (start.Y - ArenaY)}
		end = end.Add(Vec{(w.rng.Float64() - 0.5) * 300, (w.rng.Float64() - 0.5) * 300})
		w.caches = append(w.caches, &Cache{Pos: start, Vel: end.Sub(start).Norm().Mul(75)})
	}
	n := 0
	for _, c := range w.caches {
		c.Age += dt
		c.Pos = c.Pos.Add(c.Vel.Mul(dt))
		out := c.Pos.X < ArenaX-40 || c.Pos.X > ArenaX+ArenaW+40 || c.Pos.Y < ArenaY-40 || c.Pos.Y > ArenaY+ArenaH+40
		if c.Dead || (out && c.Age > 2) || c.Age > 20 {
			continue
		}
		w.caches[n] = c
		n++
	}
	w.caches = w.caches[:n]
}

// CollectCache claims the cache under p, if any. Returns the reward kind or -1.
func (w *World) CollectCache(p Vec) int {
	for _, c := range w.caches {
		if c.Dead || c.Pos.Dist(p) > cacheR+8 {
			continue
		}
		c.Dead = true
		k := w.rng.Intn(NumCache)
		switch k {
		case CacheCash:
			v := math.Floor(float64(8+w.wave) * enemyDefs[EGrunt].Cash * cashScale(w.wave) * w.stat(UCash) * 1.5)
			w.cash += v
			w.cashEarned += v
			w.addText(c.Pos.Add(Vec{0, -40}), "+$"+fmtNum(v), colGold, true)
		case CacheReroll:
			w.rerolls++
		case CacheOD:
			w.od = math.Min(1, w.od+0.5)
		case CacheFrenzy:
			w.frenzyT = 15
		case CacheStrike:
			w.strikeCD = 0
		}
		w.cacheGot++
		w.meta.Caches++
		w.addText(c.Pos.Add(Vec{0, -22}), cacheNames[k], colGold, false)
		w.burst(c.Pos, colGold, 30, 240, 2.5)
		w.parts = append(w.parts, Particle{Pos: c.Pos, Life: 0.4, Max: 0.4, Size: 60, Col: colGold, Ring: true})
		w.emit(EvCoin, c.Pos, 1)
		w.sfx(SfxUpgrade)
		return k
	}
	return -1
}

var cacheCol = color.RGBA{0xc8, 0x7a, 0x14, 255} // deep amber: saturated yellow belongs to bombers and elites
