package main

import (
	"image/color"
	"math"
	"math/rand"
	"sort"
)

const (
	Tile   = 48.0
	MapX   = 0.0
	MapY   = 48.0
	GridW  = 20
	GridH  = 14
	dt     = 1.0 / 60.0
	MapW   = GridW * Tile
	MapH   = GridH * Tile
	ScreenW = 1280
	ScreenH = 720
)

type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec         { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec         { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(s float64) Vec     { return Vec{a.X * s, a.Y * s} }
func (a Vec) Len() float64          { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64    { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func (a Vec) Norm() Vec             { l := a.Len(); if l == 0 { return Vec{} }; return Vec{a.X / l, a.Y / l} }

type Enemy struct {
	Kind   EnemyKind
	Pos    Vec
	Dist   float64
	HP     float64
	MaxHP  float64
	Speed  float64
	Gold   float64
	Armor  float64
	Size   float64
	SlowT  float64
	SlowF  float64
	Hit    float64
	Dead   bool
	Spin   float64
	Boss   bool
}

type Tower struct {
	Kind     TowerKind
	GX, GY   int
	Pos      Vec
	Level    int
	Spent    float64
	CD       float64
	Angle    float64
	Lock     *Enemy
	Ramp     float64
	Kills    int
	Mode     int // 0 first,1 last,2 strong,3 close
	Flash    float64
	Pulse    float64
}

type Proj struct {
	Pos    Vec
	Target *Enemy
	Last   Vec
	Speed  float64
	Dmg    float64
	Splash float64
	Src    *Tower
	Col    color.RGBA
	Dead   bool
}

type Particle struct {
	Pos, Vel Vec
	Life     float64
	Max      float64
	Size     float64
	Col      color.RGBA
	Ring     bool
}

type FloatText struct {
	Pos  Vec
	Text string
	Life float64
	Col  color.RGBA
	Big  bool
}

type Beam struct {
	Pts  []Vec
	Life float64
	Max  float64
	Col  color.RGBA
	W    float64
}

type Spawn struct {
	Kind  EnemyKind
	Delay float64
}

type Sfx int

const (
	SfxShoot Sfx = iota
	SfxCannon
	SfxZap
	SfxPop
	SfxCoin
	SfxBuild
	SfxUpgrade
	SfxLeak
	SfxWave
	SfxBossDie
	SfxBoom
	SfxClick
	SfxFrost
	SfxRail
	SfxError
	NumSfx
)

type World struct {
	meta    *Meta
	sector  int
	path    []Vec
	pathLen float64
	blocked [GridW][GridH]bool
	grid    [GridW][GridH]*Tower

	towers  []*Tower
	enemies []*Enemy
	projs   []*Proj
	parts   []Particle
	texts   []FloatText
	beams   []Beam

	gold        float64
	lives       int
	wave        int
	inWave      bool
	queue       []Spawn
	spawnT      float64
	autoT       float64
	time        float64
	runCores    float64
	kills       int
	shake       float64
	over        bool
	overclockT  float64
	overclockCD float64
	orbitalCD   float64
	autoUpgT    float64
	waveFlash   float64
	leakFlash   float64

	sfx func(Sfx)
	rng *rand.Rand
}

func gridCenter(gx, gy int) Vec {
	return Vec{MapX + (float64(gx)+0.5)*Tile, MapY + (float64(gy)+0.5)*Tile}
}

func NewWorld(m *Meta, sector int, sfx func(Sfx)) *World {
	w := &World{meta: m, sector: sector, sfx: sfx, rng: rand.New(rand.NewSource(rand.Int63()))}
	sec := sectors[sector]
	for _, p := range sec.Way {
		w.path = append(w.path, gridCenter(p[0], p[1]))
	}
	for i := 1; i < len(w.path); i++ {
		w.pathLen += w.path[i].Dist(w.path[i-1])
		a, b := sec.Way[i-1], sec.Way[i]
		dx, dy := sign(b[0]-a[0]), sign(b[1]-a[1])
		x, y := a[0], a[1]
		for {
			if x >= 0 && x < GridW && y >= 0 && y < GridH {
				w.blocked[x][y] = true
			}
			if x == b[0] && y == b[1] {
				break
			}
			x += dx
			y += dy
		}
	}
	w.lives = m.StartLives()
	w.wave = m.StartWave() - 1
	w.gold = m.StartGold()
	if w.wave > 0 {
		// compensate skipped waves
		w.gold += 55 * float64(w.wave) * goldScale(w.wave) * sectors[sector].GoldMul * m.GoldMul()
	}
	return w
}

func sign(v int) int {
	if v > 0 {
		return 1
	} else if v < 0 {
		return -1
	}
	return 0
}

func (w *World) posAt(d float64) Vec {
	if d <= 0 {
		return w.path[0]
	}
	for i := 1; i < len(w.path); i++ {
		l := w.path[i].Dist(w.path[i-1])
		if d <= l {
			return w.path[i-1].Add(w.path[i].Sub(w.path[i-1]).Mul(d / l))
		}
		d -= l
	}
	return w.path[len(w.path)-1]
}

// ---------- Tower stats ----------

func (w *World) costMul() float64 { return w.meta.CostMul() }

func (w *World) buildCost(k TowerKind) float64 {
	n := 0
	for _, t := range w.towers {
		if t.Kind == k {
			n++
		}
	}
	extra := 1.0
	if k == TMint {
		extra = math.Pow(1.6, float64(n)) // mints get pricier
	}
	return math.Floor(towerDefs[k].Cost * w.costMul() * extra)
}

func (w *World) upgradeCost(t *Tower) float64 {
	return math.Floor(towerDefs[t.Kind].Cost * 0.85 * math.Pow(1.55, float64(t.Level-1)) * w.costMul())
}

func (w *World) towerDmg(t *Tower) float64 {
	d := towerDefs[t.Kind].Dmg * math.Pow(1.5, float64(t.Level-1)) * w.meta.DmgMul()
	d *= 1 + 0.1*float64(rankFor(t.Kills))
	return d
}

func (w *World) towerRate(t *Tower) float64 {
	r := towerDefs[t.Kind].Rate * (1 + 0.04*float64(t.Level-1)) * w.meta.RateMul()
	if w.overclockT > 0 {
		r *= 2
	}
	return r
}

func (w *World) towerRange(t *Tower) float64 {
	return w.rangeFor(t.Kind, t.Level)
}

func (w *World) rangeFor(k TowerKind, lvl int) float64 {
	r := towerDefs[k].Range * math.Min(1.4, 1+0.02*float64(lvl-1)) * w.meta.RangeMul()
	return r * Tile
}

func (w *World) slowFor(t *Tower) float64 {
	return math.Min(0.75, 0.35+0.025*float64(t.Level-1))
}

func (w *World) chainsFor(t *Tower) int { return 3 + (t.Level-1)/3 }

func (w *World) mintIncome(t *Tower) float64 {
	return math.Floor(22 * math.Pow(1.48, float64(t.Level-1)) * math.Sqrt(goldScale(w.wave)) * w.meta.GoldMul())
}

func (w *World) sellValue(t *Tower) float64 { return math.Floor(t.Spent * 0.7) }

// ---------- Actions ----------

func (w *World) CanPlace(gx, gy int) bool {
	return gx >= 0 && gy >= 0 && gx < GridW && gy < GridH && !w.blocked[gx][gy] && w.grid[gx][gy] == nil
}

func (w *World) Place(k TowerKind, gx, gy int) *Tower {
	c := w.buildCost(k)
	if !w.CanPlace(gx, gy) || w.gold < c {
		return nil
	}
	w.gold -= c
	t := &Tower{Kind: k, GX: gx, GY: gy, Pos: gridCenter(gx, gy), Level: 1, Spent: c, Angle: -math.Pi / 2}
	w.towers = append(w.towers, t)
	w.grid[gx][gy] = t
	w.burst(t.Pos, towerDefs[k].Col, 18, 120, 3)
	w.ring(t.Pos, towerDefs[k].Col, 40)
	w.sfx(SfxBuild)
	return t
}

func (w *World) Upgrade(t *Tower) bool {
	c := w.upgradeCost(t)
	if w.gold < c {
		return false
	}
	w.gold -= c
	t.Spent += c
	t.Level++
	t.Flash = 0.4
	w.ring(t.Pos, towerDefs[t.Kind].Col, 34)
	w.burst(t.Pos, towerDefs[t.Kind].Col, 10, 90, 2.5)
	return true
}

func (w *World) Sell(t *Tower) {
	w.gold += w.sellValue(t)
	w.addText(t.Pos, "+"+fmtNum(w.sellValue(t)), color.RGBA{255, 220, 80, 255}, false)
	w.grid[t.GX][t.GY] = nil
	for i, o := range w.towers {
		if o == t {
			w.towers = append(w.towers[:i], w.towers[i+1:]...)
			break
		}
	}
	w.burst(t.Pos, color.RGBA{200, 200, 200, 255}, 16, 100, 2.5)
	w.sfx(SfxCoin)
}

func (w *World) CanStartWave() bool { return !w.over && len(w.queue) == 0 }

func (w *World) StartWave() {
	if !w.CanStartWave() {
		return
	}
	w.wave++
	w.inWave = true
	w.queue = w.buildWave(w.wave)
	w.spawnT = 0.3
	w.waveFlash = 2.5
	if w.wave%10 == 0 {
		w.sfx(SfxBossDie)
	} else {
		w.sfx(SfxWave)
	}
}

func (w *World) buildWave(n int) []Spawn {
	r := rand.New(rand.NewSource(int64(n*7919 + w.sector*31)))
	var q []Spawn
	count := 7 + int(float64(n)*0.9)
	if count > 45 {
		count = 45
	}
	gap := math.Max(0.32, 0.75-float64(n)*0.006)
	if n%10 == 0 {
		esc := count / 2
		for i := 0; i < esc; i++ {
			q = append(q, Spawn{EDrone, gap})
		}
		bosses := 1 + n/50
		for i := 0; i < bosses; i++ {
			q = append(q, Spawn{EBoss, 1.5})
		}
		return q
	}
	if n%4 == 0 && n >= 4 {
		for i := 0; i < count*3; i++ {
			q = append(q, Spawn{ESwarm, gap * 0.33})
		}
		return q
	}
	for i := 0; i < count; i++ {
		k := EDrone
		roll := r.Float64()
		switch {
		case n >= 3 && roll < 0.25:
			k = EDart
		case n >= 6 && roll < 0.42:
			k = EBrute
		case n >= 9 && roll < 0.58:
			k = ESplitter
		}
		if n%5 == 0 && n >= 5 && i%2 == 0 {
			k = EBrute
		}
		d := gap
		if k == EBrute {
			d *= 1.3
		}
		q = append(q, Spawn{k, d})
	}
	return q
}

func (w *World) spawn(k EnemyKind, dist float64) *Enemy {
	def := enemyDefs[k]
	sec := sectors[w.sector]
	hp := def.HP * hpScale(w.wave) * sec.HPMul
	if w.wave > 45 { // waves stop growing in count, grow in toughness instead
		hp *= 1 + float64(w.wave-45)*0.02
	}
	e := &Enemy{
		Kind: k, Dist: dist, HP: hp, MaxHP: hp,
		Speed: def.Speed * (1 + math.Min(float64(w.wave), 120)*0.003),
		Gold:  def.Gold * goldScale(w.wave) * sec.GoldMul * w.meta.GoldMul(),
		Armor: def.Armor, Size: def.Size, SlowF: 1, Boss: k == EBoss,
		Spin: w.rng.Float64() * 6,
	}
	e.Pos = w.posAt(dist)
	w.enemies = append(w.enemies, e)
	return e
}

func (w *World) Orbital(p Vec) bool {
	if !w.meta.Has("orbital") || w.orbitalCD > 0 {
		return false
	}
	w.orbitalCD = 40
	dmg := enemyDefs[EDrone].HP * hpScale(w.wave) * sectors[w.sector].HPMul * 12
	rad := 2.6 * Tile
	for _, e := range w.enemies {
		if !e.Dead && e.Pos.Dist(p) < rad+e.Size {
			w.damage(e, dmg, nil, true)
		}
	}
	w.shake = 14
	for i := 0; i < 3; i++ {
		w.parts = append(w.parts, Particle{Pos: p, Life: 0.5 + float64(i)*0.2, Max: 0.5 + float64(i)*0.2, Size: rad * (1 + float64(i)*0.3), Col: color.RGBA{255, 160, 60, 255}, Ring: true})
	}
	w.burst(p, color.RGBA{255, 200, 80, 255}, 80, 400, 4)
	w.burst(p, color.RGBA{255, 80, 40, 255}, 50, 250, 5)
	w.beams = append(w.beams, Beam{Pts: []Vec{{p.X, MapY}, p}, Life: 0.35, Max: 0.35, Col: color.RGBA{255, 220, 150, 255}, W: 22})
	w.sfx(SfxBoom)
	return true
}

func (w *World) Overclock() bool {
	if !w.meta.Has("overclock") || w.overclockCD > 0 {
		return false
	}
	w.overclockT = 8
	w.overclockCD = 55
	for _, t := range w.towers {
		w.ring(t.Pos, color.RGBA{255, 255, 255, 255}, 30)
	}
	w.sfx(SfxUpgrade)
	return true
}

// ---------- Simulation ----------

func (w *World) Step() {
	if w.over {
		w.updateFX()
		return
	}
	w.time += dt
	if w.overclockT > 0 {
		w.overclockT -= dt
	}
	if w.overclockCD > 0 {
		w.overclockCD -= dt
	}
	if w.orbitalCD > 0 {
		w.orbitalCD -= dt
	}
	if w.waveFlash > 0 {
		w.waveFlash -= dt
	}
	if w.leakFlash > 0 {
		w.leakFlash -= dt
	}

	// spawning
	if len(w.queue) > 0 {
		w.spawnT -= dt
		for len(w.queue) > 0 && w.spawnT <= 0 {
			s := w.queue[0]
			w.queue = w.queue[1:]
			w.spawn(s.Kind, 0)
			if len(w.queue) > 0 {
				w.spawnT += w.queue[0].Delay
			}
		}
	}

	// enemies
	for _, e := range w.enemies {
		if e.Dead {
			continue
		}
		if e.SlowT > 0 {
			e.SlowT -= dt
			if e.SlowT <= 0 {
				e.SlowF = 1
			}
		}
		if e.Hit > 0 {
			e.Hit -= dt
		}
		e.Spin += dt * (1 + e.Speed)
		e.Dist += e.Speed * Tile * e.SlowF * dt
		e.Pos = w.posAt(e.Dist)
		if e.Dist >= w.pathLen {
			e.Dead = true
			loss := 1
			if e.Boss {
				loss = 5
			}
			w.lives -= loss
			w.leakFlash = 0.5
			w.shake = math.Max(w.shake, 6)
			w.burst(e.Pos, color.RGBA{255, 40, 40, 255}, 20, 160, 3)
			w.sfx(SfxLeak)
			if w.lives <= 0 {
				w.lives = 0
				w.over = true
			}
		}
	}

	// towers
	for _, t := range w.towers {
		w.updateTower(t)
	}

	// projectiles
	for _, p := range w.projs {
		if p.Dead {
			continue
		}
		dest := p.Last
		if p.Target != nil && !p.Target.Dead {
			dest = p.Target.Pos
			p.Last = dest
		}
		d := dest.Sub(p.Pos)
		step := p.Speed * dt
		if d.Len() <= step+4 {
			p.Dead = true
			w.impact(p, dest)
		} else {
			p.Pos = p.Pos.Add(d.Norm().Mul(step))
		}
	}

	// cleanup
	w.enemies = filterEnemies(w.enemies)
	n := 0
	for _, p := range w.projs {
		if !p.Dead {
			w.projs[n] = p
			n++
		}
	}
	w.projs = w.projs[:n]

	// wave end
	if w.inWave && len(w.queue) == 0 && len(w.enemies) == 0 && !w.over {
		w.waveClear()
	}
	if !w.inWave && w.meta.AutoWave && !w.over {
		w.autoT += dt
		if w.autoT > 1.2 {
			w.autoT = 0
			w.StartWave()
		}
	}

	// auto upgrader
	if w.meta.AutoUpg && w.meta.Has("autoupg") {
		w.autoUpgT += dt
		if w.autoUpgT > 0.4 {
			w.autoUpgT = 0
			var best *Tower
			bc := math.Inf(1)
			for _, t := range w.towers {
				if c := w.upgradeCost(t); c < bc {
					bc, best = c, t
				}
			}
			if best != nil && w.gold >= bc {
				w.Upgrade(best)
				w.sfx(SfxUpgrade)
			}
		}
	}

	w.updateFX()
}

func filterEnemies(es []*Enemy) []*Enemy {
	n := 0
	for _, e := range es {
		if !e.Dead {
			es[n] = e
			n++
		}
	}
	for i := n; i < len(es); i++ {
		es[i] = nil
	}
	return es[:n]
}

func (w *World) waveClear() {
	w.inWave = false
	w.autoT = 0
	bonus := math.Floor(12 * goldScale(w.wave) * sectors[w.sector].GoldMul * w.meta.GoldMul())
	cap := 400 * goldScale(w.wave) * sectors[w.sector].GoldMul
	interest := math.Floor(math.Min(w.gold*w.meta.Interest(), cap))
	w.gold += bonus + interest
	mid := Vec{MapX + MapW/2, MapY + MapH/2 - 40}
	w.addText(mid, "WAVE "+itoa(w.wave)+" CLEAR  +"+fmtNum(bonus+interest), color.RGBA{120, 255, 200, 255}, true)
	for _, t := range w.towers {
		if t.Kind == TMint {
			inc := w.mintIncome(t)
			w.gold += inc
			t.Flash = 0.5
			w.addText(t.Pos.Add(Vec{0, -20}), "+"+fmtNum(inc), color.RGBA{120, 255, 140, 255}, false)
			w.burst(t.Pos, color.RGBA{120, 255, 140, 255}, 12, 90, 2.5)
		}
	}
	if w.wave > w.meta.Best[w.sector] {
		w.meta.Best[w.sector] = w.wave
	}
	w.sfx(SfxCoin)
}

func (w *World) inRange(t *Tower, r float64) []*Enemy {
	var out []*Enemy
	for _, e := range w.enemies {
		if !e.Dead && e.Pos.Dist(t.Pos) <= r+e.Size*0.5 {
			out = append(out, e)
		}
	}
	return out
}

func (w *World) pickTarget(t *Tower, r float64) *Enemy {
	var best *Enemy
	bv := math.Inf(-1)
	for _, e := range w.enemies {
		if e.Dead {
			continue
		}
		d := e.Pos.Dist(t.Pos)
		if d > r+e.Size*0.5 {
			continue
		}
		var v float64
		switch t.Mode {
		case 0:
			v = e.Dist
		case 1:
			v = -e.Dist
		case 2:
			v = e.HP
		case 3:
			v = -d
		}
		if v > bv {
			bv, best = v, e
		}
	}
	return best
}

func (w *World) updateTower(t *Tower) {
	if t.Flash > 0 {
		t.Flash -= dt
	}
	if t.Pulse > 0 {
		t.Pulse -= dt
	}
	def := towerDefs[t.Kind]
	r := w.towerRange(t)
	switch t.Kind {
	case TMint:
		t.Angle += dt
		return
	case TLaser:
		if t.Lock == nil || t.Lock.Dead || t.Lock.Pos.Dist(t.Pos) > r+t.Lock.Size*0.5 {
			nt := w.pickTarget(t, r)
			if nt != t.Lock {
				t.Ramp = 0
			}
			t.Lock = nt
		}
		if t.Lock == nil {
			t.Ramp = math.Max(0, t.Ramp-dt*2)
			return
		}
		t.Ramp = math.Min(4, t.Ramp+dt*1.2*w.meta.RateMul())
		t.Angle = math.Atan2(t.Lock.Pos.Y-t.Pos.Y, t.Lock.Pos.X-t.Pos.X)
		mult := 1.0
		if w.overclockT > 0 {
			mult = 2
		}
		w.damage(t.Lock, w.towerDmg(t)*(1+t.Ramp)*dt*mult, t, true)
		if w.rng.Float64() < 0.3 {
			w.spark(t.Lock.Pos, def.Col)
		}
		return
	}
	if t.CD > 0 {
		t.CD -= dt
		return
	}
	if t.Kind == TFrost {
		targets := w.inRange(t, r)
		if len(targets) == 0 {
			return
		}
		t.CD = 1 / w.towerRate(t)
		t.Pulse = 0.4
		dmg := w.towerDmg(t)
		sl := w.slowFor(t)
		for _, e := range targets {
			f := 1 - sl
			if e.Boss {
				f = 1 - sl*0.5
			}
			if f < e.SlowF || e.SlowT <= 0 {
				e.SlowF = math.Min(f, e.SlowF)
			}
			e.SlowT = 1.6
			w.damage(e, dmg, t, false)
		}
		w.parts = append(w.parts, Particle{Pos: t.Pos, Life: 0.45, Max: 0.45, Size: r, Col: def.Col, Ring: true})
		w.sfx(SfxFrost)
		return
	}
	tg := w.pickTarget(t, r)
	if tg == nil {
		return
	}
	t.Angle = math.Atan2(tg.Pos.Y-t.Pos.Y, tg.Pos.X-t.Pos.X)
	t.CD = 1 / w.towerRate(t)
	t.Pulse = 0.12
	dir := Vec{math.Cos(t.Angle), math.Sin(t.Angle)}
	muzzle := t.Pos.Add(dir.Mul(18))
	switch t.Kind {
	case TBlaster:
		w.projs = append(w.projs, &Proj{Pos: muzzle, Target: tg, Last: tg.Pos, Speed: 640, Dmg: w.towerDmg(t), Src: t, Col: def.Col})
		w.sfx(SfxShoot)
	case TCannon:
		w.projs = append(w.projs, &Proj{Pos: muzzle, Target: tg, Last: tg.Pos, Speed: 380, Dmg: w.towerDmg(t), Splash: 1.25 * Tile, Src: t, Col: def.Col})
		w.sfx(SfxCannon)
	case TTesla:
		hit := map[*Enemy]bool{}
		cur := tg
		pts := []Vec{t.Pos.Add(Vec{0, -14})}
		dmg := w.towerDmg(t)
		for i := 0; i < w.chainsFor(t) && cur != nil; i++ {
			hit[cur] = true
			pts = append(pts, cur.Pos)
			w.damage(cur, dmg, t, false)
			dmg *= 0.85
			var nx *Enemy
			nd := 2.2 * Tile
			for _, e := range w.enemies {
				if !e.Dead && !hit[e] {
					if d := e.Pos.Dist(cur.Pos); d < nd {
						nd, nx = d, e
					}
				}
			}
			cur = nx
		}
		w.beams = append(w.beams, Beam{Pts: jagged(pts, w.rng), Life: 0.18, Max: 0.18, Col: def.Col, W: 2.5})
		w.sfx(SfxZap)
	case TRail:
		end := t.Pos.Add(dir.Mul(r))
		dmg := w.towerDmg(t)
		for _, e := range w.enemies {
			if e.Dead {
				continue
			}
			if segDist(e.Pos, t.Pos, end) < e.Size+6 {
				w.damage(e, dmg, t, true)
			}
		}
		w.beams = append(w.beams, Beam{Pts: []Vec{muzzle, end}, Life: 0.3, Max: 0.3, Col: def.Col, W: 5})
		w.burst(muzzle, def.Col, 8, 160, 2)
		w.shake = math.Max(w.shake, 2)
		w.sfx(SfxRail)
	}
}

func segDist(p, a, b Vec) float64 {
	ab := b.Sub(a)
	l2 := ab.X*ab.X + ab.Y*ab.Y
	if l2 == 0 {
		return p.Dist(a)
	}
	t := ((p.X-a.X)*ab.X + (p.Y-a.Y)*ab.Y) / l2
	t = math.Max(0, math.Min(1, t))
	return p.Dist(a.Add(ab.Mul(t)))
}

func jagged(pts []Vec, r *rand.Rand) []Vec {
	out := []Vec{pts[0]}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		segs := 4
		n := b.Sub(a)
		perp := Vec{-n.Y, n.X}.Norm()
		for s := 1; s < segs; s++ {
			f := float64(s) / float64(segs)
			out = append(out, a.Add(n.Mul(f)).Add(perp.Mul((r.Float64()-0.5)*14)))
		}
		out = append(out, b)
	}
	return out
}

func (w *World) impact(p *Proj, at Vec) {
	if p.Splash > 0 {
		for _, e := range w.enemies {
			if !e.Dead && e.Pos.Dist(at) <= p.Splash+e.Size*0.5 {
				w.damage(e, p.Dmg, p.Src, false)
			}
		}
		w.parts = append(w.parts, Particle{Pos: at, Life: 0.3, Max: 0.3, Size: p.Splash, Col: p.Col, Ring: true})
		w.burst(at, p.Col, 14, 150, 3)
		w.shake = math.Max(w.shake, 1.5)
	} else if p.Target != nil && !p.Target.Dead {
		w.damage(p.Target, p.Dmg, p.Src, false)
		w.spark(at, p.Col)
	}
}

func (w *World) damage(e *Enemy, dmg float64, src *Tower, pierce bool) {
	if e.Dead {
		return
	}
	crit := false
	if src != nil && src.Kind != TLaser && w.rng.Float64() < w.meta.Crit() {
		dmg *= 3
		crit = true
	}
	if !pierce {
		dmg *= 1 - e.Armor
	}
	e.HP -= dmg
	e.Hit = 0.08
	if crit && dmg > e.MaxHP*0.05 {
		w.addText(e.Pos.Add(Vec{0, -e.Size}), fmtNum(dmg)+"!", color.RGBA{255, 255, 120, 255}, false)
	}
	if e.HP <= 0 {
		w.kill(e, src)
	}
}

func (w *World) kill(e *Enemy, src *Tower) {
	e.Dead = true
	w.kills++
	w.meta.TotalKills++
	if src != nil {
		src.Kills++
	}
	w.gold += e.Gold
	def := enemyDefs[e.Kind]
	w.burst(e.Pos, def.Col, int(6+e.Size), 60+e.Size*6, 2.5)
	if e.Kind == ESplitter {
		for i := 0; i < 2; i++ {
			c := w.spawn(EShard, math.Max(0, e.Dist-float64(i)*14))
			c.HP = e.MaxHP * 0.3
			c.MaxHP = c.HP
		}
	}
	if e.Boss {
		cores := math.Floor((1+float64(w.wave)/10)*sectors[w.sector].CoreMul) * 1
		w.runCores += cores
		w.addText(e.Pos.Add(Vec{0, -30}), "+"+fmtNum(cores)+" CORES", color.RGBA{90, 230, 255, 255}, true)
		w.shake = 12
		w.burst(e.Pos, color.RGBA{255, 255, 255, 255}, 60, 320, 4)
		w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.6, Max: 0.6, Size: 120, Col: def.Col, Ring: true})
		w.sfx(SfxBossDie)
	} else {
		w.sfx(SfxPop)
	}
	if len(w.texts) < 60 && (e.Boss || w.rng.Float64() < 0.5) {
		w.addText(e.Pos, "+"+fmtNum(e.Gold), color.RGBA{255, 215, 70, 255}, false)
	}
}

// ---------- FX ----------

func (w *World) burst(p Vec, c color.RGBA, n int, speed, size float64) {
	for i := 0; i < n && len(w.parts) < 1800; i++ {
		a := w.rng.Float64() * math.Pi * 2
		s := speed * (0.3 + w.rng.Float64()*0.7)
		l := 0.3 + w.rng.Float64()*0.5
		w.parts = append(w.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: size * (0.5 + w.rng.Float64()), Col: c})
	}
}

func (w *World) spark(p Vec, c color.RGBA) { w.burst(p, c, 3, 90, 1.8) }

func (w *World) ring(p Vec, c color.RGBA, r float64) {
	w.parts = append(w.parts, Particle{Pos: p, Life: 0.35, Max: 0.35, Size: r, Col: c, Ring: true})
}

func (w *World) addText(p Vec, s string, c color.RGBA, big bool) {
	l := 0.9
	if big {
		l = 2.0
	}
	w.texts = append(w.texts, FloatText{Pos: p, Text: s, Life: l, Col: c, Big: big})
}

func (w *World) updateFX() {
	n := 0
	for i := range w.parts {
		p := &w.parts[i]
		p.Life -= dt
		if p.Life <= 0 {
			continue
		}
		p.Pos = p.Pos.Add(p.Vel.Mul(dt))
		p.Vel = p.Vel.Mul(0.93)
		w.parts[n] = *p
		n++
	}
	w.parts = w.parts[:n]
	n = 0
	for i := range w.texts {
		t := &w.texts[i]
		t.Life -= dt
		if t.Life <= 0 {
			continue
		}
		if t.Big {
			t.Pos.Y -= 12 * dt
		} else {
			t.Pos.Y -= 40 * dt
		}
		w.texts[n] = *t
		n++
	}
	w.texts = w.texts[:n]
	n = 0
	for i := range w.beams {
		b := &w.beams[i]
		b.Life -= dt
		if b.Life > 0 {
			w.beams[n] = *b
			n++
		}
	}
	w.beams = w.beams[:n]
	w.shake *= 0.9
	if w.shake < 0.1 {
		w.shake = 0
	}
}

// ---------- Run summary ----------

func (w *World) PendingCores() float64 {
	cleared := w.wave
	if w.inWave {
		cleared--
	}
	return math.Floor((coresForWave(cleared, w.sector)+w.runCores)*w.meta.CoreMul())
}

func (w *World) ToSave() *RunSave {
	rs := &RunSave{Sector: w.sector, Wave: w.wave, Gold: w.gold, Lives: w.lives, Cores: w.runCores, Kills: w.kills}
	if w.inWave {
		rs.Wave--
	}
	for _, t := range w.towers {
		rs.Towers = append(rs.Towers, TowerSave{t.Kind, t.GX, t.GY, t.Level, t.Spent, t.Kills, t.Mode})
	}
	return rs
}

func LoadWorld(m *Meta, rs *RunSave, sfx func(Sfx)) *World {
	w := NewWorld(m, rs.Sector, sfx)
	w.wave, w.gold, w.lives, w.runCores, w.kills = rs.Wave, rs.Gold, rs.Lives, rs.Cores, rs.Kills
	for _, ts := range rs.Towers {
		if ts.GX < 0 || ts.GY < 0 || ts.GX >= GridW || ts.GY >= GridH || w.grid[ts.GX][ts.GY] != nil {
			continue
		}
		t := &Tower{Kind: ts.Kind, GX: ts.GX, GY: ts.GY, Pos: gridCenter(ts.GX, ts.GY), Level: ts.Level, Spent: ts.Spent, Kills: ts.Kills, Mode: ts.Mode, Angle: -math.Pi / 2}
		w.towers = append(w.towers, t)
		w.grid[ts.GX][ts.GY] = t
	}
	return w
}

// sorted copy of towers by y for drawing
func (w *World) sortedTowers() []*Tower {
	out := append([]*Tower(nil), w.towers...)
	sort.Slice(out, func(i, j int) bool { return out[i].GY < out[j].GY })
	return out
}
