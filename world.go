package main

import (
	"image/color"
	"math"
	"math/rand"
)

const (
	dt      = 1.0 / 60.0
	ScreenW = 1280
	ScreenH = 720
	ArenaX  = 0.0
	ArenaY  = 48.0
	ArenaW  = 840.0
	ArenaH  = 672.0
	TowerR  = 50.0
	WaveLen = 24.0
	OrbitR  = 104.0
)

var TowerPos = Vec{ArenaX + ArenaW/2, ArenaY + ArenaH/2}

type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec      { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec      { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(s float64) Vec  { return Vec{a.X * s, a.Y * s} }
func (a Vec) Len() float64       { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func (a Vec) Norm() Vec {
	l := a.Len()
	if l == 0 {
		return Vec{}
	}
	return Vec{a.X / l, a.Y / l}
}

type Enemy struct {
	Kind   EnemyKind
	Pos    Vec
	HP     float64
	MaxHP  float64
	Dmg    float64
	Speed  float64
	Cash   float64
	Size   float64
	AtkCD  float64
	Hit    float64
	SlowF  float64
	SlowT  float64
	OrbT    float64
	Pending float64 // damage already in flight toward this enemy
	Spin   float64
	Age    float64
	Dead   bool
	Boss   bool
	Ranged bool
}

type Proj struct {
	Pos    Vec
	Vel    Vec
	Target *Enemy
	Dmg    float64
	Speed  float64
	Splash float64
	Bounce int
	Kind   int // 0 bolt, 1 missile, 2 enemy shot
	Col    color.RGBA
	Life   float64
	Dead   bool
	Trail  []Vec
	Pend   float64 // damage reserved on Target
}

type Particle struct {
	Pos, Vel Vec
	Life     float64
	Max      float64
	Size     float64
	Col      color.RGBA
	Ring     bool
	Shard    bool
	Rot      float64
	RotV     float64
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

// Event is a visual cue emitted by the simulation for the renderer (grid ripples, coins...).
type EvKind int

const (
	EvShot EvKind = iota
	EvHit
	EvKill
	EvBlast
	EvPull
	EvBossDie
	EvCoin
	EvHurt
)

type Event struct {
	Kind EvKind
	Pos  Vec
	Mag  float64
}

type Spawn struct {
	Kind EnemyKind
	At   float64
}

type Sfx int

const (
	SfxShoot Sfx = iota
	SfxHit
	SfxZap
	SfxPop
	SfxCoin
	SfxBuy
	SfxUpgrade
	SfxHurt
	SfxWave
	SfxBossDie
	SfxBoom
	SfxClick
	SfxFrost
	SfxLaser
	SfxError
	SfxMissile
	NumSfx
)

type World struct {
	meta *Meta
	tier int

	lv    [NumUpg]int
	cash  float64
	hp    float64
	shield float64
	shieldT float64

	wave    int
	waveT   float64
	queue   []Spawn
	enemies []*Enemy
	projs   []*Proj
	parts   []Particle
	texts   []FloatText
	beams   []Beam

	atkCD   float64
	lock    *Enemy
	barrel  int
	angle   float64
	recoil  float64
	modCD   map[string]float64
	orbAng  float64
	rayT    float64
	rayAng  float64
	holeT   float64
	holePos Vec
	novaT   float64
	shockT  float64

	time      float64
	kills     int
	runCores  float64
	shake     float64
	hurtFlash float64
	waveFlash float64
	over      bool
	autoT     float64
	dmgDealt  float64

	events []Event

	sfx func(Sfx)
	rng *rand.Rand
}

func NewWorld(m *Meta, tier int, sfx func(Sfx)) *World {
	w := &World{meta: m, tier: tier, sfx: sfx, rng: rand.New(rand.NewSource(rand.Int63())), modCD: map[string]float64{}}
	free := 2 * m.W("w_free")
	w.lv[UDamage] = free
	w.lv[UHealth] = free
	w.cash = m.StartCash()
	w.hp = w.maxHP()
	w.shield = w.maxShield()
	w.wave = 0
	w.nextWave()
	for _, md := range modDefs {
		w.modCD[md.ID] = 3 + w.rng.Float64()*3
	}
	return w
}

func LoadWorld(m *Meta, rs *RunSave, sfx func(Sfx)) *World {
	w := NewWorld(m, rs.Tier, sfx)
	for i := range w.lv {
		w.lv[i] = rs.Levels[i]
	}
	w.cash, w.kills, w.runCores = rs.Cash, rs.Kills, rs.Cores
	w.hp = w.maxHP()
	w.wave = rs.Wave - 1
	w.nextWave()
	return w
}

func (w *World) ToSave() *RunSave {
	rs := &RunSave{Tier: w.tier, Wave: w.wave, Cash: w.cash, Kills: w.kills, Cores: w.runCores}
	rs.Levels = append([]int(nil), w.lv[:]...)
	return rs
}

// ---------- Stats ----------

func (w *World) L(u Upg) float64 { return float64(w.lv[u]) }

func growth(l float64) float64 { return (1 + 0.4*l) * math.Pow(1.03, l) }

func (w *World) statAt(u Upg, l float64) float64 {
	m := w.meta
	switch u {
	case UDamage:
		return 3 * growth(l) * m.DmgMul()
	case URate:
		return (1 + 0.05*l) * (1 + 0.04*float64(m.W("w_rate")))
	case UCritC:
		return 0.01 * l
	case UCritF:
		return 1.5 + 0.1*l + 0.1*float64(m.W("w_crit"))
	case URange:
		return 210 + 4*l + 5*float64(m.W("w_range"))
	case UMulti:
		return 0.01 * l
	case UBounce:
		return 0.02 * l
	case UHealth:
		return 100 * growth(l) * m.HPMul()
	case URegen:
		return 1.0 * growth(l) * m.RegenMul()
	case UDefense:
		return math.Min(0.7, 0.008*l+0.01*float64(m.W("w_def")))
	case UThorns:
		return 0.25 * l
	case ULifesteal:
		return 0.002 * l
	case UKnock:
		return 0.01 * l
	case UCash:
		return (1 + 0.06*l) * m.CashMul()
	case UWaveCash:
		return 4 * l * cashScale(w.wave) * m.CashMul()
	case UInterest:
		return 0.01 * l
	case UCoreBonus:
		return 1 + 0.03*l
	case UFree:
		return 0.01 * l
	}
	return 0
}

func (w *World) stat(u Upg) float64 { return w.statAt(u, w.L(u)) }

func (w *World) maxHP() float64 { return w.stat(UHealth) }
func (w *World) dmg() float64   { return w.stat(UDamage) }
func (w *World) rng_() float64  { return w.stat(URange) }

func (w *World) maxShield() float64 {
	l := w.meta.Mod("shield")
	if l == 0 {
		return 0
	}
	return w.maxHP() * (0.2 + 0.03*float64(l-1))
}

func (w *World) UpgCost(u Upg, lvl int) float64 {
	d := upgDefs[u]
	base := lvl
	if u == UDamage || u == UHealth {
		base -= 2 * w.meta.W("w_free") // free levels don't raise prices
		if base < 0 {
			base = 0
		}
	}
	return math.Max(1, math.Floor(d.Base*math.Pow(d.Growth, float64(base))*w.meta.CostMul()))
}

func (w *World) Maxed(u Upg) bool {
	return upgDefs[u].Max > 0 && w.lv[u] >= upgDefs[u].Max
}

// Buy buys up to n levels (n<0 = as many as affordable). Returns levels bought.
func (w *World) Buy(u Upg, n int) int {
	bought := 0
	oldMax := w.maxHP()
	for (n < 0 || bought < n) && !w.Maxed(u) {
		c := w.UpgCost(u, w.lv[u])
		if w.cash < c {
			break
		}
		w.cash -= c
		w.lv[u]++
		bought++
		if w.rng.Float64() < w.stat(UFree) && !w.Maxed(u) {
			w.lv[u]++
			w.addText(TowerPos.Add(Vec{0, -50}), "FREE UPGRADE!", color.RGBA{120, 255, 160, 255}, false)
		}
		if bought > 5000 {
			break
		}
	}
	if bought > 0 {
		if u == UHealth {
			w.hp = math.Min(w.maxHP(), w.hp+w.maxHP()-oldMax)
		}
		w.recoil = 0.3
	}
	return bought
}

// cost of buying n levels (n<0 = max affordable); returns cost and count
func (w *World) BulkCost(u Upg, n int) (float64, int) {
	total, cnt := 0.0, 0
	l := w.lv[u]
	for (n < 0 || cnt < n) && !(upgDefs[u].Max > 0 && l >= upgDefs[u].Max) {
		c := w.UpgCost(u, l)
		if n < 0 && total+c > w.cash {
			break
		}
		total += c
		cnt++
		l++
		if cnt > 5000 {
			break
		}
	}
	if n < 0 && cnt == 0 && !w.Maxed(u) {
		return w.UpgCost(u, w.lv[u]), 1
	}
	return total, cnt
}

// ---------- Waves ----------

func (w *World) nextWave() {
	if w.wave > 0 {
		inc := math.Floor(w.stat(UWaveCash))
		cap := 200 * cashScale(w.wave) * w.meta.CashMul()
		interest := math.Floor(math.Min(w.cash*w.stat(UInterest), cap))
		bonus := math.Floor(5 * cashScale(w.wave) * w.meta.CashMul())
		total := inc + interest + bonus
		w.cash += total
		w.addText(TowerPos.Add(Vec{0, -80}), "WAVE "+itoa(w.wave)+" CLEARED  +$"+fmtNum(total), color.RGBA{120, 255, 200, 255}, true)
		if w.wave > w.meta.Best[w.tier] {
			w.meta.Best[w.tier] = w.wave
		}
	}
	w.wave++
	w.waveT = 0
	w.waveFlash = 2.2
	w.queue = w.buildWave(w.wave)
	if w.wave%10 == 0 {
		w.sfx(SfxBossDie)
	} else if w.wave > 1 {
		w.sfx(SfxWave)
	}
}

func (w *World) buildWave(n int) []Spawn {
	r := rand.New(rand.NewSource(int64(n*7919 + w.tier*131)))
	var q []Spawn
	count := 8 + int(float64(n)*1.0)
	if count > 80 {
		count = 80
	}
	spread := 17.0
	if n%10 == 0 {
		bosses := 1 + n/40
		for i := 0; i < bosses; i++ {
			q = append(q, Spawn{EBoss, 0.5 + float64(i)*2})
		}
		count /= 2
	}
	for i := 0; i < count; i++ {
		k := EGrunt
		roll := r.Float64()
		switch {
		case n >= 3 && roll < 0.2:
			k = ERunner
		case n >= 6 && roll < 0.32:
			k = ETank
		case n >= 8 && roll < 0.44:
			k = EGunner
		}
		q = append(q, Spawn{k, float64(i) / float64(count) * spread})
	}
	if n%5 == 0 && n >= 5 {
		for i := 0; i < count; i++ {
			q = append(q, Spawn{ESwarm, 4 + r.Float64()*10})
		}
	}
	// sort by time
	for i := 1; i < len(q); i++ {
		for j := i; j > 0 && q[j].At < q[j-1].At; j-- {
			q[j], q[j-1] = q[j-1], q[j]
		}
	}
	return q
}

func (w *World) spawn(k EnemyKind) {
	def := enemyDefs[k]
	tm := tierDefs[w.tier].HPMul
	// random point on arena border
	var p Vec
	per := 2 * (ArenaW + ArenaH)
	d := w.rng.Float64() * per
	switch {
	case d < ArenaW:
		p = Vec{ArenaX + d, ArenaY - 10}
	case d < ArenaW+ArenaH:
		p = Vec{ArenaX + ArenaW + 10, ArenaY + d - ArenaW}
	case d < 2*ArenaW+ArenaH:
		p = Vec{ArenaX + d - ArenaW - ArenaH, ArenaY + ArenaH + 10}
	default:
		p = Vec{ArenaX - 10, ArenaY + d - 2*ArenaW - ArenaH}
	}
	hp := def.HP * hpScale(w.wave) * tm
	if w.wave > 60 {
		hp *= 1 + float64(w.wave-60)*0.03
	}
	e := &Enemy{
		Kind: k, Pos: p, HP: hp, MaxHP: hp,
		Dmg:   def.Dmg * dmgScale(w.wave) * math.Sqrt(tm),
		Speed: def.Speed * (1 + math.Min(float64(w.wave), 100)*0.004) * (0.9 + w.rng.Float64()*0.2),
		Cash:  def.Cash * cashScale(w.wave) * (1 + 0.5*float64(w.tier)),
		Size:  def.Size, SlowF: 1, Boss: k == EBoss, Ranged: k == EGunner,
		Spin: w.rng.Float64() * 6, AtkCD: 0.5,
	}
	w.enemies = append(w.enemies, e)
}

// ---------- Simulation ----------

func (w *World) Step() {
	if w.over {
		w.updateFX()
		return
	}
	w.time += dt
	w.waveT += dt
	if w.waveFlash > 0 {
		w.waveFlash -= dt
	}
	if w.hurtFlash > 0 {
		w.hurtFlash -= dt
	}
	if w.recoil > 0 {
		w.recoil -= dt
	}
	for len(w.queue) > 0 && w.queue[0].At <= w.waveT {
		w.spawn(w.queue[0].Kind)
		w.queue = w.queue[1:]
	}
	if w.waveT >= WaveLen {
		w.nextWave()
	}

	// regen + shield
	mh := w.maxHP()
	w.hp = math.Min(mh, w.hp+w.stat(URegen)*dt)
	if ms := w.maxShield(); ms > 0 {
		if w.shieldT > 0 {
			w.shieldT -= dt
		} else {
			w.shield = math.Min(ms, w.shield+ms*0.12*dt)
		}
	}

	w.updateEnemies()
	w.updateTower()
	w.updateModules()
	w.updateProjs()

	n := 0
	for _, e := range w.enemies {
		if !e.Dead {
			w.enemies[n] = e
			n++
		}
	}
	for i := n; i < len(w.enemies); i++ {
		w.enemies[i] = nil
	}
	w.enemies = w.enemies[:n]

	if w.meta.AutoBuy && w.meta.Has("w_auto") {
		w.autoT += dt
		if w.autoT >= 0.5 {
			w.autoT = 0
			w.autoBuy()
		}
	}
	w.updateFX()
}

func (w *World) autoBuy() {
	best := Upg(-1)
	bc := math.Inf(1)
	for u := Upg(0); u < NumUpg; u++ {
		if !w.meta.AutoTab[upgDefs[u].Tab] || w.Maxed(u) {
			continue
		}
		if c := w.UpgCost(u, w.lv[u]); c < bc {
			bc, best = c, u
		}
	}
	if best >= 0 && w.cash >= bc {
		w.Buy(best, 1)
	}
}

func (w *World) updateEnemies() {
	for _, e := range w.enemies {
		if e.Dead {
			continue
		}
		if e.Hit > 0 {
			e.Hit -= dt
		}
		if e.OrbT > 0 {
			e.OrbT -= dt
		}
		if e.SlowT > 0 {
			e.SlowT -= dt
			if e.SlowT <= 0 {
				e.SlowF = 1
			}
		}
		e.Spin += dt * 2
		e.Age += dt
		to := TowerPos.Sub(e.Pos)
		d := to.Len()
		stop := TowerR + e.Size
		if e.Ranged {
			stop = 200
		}
		if d > stop {
			step := e.Speed * e.SlowF * dt
			e.Pos = e.Pos.Add(to.Norm().Mul(math.Min(step, d-stop)))
		} else {
			e.AtkCD -= dt
			if e.AtkCD <= 0 {
				if e.Ranged {
					e.AtkCD = 2
					w.projs = append(w.projs, &Proj{Pos: e.Pos, Vel: to.Norm().Mul(210), Dmg: e.Dmg, Kind: 2, Col: enemyDefs[e.Kind].Col, Life: 4})
				} else {
					e.AtkCD = 1
					w.hurt(e.Dmg)
					if th := w.stat(UThorns); th > 0 {
						w.damage(e, w.dmg()*th, false, true)
					}
					w.burst(TowerPos.Add(to.Norm().Mul(-TowerR)), enemyDefs[e.Kind].Col, 6, 90, 2)
				}
			}
		}
	}
	// singularity pull
	if w.holeT > 0 {
		w.holeT -= dt
		w.emit(EvPull, w.holePos, 1)
		lv := float64(w.meta.Mod("hole"))
		for _, e := range w.enemies {
			if e.Dead {
				continue
			}
			d := w.holePos.Sub(e.Pos)
			if d.Len() < 150 {
				if !e.Boss {
					e.Pos = e.Pos.Add(d.Norm().Mul(math.Min(d.Len(), 130*dt)))
				}
				w.damage(e, 2.5*(1+0.25*(lv-1))*w.dmg()*dt, false, true)
			}
		}
	}
}

func (w *World) hurt(d float64) {
	d *= 1 - w.stat(UDefense)
	if w.shield > 0 {
		a := math.Min(w.shield, d)
		w.shield -= a
		d -= a
	}
	w.shieldT = 4
	if d <= 0 {
		return
	}
	w.hp -= d
	w.hurtFlash = 0.25
	w.emit(EvHurt, TowerPos, d/w.maxHP())
	if d > w.maxHP()*0.02 {
		w.shake = math.Max(w.shake, 3)
	}
	w.sfx(SfxHurt)
	if w.hp <= 0 {
		w.hp = 0
		w.over = true
		w.shake = 18
		w.burst(TowerPos, color.RGBA{255, 255, 255, 255}, 120, 420, 4)
		w.burst(TowerPos, color.RGBA{60, 200, 255, 255}, 80, 300, 5)
		w.shatter(TowerPos, color.RGBA{60, 230, 255, 255}, 26, 30)
		w.emit(EvBossDie, TowerPos, 2)
		w.sfx(SfxBoom)
	}
}

func (w *World) nearest(p Vec, r float64, skip map[*Enemy]bool) *Enemy {
	var best *Enemy
	bd := r
	for _, e := range w.enemies {
		if e.Dead || skip[e] {
			continue
		}
		if d := e.Pos.Dist(p) - e.Size; d < bd {
			bd, best = d, e
		}
	}
	return best
}

// ---------- Targeting ----------
//
// The tower locks onto one enemy and keeps firing at it until it dies or leaves
// range. Every bolt in flight reserves its damage on its target ("Pending"), so
// the tower never wastes shots on an enemy that is already going to die and
// moves on to the next one instead.

const (
	TgtClosest = iota
	TgtWeakest
	TgtStrongest
	TgtBoss
	NumTgt
)

var tgtNames = []string{"CLOSEST", "WEAKEST", "STRONGEST", "BOSS FIRST"}

func (e *Enemy) doomed() bool { return e.Pending >= e.HP }

func (w *World) inRange(e *Enemy, r float64) bool {
	return !e.Dead && e.Pos.Dist(TowerPos)-e.Size <= r
}

// score ranks a candidate under the current targeting mode (higher is better).
func (w *World) score(e *Enemy) float64 {
	d := e.Pos.Dist(TowerPos)
	switch w.meta.TargetMode {
	case TgtWeakest:
		return -(e.HP - e.Pending)
	case TgtStrongest:
		return e.HP - e.Pending
	case TgtBoss:
		s := -d
		if e.Boss {
			s += 1e9
		} else if e.Ranged || e.Kind == ETank {
			s += 1e6
		}
		return s
	}
	return -d
}

func (w *World) pickTarget(r float64, skip map[*Enemy]bool) *Enemy {
	var best *Enemy
	bs := math.Inf(-1)
	for _, e := range w.enemies {
		if skip[e] || !w.inRange(e, r) || e.doomed() {
			continue
		}
		if sc := w.score(e); sc > bs {
			bs, best = sc, e
		}
	}
	return best
}

func (w *World) updateTower() {
	w.atkCD -= dt
	r := w.rng_()
	l := w.lock
	if l != nil && (l.Dead || !w.inRange(l, r) || l.doomed()) {
		l = nil
	}
	// in Boss First mode, break off as soon as a boss comes into range
	if l != nil && w.meta.TargetMode == TgtBoss && !l.Boss {
		if b := w.pickTarget(r, nil); b != nil && b.Boss {
			l = b
		}
	}
	if l == nil {
		l = w.pickTarget(r, nil)
	}
	w.lock = l
	if l != nil {
		want := math.Atan2(l.Pos.Y-TowerPos.Y, l.Pos.X-TowerPos.X)
		diff := math.Remainder(want-w.angle, 2*math.Pi)
		w.angle += diff * math.Min(1, dt*18)
	}
	if w.atkCD > 0 || l == nil {
		return
	}
	w.atkCD = 1 / w.stat(URate)
	w.fire(l)
	if w.rng.Float64() < w.stat(UMulti) {
		extra := 1 + w.lv[UMulti]/10
		skip := map[*Enemy]bool{l: true}
		for i := 0; i < extra; i++ {
			t2 := w.pickTarget(r, skip)
			if t2 == nil {
				break
			}
			skip[t2] = true
			w.fire(t2)
		}
	}
	w.recoil = math.Max(w.recoil, 0.08)
	w.emit(EvShot, TowerPos, 1)
	w.sfx(SfxShoot)
}

// reserve / release a bolt's damage on its target
func (w *World) reserve(p *Proj, e *Enemy) {
	p.Target = e
	if e != nil {
		e.Pending += p.Dmg
		p.Pend = p.Dmg
	}
}

func (w *World) release(p *Proj) {
	if p.Target != nil && p.Pend > 0 {
		p.Target.Pending = math.Max(0, p.Target.Pending-p.Pend)
	}
	p.Pend = 0
}

// retarget finds a live, not-yet-doomed enemy near p for a bolt whose target died.
func (w *World) retarget(p Vec, r float64, skip *Enemy) *Enemy {
	var best *Enemy
	bd := r
	for _, e := range w.enemies {
		if e.Dead || e == skip || e.doomed() {
			continue
		}
		if d := e.Pos.Dist(p) - e.Size; d < bd {
			bd, best = d, e
		}
	}
	return best
}

func (w *World) fire(tg *Enemy) {
	dir := tg.Pos.Sub(TowerPos).Norm()
	b := 0
	if w.rng.Float64() < w.stat(UBounce) {
		b = 1 + w.lv[UBounce]/10
	}
	// alternate between the turret's two front barrels
	w.barrel = 1 - w.barrel
	side := float64(w.barrel*2 - 1)
	perp := Vec{-dir.Y, dir.X}.Mul(side * 11)
	pr := &Proj{Pos: TowerPos.Add(dir.Mul(44)).Add(perp), Dmg: w.dmg(), Speed: 720, Bounce: b, Kind: 0, Col: color.RGBA{60, 230, 255, 255}, Life: 3}
	w.reserve(pr, tg)
	w.projs = append(w.projs, pr)
}

func (w *World) updateProjs() {
	for _, p := range w.projs {
		if p.Dead {
			continue
		}
		p.Life -= dt
		if p.Life <= 0 {
			p.Dead = true
			w.release(p)
			continue
		}
		if len(p.Trail) > 6 {
			p.Trail = p.Trail[1:]
		}
		p.Trail = append(p.Trail, p.Pos)
		switch p.Kind {
		case 2: // enemy shot
			p.Pos = p.Pos.Add(p.Vel.Mul(dt))
			if p.Pos.Dist(TowerPos) < TowerR {
				p.Dead = true
				w.hurt(p.Dmg)
				w.burst(p.Pos, p.Col, 6, 80, 2)
			}
		default:
			if p.Target == nil || p.Target.Dead {
				w.release(p)
				var nt *Enemy
				if p.Kind == 0 {
					nt = w.retarget(p.Pos, 300, nil)
					w.reserve(p, nt)
				} else {
					nt = w.nearest(p.Pos, 300, nil)
					p.Target = nt
				}
				if nt == nil {
					p.Dead = true
					continue
				}
			}
			d := p.Target.Pos.Sub(p.Pos)
			step := p.Speed * dt
			if d.Len() <= step+p.Target.Size {
				p.Dead = true
				w.release(p)
				w.impact(p, p.Target)
			} else {
				if p.Kind == 1 {
					// missiles steer
					want := d.Norm().Mul(p.Speed)
					p.Vel = p.Vel.Add(want.Sub(p.Vel).Mul(math.Min(1, dt*6)))
					p.Pos = p.Pos.Add(p.Vel.Mul(dt))
				} else {
					p.Pos = p.Pos.Add(d.Norm().Mul(step))
				}
			}
		}
	}
	n := 0
	for _, p := range w.projs {
		if !p.Dead {
			w.projs[n] = p
			n++
		}
	}
	w.projs = w.projs[:n]
}

func (w *World) impact(p *Proj, e *Enemy) {
	if p.Kind == 1 {
		for _, o := range w.enemies {
			if !o.Dead && o.Pos.Dist(e.Pos) < p.Splash+o.Size {
				w.damage(o, p.Dmg, true, false)
			}
		}
		w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.3, Max: 0.3, Size: p.Splash, Col: p.Col, Ring: true})
		w.burst(e.Pos, p.Col, 12, 150, 3)
		w.emit(EvBlast, e.Pos, 0.6)
		w.sfx(SfxHit)
		return
	}
	w.damage(e, p.Dmg, true, false)
	w.spark(e.Pos, p.Col)
	w.emit(EvHit, e.Pos, 1)
	if !e.Dead && w.rng.Float64() < w.stat(UKnock) && !e.Boss {
		e.Pos = e.Pos.Add(e.Pos.Sub(TowerPos).Norm().Mul(26))
	}
	// arc discharge
	if lv := w.meta.Mod("chain"); lv > 0 && w.rng.Float64() < 0.1+0.02*float64(lv-1) {
		hit := map[*Enemy]bool{e: true}
		cur := e
		pts := []Vec{e.Pos}
		cd := p.Dmg * 0.6 * (1 + 0.1*float64(lv-1))
		for i := 0; i < 2+lv/4; i++ {
			nx := w.nearest(cur.Pos, 160, hit)
			if nx == nil {
				break
			}
			hit[nx] = true
			pts = append(pts, nx.Pos)
			w.damage(nx, cd, false, false)
			cur = nx
		}
		if len(pts) > 1 {
			w.beams = append(w.beams, Beam{Pts: jagged(pts, w.rng), Life: 0.18, Max: 0.18, Col: modDefs[1].Col, W: 2.5})
			w.sfx(SfxZap)
		}
	}
	if p.Bounce > 0 {
		nx := w.retarget(e.Pos, 180, e)
		if nx != nil {
			bp := &Proj{Pos: e.Pos, Dmg: p.Dmg * 0.75, Speed: p.Speed, Bounce: p.Bounce - 1, Col: color.RGBA{150, 255, 255, 255}, Life: 2}
			w.reserve(bp, nx)
			w.projs = append(w.projs, bp)
		}
	}
}

func (w *World) damage(e *Enemy, d float64, canCrit, quiet bool) {
	if e.Dead {
		return
	}
	crit := false
	if canCrit && w.rng.Float64() < w.stat(UCritC) {
		d *= w.stat(UCritF)
		crit = true
	}
	e.HP -= d
	e.Hit = 0.08
	w.dmgDealt += d
	if ls := w.stat(ULifesteal); ls > 0 {
		w.hp = math.Min(w.maxHP(), w.hp+math.Min(d*ls, w.maxHP()*0.01))
	}
	if w.meta.Set.DmgNums && !quiet && len(w.texts) < 80 && (crit || w.rng.Float64() < 0.25) {
		c := color.RGBA{220, 230, 255, 255}
		if crit {
			c = color.RGBA{255, 230, 80, 255}
		}
		w.texts = append(w.texts, FloatText{Pos: e.Pos.Add(Vec{w.rng.Float64()*16 - 8, -e.Size}), Text: fmtNum(d), Life: 0.6, Col: c, Big: false})
	}
	if e.HP <= 0 {
		w.kill(e)
	}
}

func (w *World) kill(e *Enemy) {
	e.Dead = true
	w.kills++
	w.meta.Kills++
	cash := e.Cash * w.stat(UCash)
	w.cash += cash
	def := enemyDefs[e.Kind]
	w.burst(e.Pos, def.Col, int(4+e.Size*0.6), 50+e.Size*6, 2.2)
	w.shatter(e.Pos, def.Col, e.Size, 3+int(e.Size/4))
	w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.25, Max: 0.25, Size: e.Size * 2.2, Col: def.Col, Ring: true})
	w.emit(EvKill, e.Pos, e.Size)
	if w.rng.Float64() < 0.35 || e.Boss {
		w.emit(EvCoin, e.Pos, cash)
	}
	if e.Boss {
		c := math.Floor((2 + float64(w.wave)/10) * tierDefs[w.tier].CoreMul)
		w.runCores += c
		w.addText(e.Pos.Add(Vec{0, -30}), "+"+fmtNum(c)+" CORES", color.RGBA{90, 230, 255, 255}, true)
		w.shake = 12
		w.burst(e.Pos, color.RGBA{255, 255, 255, 255}, 60, 320, 4)
		w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.6, Max: 0.6, Size: 120, Col: def.Col, Ring: true})
		w.shatter(e.Pos, colWhite, 20, 24)
		w.emit(EvBossDie, e.Pos, 1)
		for i := 0; i < 12; i++ {
			w.emit(EvCoin, e.Pos, cash/12)
		}
		w.sfx(SfxBossDie)
	} else {
		w.sfx(SfxPop)
	}
}

// ---------- Modules ----------

func (w *World) cd(id string, base, per, min float64) (bool, int) {
	lv := w.meta.Mod(id)
	if lv == 0 {
		return false, 0
	}
	w.modCD[id] -= dt
	if w.modCD[id] > 0 {
		return false, lv
	}
	w.modCD[id] = math.Max(min, base-per*float64(lv-1))
	return true, lv
}

func (w *World) ModCooldown(id string) (cur, max float64) {
	lv := w.meta.Mod(id)
	if lv == 0 {
		return 0, 0
	}
	switch id {
	case "nova":
		max = math.Max(5, 12-0.35*float64(lv-1))
	case "missile":
		max = math.Max(2.5, 7-0.22*float64(lv-1))
	case "shock":
		max = math.Max(7, 16-0.45*float64(lv-1))
	case "ray":
		max = math.Max(10, 22-0.6*float64(lv-1))
	case "hole":
		max = math.Max(12, 26-0.7*float64(lv-1))
	default:
		return 0, 0
	}
	return math.Max(0, w.modCD[id]), max
}

func (w *World) updateModules() {
	td := w.dmg()
	r := w.rng_()
	// orbitals (continuous)
	if lv := w.meta.Mod("orbit"); lv > 0 {
		w.orbAng += dt * 2.6
		n := 2 + (lv-1)/4
		od := 0.6 * (1 + 0.15*float64(lv-1)) * td
		for i := 0; i < n; i++ {
			a := w.orbAng + float64(i)*2*math.Pi/float64(n)
			p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(OrbitR))
			for _, e := range w.enemies {
				if !e.Dead && e.OrbT <= 0 && e.Pos.Dist(p) < e.Size+10 {
					e.OrbT = 0.35
					w.damage(e, od, false, false)
					w.spark(e.Pos, modDefs[0].Col)
				}
			}
		}
	}
	if ok, lv := w.cd("nova", 12, 0.35, 5); ok {
		if w.nearest(TowerPos, r, nil) != nil {
			sl := math.Min(0.8, 0.4+0.02*float64(lv-1))
			for _, e := range w.enemies {
				if !e.Dead && e.Pos.Dist(TowerPos) < r+e.Size {
					f := 1 - sl
					if e.Boss {
						f = 1 - sl*0.5
					}
					e.SlowF = math.Min(e.SlowF, f)
					e.SlowT = 3
					w.damage(e, td*(1+0.2*float64(lv-1)), false, true)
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
	if ok, lv := w.cd("missile", 7, 0.22, 2.5); ok {
		n := 2 + (lv-1)/3
		any := false
		for i := 0; i < n; i++ {
			tg := w.nearest(TowerPos, r*1.6, nil)
			if len(w.enemies) > 0 {
				tg = w.enemies[w.rng.Intn(len(w.enemies))]
			}
			if tg == nil || tg.Dead {
				continue
			}
			any = true
			a := w.rng.Float64() * 2 * math.Pi
			w.projs = append(w.projs, &Proj{Pos: TowerPos, Vel: Vec{math.Cos(a), math.Sin(a)}.Mul(260), Target: tg, Dmg: td * 1.6 * (1 + 0.2*float64(lv-1)), Speed: 420, Splash: 48, Kind: 1, Col: modDefs[3].Col, Life: 4})
		}
		if any {
			w.sfx(SfxMissile)
		} else {
			w.modCD["missile"] = 0.5
		}
	}
	if ok, lv := w.cd("shock", 16, 0.45, 7); ok {
		if w.nearest(TowerPos, r, nil) != nil {
			for _, e := range w.enemies {
				if !e.Dead && e.Pos.Dist(TowerPos) < r+e.Size {
					w.damage(e, td*3*(1+0.25*float64(lv-1)), false, true)
					if !e.Boss && !e.Dead {
						e.Pos = e.Pos.Add(e.Pos.Sub(TowerPos).Norm().Mul(90))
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
		} else {
			w.modCD["shock"] = 0.5
		}
	}
	if ok, _ := w.cd("ray", 22, 0.6, 10); ok {
		if w.nearest(TowerPos, r*1.3, nil) != nil {
			w.rayT = 3
			w.rayAng = w.angle
			w.sfx(SfxLaser)
		} else {
			w.modCD["ray"] = 0.5
		}
	}
	if w.rayT > 0 {
		lv := float64(w.meta.Mod("ray"))
		w.rayT -= dt
		w.rayAng += dt * 2 * math.Pi / 3
		dir := Vec{math.Cos(w.rayAng), math.Sin(w.rayAng)}
		end := TowerPos.Add(dir.Mul(r * 1.3))
		for _, e := range w.enemies {
			if !e.Dead && segDist(e.Pos, TowerPos, end) < e.Size+8 {
				w.damage(e, td*6*(1+0.25*(lv-1))*dt, false, true)
				if w.rng.Float64() < 0.2 {
					w.spark(e.Pos, modDefs[6].Col)
				}
			}
		}
	}
	if ok, _ := w.cd("hole", 26, 0.7, 12); ok {
		// densest enemy
		var best *Enemy
		bn := 0
		for _, e := range w.enemies {
			if e.Dead || e.Pos.Dist(TowerPos) > r*1.4 {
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
		if best != nil {
			w.holePos = best.Pos
			w.holeT = 4
			w.sfx(SfxBoom)
		} else {
			w.modCD["hole"] = 0.5
		}
	}
	if w.shockT > 0 {
		w.shockT -= dt
	}
}

func segDist(p, a, b Vec) float64 {
	ab := b.Sub(a)
	l2 := ab.X*ab.X + ab.Y*ab.Y
	if l2 == 0 {
		return p.Dist(a)
	}
	t := math.Max(0, math.Min(1, ((p.X-a.X)*ab.X+(p.Y-a.Y)*ab.Y)/l2))
	return p.Dist(a.Add(ab.Mul(t)))
}

func jagged(pts []Vec, r *rand.Rand) []Vec {
	out := []Vec{pts[0]}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		n := b.Sub(a)
		perp := Vec{-n.Y, n.X}.Norm()
		for s := 1; s < 4; s++ {
			f := float64(s) / 4
			out = append(out, a.Add(n.Mul(f)).Add(perp.Mul((r.Float64()-0.5)*14)))
		}
		out = append(out, b)
	}
	return out
}

// ---------- FX ----------

func (w *World) emit(k EvKind, p Vec, mag float64) {
	if len(w.events) < 400 {
		w.events = append(w.events, Event{k, p, mag})
	}
}

// shatter breaks an enemy outline into spinning shards.
func (w *World) shatter(p Vec, c color.RGBA, size float64, n int) {
	for i := 0; i < n && len(w.parts) < 1700; i++ {
		a := w.rng.Float64() * math.Pi * 2
		s := 60 + w.rng.Float64()*160
		l := 0.5 + w.rng.Float64()*0.5
		w.parts = append(w.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: size * (0.35 + w.rng.Float64()*0.4), Col: c, Shard: true, Rot: a, RotV: (w.rng.Float64() - 0.5) * 18})
	}
}

func (w *World) burst(p Vec, c color.RGBA, n int, speed, size float64) {
	for i := 0; i < n && len(w.parts) < 1600; i++ {
		a := w.rng.Float64() * math.Pi * 2
		s := speed * (0.3 + w.rng.Float64()*0.7)
		l := 0.3 + w.rng.Float64()*0.5
		w.parts = append(w.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: size * (0.5 + w.rng.Float64()), Col: c})
	}
}

func (w *World) spark(p Vec, c color.RGBA) { w.burst(p, c, 3, 90, 1.8) }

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
		p.Rot += p.RotV * dt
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
			t.Pos.Y -= 45 * dt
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

// ---------- Rewards ----------

func (w *World) PendingCores() float64 {
	wv := float64(w.wave - 1)
	base := math.Floor(0.6 * math.Pow(math.Max(0, wv), 1.35))
	return math.Floor((base*tierDefs[w.tier].CoreMul + w.runCores) * w.stat(UCoreBonus) * w.meta.CoreMul())
}
