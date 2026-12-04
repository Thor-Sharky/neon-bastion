package main

import "math"

// ---------- Modules ----------

// cdFn ticks a module's cooldown; it returns true (and the level) when the module fires.
func (w *World) cdFn(id string, cdOf func(int) float64) (bool, int) {
	lv := w.modLv(id)
	if lv == 0 {
		return false, 0
	}
	w.modCD[id] -= dt
	if w.modCD[id] > 0 {
		return false, lv
	}
	w.modCD[id] = cdOf(lv)
	return true, lv
}

var modCDs = map[string]func(int) float64{"nova": novaCD, "missile": missileCD, "shock": shockCD, "ray": rayCD, "hole": holeCD}

func (w *World) ModCooldown(id string) (cur, max float64) {
	lv := w.modLv(id)
	f, ok := modCDs[id]
	if lv == 0 || !ok {
		return 0, 0
	}
	return math.Max(0, w.modCD[id]), f(lv)
}

func (w *World) orbitN() int {
	lv := w.modLv("orbit")
	if lv == 0 {
		return 0
	}
	return orbitBlades(lv) + 2*w.perk("m_orbit")
}

// rayAngles lists the directions of every active death-ray beam.
func (w *World) rayAngles() []float64 {
	a := []float64{w.rayAng}
	if w.perk("f_prism") > 0 {
		a = append(a, w.rayAng-0.45, w.rayAng+0.45)
	}
	if w.perk("m_ray") > 0 {
		n := len(a)
		for i := 0; i < n; i++ {
			a = append(a, a[i]+math.Pi)
		}
	}
	return a
}

func (w *World) shockwave(lv int, mul float64) {
	r := w.rng_()
	td := w.dmg()
	for _, e := range w.enemies {
		if !e.Dead && e.Pos.Dist(TowerPos) < r+e.Size {
			w.damage(e, td*shockDmg(lv)*mul, false, true, SrcShock)
			if !e.Boss && !e.Dead {
				e.Pos = e.Pos.Add(e.Pos.Sub(TowerPos).Norm().Mul(shockKnock))
			}
		}
	}
	w.shockT = 0.5
	w.emit(EvBlast, TowerPos, 3)
	for i := 0; i < 3; i++ {
		w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.4 + float64(i)*0.15, Max: 0.4 + float64(i)*0.15, Size: r * (1 + float64(i)*0.15), Col: modDefs[4].Col, Ring: true})
	}
	w.shake = math.Max(w.shake, 8)
	w.sfx(SfxBoom)
	if w.perk("f_gravity") > 0 {
		w.openHole(r * 1.4)
	}
}

// openHole places a singularity on the densest cluster within reach.
func (w *World) openHole(reach float64) bool {
	var best *Enemy
	bn := 0
	for _, e := range w.enemies {
		if e.Dead || e.Pos.Dist(TowerPos) > reach {
			continue
		}
		c := 0
		for _, o := range w.enemies {
			if o.Pos.Dist(e.Pos) < 120 {
				c++
			}
		}
		if c > bn {
			bn, best = c, e
		}
	}
	if best == nil {
		return false
	}
	w.holePos = best.Pos
	w.holeT = holeDur + 2*w.perkF("m_hole")
	w.sfx(SfxBoom)
	return true
}

func (w *World) updateModules() {
	td := w.dmg()
	r := w.rng_()
	// orbitals (continuous)
	if lv := w.modLv("orbit"); lv > 0 {
		w.orbAng += dt * 2.6
		n := w.orbitN()
		od := orbitDmg(lv) * td * (1 + 0.5*w.perkF("m_orbit"))
		tesla := w.perk("f_tesla") > 0
		frost := w.perk("f_frost") > 0
		for i := 0; i < n; i++ {
			a := w.orbAng + float64(i)*2*math.Pi/float64(n)
			p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(OrbitR))
			for _, e := range w.enemies {
				if e.Dead || e.OrbT > 0 || e.Pos.Dist(p) >= e.Size+10 {
					continue
				}
				e.OrbT = 0.35
				d := od
				if frost {
					if e.SlowT > 0 && e.SlowF < 1 {
						d *= 2
					}
					e.SlowF = math.Min(e.SlowF, 0.5)
					e.SlowT = math.Max(e.SlowT, 2)
				}
				w.damage(e, d, false, false, SrcOrbit)
				w.spark(e.Pos, modDefs[0].Col)
				if tesla && !e.Dead {
					w.arc(e, 2, d*0.6, SrcOrbit, modDefs[1].Col)
				}
			}
		}
	}
	if ok, lv := w.cdFn("nova", novaCD); ok {
		if w.nearest(TowerPos, r, nil) != nil {
			sl := novaSlow(lv)
			for _, e := range w.enemies {
				if !e.Dead && e.Pos.Dist(TowerPos) < r+e.Size {
					f := 1 - sl
					if e.Boss {
						f = 1 - sl*0.5
					}
					e.SlowF = math.Min(e.SlowF, f)
					e.SlowT = novaSlowDur
					w.damage(e, td*novaDmg(lv), false, true, SrcNova)
				}
			}
			w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.6, Max: 0.6, Size: r, Col: modDefs[2].Col, Ring: true})
			w.burst(TowerPos, modDefs[2].Col, 30, r*1.5, 2.5)
			w.emit(EvBlast, TowerPos, 1.2)
			w.sfx(SfxFrost)
		} else {
			w.modCD["nova"] = 0.5
		}
	}
	if ok, lv := w.cdFn("missile", missileCD); ok {
		n := missileCount(lv)
		any := false
		for i := 0; i < n; i++ {
			var tg *Enemy
			if len(w.enemies) > 0 {
				tg = w.enemies[w.rng.Intn(len(w.enemies))]
			}
			if tg == nil || tg.Dead {
				continue
			}
			any = true
			a := w.rng.Float64() * 2 * math.Pi
			w.projs = append(w.projs, &Proj{Pos: TowerPos, Vel: Vec{math.Cos(a), math.Sin(a)}.Mul(260), Target: tg, Dmg: td * missileDmg(lv), Speed: 420, Splash: missileSplah, Kind: 1, Col: modDefs[3].Col, Life: 4})
		}
		if any {
			w.sfx(SfxMissile)
		} else {
			w.modCD["missile"] = 0.5
		}
	}
	if ok, lv := w.cdFn("shock", shockCD); ok {
		if w.nearest(TowerPos, r, nil) != nil {
			w.shockwave(lv, 1)
			if w.perk("m_shock") > 0 {
				w.shock2T = 0.6
			}
		} else {
			w.modCD["shock"] = 0.5
		}
	}
	if w.shock2T > 0 {
		w.shock2T -= dt
		if w.shock2T <= 0 {
			w.shockwave(max(w.modLv("shock"), 1), 0.7)
		}
	}
	if ok, _ := w.cdFn("ray", rayCD); ok {
		if w.nearest(TowerPos, r*1.3, nil) != nil {
			w.rayT = rayDur
			w.rayAng = w.angle
			w.sfx(SfxLaser)
		} else {
			w.modCD["ray"] = 0.5
		}
	}
	if w.rayT > 0 {
		lv := max(w.modLv("ray"), 1)
		w.rayT -= dt
		w.rayAng += dt * 2 * math.Pi / rayDur
		dps := td * rayDPS(lv)
		if w.perk("f_prism") > 0 {
			dps *= 1.5
		}
		hit := map[*Enemy]bool{}
		for _, ang := range w.rayAngles() {
			end := TowerPos.Add(Vec{math.Cos(ang), math.Sin(ang)}.Mul(r * 1.3))
			for _, e := range w.enemies {
				if e.Dead || hit[e] || segDist(e.Pos, TowerPos, end) >= e.Size+8 {
					continue
				}
				hit[e] = true
				w.damage(e, dps*dt, false, true, SrcRay)
				if w.rng.Float64() < 0.2 {
					w.spark(e.Pos, modDefs[6].Col)
				}
			}
		}
	}
	if ok, _ := w.cdFn("hole", holeCD); ok {
		if !w.openHole(r * 1.4) {
			w.modCD["hole"] = 0.5
		}
	}
	if w.shockT > 0 {
		w.shockT -= dt
	}
}
