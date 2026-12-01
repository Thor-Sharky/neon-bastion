package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	colBG      = color.RGBA{7, 9, 20, 255}
	colPanel   = color.RGBA{12, 16, 34, 255}
	colPanel2  = color.RGBA{20, 26, 52, 255}
	colLine    = color.RGBA{40, 60, 110, 255}
	colText    = color.RGBA{220, 230, 255, 255}
	colDim     = color.RGBA{120, 135, 175, 255}
	colGold    = color.RGBA{255, 210, 60, 255}
	colGood    = color.RGBA{90, 255, 160, 255}
	colBad     = color.RGBA{255, 80, 100, 255}
	colCore    = color.RGBA{90, 230, 255, 255}
	colAccent  = color.RGBA{60, 180, 255, 255}
	colWhite   = color.RGBA{255, 255, 255, 255}
)

// static background for a sector
func makeBackground(w *World) *ebiten.Image {
	img := ebiten.NewImage(ScreenW, ScreenH)
	img.Fill(colBG)
	sec := sectors[w.sector]
	acc := sec.Accent
	// vignette gradient
	for i := 0; i < 24; i++ {
		f := float64(i) / 24
		c := alpha(lerpC(color.RGBA{14, 18, 40, 255}, colBG, f), 1)
		r := 900 - f*700
		circle(img, MapX+MapW/2, MapY+MapH/2, r, alpha(c, 0.25))
	}
	// grid
	for x := 0; x <= GridW; x++ {
		line(img, Vec{MapX + float64(x)*Tile, MapY}, Vec{MapX + float64(x)*Tile, MapY + MapH}, 1, alpha(acc, 0.08))
	}
	for y := 0; y <= GridH; y++ {
		line(img, Vec{MapX, MapY + float64(y)*Tile}, Vec{MapX + MapW, MapY + float64(y)*Tile}, 1, alpha(acc, 0.08))
	}
	// grid dots
	for x := 0; x <= GridW; x++ {
		for y := 0; y <= GridH; y++ {
			circle(img, MapX+float64(x)*Tile, MapY+float64(y)*Tile, 1.5, alpha(acc, 0.25))
		}
	}
	// path
	pts := w.path
	strokePoly(img, pts, Tile+10, alpha(acc, 0.12), false)
	strokePoly(img, pts, Tile+2, alpha(acc, 0.55), false)
	strokePoly(img, pts, Tile-4, color.RGBA{10, 14, 30, 255}, false)
	strokePoly(img, pts, Tile-10, color.RGBA{14, 20, 42, 255}, false)
	// chevrons along path
	for d := 20.0; d < w.pathLen-20; d += 36 {
		p := w.posAt(d)
		q := w.posAt(d + 1)
		dir := q.Sub(p).Norm()
		perp := Vec{-dir.Y, dir.X}
		a := p.Add(dir.Mul(5))
		b := p.Sub(dir.Mul(3)).Add(perp.Mul(7))
		c := p.Sub(dir.Mul(3)).Sub(perp.Mul(7))
		strokePoly(img, []Vec{b, a, c}, 2, alpha(acc, 0.22), false)
	}
	// clip outside map
	rect(img, MapX+MapW, 0, ScreenW-MapW, ScreenH, colPanel)
	rect(img, 0, 0, ScreenW, MapY, colPanel)
	// map frame
	line(img, Vec{MapX + MapW, MapY}, Vec{MapX + MapW, ScreenH}, 2, alpha(acc, 0.6))
	line(img, Vec{0, MapY}, Vec{ScreenW, MapY}, 2, alpha(acc, 0.6))
	return img
}

func (g *Game) drawCore(dst *ebiten.Image, w *World) {
	p := w.path[len(w.path)-1]
	t := g.t
	acc := sectors[w.sector].Accent
	if w.leakFlash > 0 {
		acc = lerpC(acc, colBad, w.leakFlash*2)
	}
	circle(dst, p.X, p.Y, 30+3*math.Sin(t*2), alpha(acc, 0.15))
	fillPoly(dst, regPoly(p.X, p.Y, 22, t*0.5, 6), color.RGBA{10, 20, 40, 255})
	strokePoly(dst, regPoly(p.X, p.Y, 22, t*0.5, 6), 3, acc, true)
	strokePoly(dst, regPoly(p.X, p.Y, 14, -t*0.8, 6), 2, alpha(colWhite, 0.8), true)
	circle(dst, p.X, p.Y, 6+math.Sin(t*4), colWhite)
	// spawn portal
	s := w.path[0]
	s.X = math.Max(MapX+6, math.Min(MapX+MapW-6, s.X))
	s.Y = math.Max(MapY+6, math.Min(MapY+MapH-6, s.Y))
	for i := 0; i < 3; i++ {
		r := 10 + math.Mod(t*20+float64(i)*10, 30)
		ringC(dst, s.X, s.Y, r, 2, alpha(colBad, 1-r/40))
	}
}

func (g *Game) drawEnemy(dst *ebiten.Image, w *World, e *Enemy) {
	def := enemyDefs[e.Kind]
	c := def.Col
	if e.Hit > 0 {
		c = lerpC(c, colWhite, 0.7)
	}
	x, y, r := e.Pos.X, e.Pos.Y, e.Size
	dark := scaleC(def.Col, 0.22)
	switch def.Sides {
	case 0:
		circle(dst, x, y, r, dark)
		ringC(dst, x, y, r, 2.5, c)
		circle(dst, x, y, r*0.35, c)
	case 3:
		q := w.posAt(e.Dist + 2)
		ang := math.Atan2(q.Y-y, q.X-x)
		pts := regPoly(x, y, r, ang, 3)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
	default:
		pts := regPoly(x, y, r, e.Spin*0.6, def.Sides)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
		if e.Boss {
			strokePoly(dst, regPoly(x, y, r*0.6, -e.Spin, 4), 2.5, colWhite, true)
			circle(dst, x, y, r*0.22, colWhite)
			ringC(dst, x, y, r+6+2*math.Sin(g.t*6), 1.5, alpha(c, 0.6))
		} else if def.Armor > 0 {
			strokePoly(dst, regPoly(x, y, r*0.55, e.Spin*0.6, def.Sides), 2, alpha(c, 0.7), true)
		} else {
			circle(dst, x, y, r*0.3, c)
		}
	}
	if e.SlowT > 0 && e.SlowF < 1 {
		ringC(dst, x, y, r+3, 2, alpha(color.RGBA{150, 210, 255, 255}, 0.7))
	}
}

func (g *Game) drawEnemyHP(dst *ebiten.Image, e *Enemy) {
	if e.HP >= e.MaxHP {
		return
	}
	bw := math.Max(18, e.Size*2)
	if e.Boss {
		bw = 60
	}
	x := e.Pos.X - bw/2
	y := e.Pos.Y - e.Size - 9
	f := math.Max(0, e.HP/e.MaxHP)
	rect(dst, x-1, y-1, bw+2, 5, color.RGBA{0, 0, 0, 200})
	col := lerpC(colBad, colGood, f)
	rect(dst, x, y, bw*f, 3, col)
}

func (g *Game) drawTower(dst *ebiten.Image, w *World, t *Tower) {
	def := towerDefs[t.Kind]
	c := def.Col
	if t.Flash > 0 {
		c = lerpC(c, colWhite, t.Flash*2)
	}
	drawTowerShape(dst, t.Kind, t.Pos.X, t.Pos.Y, t.Angle, c, g.t, t.Pulse, t.Kind == TLaser && t.Lock != nil, w != nil && w.overclockT > 0)
	if t.Kind == TLaser && t.Lock != nil && !t.Lock.Dead {
		dir := t.Lock.Pos.Sub(t.Pos).Norm()
		a := t.Pos.Add(dir.Mul(16))
		wd := 2 + t.Ramp*1.3
		line(dst, a, t.Lock.Pos, wd+5, alpha(def.Col, 0.25))
		line(dst, a, t.Lock.Pos, wd, def.Col)
		line(dst, a, t.Lock.Pos, math.Max(1, wd*0.35), colWhite)
		circle(dst, t.Lock.Pos.X, t.Lock.Pos.Y, 4+t.Ramp, alpha(colWhite, 0.8))
	}
}

func drawTowerShape(dst *ebiten.Image, k TowerKind, x, y, ang float64, c color.RGBA, tm, pulse float64, active, oc bool) {
	base := color.RGBA{14, 20, 40, 255}
	rrect(dst, x-19, y-19, 38, 38, 8, base)
	bc := alpha(c, 0.45)
	if oc {
		bc = alpha(colWhite, 0.4+0.3*math.Sin(tm*20))
	}
	rrectStroke(dst, x-19, y-19, 38, 38, 8, 1.5, bc)
	dir := Vec{math.Cos(ang), math.Sin(ang)}
	ctr := Vec{x, y}
	recoil := pulse * 30
	dark := scaleC(c, 0.25)
	switch k {
	case TBlaster:
		tip := ctr.Add(dir.Mul(20 - recoil))
		line(dst, ctr, tip, 6, c)
		circle(dst, x, y, 11, dark)
		ringC(dst, x, y, 11, 2.5, c)
		circle(dst, tip.X, tip.Y, 2.5, colWhite)
	case TCannon:
		tip := ctr.Add(dir.Mul(17 - recoil*0.6))
		line(dst, ctr, tip, 10, c)
		pts := regPoly(x, y, 14, ang+math.Pi/8, 8)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
		circle(dst, x, y, 4, c)
	case TFrost:
		rot := tm * 0.8
		for i := 0; i < 6; i++ {
			a := rot + float64(i)*math.Pi/3
			e := ctr.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(15))
			line(dst, ctr, e, 2.5, c)
			circle(dst, e.X, e.Y, 2.5, colWhite)
		}
		circle(dst, x, y, 7+pulse*10, dark)
		ringC(dst, x, y, 7+pulse*10, 2, c)
	case TLaser:
		pts := regPoly(x, y, 15, ang, 4)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
		e := ctr.Add(dir.Mul(13))
		r := 3.0
		if active {
			r = 4.5 + math.Sin(tm*30)
		}
		circle(dst, e.X, e.Y, r, colWhite)
	case TTesla:
		circle(dst, x, y, 12, dark)
		for i := 0; i < 3; i++ {
			ringC(dst, x, y+6-float64(i)*5, 10-float64(i)*2, 2, c)
		}
		oy := y - 12 + math.Sin(tm*3)*2
		circle(dst, x, oy, 6+pulse*8, alpha(c, 0.4))
		circle(dst, x, oy, 4.5, colWhite)
	case TMint:
		pts := regPoly(x, y, 14, tm*0.5, 6)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
		drawTextOutlined(dst, "$", 16, true, x, y, c, AlignC)
	case TRail:
		perp := Vec{-dir.Y, dir.X}
		back := ctr.Sub(dir.Mul(6 - recoil*0.3))
		tip := ctr.Add(dir.Mul(24 - recoil*0.5))
		line(dst, back.Add(perp.Mul(4)), tip.Add(perp.Mul(4)), 3, c)
		line(dst, back.Sub(perp.Mul(4)), tip.Sub(perp.Mul(4)), 3, c)
		pts := regPoly(x, y, 10, ang+math.Pi/4, 4)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2, c, true)
		circle(dst, x, y, 3, colWhite)
	}
}

func (g *Game) drawTowerBadges(dst *ebiten.Image, t *Tower) {
	x, y := t.Pos.X, t.Pos.Y
	lv := itoa(t.Level)
	drawTextOutlined(dst, lv, 11, true, x+17, y+14, colText, AlignR)
	rk := rankFor(t.Kills)
	for i := 0; i < rk; i++ {
		cx := x - 15 + float64(i)*5
		fillPoly(dst, []Vec{{cx - 2, y - 17}, {cx + 2, y - 17}, {cx, y - 13}}, colGold)
	}
}

func (g *Game) drawWorld(fx *ebiten.Image, w *World) {
	g.drawCore(fx, w)
	for _, t := range w.sortedTowers() {
		g.drawTower(fx, w, t)
	}
	for _, e := range w.enemies {
		g.drawEnemy(fx, w, e)
	}
	for _, p := range w.projs {
		dir := p.Last.Sub(p.Pos).Norm()
		tail := p.Pos.Sub(dir.Mul(10))
		if p.Splash > 0 {
			circle(fx, p.Pos.X, p.Pos.Y, 6, alpha(p.Col, 0.4))
			circle(fx, p.Pos.X, p.Pos.Y, 4, p.Col)
			circle(fx, p.Pos.X, p.Pos.Y, 2, colWhite)
		} else {
			line(fx, tail, p.Pos, 3, p.Col)
			circle(fx, p.Pos.X, p.Pos.Y, 2.5, colWhite)
		}
	}
	for _, b := range w.beams {
		f := b.Life / b.Max
		strokePoly(fx, b.Pts, float32(b.W*2.5*f), alpha(b.Col, 0.3*f), false)
		strokePoly(fx, b.Pts, float32(b.W*f+0.5), alpha(b.Col, f), false)
		strokePoly(fx, b.Pts, float32(math.Max(0.8, b.W*0.4*f)), alpha(colWhite, f), false)
	}
	for _, p := range w.parts {
		f := p.Life / p.Max
		if p.Ring {
			r := p.Size * (1 - f*f*0.7)
			ringC(fx, p.Pos.X, p.Pos.Y, r, 3*f+0.5, alpha(p.Col, f*0.9))
		} else {
			circle(fx, p.Pos.X, p.Pos.Y, p.Size*f+0.4, alpha(p.Col, math.Min(1, f*1.5)))
		}
	}
}

func (g *Game) drawWorldOverlay(dst *ebiten.Image, w *World) {
	for _, e := range w.enemies {
		g.drawEnemyHP(dst, e)
	}
	for _, t := range w.towers {
		g.drawTowerBadges(dst, t)
	}
	for _, t := range w.texts {
		a := math.Min(1, t.Life*2)
		size := 13.0
		if t.Big {
			size = 26
		}
		drawTextOutlined(dst, t.Text, size, true, t.Pos.X, t.Pos.Y, alpha(t.Col, a), AlignC)
	}
}
