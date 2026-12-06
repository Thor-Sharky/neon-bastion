package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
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
	t := g.t
	R := 66.0

	// death ray beams
	if w.rayT > 0 {
		f := math.Min(1, w.rayT)
		for _, ang := range w.rayAngles() {
			dir := Vec{math.Cos(ang), math.Sin(ang)}
			end := TowerPos.Add(dir.Mul(w.rng_() * 1.3))
			line(dst, TowerPos, end, 14*f, alpha(modDefs[6].Col, 0.35))
			line(dst, TowerPos, end, 6*f, modDefs[6].Col)
			line(dst, TowerPos, end, 2, colWhite)
		}
	}
	// orbital blades
	if n := w.orbitN(); n > 0 {
		for i := 0; i < n; i++ {
			a := w.orbAng + float64(i)*2*math.Pi/float64(n)
			// pale-ice crescent along the orbit: a thick leading edge tapering into a
			// darker tail, so it reads as a spinning blade, not a pointer or needle
			// a 7x7 pixel shuriken that turns in 90-degree steps: reads as a spinning blade,
			// never as a pointer, and stays on the art-pixel grid
			p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(OrbitR))
			q := TowerPos.Add(Vec{math.Cos(a - 0.12), math.Sin(a - 0.12)}.Mul(OrbitR))
			rect(g.spr, snap2(q.X)-1, snap2(q.Y)-1, 2, 2, color.RGBA{0x3c, 0xc8, 0xe6, 255}) // smear pixel trailing on the orbit
			drawBladePix(g.spr, p.X, p.Y, int(g.t*12)%4)
		}
	}
	// shield: a hex lattice outline while charged
	if ms := w.maxShield(); ms > 0 && w.shield > 0 {
		f := w.shield / ms
		strokePoly(dst, regPoly(x, y, R+10, t*0.2, 6), 2, alpha(modDefs[5].Col, 0.35+0.45*f), true)
	}
	// one segmented power ring: segments grow with the tower's power tier
	if w.odT > 0 { // the segmented ring now only marks overdrive; at rest it read as a hull gauge
		segs := 2 + pt*2
		rc := tierCols[pt]
		if w.odT > 0 {
			rc = colODHot // cyan-white overdrive: the tower's own colour, hotter
		}
		hide := false
		for _, e := range w.enemies {
			if e.Boss && e.Tele > 0 {
				hide = true // the boss charge owns the eye; a dimmed ring read as an unexplained olive arc
			}
		}
		for s := 0; s < segs && !hide; s++ {
			a := t*0.5 + float64(s)*2*math.Pi/float64(segs)
			b := a + math.Pi/float64(segs)*0.8
			arc(dst, x, y, R+13, a, b, 2, scaleC(rc, 0.55))  // shaded outer edge (clear of the blade orbit)
			arc(dst, x, y, R+10, a, b, 4, rc)                // body, 2 art px
			hx, hy := x+math.Cos(b)*(R+11), y+math.Sin(b)*(R+11) // bright leading pixel
			rect(dst, snap2(hx)-2, snap2(hy)-2, 4, 4, colWhite)
		}
	}
	// armour plates
	plates := 0
	if w.lv[UDefense] > 0 {
		plates = min(6, 2+w.lv[UDefense]/6)
	}
	for i := 0; i < plates; i++ {
		a := float64(i)*math.Pi/3 + math.Pi/6
		p := TowerPos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(R - 4))
		drawSpr(g.spr, sprPlate, p.X, p.Y, 0, a+math.Pi/2, 0, plainCS(), ebiten.BlendSourceOver)
	}
	// base platform, reactor core and turret
	drawSprShadow(g.spr, sprBase, x, y, 0, 0)
	drawSpr(g.spr, sprBase, x, y, 0, 0, 0, plainCS(), ebiten.BlendSourceOver)
	drawSpr(g.spr, sprCore, x, y, 0, 0, 0, plainCS(), ebiten.BlendSourceOver) // unrotated: free rotation broke the core into checker noise

	rec := math.Min(6, math.Max(0, w.recoil)*40)
	dir := Vec{math.Cos(w.angle), math.Sin(w.angle)}
	tp := TowerPos.Sub(dir.Mul(rec))
	rot := w.angle + math.Pi/2
	drawSprShadow(g.spr, sprTurret, tp.X, tp.Y, 0, rot)
	drawSpr(g.spr, sprTurret, tp.X, tp.Y, 0, rot, 0, plainCS(), ebiten.BlendSourceOver)
	if w.frameID != FrBalanced {
		// the Frame recolours the turret's neon conduits
		fc := w.frame().Col
		img := sprTurret.frame(rot, 0, true)
		if img != nil {
			ow := float64(img.Bounds().Dx())
			op := &colorm.DrawImageOptions{Filter: ebiten.FilterNearest}
			op.GeoM.Translate(math.Floor((tp.X+xf.ox)*xf.s-ow/2), math.Floor((tp.Y+xf.oy)*xf.s-ow/2))
			var cm colorm.ColorM
			cm.Scale(0, 0, 0, 1)
			cm.Translate(float64(fc.R)/255, float64(fc.G)/255, float64(fc.B)/255, 0)
			colorm.DrawImage(g.spr, img, cm, op)
		}
	}
	drawSprE(dst, sprTurret, tp.X, tp.Y, 0, rot, 0, 0.35)
	// the turret's sensor eye is redrawn unrotated on the art grid: free-angle rotation of
	// its tiny light broke it into a red/cyan checker
	ey := tp.Sub(dir.Mul(19))
	ex, eyy := snap2(ey.X), snap2(ey.Y)
	rect(g.spr, ex-6, eyy-4, 12, 8, color.RGBA{0x12, 0x50, 0x6a, 255})
	rect(g.spr, ex-4, eyy-6, 8, 12, color.RGBA{0x12, 0x50, 0x6a, 255})
	rect(g.spr, ex-4, eyy-4, 8, 8, color.RGBA{0x3c, 0xc8, 0xe6, 255})
	rect(g.spr, ex-4, eyy-4, 4, 4, color.RGBA{0x9c, 0xf2, 0xff, 255})
	if w.recoil > 0.04 {
		for _, side := range []float64{-1, 1} {
			perp := Vec{-dir.Y, dir.X}.Mul(side * 14)
			tip := tp.Add(dir.Mul(46)).Add(perp)
			c := tierCols[pt]
			if w.odT > 0 {
				c = colOrange
			}
			circle(dst, tip.X, tip.Y, 3+w.recoil*14, alpha(c, 0.8))
			circle(dst, tip.X, tip.Y, 2, colWhite)
		}
	}
	// hull integrity arc (state shown on the tower itself)
	// hull arc only once the tower is damaged: at full health the top bar says it all
	// (no hull arc on the tower: the top bar shows hull, and a dim arc read as an artifact)
	if w.shockT > 0 {
		ringC(dst, x, y, 60, 4, alpha(modDefs[4].Col, w.shockT*1.5))
	}

}

// radar sweep and soft field inside the tower's range
func (g *Game) drawRangeField(dst *ebiten.Image, w *World) {
	r := w.rng_()
	c := tierCols[w.powerTier()]
	circle(dst, TowerPos.X, TowerPos.Y, r, alpha(c, 0.03))
	// range edge: a regular ring of 2x2 dots (one art pixel each) that reads as a boundary,
	// not as scratches on the floor
	for _, e := range w.enemies {
		if e.Boss && e.Tele > 0 {
			return // the charge telegraph owns the field while it winds up
		}
	}
	if w.strikeT > 0 {
		return // and so does an incoming strike
	}
	n := int(2 * math.Pi * r / 14) // evenly spaced single art pixels at fixed angular steps
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*math.Pi*2 + g.t*0.05
		rect(dst, math.Round((TowerPos.X+math.Cos(a)*r)/2)*2-1, math.Round((TowerPos.Y+math.Sin(a)*r)/2)*2-1, 2, 2, color.RGBA{0x3c, 0xc8, 0xe6, 255}) // brighter teal: reads apart from the floor ripple
	}
	// (radar blips removed: they lingered as empty rings around blinking phasers)
}

func (g *Game) drawEnemyFX(dst *ebiten.Image, e *Enemy) {
	def := enemyDefs[e.Kind]
	// spawn warp-in
	if e.Age < 0.4 {
		f := e.Age / 0.4
		rr := e.Size * (3 - 2*f)
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			rect(dst, snap2(e.Pos.X+math.Cos(a)*rr)-1, snap2(e.Pos.Y+math.Sin(a)*rr)-1, 2, 2, color.RGBA{0xd0, 0xe8, 0xff, 255}) // ice blue: white is reserved
		}
	}
	// engine trail for fast movers: a few stepped pixels behind them
	if e.Speed*e.SlowF > 70 && e.Age > 0.1 {
		dir := TowerPos.Sub(e.Pos).Norm()
		for k := 1; k <= 3; k++ {
			p := e.Pos.Sub(dir.Mul(e.Size*0.8 + float64(k)*6))
			circle(dst, p.X, p.Y, 3-float64(k)*0.7, alpha(def.Col, 0.7-0.18*float64(k)))
		}
	}
	// boss aura and mechanic tells
	if e.Boss {
		bc := bossCols[e.BossType]
		for k := 0; k < 1; k++ { // one aura ring: three stacked rings cluttered boss arrivals
			p := math.Mod(g.t*0.8+float64(k)/3, 1)
			ringC(dst, e.Pos.X, e.Pos.Y, e.Size*1.8+p*40, 1.5, alpha(bc, 0.3*(1-p)))
		}
		if e.Tele > 0 {
			// juggernaut: flashing charge lane toward the hull
			dir := TowerPos.Sub(e.Pos).Norm()
			L := TowerPos.Dist(e.Pos) - TowerR - 44 // stops a ring-width short of the hull and blades
			on := math.Mod(g.t*10, 1) < 0.6
			// a band as wide as the boss: a faint fill always, bright edges that flash
			perp := Vec{-dir.Y, dir.X}.Mul(e.Size * 0.9)
			// no fill: red cross-bars march toward the hull, so units inside keep their rims
			for s := math.Mod(g.t*120, 36); s < L; s += 36 { // half as many bars: the lane stays legible around units
				c := e.Pos.Add(dir.Mul(s))
				blocked := false
				for _, o := range g.w.enemies {
					if o != e && !o.Dead && o.Pos.Dist(c) < spriteRadius(o)+e.Size*0.8 {
						blocked = true // bars stop where a unit sits, so they never cut its sprite
						break
					}
				}
				if !blocked {
					line(dst, c.Add(perp.Mul(0.8)), c.Sub(perp.Mul(0.8)), 4, scaleC(colBad, 0.6)) // 2 art px, readable at 1x but under the units
				}
			}
			ec := color.RGBA{0xe0, 0x70, 0x8a, 255} // desaturated salmon edges, flashing lighter: they stay
			if on {                                // apart from crimson grunts and the white reticle
				ec = color.RGBA{0xff, 0x8a, 0x8a, 255}
			}
			// continuous edges with a dark outline, drawn on the layer under the sprites:
			// the lane reads as one shape and units still sit on top of it
			end := e.Pos.Add(dir.Mul(L))
			for _, side := range []float64{1, -1} {
				off := perp.Mul(side)
				line(dst, e.Pos.Add(off), end.Add(off), 6, color.RGBA{0x0b, 0x0a, 0x16, 255})
				line(dst, e.Pos.Add(off), end.Add(off), 2, ec) // 1 art px: the units inside stay louder
			}
			line(dst, end.Add(perp), end.Sub(perp), 6, color.RGBA{0x0b, 0x0a, 0x16, 255}) // end cap: the lane stops here
			line(dst, end.Add(perp), end.Sub(perp), 2, ec)
			// charge wind-up: a dotted ring that tightens, one art pixel per dot
			rr := spriteRadius(e) + 10 + 8*(1-math.Min(1, e.Tele)) // outside the hull and its health bar, tightening
			n := int(2 * math.Pi * rr / 14)
			for i := 0; i < n; i++ {
				a := float64(i)/float64(n)*2*math.Pi + g.t
				rect(dst, snap2(e.Pos.X+math.Cos(a)*rr)-2, snap2(e.Pos.Y+math.Sin(a)*rr)-2, 4, 4, chargeCol(g.t, i)) // pulsing white/hot-red: its own hue, never overdrive orange
			}
		}
		if e.Barrier > 0 {
			f := math.Min(1, e.Barrier)
			strokePoly(dst, regPoly(e.Pos.X, e.Pos.Y, e.Size*2.1, g.t, 6), 4, alpha(bossCols[BossWarden], 0.5+0.4*f), true)
			strokePoly(dst, regPoly(e.Pos.X, e.Pos.Y, e.Size*2.4, -g.t*0.7, 6), 2, alpha(colWhite, 0.4*f), true)
		}
	}
	// elites: affix-coloured double ring and crown pips
	if e.Elite {
		_ = affixCols[e.Affix] // marks are coloured in the late badge pass
		_ = e.Size // marks size themselves from the drawn footprint (spriteRadius)
		// two short bracket arcs (not a full ring) so packs of elites don't tangle
		brk := []float64{math.Pi * 0.65, math.Pi * 1.65}
		if e == g.w.lock {
			brk = nil // the target reticle already frames this unit; keep only the badge
		}
		for _, o := range g.w.enemies {
			if o == e {
				break
			}
			if o.Elite && !o.Dead && o.Pos.Dist(e.Pos) < (o.Size+e.Size)*2.4 {
				brk = nil // dense pack: one set of brackets per cluster, badges stay per unit
				break
			}
		}
		// (shielded elites keep their pips too: the gauge alone read as stray white dots)
		follower := false
		for _, o := range g.w.enemies {
			if o == e {
				break
			}
			if o.Elite && !o.Dead && o.Pos.Dist(e.Pos) < (o.Size+e.Size)*2.4 {
				follower = true // the pack's first elite speaks for the cluster
				break
			}
		}
		e.pips = brk != nil // pips draw in the late pass, so a square hull can't cover them
		// (crown pips removed: per-unit coloured triplets read as confetti in packs)
		if e.Shield > 0 && (!follower || e == g.w.lock) {
			f := e.Shield / e.MaxShield
			sr := spriteRadius(e) + 8 // centred on the hull, sweeping symmetrically from the top
			arc(dst, e.Pos.X, e.Pos.Y, sr, -math.Pi/2-0.55*math.Pi*f, -math.Pi/2+0.55*math.Pi*f, 6, color.RGBA{0x0b, 0x0a, 0x16, 255}) // dark under-stroke
			arc(dst, e.Pos.X, e.Pos.Y, sr, -math.Pi/2-0.55*math.Pi*f, -math.Pi/2+0.55*math.Pi*f, 4, affixCols[AffShield]) // open gauge (max 270°) so it never reads as a target ring
			arc(dst, e.Pos.X, e.Pos.Y, sr+1, -math.Pi/2-0.55*math.Pi*f, -math.Pi/2+0.55*math.Pi*f, 2, color.RGBA{0xd0, 0xe8, 0xff, 255}) // ice-blue outer highlight: apart from the hull's own blues
		}
		lead := true
		for _, o := range g.w.enemies {
			if o == e {
				break
			}
			if o.Elite && !o.Dead && o.Affix == e.Affix && o.Pos.Dist(e.Pos) < (o.Size+e.Size)*1.6 {
				lead = false // one badge per same-affix cluster
				break
			}
		}
		e.badge = lead && !follower // drawn in a late pass, above every sprite
	}
	if e.Kind == EPhaser && e.Phase < 0.6 && !e.Boss {
		// phase charge: four diagonal ticks closing in (a ring read as a strike marker)
		rr := e.Size * (1.5 + e.Phase*2)
		for k := 0; k < 4; k++ {
			a := math.Pi/4 + float64(k)*math.Pi/2
			// a short 2-art-px tick pointing at the unit, so it reads as "charging", not as dirt
			for k2 := 0.0; k2 < 2; k2++ {
				px, py := snap2(e.Pos.X+math.Cos(a)*(rr-k2*4)), snap2(e.Pos.Y+math.Sin(a)*(rr-k2*4))
				rect(dst, px-2, py-2, 4, 4, def.Col)
			}
		}
	}
}

// enemy draw scale: pop in on spawn, squash on hit
func enemyScale(e *Enemy) float64 {
	s := 1.0
	// no fractional scaling ever: it resampled the pixel art into smears. Spawn pops in
	// at exactly half size, and a hit shows as a white flash, not a squash.
	if e.Age < 0.12 {
		s = 0.5
	}
	return s
}

func (g *Game) drawScreenFX(dst *ebiten.Image) {
	w := g.w
	// cash orbs
	for _, o := range g.orbs {
		// exactly 2x on even pixels: one coin pixel per art pixel, like every other sprite
		drawSpr(dst, sprCoin, snap2(o.Pos.X)+float64(sprCoin.w%2), snap2(o.Pos.Y)+float64(sprCoin.w%2), float64(sprCoin.w)*2, 0, 0, plainCS(), ebiten.BlendSourceOver) // odd width: shift so the corner lands on an even pixel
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

// sprite-based enemy rendering: crisp pre-rotated frames, a 2-frame idle pulse,
// a 2-frame white hit flash and an emissive layer for the neon accents
func (g *Game) drawEnemySprite(dst, glow *ebiten.Image, e *Enemy) {
	s := sprEnemy[e.Kind]
	if e.Boss && sprBoss[e.BossType] != nil {
		s = sprBoss[e.BossType]
	}
	if s == nil {
		g.drawEnemy(glow, e)
		return
	}
	if e.Age < 0.1 {
		return // warping in (the warp ring is drawn by drawEnemyFX)
	}
	rot := math.Atan2(TowerPos.Y-e.Pos.Y, TowerPos.X-e.Pos.X) + math.Pi/2
	switch {
	case e.Boss && e.BossType == BossJuggernaut:
		if e.Dash > 0 {
			rot = math.Atan2(e.DashDir.Y, e.DashDir.X) + math.Pi/2
		}
	case e.Kind == ETank || e.Kind == ESplitter:
		rot = 0 // axis-aligned: the bulwark is square and the splitter's pods orbit in its frames
	case e.Boss:
		rot = e.Spin * 0.25
	}
	if !(e.Boss && e.BossType == BossJuggernaut && e.Dash > 0) {
		step := math.Pi / 2 // bosses too: 4 facings keep the big hand-built planes intact
		if !e.Boss && s.w <= 24 {
			step = math.Pi / 2 // small sprites face 4 ways: never resampled, every cluster intact
		}
		rot = math.Round(rot/step) * step
	}
	fps := 6.0
	if e.Kind == EBomber || e.Kind == ESwarm || e.Kind == ERunner {
		fps = 12 // engines and legs cycle fast
	}
	alt := int(g.t*fps + e.Spin*3)
	if e.Kind == EGunner && e.Pos.Dist(TowerPos) <= 205 {
		// anticipation tied to gameplay: the barrel charge tracks the real shot timer
		alt = min(3, int((1-math.Max(0, e.AtkCD)/2)*4))
		if e.AtkCD > 1.84 {
			alt = 4 // just fired: recoil with muzzle flash
		} else if e.AtkCD > 1.7 {
			alt = 5 // settling back
		}
	}
	if e.Blink > 0 && math.Mod(g.t*30, 2) < 1 {
		return // phaser blink flicker
	}
	// hovering units bob one art pixel in time with their animation (the shadow stays put)
	py := e.Pos.Y
	switch {
	case e.Kind == EGrunt || e.Kind == EGunner || e.Kind == EPhaser || (e.Boss && e.BossType != BossJuggernaut):
		py -= []float64{0, 2, 2, 0}[((alt%4)+4)%4]
	}
	ph := ((alt % 4) + 4) % 4
	wx := 0.0
	if !e.Boss {
		switch e.Kind {
		case ETank, ESplitter:
			py += []float64{0, 2, 2, 0}[((alt/2%4)+4)%4] // heavy hull settles on its treads
		case ERunner:
			wx = []float64{0, 2, 0, -2}[((alt/3%4)+4)%4] // weaves side to side (no off-grid rotation)
		case EBomber:
			py -= []float64{0, 2, 2, 0}[ph]
		}
	}
	px := e.Pos.X + wx
	if e.Boss && e.BossType == BossJuggernaut {
		away := e.Pos.Sub(TowerPos).Norm()
		if e.Tele > 0 {
			// anticipation: rear back two art pixels and shudder before the charge
			px += away.X*4 + []float64{-2, 2}[int(g.t*30)%2]
			py += away.Y * 4
		}
		if e.Dash > 0 {
			// smear: dithered afterimages trailing the charge
			for k := 1; k <= 3; k++ {
				p := e.Pos.Add(away.Mul(float64(k) * 14))
				drawSprWhite(glow, s, p.X, p.Y, 0, rot, alt, 0.5-0.13*float64(k))
			}
		}
	}
	if e.Kind == ERunner && !e.Boss {
		// speed afterimages: two solid, darker silhouettes trailing behind, on the art grid
		back := TowerPos.Sub(e.Pos).Norm().Mul(-1)
		drawSprFlat(dst, s, snap2(px+back.X*14), snap2(py+back.Y*14), rot, alt, color.RGBA{0x17, 0x14, 0x2a, 255})
		drawSprFlat(dst, s, snap2(px+back.X*7), snap2(py+back.Y*7), rot, alt, color.RGBA{0x37, 0x34, 0x52, 255})
	}
	drawSprShadow(dst, s, e.Pos.X, e.Pos.Y, 0, rot)
	drawSprRim(dst, s, px, py, rot, alt)
	drawSpr(dst, s, px, py, 0, rot, alt, plainCS(), ebiten.BlendSourceOver)
	if e.SlowT > 0 && e.SlowF < 1 {
		// frost: a palette-cyan ring with four ice pips instead of an off-palette tint
		r := float64(s.w) + 4
		// frost: four orbiting ice pips (no full ring, so packs stay untangled)
		for k := 0; k < 4; k++ {
			a := g.t + float64(k)*math.Pi/2
			rect(dst, snap2(e.Pos.X+math.Cos(a)*r)-2, snap2(e.Pos.Y+math.Sin(a)*r)-2, 4, 4, modDefs[2].Col) // frost pip
		}
	}
	ea := 0.55
	if !e.Boss && (e.Kind == ETank || e.Kind == EGunner) {
		ea = []float64{0.25, 1.0}[(int(g.t*3+e.Spin)%2+2)%2] // strong two-value core pulse
	}
	if e.Hit <= 0.04 {
		drawSprE(glow, s, px, py, 0, rot, alt, float32(ea)) // no glowing core through a hit flash
	}
	if e.Hit > 0.04 {
		// short partial flash: the outline and core still read through it
		drawSprWhite(dst, s, px, py, 0, rot, alt, 1) // solid: a partial alpha was dithered into a broken checker
	} else if e.Kind == EBomber && !e.Boss {
		// fuse ramp: flashes faster the closer it gets to the hull
		d := e.Pos.Dist(TowerPos) - TowerR
		if d < 160 {
			f := 2 + 10*(1-math.Max(0, d)/160)
			if math.Mod(g.t*f, 1) < 0.35 {
				drawSprWhite(dst, s, px, py, 0, rot, alt, 1)
			}
		}
	}
}

// lock-on reticle: pixel corner brackets that tighten onto the tower's current target
func (g *Game) drawLock(dst *ebiten.Image, w *World) {
	e := w.lock
	if e == nil || e.Dead {
		return
	}
	c := colWhite // white brackets: grunts share the old red
	r := snap2(tightHalf(e) + 6 + 2*math.Round(math.Sin(g.t*8))) // just outside the sprite: never hides the unit
	l := math.Max(6, r*0.5)
	x, y := snap(e.Pos.X), snap(e.Pos.Y)
	for _, s := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		cx, cy := x+s[0]*r, y+s[1]*r
		rect(dst, math.Min(cx, cx-s[0]*l), cy-1, l, 2, c) // 1 art px corners
		rect(dst, cx-1, math.Min(cy, cy-s[1]*l), 2, l, c)
	}
	if e.Hit <= 0.04 {
		// 2x2 art-grid tick, hidden during a hit flash so the flash stays a clean silhouette
		rect(dst, snap2(e.Pos.X)-2, snap2(e.Pos.Y)-2, 4, 4, colBad)
	}
}

var bladePix = [7]string{
	"...#...",
	"...##..",
	"o..#...",
	"ooo*ooo",
	"...#..o",
	"..##...",
	"...#...",
}

// drawBladePix draws the orbital blade: a solid steel saw disc lit from the top left
// (shadowed lower right, white hub) with six cyan teeth sticking out of its rim. The
// teeth step 15 degrees per frame while the lighting stays put, so it reads as a saw
// spinning, not as a washer or pickup. One art pixel per cell.
func drawBladePix(dst *ebiten.Image, x, y float64, rot int) {
	ice := color.RGBA{0xd6, 0xd0, 0xc8, 255}
	shade := color.RGBA{0x70, 0x70, 0x86, 255}
	edge := color.RGBA{0x3c, 0xc8, 0xe6, 255}
	dark := color.RGBA{0x17, 0x14, 0x2a, 255}
	// 15x15 art px: big enough to read as a saw at play scale, not a sparkle
	x0, y0 := snap2(x)-15, snap2(y)-15
	for r := 0; r < 15; r++ {
		for c := 0; c < 15; c++ {
			dx, dy := float64(c-7), float64(r-7)
			d := math.Hypot(dx, dy)
			var col color.RGBA
			switch {
			case d <= 1.0:
				col = color.RGBA{0x9e, 0x9c, 0xa8, 255} // grey rivet hub: a white ring with a dark dot read as an eye
			case d <= 2.3:
				col = dark // hub collar
			case d <= 5.2:
				col = ice
				if dx+dy > 1.5 {
					col = shade
				}
			case d <= 7.6:
				// raked sawteeth: wide at the rim, narrowing and leaning as they go out
				a := math.Mod(math.Atan2(dy, dx)*180/math.Pi+720+float64(rot)*15-(d-5.2)*12, 45)
				if a < 30*(7.8-d)/2.6 {
					col = edge
				} else if d <= 6.0 {
					col = dark // dark rim between the teeth keeps the disc solid on any floor
				} else {
					continue
				}
			default:
				continue
			}
			rect(dst, x0+float64(c)*2, y0+float64(r)*2, 2, 2, col)
		}
	}
}

// chargeCol makes the boss charge telegraph pulse white and hot red, a pair no buff uses.
func chargeCol(t float64, i int) color.RGBA {
	if (int(t*8)+i)%2 == 0 {
		return color.RGBA{0xff, 0x8a, 0x8a, 255} // salmon and warning red: white is reserved
	}
	return color.RGBA{0xec, 0x3a, 0x52, 255}
}

