package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// powerTier grows with total upgrade levels and drives the tower's visual evolution.
func (w *World) powerTier() int {
	tot := 0
	for _, l := range w.lv {
		tot += l
	}
	t := tot / 35
	if t > 6 {
		t = 6
	}
	return t
}

func (w *World) bossAlive() bool {
	for _, e := range w.enemies {
		if e.Boss && !e.Dead {
			return true
		}
	}
	return false
}

var tierCols = []color.RGBA{
	{90, 230, 255, 255},  // cyan
	{80, 200, 255, 255},  // azure
	{150, 140, 255, 255}, // violet
	{220, 110, 255, 255}, // magenta
	{255, 120, 200, 255}, // rose
	{255, 190, 90, 255},  // amber
	{255, 240, 160, 255}, // radiant gold
}

func arc(dst *ebiten.Image, cx, cy, r, a0, a1, w float64, c color.RGBA) {
	n := int(math.Max(3, (a1-a0)*r/6))
	pts := make([]Vec, 0, n+1)
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		pts = append(pts, Vec{cx + math.Cos(a)*r, cy + math.Sin(a)*r})
	}
	strokePoly(dst, pts, float32(w), c, false)
}

func (g *Game) drawTowerEvolved(dst *ebiten.Image, w *World) {
	if w.over {
		return
	}
	x, y := TowerPos.X, TowerPos.Y
	pt := w.powerTier()
	c := tierCols[pt]
	accent := tierCols[(pt+2)%len(tierCols)]
	if w.hurtFlash > 0 {
		c = lerpC(c, colBad, w.hurtFlash*3)
	}
	t := g.t
	R := 54 + float64(pt)*2.5

	// death ray
	if w.rayT > 0 {
		f := math.Min(1, w.rayT)
		for _, ang := range w.rayAngles() {
			dir := Vec{math.Cos(ang), math.Sin(ang)}
			end := TowerPos.Add(dir.Mul(w.rng_() * 1.3))
			line(dst, TowerPos, end, 26*f, alpha(modDefs[6].Col, 0.25))
			line(dst, TowerPos, end, 10*f, modDefs[6].Col)
			line(dst, TowerPos, end, 3, colWhite)
			circle(dst, end.X, end.Y, 10*f, alpha(colWhite, 0.8))
		}
	}
	// orbital blades with motion trails
	if n := w.orbitN(); n > 0 {
		oc := modDefs[0].Col
		for i := 0; i < n; i++ {
			a := w.orbAng + float64(i)*2*math.Pi/float64(n)
			arc(dst, x, y, OrbitR, a-0.45, a, 2, alpha(oc, 0.18))
			p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(OrbitR))
			pts := regPoly(p.X, p.Y, 11, a*3, 3)
			fillPoly(dst, pts, scaleC(oc, 0.35))
			strokePoly(dst, pts, 2, oc, true)
		}
	}
	// shield bubble as a hex lattice dome
	if ms := w.maxShield(); ms > 0 && w.shield > 0 {
		f := w.shield / ms
		sc := modDefs[5].Col
		sr := R + 12
		strokePoly(dst, regPoly(x, y, sr, t*0.2, 6), float32(1+f), alpha(sc, 0.15+0.3*f), true)
	}
	// power rings: one per tier, segmented and counter-rotating
	for i := 0; i < pt; i++ {
		r := R + 16 + float64(i)*7
		sp := (0.4 + float64(i)*0.15) * float64(1-2*(i%2))
		segs := 3 + i
		rc := tierCols[i+1]
		for s := 0; s < segs; s++ {
			a := t*sp + float64(s)*2*math.Pi/float64(segs)
			arc(dst, x, y, r, a, a+math.Pi/float64(segs)*0.7, 1.5, alpha(rc, 0.55))
		}
	}
	// regen pulse
	if w.lv[URegen] > 0 {
		p := math.Mod(t*0.7, 1)
		ringC(dst, x, y, R+p*40, 2*(1-p), alpha(colGood, 0.5*(1-p)))
	}
	// armor plates
	plates := 0
	if w.lv[UDefense] > 0 {
		plates = 2 + w.lv[UDefense]/6
		if plates > 6 {
			plates = 6
		}
	}
	for i := 0; i < plates; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(R + 4))
		drawShadow(g.spr, sprPlate, p.X, p.Y, 30, a+math.Pi/2)
		drawSprite(g.spr, sprPlate, p.X, p.Y, 30, a+math.Pi/2, plainCS(), ebiten.BlendSourceOver)
	}
	// base platform, reactor core and turret sprites
	bs := 124 + float64(pt)*5
	drawShadow(g.spr, sprBase, x, y, bs, 0)
	drawSprite(g.spr, sprBase, x, y, bs, 0, plainCS(), ebiten.BlendSourceOver)
	pulse := 1 + 0.06*math.Sin(t*4)
	drawSprite(g.spr, sprCore, x, y, 54*pulse, t*0.5, plainCS(), ebiten.BlendSourceOver)
	glowDot(dst, x, y, 14+float64(pt), accent, 0.25)

	// extra barrels for multishot sit under the turret
	nb := 1 + w.lv[UMulti]/8
	if nb > 4 {
		nb = 4
	}
	rec := math.Min(8, math.Max(0, w.recoil)*40)
	ts := 88 + float64(pt)*3
	for b := 1; b < nb; b++ {
		off := float64(b) * 0.32 * float64(1-2*(b%2))
		aa := w.angle + off
		dir := Vec{math.Cos(aa), math.Sin(aa)}
		line(g.spr, TowerPos.Add(dir.Mul(14)), TowerPos.Add(dir.Mul(ts*0.55-rec)), 6, color.RGBA{60, 66, 80, 255})
		line(g.spr, TowerPos.Add(dir.Mul(20)), TowerPos.Add(dir.Mul(ts*0.55-rec)), 2, c)
	}
	dir := Vec{math.Cos(w.angle), math.Sin(w.angle)}
	tp := TowerPos.Sub(dir.Mul(rec))
	drawShadow(g.spr, sprTurret, tp.X, tp.Y, ts, w.angle-math.Pi/2)
	drawSprite(g.spr, sprTurret, tp.X, tp.Y, ts, w.angle-math.Pi/2, plainCS(), ebiten.BlendSourceOver)
	if w.recoil > 0.04 {
		for _, side := range []float64{-1, 1} {
			perp := Vec{-dir.Y, dir.X}.Mul(side * ts * 0.13)
			tip := tp.Add(dir.Mul(ts * 0.48)).Add(perp)
			glowDot(dst, tip.X, tip.Y, 8+w.recoil*40, c, 0.9)
		}
	}
	// hp arc
	f := w.hp / w.maxHP()
	arc(dst, x, y, R+16+float64(pt)*7+6, -math.Pi/2, -math.Pi/2+2*math.Pi*f, 2, alpha(lerpC(colBad, colGood, f), 0.6))
	if w.shockT > 0 {
		circle(dst, x, y, 60, alpha(modDefs[4].Col, w.shockT))
	}
}

// radar sweep and soft field inside the tower's range
func (g *Game) drawRangeField(dst *ebiten.Image, w *World) {
	r := w.rng_()
	c := tierCols[w.powerTier()]
	circle(dst, TowerPos.X, TowerPos.Y, r, alpha(c, 0.03))
	for i := 0; i < 72; i += 2 {
		a0 := float64(i)/72*math.Pi*2 + g.t*0.15
		a1 := float64(i+1)/72*math.Pi*2 + g.t*0.15
		line(dst, Vec{TowerPos.X + math.Cos(a0)*r, TowerPos.Y + math.Sin(a0)*r}, Vec{TowerPos.X + math.Cos(a1)*r, TowerPos.Y + math.Sin(a1)*r}, 1.5, alpha(c, 0.4))
	}
	sw := g.t * 1.4
	for k := 0; k < 14; k++ {
		a := sw - float64(k)*0.035
		line(dst, TowerPos, TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(r)), 2, alpha(c, 0.07*(1-float64(k)/14)))
	}
	// blips on enemies the sweep just passed
	for _, e := range w.enemies {
		d := e.Pos.Sub(TowerPos)
		if d.Len() > r {
			continue
		}
		ea := math.Atan2(d.Y, d.X)
		diff := math.Mod(sw-ea+20*math.Pi, 2*math.Pi)
		if diff < 0.8 {
			ringC(dst, e.Pos.X, e.Pos.Y, e.Size+4+diff*10, 1, alpha(c, 0.5*(1-diff/0.8)))
		}
	}
}

func (g *Game) drawEnemyFX(dst *ebiten.Image, e *Enemy) {
	def := enemyDefs[e.Kind]
	// spawn warp-in
	if e.Age < 0.4 {
		f := e.Age / 0.4
		ringC(dst, e.Pos.X, e.Pos.Y, e.Size*(3-2*f), 2, alpha(def.Col, 1-f))
	}
	// afterimages for fast movers
	if e.Speed*e.SlowF > 70 {
		dir := TowerPos.Sub(e.Pos).Norm()
		for k := 1; k <= 3; k++ {
			p := e.Pos.Sub(dir.Mul(float64(k) * 9))
			pts := regPoly(p.X, p.Y, e.Size*(1-0.15*float64(k)), math.Atan2(dir.Y, dir.X), 3)
			strokePoly(dst, pts, 1.5, alpha(def.Col, 0.35-0.1*float64(k)), true)
		}
	}
	// boss aura and mechanic tells
	if e.Boss {
		bc := bossCols[e.BossType]
		for k := 0; k < 3; k++ {
			p := math.Mod(g.t*0.8+float64(k)/3, 1)
			ringC(dst, e.Pos.X, e.Pos.Y, e.Size*1.8+p*40, 1.5, alpha(bc, 0.3*(1-p)))
		}
		if e.Tele > 0 {
			// juggernaut: flashing charge lane toward the hull
			dir := TowerPos.Sub(e.Pos).Norm()
			L := TowerPos.Dist(e.Pos) - TowerR
			on := math.Mod(g.t*10, 1) < 0.6
			for s := 0.0; s < L; s += 22 {
				if on {
					a := e.Pos.Add(dir.Mul(s))
					b := e.Pos.Add(dir.Mul(math.Min(L, s+12)))
					line(dst, a, b, 4, alpha(colBad, 0.8))
				}
			}
			ringC(dst, e.Pos.X, e.Pos.Y, e.Size*2.2*(e.Tele+0.3), 3, alpha(colBad, 0.8))
		}
		if e.Barrier > 0 {
			f := math.Min(1, e.Barrier)
			strokePoly(dst, regPoly(e.Pos.X, e.Pos.Y, e.Size*2.1, g.t, 6), 4, alpha(bossCols[BossWarden], 0.5+0.4*f), true)
			strokePoly(dst, regPoly(e.Pos.X, e.Pos.Y, e.Size*2.4, -g.t*0.7, 6), 2, alpha(colWhite, 0.4*f), true)
		}
	}
	// elites: affix-coloured double ring and crown pips
	if e.Elite {
		ac := affixCols[e.Affix]
		r := e.Size*1.9 + 2*math.Sin(g.t*5+e.Spin)
		ringC(dst, e.Pos.X, e.Pos.Y, r, 2, alpha(ac, 0.8))
		for k := 0; k < 3; k++ {
			a := -math.Pi/2 + float64(k-1)*0.35
			circle(dst, e.Pos.X+math.Cos(a)*(r+5), e.Pos.Y+math.Sin(a)*(r+5), 2.5, ac)
		}
		if e.Shield > 0 {
			f := e.Shield / e.MaxShield
			arc(dst, e.Pos.X, e.Pos.Y, r+8, -math.Pi/2, -math.Pi/2+2*math.Pi*f, 3, affixCols[AffShield])
		}
		if e.Affix == AffRegen && math.Mod(g.t+e.Spin, 1) < 0.5 {
			mono(dst, "+", 8, e.Pos.X+r, e.Pos.Y-r, ac, AlignC)
		}
	}
	if e.Kind == EPhaser && e.Phase < 0.6 && !e.Boss {
		ringC(dst, e.Pos.X, e.Pos.Y, e.Size*(1.5+e.Phase*2), 1.5, alpha(def.Col, 0.8))
	}
}

// enemy draw scale: pop in on spawn, squash on hit
func enemyScale(e *Enemy) float64 {
	s := 1.0
	if e.Age < 0.25 {
		s = e.Age / 0.25
	}
	if e.Hit > 0 {
		s *= 1 + e.Hit*3
	}
	return s
}

func (g *Game) drawScreenFX(dst *ebiten.Image) {
	w := g.w
	// cash orbs
	for _, o := range g.orbs {
		glowDot(dst, o.Pos.X, o.Pos.Y, 12, colGold, 0.5)
		drawSprite(dst, sprCoin, o.Pos.X, o.Pos.Y, 15, o.Age*6, plainCS(), ebiten.BlendSourceOver)
	}
	// low hull warning
	f := w.hp / w.maxHP()
	if f < 0.35 && !w.over {
		a := (0.35 - f) / 0.35 * (0.5 + 0.5*math.Sin(g.t*6))
		if g.meta.Set.NoFlash {
			a = (0.35 - f) / 0.35 * 0.5
		}
		for i := 0; i < 8; i++ {
			k := float64(i)
			c := alpha(colBad, a*0.08*(1-k/8))
			rect(dst, ArenaX, ArenaY+k*6, ArenaW, 6, c)
			rect(dst, ArenaX, ScreenH-(k+1)*6, ArenaW, 6, c)
			rect(dst, ArenaX+k*6, ArenaY, 6, ArenaH, c)
			rect(dst, ArenaX+ArenaW-(k+1)*6, ArenaY, 6, ArenaH, c)
		}
	}
	if g.flash > 0 && !g.meta.Set.NoFlash {
		rect(dst, ArenaX, ArenaY, ArenaW, ArenaH, alpha(colWhite, g.flash*0.5))
	}
}

// sprite stand-ins and tints for enemy kinds without their own art
var spriteAlias = map[EnemyKind]EnemyKind{ESplitter: EGrunt, EBomber: ERunner, EPhaser: EGunner}
var spriteTint = map[EnemyKind][3]float32{ESplitter: {1.25, 0.85, 0.45}, EBomber: {1.4, 0.55, 0.35}, EPhaser: {0.95, 0.6, 1.4}}
var bossTint = [][3]float32{{1, 1, 1}, {1.3, 0.85, 0.5}, {0.6, 0.9, 1.4}}

// sprite-based enemy rendering with shadow, hit flash and slow tint
func (g *Game) drawEnemySprite(dst, glow *ebiten.Image, e *Enemy) {
	k := e.Kind
	if a, ok := spriteAlias[k]; ok {
		k = a
	}
	img := sprEnemy[k]
	if img == nil {
		g.drawEnemy(glow, e)
		return
	}
	size := e.Size * 3.6 * enemyScale(e)
	if e.Boss {
		size = e.Size * 3.4 * enemyScale(e)
	}
	rot := math.Atan2(TowerPos.Y-e.Pos.Y, TowerPos.X-e.Pos.X) + math.Pi/2
	if e.Boss || e.Kind == ETank || e.Kind == ESplitter {
		rot = e.Spin * 0.25
	}
	drawShadow(dst, img, e.Pos.X, e.Pos.Y, size, rot)
	cs := plainCS()
	if t, ok := spriteTint[e.Kind]; ok {
		cs.Scale(t[0], t[1], t[2], 1)
	}
	if e.Boss {
		t := bossTint[e.BossType]
		cs.Scale(t[0], t[1], t[2], 1)
	}
	if e.Kind == EBomber {
		f := float32(1 + 0.5*math.Abs(math.Sin(g.t*10+e.Spin)))
		cs.Scale(f, f, f, 1)
	}
	if e.SlowT > 0 && e.SlowF < 1 {
		cs.Scale(0.75, 0.9, 1.2, 1)
	}
	if e.Blink > 0 {
		cs.ScaleAlpha(float32(1 - e.Blink*2))
	}
	drawSprite(dst, img, e.Pos.X, e.Pos.Y, size, rot, cs, ebiten.BlendSourceOver)
	if e.Hit > 0 {
		var hc ebiten.ColorScale
		hc.ScaleAlpha(float32(e.Hit / 0.08 * 0.35))
		drawSprite(glow, img, e.Pos.X, e.Pos.Y, size, rot, hc, ebiten.BlendLighter)
	}
}

// lock-on reticle: pixel corner brackets that tighten onto the tower's current target
func (g *Game) drawLock(dst *ebiten.Image, w *World) {
	e := w.lock
	if e == nil || e.Dead {
		return
	}
	c := colBad
	r := snap(e.Size*1.9 + 4 + 3*math.Sin(g.t*8))
	l := math.Max(6, r*0.5)
	x, y := snap(e.Pos.X), snap(e.Pos.Y)
	for _, s := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		cx, cy := x+s[0]*r, y+s[1]*r
		rect(dst, math.Min(cx, cx-s[0]*l), cy-1, l, 3, c)
		rect(dst, cx-1, math.Min(cy, cy-s[1]*l), 3, l, c)
	}
	rect(dst, x-1, y-1, 3, 3, alpha(c, 0.8))
}
