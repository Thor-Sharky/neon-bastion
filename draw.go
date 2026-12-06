package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

var arenaBG *ebiten.Image

func makeArenaBG() *ebiten.Image {
	img := ebiten.NewImage(ScreenW, ScreenH)
	img.Fill(colBG)
	for i := 0; i < 24; i++ {
		f := float64(i) / 24
		circle(img, TowerPos.X, TowerPos.Y, 700-f*620, alpha(color.RGBA{14, 20, 46, 255}, 0.18))
	}
	for r := 80.0; r < 600; r += 80 {
		ringC(img, TowerPos.X, TowerPos.Y, r, 1, alpha(colAccent, 0.06))
	}
	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		d := Vec{math.Cos(a), math.Sin(a)}
		line(img, TowerPos.Add(d.Mul(60)), TowerPos.Add(d.Mul(600)), 1, alpha(colAccent, 0.04))
	}
	return img
}

func (g *Game) Draw(screen *ebiten.Image) {
	if arenaBG == nil {
		arenaBG = makeArenaBG()
	}
	switch g.scene {
	case SceneTitle:
		g.drawTitle(screen)
	case SceneHub:
		g.drawHub(screen)
	case SceneGame:
		g.drawGame(screen)
	}
	// ui particles
	for _, p := range g.parts {
		f := p.Life / p.Max
		if p.Ring {
			ringC(screen, p.Pos.X, p.Pos.Y, p.Size*(1-f), 3*f, alpha(p.Col, f))
		} else {
			circle(screen, p.Pos.X, p.Pos.Y, p.Size*f+0.5, alpha(p.Col, f))
		}
	}
	if g.settings {
		g.drawSettings(screen)
	}
	if g.toastT > 0 {
		a := math.Min(1, g.toastT*2)
		w := textW(g.toastMsg, 15, true) + 56
		x := (ScreenW - w) / 2
		if g.scene == SceneGame {
			x = (ArenaW - w) / 2
		}
		y := 60.0 - (1-a)*10
		fillPoly(screen, chamferPts(x, y, w, 34, 10), alpha(color.RGBA{36, 8, 20, 255}, 0.95*a))
		strokePoly(screen, chamferPts(x, y, w, 34, 10), 1.5, alpha(colBad, a), true)
		fillPoly(screen, []Vec{{x + 14, y + 9}, {x + 26, y + 25}, {x + 2, y + 25}}, alpha(colBad, a))
		drawTextOutlined(screen, g.toastMsg, 15, true, x+w/2+10, y+17, alpha(colText, a), AlignC)
	}
	g.drawPadCursor(screen)
	if g.meta.Set.Scan {
		g.ovl.Draw(screen, g.t)
	}
	if g.meta.Set.ShowFPS {
		mono(screen, fmt.Sprintf("FPS %.0f", ebiten.ActualFPS()), 11, 8, ScreenH-12, colGood, AlignL)
	}
	g.debugDraw(screen)
}

func (g *Game) glow(src, dst *ebiten.Image, s float32) {
	if g.meta.Set.Glow {
		g.bloom.Apply(src, dst, s)
	}
}

// pixel-art button: flat fill with bevel rows, inverted when active
func (g *Game) hbtn(dst *ebiten.Image, r R, label string, size float64, c color.RGBA, enabled, active bool) bool {
	hover := r.In(g.mx, g.my) && enabled
	ch := math.Min(8, r.H*0.3)
	r = R{snap(r.X), snap(r.Y), snap(r.W), snap(r.H)}
	pts := chamferPts(r.X, r.Y, r.W, r.H, ch)
	fill := holoFill2
	switch {
	case active:
		fill = scaleC(c, 0.38)
	case hover:
		fill = lerpC(holoFill2, c, 0.22)
	}
	fillPoly(dst, pts, fill)
	hi, lo := alpha(colWhite, 0.10), color.RGBA{0, 0, 0, 110}
	if active {
		hi, lo = lo, hi
	}
	cc := math.Max(pxStep, float64(int(ch/pxStep))*pxStep)
	rect(dst, r.X+cc, r.Y+2, r.W-cc-2, 3, hi)
	rect(dst, r.X+2, r.Y+r.H-5, r.W-cc-2, 3, lo)
	ec := alpha(c, 0.55)
	if !enabled {
		ec = alpha(colDim, 0.3)
	} else if hover || active {
		ec = c
	}
	strokePoly(dst, pts, 2, ec, true)
	if enabled {
		rect(dst, r.X+4, r.Y+cc+2, 3, r.H-cc-8, ec)
	}
	tc := colText
	if !enabled {
		tc = colDim
	}
	if label != "" {
		drawTextOutlined(dst, label, size, true, r.X+r.W/2, r.Y+r.H/2, tc, AlignC)
	}
	return hover
}

func (g *Game) dim(dst *ebiten.Image) {
	rect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{0, 2, 10, 180})
}

func (g *Game) modal(dst *ebiten.Image, wd, h float64, accent color.RGBA, title string) R {
	r := R{(ScreenW - wd) / 2, (ScreenH - h) / 2, wd, h}
	holoPanel(dst, r.X, r.Y, r.W, r.H, 22, color.RGBA{8, 12, 30, 250}, accent)
	if title != "" {
		tw := monoW(title, 11)
		fillPoly(dst, []Vec{{r.X + 30, r.Y}, {r.X + 50 + tw, r.Y}, {r.X + 42 + tw, r.Y + 18}, {r.X + 22, r.Y + 18}}, accent)
		mono(dst, title, 11, r.X+36, r.Y+9, color.RGBA{6, 8, 20, 255}, AlignL)
	}
	return r
}

func plate(dst *ebiten.Image, r R, label string, c color.RGBA) {
	holoPanel(dst, r.X, r.Y, r.W, r.H, 8, holoFill, alpha(c, 0.8))
	mono(dst, label, 9, r.X+12, r.Y+9, alpha(c, 0.75), AlignL)
}

// ---------- Game ----------

func (g *Game) drawGame(screen *ebiten.Image) {
	w := g.w
	sx, sy := 0.0, 0.0
	if w.shake > 0 && g.meta.Set.Shake {
		sx = snapShake((math.Sin(g.t*91) + math.Sin(g.t*53)) * w.shake * 0.5)
		sy = snapShake((math.Cos(g.t*77) + math.Sin(g.t*61)) * w.shake * 0.5)
	}
	screen.Fill(colBG)
	pb := g.pix
	pb.lo.Clear()
	pb.fx.Clear()
	pb.glow.Clear()
	AA = false

	// ---- world, drawn on the half-resolution pixel grid ----
	xf = worldXF()
	if sprFloor != nil {
		pb.lo.DrawImage(sprFloor, nil) // palette-pure; the tier colour lives in the field grid
	}
	gc := colAccent
	if w.tier > 0 {
		gc = lerpC(colAccent, tierDefs[w.tier].Col, 0.55)
	}
	if w.bossAlive() {
		gc = lerpC(colAccent, colBad, 0.55+0.25*math.Sin(g.t*3))
	}
	g.grid.Draw(pb.lo, pb.fx, gc, Vec{}, g.t)
	g.drawRangeField(pb.lo, w)
	g.spr = pb.lo
	g.drawWorld(pb.fx, w)
	g.drawLock(pb.lo, w)
	g.drawBadges(pb.lo, w)
	for _, e := range w.enemies {
		g.drawEnemyHP(pb.lo, e)
	}
	g.drawThreats(pb.fx, w)
	xf = xform{}

	// ---- composite: crisp 2x upscale, dithered effects, posterized low-res bloom ----
	upscale(screen, pb.lo, paletteShader, ArenaX+sx, ArenaY+sy, ebiten.BlendSourceOver)
	upscale(screen, pb.fx, ditherShader, ArenaX+sx, ArenaY+sy, ebiten.BlendSourceOver)
	if g.meta.Set.Glow {
		pb.bloom.Apply(pb.fx, pb.glow, 0.7)
		upscale(screen, pb.glow, posterShader, ArenaX+sx, ArenaY+sy, ebiten.BlendLighter)
	}

	// arena overlays on the same 2px grid
	xf = screenXF(sx, sy)
	g.drawStrikeWorld(screen)
	xf = xform{}
	for _, c := range w.caches {
		// the label takes whichever side (above, below) is free of units, their floor
		// diamonds and badges; with both sides busy it waits, like the callouts do
		busy := func(ly float64) bool {
			for _, e := range w.enemies {
				r := spriteRadius(e)
				if e.Elite {
					r = math.Max(r, tightHalf(e)*1.6+12) // floor diamond reach
				}
				if !e.Dead && math.Abs(e.Pos.X-c.Pos.X) < 40+r && math.Abs(e.Pos.Y-ly) < 10+r {
					return true
				}
			}
			return false
		}
		ly := c.Pos.Y - cacheR - 18
		if busy(ly) {
			ly = c.Pos.Y + cacheR + 18
			if busy(ly) {
				continue
			}
		}
		mono(screen, "CACHE", 16, snap2(c.Pos.X), snap2(ly), cacheCol, AlignC) // 2x label, matches the art pixel
	}
	if w.frenzyT > 0 {
		mono(screen, fmt.Sprintf("FRENZY %.0fs", w.frenzyT), 16, ArenaW/2, ArenaY+112, alpha(colGold, 0.6+0.4*math.Sin(g.t*8)), AlignC)
	}
	g.drawScreenFX(screen)
	for pass := 0; pass < 2 && !w.drafting && g.ov == OvNone && !w.over; pass++ { // small texts first; none over a modal
		for _, t := range w.texts {
			// hard pop-out instead of fading through dark palette steps
			if t.Life < 0.12 || t.Big != (pass == 1) {
				continue
			}
			if t.Big && w.isBossWave(w.wave) && (w.waveFlash > 1.0 || (w.waveFlash > 0 && !w.newestCallout(t))) {
				continue // callouts wait while the boss warning is on screen, then one at a time
			}
			if !t.Big && w.underCallout(t.Pos) {
				continue // the announcement band wins; no half-hidden numbers behind it
			}
			if !t.Big && g.tipR.W > 0 && t.Pos.X+sx > g.tipR.X-30 && t.Pos.X+sx < g.tipR.X+g.tipR.W+30 && t.Pos.Y+sy > g.tipR.Y-12 && t.Pos.Y+sy < g.tipR.Y+g.tipR.H+12 {
				continue // the hovered tooltip wins: no numbers sliced by its edge
			}
			size := 16.0
			if t.Big {
				size = 24
			} else if t.Crit {
				size = 16 // crits differ by colour, not by an off-grid 3x font
			}
			x, y := snap2(t.Pos.X+sx), snap2(t.Pos.Y+sy)
			if t.Big {
				bw := snap2(monoW(t.Text, size) + 20)
				under := false
				for _, e := range w.enemies {
					if !e.Dead && math.Abs(e.Pos.X-t.Pos.X) < bw/2+e.Size && math.Abs(e.Pos.Y-t.Pos.Y) < 14+e.Size {
						under = true
					}
				}
				if under {
					continue // a unit is underneath: the callout waits rather than covering it
				}
				rect(screen, x-bw/2, y-14, bw, 28, colBG) // solid backing strip
			}
			if !t.Big {
				bw := snap2(monoW(t.Text, size) + 8)
				rect(screen, x-bw/2-2, y-10, bw+4, 20, colBG) // solid, slightly wider backing plate
				for _, o := range [][2]float64{{-2, 0}, {2, 0}, {0, -2}, {0, 2}} {
					mono(screen, t.Text, size, x+o[0], y+o[1], colBG, AlignC) // 1 art px outline
				}
			}
			mono(screen, t.Text, size, x, y, t.Col, AlignC)
		}
	}
	g.drawArenaHUD(screen)
	if g.ov == OvNone {
		g.drawBanners(screen) // warnings never linger under a modal
	}
	g.tipR = R{}
	g.drawEnemyTip(screen)
	g.drawTopBar(screen)
	g.drawPanel(screen)
	if w.drafting && !w.over {
		rect(screen, PX, 0, ScreenW-PX, ScreenH, alpha(colBG, 0.7)) // dim the panel like the arena
		rect(screen, 0, 0, PX, ArenaY, alpha(colBG, 0.7))
		g.fx.Clear()
		g.drawDraft(screen)
		screen.DrawImage(g.fx, nil)
	}

	switch g.ov {
	case OvResults:
		g.drawResults(screen)
	case OvMenu:
		g.drawMenu(screen)
	case OvHelp:
		g.drawHelp(screen)
	case OvConfirmEnd:
		g.drawConfirm(screen)
	case OvVictory:
		g.drawVictory(screen)
	}
}

func (g *Game) drawWorld(fx *ebiten.Image, w *World) {
	// scorch decals fade out in three hard steps; fresh ones still glow with embers
	for _, d := range w.decals {
		f := d.Life / d.Max
		step := math.Ceil(f*3) / 3
		if step > 0.34 {
			// a sparse ring of ash pixels: a filled dark disc read as a hole in the floor
			n := 8
			for k := 0; k < n; k++ {
				a := float64(k) * 2 * math.Pi / float64(n)
				rect(g.spr, snap2(d.Pos.X+math.Cos(a)*d.Size)-1, snap2(d.Pos.Y+math.Sin(a)*d.Size)-1, 2, 2, color.RGBA{0x26, 0x21, 0x3e, 255})
			}
		}
		// (the fresh-decal glow disc was removed: its partial alpha went through the dither
		// pass as a red/grey checker blob)
	}
	// singularity
	if w.holeT > 0 {
		p := w.holePos
		for i := 0; i < 5; i++ {
			rr := 150 * (1 - math.Mod(g.t*1.5+float64(i)*0.2, 1))
			ringC(fx, p.X, p.Y, rr, 2, alpha(modDefs[7].Col, 0.6*(1-rr/150)+0.1))
		}
		circle(fx, p.X, p.Y, 20, color.RGBA{0, 0, 0, 255})
		ringC(fx, p.X, p.Y, 22, 3, modDefs[7].Col)
	}
	// kill bursts sit under living units so a dying neighbour never hides one
	for _, b := range g.booms {
		if b.T < 0 {
			continue
		}
		f := int(b.T / boomFrame)
		if f > 3 { // frames 4-5 were soft smoke puffs that read as mud: end on the hard flash
			continue
		}
		k := 0
		if b.Big {
			k = 1
		}
		img := sprBoom[k][f]
		if img == nil {
			continue
		}
		sz := float64(img.Bounds().Dx())
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
		op.GeoM.Translate(math.Floor((b.Pos.X+xf.ox)*xf.s-sz/2), math.Floor((b.Pos.Y+xf.oy)*xf.s-sz/2))
		g.spr.DrawImage(img, op) // every frame on the sprite layer, under the living units
	}
	// sparks and rings sit under living units too: effects never hide a target
	for _, p := range w.parts {
		f := p.Life / p.Max
		if p.Shard {
			if f > 0.25 {
				sz := math.Min(4, math.Max(2, math.Round(p.Size*f/2)*2))
				sc := color.RGBA{0xff, 0x9a, 0x40, 255} // hull chips glow orange, then cool to grey
				if f < 0.55 {
					sc = color.RGBA{0x70, 0x70, 0x86, 255}
				}
				rect(g.spr, snap2(p.Pos.X)-sz/2, snap2(p.Pos.Y)-sz/2, sz, sz, sc)
			}
			continue
		}
		if p.Ring {
			if f < 0.35 {
				continue // drop the ring before it fades into a ghostly grey circle
			}
			// a ring of art-pixel dots (like the range edge), not an anti-aliased hairline
			rr := p.Size * (1 - f*f*0.7)
			n := int(2 * math.Pi * rr / 10)
			ds := 4.0
			if f < 0.6 {
				ds = 2
			}
			for i := 0; i < n; i++ {
				a := float64(i) / float64(n) * 2 * math.Pi
				rect(g.spr, snap2(p.Pos.X+math.Cos(a)*rr)-ds/2, snap2(p.Pos.Y+math.Sin(a)*rr)-ds/2, ds, ds, p.Col)
			}
		} else {
			// chunky art-pixel sparks that cool through a ramp and dissolve via the dither band
			c := p.Col
			warm := c.R > 180 && c.B < 120
			switch {
			case f > 0.75:
				c = lerpC(c, colWhite, 0.65)
			case f >= 0.45 && warm:
				c = color.RGBA{0xff, 0xd2, 0xa0, 255} // kill sparks burn orange-white, never enemy red
			case f < 0.45 && warm:
				c = color.RGBA{0x70, 0x70, 0x86, 255} // cools to grey ash: warm specks read as enemies
			case f < 0.45:
				c = color.RGBA{0x70, 0x70, 0x86, 255} // all debris ends as grey ash
			}
			if f < 0.3 {
				continue // cull cooled debris before a lone grey speck lingers
			}
			a := 1.0
			if f < 0.22 {
				a = 0.4 // falls in the 50% checker band: a dithered fade-out
			}
			sz := math.Min(4, math.Max(2, math.Round(p.Size*f*1.4/2)*2)) // 1-2 art px pieces only
			if f < 0.45 {
				sz = 2 // cooled specks are single art pixels, never unit-sized clumps
			}
			rect(g.spr, snap2(p.Pos.X)-sz/2, snap2(p.Pos.Y)-sz/2, sz, sz, alpha(c, a))
		}
	}
	// pickups sit under enemies so a crate never hides a unit
	for _, c := range w.caches {
		p := c.Pos.Add(Vec{0, math.Round(math.Sin(g.t*4+c.Age)) * 2})
		pr := cacheR + 4 + 2*math.Round(math.Sin(g.t*4)) // pulses in size; always a diamond
		strokePoly(g.spr, regPoly(p.X, p.Y, pr, math.Pi/8, 8), 4, cacheCol, true) // octagon: diamonds mean "elite" only
		drawSpr(g.spr, sprCache, p.X, p.Y, 0, 0, 0, plainCS(), ebiten.BlendSourceOver)
		drawSprE(fx, sprCache, p.X, p.Y, 0, 0, 0, 0.7)
	}
	for _, e := range w.enemies {
		g.drawEnemyFX(g.spr, e) // status rings sit under the bodies
	}
	g.drawEliteDiamonds(w) // above the charge lane, still under the bodies
	for _, e := range w.enemies { // ground units first, bosses on top
		if !e.Boss {
			g.drawEnemySprite(g.spr, fx, e)
		}
	}
	for _, e := range w.enemies {
		if e.Boss {
			g.drawEnemySprite(g.spr, fx, e)
		}
	}

	g.drawTowerEvolved(fx, w)
	for _, p := range w.projs {
		switch p.Kind {
		case 1:
			if len(p.Trail) > 1 {
				strokePoly(fx, p.Trail, 3, alpha(p.Col, 0.5), false)
			}
			// art-pixel orbs (snapped blocks), not anti-aliased circles finer than the sprites
			ox, oy := snap2(p.Pos.X), snap2(p.Pos.Y)
			rect(fx, ox-4, oy-2, 8, 4, p.Col)
			rect(fx, ox-2, oy-4, 4, 8, p.Col)
			rect(fx, ox-2, oy-2, 2, 2, colWhite)
		case 2:
			ox, oy := snap2(p.Pos.X), snap2(p.Pos.Y)
			rect(fx, ox-4, oy-4, 8, 8, p.Col)
			rect(fx, ox-2, oy-2, 2, 2, colWhite)
		default:
			if len(p.Trail) > 1 {
				line(fx, p.Trail[0], p.Pos, 4, alpha(p.Col, 0.2))
				d := p.Pos.Sub(p.Trail[0])
				if sprBolt != nil && d.Len() > 0.5 {
					ba := math.Atan2(d.Y, d.X) + math.Pi/2
					if p.Col == colOrange {
						drawSpr(fx, sprBolt, p.Pos.X, p.Pos.Y, 0, ba, 0, tintCS(colOrange, 1), ebiten.BlendSourceOver)
					} else {
						drawSpr(fx, sprBolt, p.Pos.X, p.Pos.Y, 0, ba, 0, plainCS(), ebiten.BlendSourceOver)
					}
				}
			}
			glowDot(fx, p.Pos.X, p.Pos.Y, 9, p.Col, 0.6)
		}
	}
	for _, b := range w.beams {
		f := b.Life / b.Max
		strokePoly(fx, b.Pts, float32(b.W*2.5*f), alpha(b.Col, 0.3*f), false)
		strokePoly(fx, b.Pts, float32(b.W*f+0.5), alpha(b.Col, f), false)
	}

}

func (g *Game) drawEnemy(dst *ebiten.Image, e *Enemy) {
	def := enemyDefs[e.Kind]
	c := def.Col
	if e.Hit > 0 {
		c = lerpC(c, colWhite, 0.7)
	}
	x, y, r := e.Pos.X, e.Pos.Y, e.Size*enemyScale(e)
	dark := scaleC(def.Col, 0.22)
	switch def.Sides {
	case 0:
		circle(dst, x, y, r, dark)
		ringC(dst, x, y, r, 2.5, c)
		circle(dst, x, y, r*0.35, c)
	case 3:
		ang := math.Atan2(TowerPos.Y-y, TowerPos.X-x)
		pts := regPoly(x, y, r, ang, 3)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
	default:
		pts := regPoly(x, y, r, e.Spin*0.6, def.Sides)
		fillPoly(dst, pts, dark)
		strokePoly(dst, pts, 2.5, c, true)
		switch {
		case e.Boss:
			strokePoly(dst, regPoly(x, y, r*0.6, -e.Spin, 4), 2.5, colWhite, true)
			circle(dst, x, y, r*0.22, colWhite)
			ringC(dst, x, y, r+6+2*math.Sin(g.t*6), 1.5, alpha(c, 0.6))
		case e.Kind == ETank:
			strokePoly(dst, regPoly(x, y, r*0.55, e.Spin*0.6, 4), 2, alpha(c, 0.7), true)
		case e.Ranged:
			ang := math.Atan2(TowerPos.Y-y, TowerPos.X-x)
			line(dst, e.Pos, e.Pos.Add(Vec{math.Cos(ang), math.Sin(ang)}.Mul(r+6)), 3, c)
		default:
			circle(dst, x, y, r*0.3, c)
		}
	}
	if e.SlowT > 0 && e.SlowF < 1 {
		ringC(dst, x, y, r+3, 2, alpha(modDefs[2].Col, 0.7))
	}
}

// drawThreats renders hostile projectiles on top of the tower's own effects so
// they stay readable even when the screen is busy.
func (g *Game) drawThreats(dst *ebiten.Image, w *World) {
	for _, p := range w.projs {
		if p.Kind != 2 {
			continue
		}
		circle(dst, p.Pos.X, p.Pos.Y, 6, color.RGBA{20, 0, 0, 230})
		circle(dst, p.Pos.X, p.Pos.Y, 4, p.Col)
		circle(dst, p.Pos.X, p.Pos.Y, 1.5, colWhite)
	}
}

func (g *Game) drawEnemyHP(dst *ebiten.Image, e *Enemy) {
	if e.HP >= e.MaxHP {
		return
	}
	bw := math.Max(18, e.Size*2)
	if e.Boss {
		bw = 72 // (no name label here: text drawn into the world buffer came out 2x and offset)
	}
	x := e.Pos.X - bw/2
	y := snap2(e.Pos.Y - tightHalf(e) - 8) // a clear art-pixel gap above the sprite's top edge
	f := math.Max(0, e.HP/e.MaxHP)
	rect(dst, x-1, y-1, bw+2, 5, color.RGBA{0x0b, 0x0a, 0x16, 255}) // solid rim
	rect(dst, x, y, bw, 3, color.RGBA{0x26, 0x21, 0x3e, 255})        // empty track: the fill reads as a fraction
	hc := colGood // stepped, saturated health colours: a lerp landed on muddy olive and grey
	if f < 0.3 {
		hc = colBad
	} else if f < 0.6 {
		hc = colGold
	}
	rect(dst, x, y, bw*f, 3, hc)
}

func (g *Game) drawModuleHUD(dst *ebiten.Image) {
	w := g.w
	x := 30.0
	y := ScreenH - 34.0
	for _, md := range modDefs {
		cur, max := w.ModCooldown(md.ID)
		lv := w.modLv(md.ID)
		if lv == 0 {
			continue
		}
		if max == 0 {
			// passive module: show badge
			fillPoly(dst, regPoly(x, y, 16, -math.Pi/2, 6), color.RGBA{10, 14, 30, 230})
			strokePoly(dst, regPoly(x, y, 16, -math.Pi/2, 6), 2, md.Col, true)
		} else {
			frac := 1 - cur/max
			dial(dst, x, y, 15, frac, md.Col, cur <= 0.05, g.t)
		}
		miniModIcon(dst, md.ID, x, y, md.Col, g.t)
		x += 48
	}
}

func (g *Game) drawBanners(dst *ebiten.Image) {
	w := g.w
	if w.waveFlash > 0 && !w.over {
		a := math.Min(1, w.waveFlash)
		slide := math.Min(1, (2.2-w.waveFlash)*4)
		y := ArenaY + 60.0
		if w.isBossWave(w.wave) {
			if w.waveFlash <= 1.0 {
				goto bannerDone
			}
			bt := w.bossTypeFor(w.wave)
			bc := bossCols[bt]
			bw := ArenaW * math.Min(slide, (w.waveFlash-1.0)*5) // slides out after ~1.2s
			y = ArenaY + 30
			for _, e := range w.enemies {
				if e.Boss && e.Pos.Y < ArenaY+200 {
					y = ScreenH - 30 // pinned to the arena's bottom edge: clear of the boss entry and the lanes
				}
			}
			// one slim 40px line: title plus hint, hazard ticks only on its edges
			// a 2px rule across the arena plus a compact text plate: no band hides the lane
			ruleClear := true
			for _, e := range w.enemies {
				if !e.Dead && math.Abs(e.Pos.Y-(y+13)) < spriteRadius(e)+4 {
					ruleClear = false // a unit crosses the rule: it steps aside rather than cut the unit
				}
			}
			if ruleClear {
				rect(dst, 0, y+12, bw, 2, bc)
			}
			msg := "WARNING // " + bossNames[bt] + " INBOUND  -  " + strings.ToUpper(bossHint[bt])
			pw := snap2(monoW(msg, 16) + 24)
			// slide the plate to whichever span along the rule is clear of units
			px := ArenaW / 2
			anyClear := false
			for _, cand := range []float64{ArenaW / 2, pw/2 + 16, ArenaW - pw/2 - 16} {
				clear := true
				for _, e := range w.enemies {
					if !e.Dead && math.Abs(e.Pos.X-cand) < pw/2+e.Size && math.Abs(e.Pos.Y-(y+13)) < 13+e.Size {
						clear = false
						break
					}
				}
				if clear {
					px = cand
					anyClear = true
					break
				}
			}
			if !anyClear {
				// every span has a unit under it: the warning steps back to the bare rule
				// instead of covering a unit (it has already shown for a moment)
				if w.waveFlash < 1.8 {
					goto bannerDone
				}
			}
			rect(dst, snap2(px-pw/2), y, pw, 26, color.RGBA{40, 6, 10, 230})
			mono(dst, msg, 16, px, y+13, bc, AlignC)
		} else {
			bw := 380.0
			x := ArenaW/2 - bw/2
			h := 50.0
			if w.theme != ThNone {
				h = 66
			}
			holoPanel(dst, x, y, bw*slide, h, 12, alpha(holoFill, a), alpha(colAccent, a))
			if slide > 0.9 {
				mono(dst, fmt.Sprintf("WAVE %03d", w.wave), 24, ArenaW/2, y+25, alpha(colText, a), AlignC)
				if w.theme != ThNone {
					mono(dst, themeNames[w.theme], 8, ArenaW/2, y+50, alpha(colGold, a), AlignC)
				}
			}
		}
	}
bannerDone:
	if w.hurtFlash > 0 {
		c := alpha(colBad, w.hurtFlash*1.2)
		if g.meta.Set.NoFlash {
			c = alpha(colBad, w.hurtFlash*0.4)
		}
		rect(dst, 0, ArenaY, ArenaW, 4, c)
		rect(dst, 0, ScreenH-4, ArenaW, 4, c)
		rect(dst, 0, ArenaY, 4, ArenaH, c)
		rect(dst, ArenaW-4, ArenaY, 4, ArenaH, c)
	}
	if g.paused && g.ov == OvNone {
		rect(dst, 0, ArenaY, ArenaW, ArenaH, color.RGBA{0, 0, 10, 110})
		hatch(dst, 0, ArenaY+ArenaH/2-60, ArenaW, 12, 16, alpha(colAccent, 0.4))
		hatch(dst, 0, ArenaY+ArenaH/2+48, ArenaW, 12, 16, alpha(colAccent, 0.4))
		mono(dst, "SIMULATION PAUSED", 34, ArenaW/2, ArenaY+ArenaH/2-8, colText, AlignC)
		mono(dst, "[SPACE] RESUME", 14, ArenaW/2, ArenaY+ArenaH/2+28, colDim, AlignC)
	}
}

func (g *Game) drawTopBar(screen *ebiten.Image) {
	w := g.w
	rect(screen, 0, 0, ScreenW, ArenaY, color.RGBA{6, 8, 20, 255})
	line(screen, Vec{0, ArenaY - 1}, Vec{ScreenW, ArenaY - 1}, 1, alpha(colAccent, 0.5))

	r := R{6, 5, 230, 38}
	plate(screen, r, "HULL", colGood)
	f := w.hp / w.maxHP()
	on := pal(lerpC(colBad, colGood, f))
	segBar(screen, r.X+12, r.Y+20, 72, 11, 8, f, on, color.RGBA{30, 20, 30, 255})
	mono(screen, fmtNum(w.hp)+"/"+fmtNum(w.maxHP()), 12, r.X+r.W-10, r.Y+25, on, AlignR)
	if w.shield > 0 {
		mono(screen, "+"+fmtNum(w.shield), 9, r.X+r.W-10, r.Y+9, modDefs[5].Col, AlignR)
	}

	r = R{242, 5, 170, 38}
	plate(screen, r, "CASH", colGold)
	coinIcon(screen, r.X+20, r.Y+25, 7)
	cs := 18.0
	// (no size pulse: growing type jumped off the font grid and out of the widget; the
	// value flashes white instead)
	mono(screen, fmtNum(g.cashShown), cs, r.X+34, r.Y+25, lerpC(colGold, colWhite, math.Max(0, g.cashPulse*3)), AlignL)

	r = R{418, 5, 136, 38}
	plate(screen, r, fmt.Sprintf("WAVE %d", w.wave), colAccent)
	segBar(screen, r.X+12, r.Y+22, r.W-24, 8, 12, w.waveT/WaveLen, colAccent, color.RGBA{20, 28, 52, 255})
	mono(screen, "T"+itoa(w.tier+1), 9, r.X+r.W-10, r.Y+9, tierDefs[w.tier].Col, AlignR)

	labels := []string{"II", "1x", "2x", "3x", "5x"}
	sp := speedBtns()
	strip := R{sp[0].X - 2, sp[0].Y - 2, sp[4].X + sp[4].W - sp[0].X + 4, sp[0].H + 4}
	fillPoly(screen, chamferPts(strip.X, strip.Y, strip.W, strip.H, 8), holoFill)
	for i, b := range sp {
		active, enabled := false, true
		if i == 0 {
			active = g.paused
			if g.paused {
				labels[0] = ">"
			}
		} else {
			s := []int{1, 2, 3, 5}[i-1]
			active = !g.paused && g.meta.Speed == s
			enabled = s <= g.meta.MaxSpeed()
		}
		pts := []Vec{{b.X + 6, b.Y}, {b.X + b.W, b.Y}, {b.X + b.W - 6, b.Y + b.H}, {b.X, b.Y + b.H}}
		c := colAccent
		if i == 0 {
			c = colGold
		}
		fill := color.RGBA{14, 20, 44, 255}
		if active {
			fill = scaleC(c, 0.45)
		} else if b.In(g.mx, g.my) && enabled {
			fill = lerpC(fill, c, 0.2)
		}
		fillPoly(screen, pts, fill)
		if active {
			strokePoly(screen, pts, 1.5, c, true)
		}
		tc := colText
		if !enabled {
			tc = alpha(colDim, 0.4)
		}
		mono(screen, labels[i], 14, b.X+b.W/2, b.Y+b.H/2, tc, AlignC)
	}

	r = R{PX + 10, 5, 320, 38}
	plate(screen, r, "CORES", colCore)
	coreIcon(screen, r.X+20, r.Y+25, 7)
	mono(screen, fmtNum(g.meta.Cores), 18, r.X+34, r.Y+25, colCore, AlignL)
	mono(screen, "+"+fmtNum(w.PendingCores())+" THIS RUN", 11, r.X+r.W-12, r.Y+25, alpha(colGood, 0.85), AlignR)
	setB, menuB := topIcons()
	g.hbtn(screen, setB, "", 12, colAccent, true, false)
	iconGear(screen, setB.X+setB.W/2+1, setB.Y+setB.H/2, colText, g.t)
	g.hbtn(screen, menuB, "", 12, colAccent, true, false)
	iconMenu(screen, menuB.X+menuB.W/2+2, menuB.Y+menuB.H/2, colText)
}

var upgDesc = [NumUpg]string{
	"Damage per shot", "Shots per second", "Chance to crit", "Crit damage multiplier",
	"Targeting radius", "Chance to fire extra shots", "Chance shots bounce",
	"Maximum hull", "Hull repaired per second", "Damage reduction", "Reflects damage to attackers",
	"Heal from damage dealt", "Chance to push enemies", "Multiplies kill cash",
	"Cash at end of each wave", "Earn % of cash each wave", "Multiplies cores earned",
	"Chance for a free extra level",
}

func fmtStat(u Upg, v float64) string {
	switch u {
	case URate:
		return fmt.Sprintf("%.2f/s", v)
	case UCritC, UMulti, UBounce, UDefense, UInterest, UFree, UKnock:
		return fmt.Sprintf("%.0f%%", v*100)
	case ULifesteal:
		return fmt.Sprintf("%.1f%%", v*100)
	case UCritF, UCash, UCoreBonus:
		return fmt.Sprintf("x%.2f", v)
	case URange:
		return fmt.Sprintf("%.0f", v)
	case UThorns:
		return fmt.Sprintf("%.0f%% DMG", v*100)
	case URegen:
		if v < 100 {
			return fmt.Sprintf("%.1f/s", v)
		}
		return fmtNum(v) + "/s"
	}
	if v < 100 {
		return fmt.Sprintf("%.1f", v)
	}
	return fmtNum(v)
}

func (g *Game) drawPanel(screen *ebiten.Image) {
	w := g.w
	rect(screen, PX, ArenaY, ScreenW-PX, ScreenH-ArenaY, color.RGBA{6, 8, 20, 255})
	rect(screen, PX-2, ArenaY, 2, ScreenH-ArenaY, scaleC(colAccent, 0.5)) // divider on the 2px grid, solid
	tabs := []string{"ATTACK", "DEFENSE", "UTILITY"}
	tcol := []color.RGBA{colBad, colGood, colGold}
	for i, name := range tabs {
		r := tabBtn(i)
		act := g.tab == i
		pts := []Vec{{r.X + 10, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W - 10, r.Y + r.H}, {r.X, r.Y + r.H}}
		fill := holoFill
		if act {
			fill = scaleC(tcol[i], 0.3)
		} else if r.In(g.mx, g.my) {
			fill = lerpC(holoFill, tcol[i], 0.15)
		}
		fillPoly(screen, pts, fill)
		ec := alpha(tcol[i], 0.4)
		if act {
			ec = tcol[i]
		}
		strokePoly(screen, pts, 1.5, ec, true)
		mono(screen, name, 14, r.X+r.W/2, r.Y+r.H/2, map[bool]color.RGBA{true: colText, false: colDim}[act], AlignC)
		mono(screen, itoa(i+1), 9, r.X+r.W-16, r.Y+8, alpha(colDim, 0.6), AlignC)
	}
	line(screen, Vec{PX + 10, 97}, Vec{ScreenW - 10, 97}, 2, tcol[g.tab])

	for i, n := range []int{1, 10, 100, -1} {
		r := buyBtn(i)
		label := "x" + itoa(n)
		if n < 0 {
			label = "MAX"
		}
		g.hbtn(screen, r, "", 12, colAccent, true, g.buyN == n)
		mono(screen, label, 12, r.X+r.W/2, r.Y+r.H/2, colText, AlignC)
	}
	ar := autoTabBtn()
	has := g.meta.Has("w_auto")
	g.hbtn(screen, ar, "", 12, colGold, has, false)
	if !has {
		lockIcon(screen, ar.X+18, ar.Y+16, 6, alpha(colDim, 0.6))
	}
	on := g.meta.AutoTab[g.tab] && has
	mono(screen, "AUTO "+tabs[g.tab], 11, ar.X+ar.W/2-6, ar.Y+ar.H/2, map[bool]color.RGBA{true: colText, false: colDim}[has], AlignC)
	if on {
		circle(screen, ar.X+ar.W-14, ar.Y+ar.H/2, 4, colGold)
	} else {
		ringC(screen, ar.X+ar.W-14, ar.Y+ar.H/2, 4, 1.5, alpha(colDim, 0.6))
	}

	for i, u := range tabUpgs(g.tab) {
		r := upgRow(i)
		d := upgDefs[u]
		maxed := w.Maxed(u)
		fillPoly(screen, chamferPts(r.X, r.Y, r.W, r.H, 10), holoFill)
		strokePoly(screen, chamferPts(r.X, r.Y, r.W, r.H, 10), 1, alpha(tcol[g.tab], 0.3), true)
		fillPoly(screen, []Vec{{r.X, r.Y + 10}, {r.X + 4, r.Y + 6}, {r.X + 4, r.Y + r.H}, {r.X, r.Y + r.H}}, tcol[g.tab])
		if i < len(g.rowFlash) && g.rowFlash[i] > 0 {
			fillPoly(screen, chamferPts(r.X, r.Y, r.W, r.H, 10), alpha(tcol[g.tab], g.rowFlash[i]*0.6))
		}
		drawText(screen, d.Name, 15, true, r.X+14, r.Y+6, colText, AlignL)
		mono(screen, "LV "+itoa(w.lv[u]), 10, r.X+14+textW(d.Name, 15, true)+10, r.Y+16, lerpC(tcol[g.tab], colWhite, 0.45), AlignL)
		drawText(screen, upgDesc[u], 11, false, r.X+14, r.Y+28, colDim, AlignL)
		if hasBreakpoints(u) {
			nb := (w.lv[u]/breakEvery + 1) * breakEvery
			mono(screen, fmt.Sprintf("x%.3g @ LV %d", breakFactor, nb), 8, r.X+268, r.Y+33, alpha(colGold, 0.85), AlignR)
		}
		cur := w.stat(u)
		cost, cnt := w.BulkCost(u, g.buyN)
		valS := fmtStat(u, cur)
		mono(screen, valS, 13, r.X+14, r.Y+r.H-12, colText, AlignL)
		if !maxed && cnt > 0 {
			nx := w.statAt(u, w.L(u)+float64(cnt))
			mono(screen, "> "+fmtStat(u, nx), 12, r.X+22+monoW(valS, 13), r.Y+r.H-12, colGood, AlignL)
		}
		b := upgBtn(i)
		if maxed {
			g.hbtn(screen, b, "MAXED", 14, colDim, false, false)
			continue
		}
		afford := w.cash >= cost && cnt > 0
		g.hbtn(screen, b, "", 12, colGood, afford, false)
		if !afford && cost > 0 {
			fr := math.Min(1, w.cash/cost)
			fillPoly(screen, []Vec{{b.X + 6, b.Y + b.H - 5}, {b.X + 6 + (b.W-16)*fr, b.Y + b.H - 5}, {b.X + 6 + (b.W-16)*fr, b.Y + b.H - 2}, {b.X + 6, b.Y + b.H - 2}}, alpha(colGold, 0.7))
		} else if afford {
			sp := math.Mod(g.t*0.6+float64(i)*0.13, 1.6)
			if sp < 1 {
				sx := b.X + 10 + (b.W-30)*sp
				fillPoly(screen, []Vec{{sx, b.Y + 3}, {sx + 10, b.Y + 3}, {sx + 2, b.Y + b.H - 3}, {sx - 8, b.Y + b.H - 3}}, alpha(colWhite, 0.10))
			}
		}
		cc := colGold
		if !afford {
			cc = colBad
		}
		coinIcon(screen, b.X+18, b.Y+b.H/2+6, 6)
		mono(screen, fmtNum(cost), 14, b.X+30, b.Y+b.H/2+6, cc, AlignL)
		mono(screen, "BUY +"+itoa(cnt), 10, b.X+b.W/2, b.Y+12, map[bool]color.RGBA{true: colText, false: colDim}[afford], AlignC)
	}

	tb := targetBtn()
	g.hbtn(screen, tb, "", 12, colBad, true, false)
	mono(screen, "TARGET [T]", 9, tb.X+16, tb.Y+tb.H/2, colDim, AlignL)
	mono(screen, "< "+tgtNames[g.meta.TargetMode]+" >", 16, tb.X+tb.W/2+40, tb.Y+tb.H/2, colText, AlignC)
	a, b := panelBottomBtns()
	g.hbtn(screen, a, "", 12, colGold, has, false)
	if !has {
		lockIcon(screen, a.X+18, a.Y+22, 6, alpha(colDim, 0.6))
	}
	mono(screen, "AUTO-BUY", 13, a.X+a.W/2-8, a.Y+a.H/2, map[bool]color.RGBA{true: colText, false: colDim}[has], AlignC)
	if g.meta.AutoBuy && has {
		circle(screen, a.X+a.W-16, a.Y+a.H/2, 7, alpha(colGold, 0.3))
		circle(screen, a.X+a.W-16, a.Y+a.H/2, 4, colGold)
	} else {
		ringC(screen, a.X+a.W-16, a.Y+a.H/2, 4, 1.5, alpha(colDim, 0.6))
	}
	g.hbtn(screen, b, "", 12, colCore, true, false)
	mono(screen, "END RUN", 13, b.X+b.W/2-24, b.Y+b.H/2, colText, AlignC)
	mono(screen, "+"+fmtNum(w.PendingCores()), 12, b.X+b.W-12, b.Y+b.H/2, colCore, AlignR)
}

func (g *Game) drawConfirm(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 520, 250, colCore, "END RUN")
	mono(dst, "END THIS RUN?", 28, ScreenW/2, r.Y+56, colCore, AlignC)
	drawTextOutlined(dst, "You will collect", 15, false, ScreenW/2, r.Y+96, colText, AlignC)
	mono(dst, "+"+fmtNum(g.w.PendingCores())+" CORES", 26, ScreenW/2, r.Y+130, colCore, AlignC)
	a, b := confirmBtns()
	g.hbtn(dst, a, "COLLECT", 15, colCore, true, false)
	g.hbtn(dst, b, "KEEP FIGHTING", 15, colDim, true, false)
}

func (g *Game) drawMenu(dst *ebiten.Image) {
	g.dim(dst)
	g.modal(dst, 380, 400, colAccent, "SYSTEM")
	mono(dst, "PAUSED", 28, ScreenW/2, 190, colText, AlignC)
	labels := []string{"RESUME", "SETTINGS", "HOW TO PLAY", "END RUN", "SAVE & QUIT TO MENU"}
	for i, b := range menuBtns() {
		g.hbtn(dst, b, labels[i], 15, colAccent, true, false)
	}
}

func (g *Game) drawHelp(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 800, 500, colAccent, "FIELD MANUAL")
	mono(dst, "HOW TO PLAY", 28, ScreenW/2, r.Y+44, colAccent, AlignC)
	left := "Your tower fires on its own. Kills earn CASH:\n" +
		"spend it in the ATTACK, DEFENSE and UTILITY\n" +
		"tabs on the right.\n\n" +
		"OVERCLOCKS: after waves 3, 6 and every 5th\n" +
		"wave, pick 1 of 3 cards. They stack, and some\n" +
		"combine with your modules into FUSIONS.\n\n" +
		"OVERDRIVE charges as you destroy enemies.\n" +
		"Press E to unleash it. ORBITAL STRIKE: click\n" +
		"in the arena to call down an aimed blast.\n\n" +
		"When the tower falls you keep CORES for the\n" +
		"COMMAND HUB: permanent upgrades, modules,\n" +
		"tiers, protocols and milestones."
	drawText(dst, left, 14, false, r.X+30, r.Y+76, colText, AlignL)
	keys := [][2]string{{"1/2/3", "Switch tab / pick card"}, {"E", "Overdrive"}, {"S/CLICK", "Orbital strike"}, {"R", "Reroll a draft"}, {"Q", "Buy amount"}, {"SPACE", "Pause"}, {"F", "Game speed"}, {"T", "Targeting mode"}, {"C", "Cycle frame"}, {"ESC", "Menu"}, {"F11", "Fullscreen"}, {"PAD A/B", "Click / Overdrive"}, {"PAD X/Y", "Frame / Strike"}}
	for i, k := range keys {
		y := r.Y + 82 + float64(i)*30
		kx := r.X + 500
		fillPoly(dst, chamferPts(kx, y-11, 64, 23, 5), holoFill2)
		strokePoly(dst, chamferPts(kx, y-11, 64, 23, 5), 1, alpha(colAccent, 0.6), true)
		mono(dst, k[0], 8, kx+32, y, colText, AlignC)
		drawTextOutlined(dst, k[1], 14, false, kx+76, y, colDim, AlignL)
	}
	mono(dst, "[ CLICK TO BEGIN ]", 14, ScreenW/2, r.Y+r.H-32, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignC)
}

// ---------- Title ----------

func (g *Game) drawTitle(screen *ebiten.Image) {
	screen.Fill(colBG)
	g.fx.Clear()
	hor := 410.0
	xf = xform{on: true, s: 0.5, k: 2}
	for i := 0; i < 14; i++ {
		f := math.Mod(float64(i)/14+g.t*0.05, 1)
		if f < 0.22 {
			continue // rows bunch into moire at the horizon; let the rays carry depth there
		}
		y := hor + (ScreenH-hor)*f*f
		// solid palette steps (no alpha blends): far lines dark plum, near lines brighter
		c := color.RGBA{0x2a, 0x0a, 0x2e, 255}
		if f > 0.45 {
			c = color.RGBA{0x5c, 0x16, 0x60, 255}
		}
		line(screen, Vec{0, y}, Vec{ScreenW, y}, 2, c)
	}
	for i := -12; i <= 12; i++ {
	}
	xf = xform{}
	// converging rays rasterised as stepped 2x2 art pixels so they stay on the grid
	for i := -12; i <= 12; i++ {
		x0, x1 := ScreenW/2+float64(i)*20, ScreenW/2+float64(i)*140
		for y := hor; y < ScreenH; y += 2 {
			t := (y - hor) / (ScreenH - hor)
			xa := snap2(x0 + (x1-x0)*t)
			xb := snap2(x0 + (x1-x0)*(t+2/(ScreenH-hor)))
			lo, hi := math.Min(xa, xb), math.Max(xa, xb)
			rect(screen, lo, y, math.Max(2, hi-lo), 2, color.RGBA{0x2a, 0x0a, 0x2e, 255})
		}
	}
	for i, s := range g.bgStars {
		if s.Y > hor {
			continue
		}
		tw := 0.4 + 0.6*math.Abs(math.Sin(g.t+float64(i)))
		rect(g.fx, snap2(s.X), snap2(s.Y), 2, 2, alpha(colAccent, tw)) // 2x2 on even pixels: on the 2px grid
	}
	cx, cy := ScreenW/2.0, 140.0
	xf = xform{on: true, s: 0.5, k: 2}
	ringC(g.fx, cx, cy, 80+2*math.Round(math.Sin(g.t*2)), 2, colCore)
	arc(g.fx, cx, cy, 92, g.t*0.6, g.t*0.6+1.6, 2, colMag)
	arc(g.fx, cx, cy, 92, g.t*0.6+math.Pi, g.t*0.6+math.Pi+1.6, 2, colMag)
	xf = xform{}
	drawSprShadow(screen, sprBase, cx, cy, 128, 0)
	drawSpr(screen, sprBase, cx, cy, 128, 0, 0, plainCS(), ebiten.BlendSourceOver)
	drawSpr(screen, sprCore, cx, cy, 56, g.t*0.5, 0, plainCS(), ebiten.BlendSourceOver)
	drawSpr(screen, sprTurret, cx, cy, 88, g.t*0.7, 0, plainCS(), ebiten.BlendSourceOver)
	drawTextOutlined(g.fx, "NEON BASTION", 66, true, cx, 256, colAccent, AlignC)
	screen.DrawImage(g.fx, nil)
	glitchText(screen, "NEON BASTION", 66, cx, 256, g.t, color.RGBA{225, 245, 255, 255})
	hatch(screen, cx-300, 300, 110, 8, 8, alpha(colAccent, 0.5))
	hatch(screen, cx+190, 300, 110, 8, 8, alpha(colAccent, 0.5))
	mono(screen, "ONE TOWER // ENDLESS UPGRADES", 15, cx, 304, colDim, AlignC)

	bs := titleBtns()
	first := "START"
	if g.meta.Run != nil {
		first = fmt.Sprintf("CONTINUE  //  WAVE %d", g.meta.Run.Wave)
	} else if g.meta.Runs > 0 {
		first = "BATTLE"
	}
	g.hbtn(screen, bs[0], first, 19, colGood, true, false)
	g.hbtn(screen, bs[1], "COMMAND HUB", 19, colCore, true, false)
	g.hbtn(screen, bs[2], "SETTINGS", 19, colAccent, true, false)
	g.hbtn(screen, bs[3], "QUIT", 19, colDim, true, false)
	if g.meta.Runs > 0 {
		s := fmt.Sprintf("RUNS %d  //  BEST WAVE %d  //  KILLS %s  //  CORES %s", g.meta.Runs, g.meta.BestAny, fmtNum(float64(g.meta.Kills)), fmtNum(g.meta.Cores))
		mono(screen, s, 12, cx, ScreenH-28, colDim, AlignC)
	}
	mono(screen, "v"+Version, 10, ScreenW-14, ScreenH-14, alpha(colDim, 0.5), AlignR)
}

// ---------- Hub ----------

func modIcon(dst *ebiten.Image, id string, x, y float64, c color.RGBA, t float64) {
	switch id {
	case "orbit":
		ringC(dst, x, y, 22, 1, alpha(c, 0.4))
		for i := 0; i < 3; i++ {
			a := t*2 + float64(i)*2*math.Pi/3
			p := Vec{x + math.Cos(a)*22, y + math.Sin(a)*22}
			strokePoly(dst, regPoly(p.X, p.Y, 7, a*3, 3), 2, c, true)
		}
		circle(dst, x, y, 6, c)
	case "chain":
		pts := []Vec{{x - 24, y - 10}, {x - 8, y + 6}, {x - 2, y - 8}, {x + 12, y + 8}, {x + 24, y - 6}}
		strokePoly(dst, pts, 3, c, false)
		for _, p := range []Vec{pts[0], pts[2], pts[4]} {
			circle(dst, p.X, p.Y, 4, colWhite)
		}
	case "nova":
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + t*0.5
			d := Vec{math.Cos(a), math.Sin(a)}
			line(dst, Vec{x, y}, Vec{x, y}.Add(d.Mul(22)), 3, c)
			circle(dst, x+d.X*22, y+d.Y*22, 3, colWhite)
		}
		ringC(dst, x, y, 10+4*math.Sin(t*3), 2, c)
	case "missile":
		for i := -1; i <= 1; i++ {
			bx := x + float64(i)*14
			fillPoly(dst, []Vec{{bx, y - 20}, {bx + 5, y - 8}, {bx + 5, y + 12}, {bx - 5, y + 12}, {bx - 5, y - 8}}, c)
			circle(dst, bx, y+16+2*math.Sin(t*20+float64(i)), 3, colGold)
		}
	case "shock":
		for i := 0; i < 3; i++ {
			rr := 8 + math.Mod(t*20+float64(i)*8, 24)
			ringC(dst, x, y, rr, 2.5, alpha(c, 1-rr/32))
		}
	case "shield":
		pts := []Vec{{x, y - 24}, {x + 20, y - 14}, {x + 16, y + 12}, {x, y + 24}, {x - 16, y + 12}, {x - 20, y - 14}}
		fillPoly(dst, pts, scaleC(c, 0.25))
		strokePoly(dst, pts, 3, c, true)
	case "ray":
		a := t
		d := Vec{math.Cos(a), math.Sin(a)}
		line(dst, Vec{x, y}, Vec{x, y}.Add(d.Mul(28)), 7, alpha(c, 0.5))
		line(dst, Vec{x, y}, Vec{x, y}.Add(d.Mul(28)), 2.5, colWhite)
		circle(dst, x, y, 7, c)
	case "hole":
		for i := 0; i < 4; i++ {
			rr := 26 * (1 - math.Mod(t*0.8+float64(i)*0.25, 1))
			ringC(dst, x, y, rr, 2, alpha(c, 1-rr/30))
		}
		circle(dst, x, y, 8, color.RGBA{0, 0, 0, 255})
		ringC(dst, x, y, 9, 2, c)
	}
}

func (g *Game) drawHub(screen *ebiten.Image) {
	screen.Fill(colBG)
	off := math.Mod(g.t*10, 40)
	for x := -40.0; x < ScreenW+40; x += 40 {
		line(screen, Vec{x + off, 0}, Vec{x + off, ScreenH}, 1, alpha(colCore, 0.035))
	}
	g.fx.Clear()
	m := g.meta
	g.hbtn(screen, hubBackBtn(), "< BACK", 14, colDim, true, false)
	mono(screen, "COMMAND HUB", 24, 142, 36, colCore, AlignL)
	hatch(screen, 142+monoW("COMMAND HUB", 24)+14, 32, 200, 8, 8, alpha(colCore, 0.35))
	cr := R{ScreenW - 324, 14, 300, 50}
	holoPanel(screen, cr.X, cr.Y, cr.W, cr.H, 12, holoFill, colCore)
	mono(screen, "CORES", 9, cr.X+14, cr.Y+11, alpha(colCore, 0.7), AlignL)
	coreIcon(screen, cr.X+24, cr.Y+31, 9)
	mono(screen, fmtNum(m.Cores), 22, cr.X+40, cr.Y+31, colCore, AlignL)
	if g.labGain > 0 {
		mono(screen, "+"+fmtNum(g.labGain), 13, cr.X+cr.W-14, cr.Y+31, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignR)
	}
	names := []string{"WORKSHOP", "MODULES", "TIERS", "RECORDS"}
	for i, n := range names {
		r := hubTabBtn(i)
		g.hbtn(screen, r, n, 15, colCore, true, g.hubTab == i)
	}
	line(screen, Vec{24, 116}, Vec{ScreenW - 24, 116}, 1, alpha(colCore, 0.4))

	switch g.hubTab {
	case 0:
		for i, d := range wsDefs {
			r := wsCard(i)
			l := m.W(d.ID)
			maxed := d.Max > 0 && l >= d.Max
			cost := geoCost(d.Base, d.Growth, l)
			afford := !maxed && m.Cores >= cost
			g.card(screen, r, colCore, afford, maxed, d.Max == 1)
			nc := colText
			if !afford && !maxed {
				nc = colDim
			}
			drawText(screen, d.Name, 15, true, r.X+14, r.Y+10, nc, AlignL)
			drawText(screen, d.Desc, 11, false, r.X+14, r.Y+34, colDim, AlignL)
			switch {
			case maxed && d.Max == 1:
				mono(screen, "UNLOCKED", 8, r.X+12, r.Y+r.H-16, colGood, AlignL)
			case maxed:
				mono(screen, fmt.Sprintf("LV %d  MAX", l), 8, r.X+12, r.Y+r.H-16, colGood, AlignL)
			default:
				if d.Max != 1 {
					lv := fmt.Sprintf("LV %d", l)
					if d.Max > 0 {
						lv += fmt.Sprintf("/%d", d.Max)
					}
					mono(screen, lv, 8, r.X+12, r.Y+r.H-16, colText, AlignL)
				}
				cc := colCore
				if !afford {
					cc = colBad
				}
				mono(screen, fmtNum(cost), 16, r.X+r.W-12, r.Y+r.H-16, cc, AlignR)
				coreIcon(screen, r.X+r.W-24-monoW(fmtNum(cost), 16), r.Y+r.H-16, 7)
			}
		}
	case 1:
		eq := m.Equipped()
		mono(screen, fmt.Sprintf("LOADOUT  %d/%d SLOTS", len(eq), m.ModSlots()), 16, 24, 136, colCore, AlignL)
		for k := 0; k < 5; k++ {
			x := 300 + float64(k)*30
			c := alpha(colDim, 0.3)
			if k < m.ModSlots() {
				c = alpha(colCore, 0.5)
			}
			if k < len(eq) {
				c = colCore
			}
			fillPoly(screen, regPoly(x, 136, 11, -math.Pi/2, 6), c)
		}
		mono(screen, "ONLY EQUIPPED MODULES FIGHT. MORE SLOTS COME FROM MILESTONES.", 8, ScreenW-24, 136, colDim, AlignR)
		for i, d := range modDefs {
			r := modCard(i)
			l := m.Mod(d.ID)
			maxed := l >= d.Max
			cost := modCost(d, l)
			afford := !maxed && m.Cores >= cost
			g.card(screen, r, d.Col, afford, maxed, false)
			ic := d.Col
			if l == 0 {
				ic = scaleC(d.Col, 0.62)
			}
			ix, iy := r.X+40, r.Y+46
			fillPoly(screen, regPoly(ix, iy, 30, -math.Pi/2, 6), color.RGBA{8, 12, 28, 255})
			strokePoly(screen, regPoly(ix, iy, 30, -math.Pi/2, 6), 2, alpha(ic, 0.7), true)
			xf = xform{on: true, s: 0.5, k: 2}
			modIcon(g.fx, d.ID, ix, iy, ic, g.t*0.9)
			xf = xform{}
			nameCol := colDim
			if l > 0 || afford {
				nameCol = colText
			}
			mono(screen, strings.ToUpper(d.Name), 16, r.X+80, r.Y+20, nameCol, AlignL)
			if l == 0 {
				mono(screen, "OFFLINE", 8, r.X+r.W-14, r.Y+20, alpha(colDim, 0.8), AlignR)
			} else {
				mk := fmt.Sprintf("MK %d/%d", l, d.Max)
				my := r.Y + 20.0
				if r.X+80+monoW(strings.ToUpper(d.Name), 16)+8 > r.X+r.W-14-monoW(mk, 8) {
					my = r.Y + 8 // long names: lift the level tag above the title line
				}
				mono(screen, mk, 8, r.X+r.W-14, my, d.Col, AlignR)
			}
			drawText(screen, d.Desc, 11, false, r.X+80, r.Y+32, colDim, AlignL)

			// exact stats: current value, and the next level's value in green
			cur := modStats(d.ID, max(l, 1))
			var nxt []ModStat
			if l > 0 && !maxed {
				nxt = modStats(d.ID, l+1)
			}
			hdr := "CURRENT"
			if l == 0 {
				hdr = "ON UNLOCK"
			}
			if len(nxt) > 0 {
				hdr += "  >  NEXT MK"
			}
			rect(screen, r.X+14, r.Y+84, r.W-28, 1, alpha(d.Col, 0.35))
			mono(screen, hdr, 16, r.X+r.W-14, r.Y+94, d.Col, AlignR)
			for k, st := range cur {
				y := r.Y + 112 + float64(k)*16
				drawTextOutlined(screen, st.Label, 16, false, r.X+14, y, colDim, AlignL)
				vc := colText
				if l == 0 {
					vc = colDim
				}
				right := r.X + r.W - 14
				if len(nxt) > k && nxt[k].Value != st.Value {
					drawTextOutlined(screen, "> "+nxt[k].Value, 16, false, right, y, colGood, AlignR)
					right -= textW("> "+nxt[k].Value, 16, false) + 8
				}
				drawTextOutlined(screen, st.Value, 16, false, right, y, vc, AlignR)
			}
			drawTextOutlined(screen, modNote(d.ID), 16, false, r.X+14, r.Y+161, colDim, AlignL)
			segBar(screen, r.X+14, r.Y+170, r.W-28, 4, d.Max, float64(l)/float64(d.Max), d.Col, color.RGBA{20, 28, 52, 255})
			if l > 0 {
				on := m.IsEquipped(d.ID)
				eb := equipBtn(i)
				lbl := "EQUIP"
				if on {
					lbl = "ACTIVE" // fits the button with the same padding as EQUIP
				}
				g.hbtn(screen, eb, "", 8, colCore, true, on)
				mono(screen, lbl, 8, eb.X+eb.W/2, eb.Y+eb.H/2, colText, AlignC)
			}
			if maxed {
				mono(screen, "MAX", 16, r.X+r.W-14, r.Y+r.H-18, colGood, AlignR)
			} else {
				if l == 0 {
					mono(screen, "UNLOCK", 8, r.X+14, r.Y+r.H-18, colText, AlignL)
				}
				cc := colCore
				if !afford {
					cc = colBad
				}
				mono(screen, fmtNum(cost), 16, r.X+r.W-14, r.Y+r.H-18, cc, AlignR)
				coreIcon(screen, r.X+r.W-26-monoW(fmtNum(cost), 16), r.Y+r.H-18, 7)
			}
		}
	case 2:
		mono(screen, fmt.Sprintf("REACH WAVE %d ON A TIER TO UNLOCK THE NEXT. EACH TIER ADDS A RULE AND PAYS FAR MORE CORES.", TierUnlockWave), 8, ScreenW/2, 126, colDim, AlignC)
		for i, t := range tierDefs {
			r := tierCard(i)
			un := m.TierUnlocked(i)
			sel := m.Tier == i
			if m.Run != nil {
				sel = m.Run.Tier == i
			}
			fill := holoFill
			if sel {
				fill = scaleC(t.Col, 0.22)
			}
			ec := alpha(t.Col, 0.5)
			if sel {
				ec = t.Col
			}
			if !un {
				ec = alpha(colDim, 0.25)
			}
			holoPanel(screen, r.X, r.Y, r.W, r.H, 14, fill, ec)
			tc := t.Col
			if !un {
				tc = colDim
			}
			mono(screen, "TIER", 13, r.X+r.W/2, r.Y+30, alpha(tc, 0.8), AlignC)
			mono(screen, itoa(i+1), 64, r.X+r.W/2, r.Y+90, tc, AlignC)
			if !un {
				lockIcon(screen, r.X+r.W/2, r.Y+160, 10, alpha(colDim, 0.6))
				mono(screen, "LOCKED", 12, r.X+r.W/2, r.Y+200, colDim, AlignC)
				continue
			}
			mono(screen, fmt.Sprintf("ENEMY HP x%g", t.HPMul), 8, r.X+r.W/2, r.Y+132, colText, AlignC)
			mono(screen, fmt.Sprintf("CORES x%g", t.CoreMul), 8, r.X+r.W/2, r.Y+150, colCore, AlignC)
			if i > 0 {
				mono(screen, "+ "+t.Rule, 8, r.X+r.W/2, r.Y+172, alpha(colGold, 0.9), AlignC)
			}
			mono(screen, fmt.Sprintf("BEST WAVE %d", m.Best[i]), 8, r.X+r.W/2, r.Y+194, colDim, AlignC)
			if sel {
				mono(screen, "SELECTED", 8, r.X+r.W/2, r.Y+r.H-18, t.Col, AlignC)
			}
		}
		sectionHeader(screen, fmt.Sprintf("PROTOCOLS  //  OPTIONAL HANDICAPS  //  +%.0f%% CORES", m.protoBonus()*100), 24, 384, ScreenW-48, colGold)
		for i, pd := range protoDefs {
			r := protoBtn(i)
			on := m.Proto[i]
			fill := holoFill
			if on {
				fill = color.RGBA{40, 30, 8, 240}
			} else if r.In(g.mx, g.my) {
				fill = lerpC(holoFill, colGold, 0.1)
			}
			ec := alpha(colGold, 0.35)
			if on {
				ec = colGold
			}
			holoPanel(screen, r.X, r.Y, r.W, r.H, 10, fill, ec)
			mono(screen, pd.Name, 16, r.X+16, r.Y+22, map[bool]color.RGBA{true: colText, false: colDim}[on], AlignL)
			drawTextOutlined(screen, pd.Desc, 14, false, r.X+16, r.Y+50, colDim, AlignL)
			mono(screen, fmt.Sprintf("+%.0f%% CORES", pd.Bonus*100), 8, r.X+r.W-16, r.Y+22, colCore, AlignR)
			bx := r.X + r.W - 40
			if on {
				rect(screen, bx, r.Y+40, 20, 20, colGold)
				mono(screen, "ON", 8, bx-10, r.Y+50, colGold, AlignR)
			} else {
				strokePoly(screen, []Vec{{bx, r.Y + 40}, {bx + 20, r.Y + 40}, {bx + 20, r.Y + 60}, {bx, r.Y + 60}}, 2, alpha(colDim, 0.6), true)
			}
		}
	case 3:
		g.drawRecords(screen)
	}

	// stats + battle
	st := R{24, 600, 560, 90}
	holoPanel(screen, st.X, st.Y, st.W, st.H, 12, holoFill, alpha(colAccent, 0.6))
	mono(screen, "SERVICE RECORD", 10, st.X+16, st.Y+16, alpha(colAccent, 0.8), AlignL)
	rec := []string{
		fmt.Sprintf("RUNS  %d", m.Runs),
		fmt.Sprintf("KILLS  %s", fmtNum(float64(m.Kills))),
		fmt.Sprintf("CORES EARNED  %s", fmtNum(m.CoresTotal)),
		fmt.Sprintf("BEST  T%d W%d", m.Tier+1, m.Best[m.Tier]),
		fmt.Sprintf("MILESTONES  %d/%d", milesDone(m), len(mileDefs)),
		fmt.Sprintf("OVERCLOCKS FOUND  %d/%d", len(m.Seen), len(perkDefs)),
	}
	for i, s := range rec {
		mono(screen, s, 8, st.X+16+float64(i%2)*270, st.Y+38+float64(i/2)*18, colText, AlignL)
	}
	g.hbtn(screen, hubSetBtn(), "", 12, colAccent, true, false)
	iconGear(screen, hubSetBtn().X+25, hubSetBtn().Y+45, colText, g.t)
	label := fmt.Sprintf("BATTLE  //  TIER %d", m.Tier+1)
	if pb := m.protoBonus(); pb > 0 {
		label += fmt.Sprintf("  +%.0f%%", pb*100)
	}
	if m.Run != nil {
		label = fmt.Sprintf("RESUME  //  WAVE %d", m.Run.Wave)
	}
	g.hbtn(screen, battleBtn(), label, 16, colGood, true, false)
	// daily ops
	db := dailyBtn()
	key := dailyKey(time.Now())
	g.hbtn(screen, db, "", 16, colMag, m.Run == nil, false)
	mono(screen, "DAILY OPS", 16, db.X+db.W/2, db.Y+18, colText, AlignC)
	var pn []string
	for i, on := range dailyProtocols(key) {
		if on {
			pn = append(pn, protoDefs[i].Name)
		}
	}
	mono(screen, key+"  //  TIER "+itoa(dailyTier(m)+1), 8, db.X+db.W/2, db.Y+40, colDim, AlignC)
	mono(screen, strings.Join(pn, " + "), 8, db.X+db.W/2, db.Y+56, alpha(colGold, 0.9), AlignC)
	best := "NOT ATTEMPTED  //  +50% CORES"
	if b, ok := m.DailyBest[key]; ok {
		best = fmt.Sprintf("TODAY'S BEST: WAVE %d", b)
	}
	mono(screen, best, 8, db.X+db.W/2, db.Y+72, colCore, AlignC)

	screen.DrawImage(g.fx, nil)
	g.drawMilestoneBanner(screen)
}

func (g *Game) drawRecords(screen *ebiten.Image) {
	m := g.meta
	sectionHeader(screen, fmt.Sprintf("MILESTONES  %d/%d", milesDone(m), len(mileDefs)), 24, 132, 760, colGood)
	for i, d := range mileDefs {
		col := i / 14
		row := i % 14
		x := 24 + float64(col)*384
		y := 156 + float64(row)*31
		done := m.Ach[d.ID]
		fill := holoFill
		if done {
			fill = color.RGBA{10, 30, 24, 240}
		}
		holoPanel(screen, x, y, 376, 29, 6, fill, alpha(map[bool]color.RGBA{true: colGood, false: colDim}[done], 0.5))
		nc := colDim
		if done {
			nc = colText
		}
		mono(screen, strings.ToUpper(d.Name), 8, x+10, y+9, nc, AlignL)
		mono(screen, strings.ToUpper(d.Desc), 8, x+10, y+21, alpha(colDim, 0.8), AlignL)
		rs := "+" + fmtNum(d.Cores)
		if done {
			rs = "DONE"
		}
		mono(screen, rs, 8, x+366, y+10, map[bool]color.RGBA{true: colGood, false: colCore}[done], AlignR)
		if d.Bonus != "" {
			mono(screen, d.Bonus, 8, x+366, y+23, colGold, AlignR)
		}
	}
	// overclock codex
	cx := 808.0
	sectionHeader(screen, fmt.Sprintf("OVERCLOCK CODEX  %d/%d", len(m.Seen), len(perkDefs)), cx, 132, 448, colMag)
	for i, d := range perkDefs {
		x := cx + float64(i%3)*150
		y := 158 + float64(i/3)*30
		seen := m.Seen[d.ID]
		c := alpha(colDim, 0.4)
		name := "?????"
		if seen {
			c = perkCol(d.ID)
			name = strings.ToUpper(d.Name)
		}
		fillPoly(screen, chamferPts(x, y, 144, 27, 5), holoFill)
		strokePoly(screen, chamferPts(x, y, 144, 27, 5), 1, alpha(c, 0.6), true)
		if monoW(name, 8) > 130 {
			name = name[:15]
		}
		mono(screen, name, 8, x+8, y+10, c, AlignL)
		mono(screen, rarNames[d.Rarity], 8, x+8, y+21, alpha(rarCols[d.Rarity], 0.7), AlignL)
	}
}

func (g *Game) card(dst *ebiten.Image, r R, c color.RGBA, afford, maxed, unlock bool) {
	hover := r.In(g.mx, g.my)
	fill := holoFill
	if maxed {
		fill = color.RGBA{10, 30, 24, 240}
	} else if hover && afford {
		fill = lerpC(holoFill, c, 0.15)
	}
	ec := alpha(c, 0.25)
	switch {
	case maxed:
		ec = alpha(colGood, 0.6)
	case afford:
		ec = alpha(c, 0.6+0.4*math.Sin(g.t*3+r.X*0.01+r.Y*0.02))
		strokePoly(g.fx, chamferPts(r.X, r.Y, r.W, r.H, 12), 1.5, alpha(c, 0.5), true)
	}
	holoPanel(dst, r.X, r.Y, r.W, r.H, 12, fill, ec)
	if unlock && !maxed {
		fillPoly(dst, []Vec{{r.X + r.W - 40, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W, r.Y + 40}}, alpha(colMag, 0.5))
	}
}

func iconGear(dst *ebiten.Image, cx, cy float64, c color.RGBA, t float64) {
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + t*0.3
		d := Vec{math.Cos(a), math.Sin(a)}
		line(dst, Vec{cx, cy}.Add(d.Mul(6)), Vec{cx, cy}.Add(d.Mul(11)), 4, c)
	}
	ringC(dst, cx, cy, 7, 2.5, c)
}

// drawBadges puts each elite's affix badge above every sprite and the reticle, at the
// owner's top-right, or top-left when a neighbour already occupies that corner.
// drawEliteDiamonds draws the elite floor diamonds on the sprite layer, before the bodies.
func (g *Game) drawEliteDiamonds(w *World) {
	for _, e := range w.enemies {
		if e.Dead || !e.Elite || !e.pips {
			continue
		}
		if e.MaxShield > 0 && e.Shield > 0 {
			continue // the blue shield gauge arc already frames it: no extra blue corner marks
		}
		if inChargeLane(w, e) {
			continue // the boss lane is the loudest cue while it winds up
		}
		// elite floor diamond: drawn under the sprite, so its corners poke out past the hull.
		// Diamonds mean "elite" (caches are octagons, the reticle owns the L-corners).
		hw := tightHalf(e)
		R := snap2(hw*1.6 + 6)
		p := Vec{snap2(e.Pos.X), snap2(e.Pos.Y)}
		strokePoly(g.spr, regPoly(p.X, p.Y, R, -math.Pi/2, 4), 6, color.RGBA{0x0b, 0x0a, 0x16, 255}, true)
		dc := affixCols[e.Affix] // full affix hue: a dimmed one snapped to grey and read like the reticle
		strokePoly(g.spr, regPoly(p.X, p.Y, R, -math.Pi/2, 4), 2, dc, true) // 1 art px: lighter than the unit it frames
	}
}

func (g *Game) drawBadges(dst *ebiten.Image, w *World) {
	var placed []Vec // badges already set this frame: neighbouring elites fan out, never cross
	for _, e := range w.enemies {
		if e.Dead || !e.Elite || !e.badge {
			continue
		}
		hw := tightHalf(e)
		if e.MaxShield > 0 {
			hw += 12 // shielded: sit outside the shield gauge arc, not on it
		}
		// try the four corners and take the first one clear of other units and caches
		if inChargeLane(w, e) {
			continue // during a boss wind-up the lane owns that space: corner marks stay, badge waits
		}
		corners := [][2]float64{{hw + 16, -hw - 16}, {-hw - 16, -hw - 16}, {hw + 16, hw + 14}, {-hw - 16, hw + 14}} // out along the diagonal, past the L mark
		x, y := e.Pos.X+corners[0][0], e.Pos.Y+corners[0][1]
		for _, c := range corners {
			cx, cy := e.Pos.X+c[0], e.Pos.Y+c[1]
			clear := true
			for _, o := range w.enemies {
				if o != e && !o.Dead && o.Pos.Dist(Vec{cx, cy}) < spriteRadius(o)+18 { // a clear margin from neighbours
					clear = false
					break
				}
			}
			for _, k := range w.caches {
				if k.Pos.Dist(Vec{cx, cy}) < cacheR+16 || (math.Abs(cx-k.Pos.X) < 52 && cy < k.Pos.Y && k.Pos.Y-cy < cacheR+48) {
					clear = false // the octagon and the CACHE label above it
				}
			}
			for _, q := range placed {
				if q.Dist(Vec{cx, cy}) < 40 {
					clear = false
				}
			}
			if clear {
				x, y = cx, cy
				break
			}
		}
		x = math.Max(ArenaX+20, math.Min(ArenaX+ArenaW-20, x)) // clamped inside the arena
		y = math.Max(ArenaY+20, math.Min(ArenaY+ArenaH-20, y))
		placed = append(placed, Vec{x, y})
		// tether: a 1-art-px affix-coloured line from the badge to its owner's hull
		reach := hw
		if e.pips && !(e.MaxShield > 0 && e.Shield > 0) {
			reach = (tightHalf(e)*1.6 + 6) * 0.6 // start just outside the floor diamond's edge, never across it
		}
		cx := e.Pos.X + math.Copysign(reach, x-e.Pos.X)
		cy := e.Pos.Y + math.Copysign(reach, y-e.Pos.Y)
		line(dst, Vec{cx, cy}, Vec{x, y}, 6, scaleC(affixCols[e.Affix], 0.65)) // 3 art px, darker shade: reads on the floor
		drawAffixPix(dst, e.Affix, x, y, 2, affixCols[e.Affix])
	}
}

// tightHalf is a unit's drawn half-width in world px (sprite px are 2 world px, minus the pad).
func tightHalf(e *Enemy) float64 {
	hw := e.Size
	s := sprEnemy[e.Kind]
	if e.Boss {
		s = sprBoss[e.BossType]
	}
	if s != nil {
		hw = math.Max(hw, float64(s.w)-2)
	}
	return hw
}

// inChargeLane reports whether e stands in an active boss charge lane.
func inChargeLane(w *World, e *Enemy) bool {
	for _, b := range w.enemies {
		if !b.Boss || b.Dead || b.Tele <= 0 || b == e {
			continue
		}
		dir := TowerPos.Sub(b.Pos).Norm()
		rel := e.Pos.Sub(b.Pos)
		along := rel.X*dir.X + rel.Y*dir.Y
		side := math.Abs(rel.X*dir.Y - rel.Y*dir.X)
		if along > 0 && along < TowerPos.Dist(b.Pos) && side < b.Size+e.Size {
			return true
		}
	}
	return false
}
