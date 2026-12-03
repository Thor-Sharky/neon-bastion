package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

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
		sx = (math.Sin(g.t*91) + math.Sin(g.t*53)) * w.shake * 0.5
		sy = (math.Cos(g.t*77) + math.Sin(g.t*61)) * w.shake * 0.5
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(sx, sy)
	screen.DrawImage(arenaBG, op)
	if sprFloor != nil {
		fo := &ebiten.DrawImageOptions{}
		fo.GeoM.Translate(ArenaX+sx, ArenaY+sy)
		fo.ColorScale.Scale(0.5, 0.5, 0.58, 1)
		screen.DrawImage(sprFloor, fo)
	}

	g.fx.Clear()
	AA = false
	gc := colAccent
	if w.bossAlive() {
		gc = lerpC(colAccent, colBad, 0.55+0.25*math.Sin(g.t*3))
	}
	g.grid.Draw(screen, g.fx, gc, Vec{}, g.t)
	g.drawRangeField(screen, w)
	g.spr.Clear()
	g.drawWorld(g.fx, w)
	AA = false
	screen.DrawImage(g.spr, op)
	screen.DrawImage(g.fx, op)
	g.glow(g.fx, screen, 1.0)

	g.drawLock(screen, w)
	for _, e := range w.enemies {
		g.drawEnemyHP(screen, e)
	}
	for _, t := range w.texts {
		a := math.Min(1, t.Life*2)
		size := 12.0
		if t.Big {
			size = 22
		} else if t.Life > 0.45 {
			size *= 1 + (t.Life-0.45)*4
		}
		mono(screen, t.Text, size, t.Pos.X, t.Pos.Y, alpha(t.Col, a), AlignC)
	}
	g.drawScreenFX(screen)
	g.drawModuleHUD(screen)
	g.drawBanners(screen)
	g.drawTopBar(screen)
	g.drawPanel(screen)

	switch g.ov {
	case OvResults:
		g.drawResults(screen)
	case OvMenu:
		g.drawMenu(screen)
	case OvHelp:
		g.drawHelp(screen)
	case OvConfirmEnd:
		g.drawConfirm(screen)
	}
}

func (g *Game) drawWorld(fx *ebiten.Image, w *World) {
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
	for _, e := range w.enemies {
		g.drawEnemyFX(fx, e)
		g.drawEnemySprite(g.spr, fx, e)
	}
	g.drawTowerEvolved(fx, w)
	for _, p := range w.projs {
		switch p.Kind {
		case 1:
			if len(p.Trail) > 1 {
				strokePoly(fx, p.Trail, 3, alpha(p.Col, 0.5), false)
			}
			circle(fx, p.Pos.X, p.Pos.Y, 4, p.Col)
			circle(fx, p.Pos.X, p.Pos.Y, 2, colWhite)
		case 2:
			circle(fx, p.Pos.X, p.Pos.Y, 5, alpha(p.Col, 0.5))
			circle(fx, p.Pos.X, p.Pos.Y, 3, p.Col)
		default:
			if len(p.Trail) > 1 {
				line(fx, p.Trail[0], p.Pos, 4, alpha(p.Col, 0.2))
				d := p.Pos.Sub(p.Trail[0])
				if sprBolt != nil && d.Len() > 0.5 {
					drawSprite(g.spr, sprBolt, p.Pos.X, p.Pos.Y, 24, math.Atan2(d.Y, d.X)+math.Pi/2, plainCS(), ebiten.BlendSourceOver)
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
	for _, p := range w.parts {
		f := p.Life / p.Max
		if p.Shard {
			strokePoly(fx, regPoly(p.Pos.X, p.Pos.Y, p.Size, p.Rot, 3), 2, alpha(p.Col, math.Min(1, f*1.4)), true)
			continue
		}
		if p.Ring {
			rr := p.Size * (1 - f*f*0.7)
			ringC(fx, p.Pos.X, p.Pos.Y, rr, 3*f+0.5, alpha(p.Col, f*0.9))
		} else {
			glowDot(fx, p.Pos.X, p.Pos.Y, (p.Size*f+0.6)*2.2, p.Col, float32(math.Min(1, f*1.6)))
		}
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

func (g *Game) drawEnemyHP(dst *ebiten.Image, e *Enemy) {
	if e.HP >= e.MaxHP {
		return
	}
	bw := math.Max(18, e.Size*2)
	if e.Boss {
		bw = 64
	}
	x := e.Pos.X - bw/2
	y := e.Pos.Y - e.Size - 9
	f := math.Max(0, e.HP/e.MaxHP)
	rect(dst, x-1, y-1, bw+2, 5, color.RGBA{0, 0, 0, 200})
	rect(dst, x, y, bw*f, 3, lerpC(colBad, colGood, f))
}

func (g *Game) drawModuleHUD(dst *ebiten.Image) {
	w := g.w
	x := 30.0
	y := ScreenH - 34.0
	for _, md := range modDefs {
		cur, max := w.ModCooldown(md.ID)
		lv := w.meta.Mod(md.ID)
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
		mono(dst, strings.ToUpper(md.ID[:2]), 10, x, y, colText, AlignC)
		x += 48
	}
}

func (g *Game) drawBanners(dst *ebiten.Image) {
	w := g.w
	if w.waveFlash > 0 && !w.over {
		a := math.Min(1, w.waveFlash)
		slide := math.Min(1, (2.2-w.waveFlash)*4)
		y := ArenaY + 60.0
		if w.wave%10 == 0 {
			bw := ArenaW * slide
			rect(dst, 0, y, bw, 64, alpha(color.RGBA{40, 6, 10, 255}, 0.85*a))
			hatch(dst, 0, y, bw, 10, 14, alpha(colBad, a))
			hatch(dst, 0, y+54, bw, 10, 14, alpha(colBad, a))
			glitchText(dst, "WARNING // OVERLORD INBOUND", 26, ArenaW/2, y+32, g.t, alpha(colBad, a))
		} else {
			bw := 380.0
			x := ArenaW/2 - bw/2
			holoPanel(dst, x, y, bw*slide, 50, 12, alpha(holoFill, a), alpha(colAccent, a))
			if slide > 0.9 {
				mono(dst, fmt.Sprintf("WAVE %03d", w.wave), 26, ArenaW/2, y+25, alpha(colText, a), AlignC)
			}
		}
	}
	if w.hurtFlash > 0 {
		c := alpha(colBad, w.hurtFlash*1.2)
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
	on := lerpC(colBad, colGood, f)
	segBar(screen, r.X+12, r.Y+20, 72, 11, 8, f, on, color.RGBA{30, 20, 30, 255})
	mono(screen, fmtNum(w.hp)+"/"+fmtNum(w.maxHP()), 12, r.X+r.W-10, r.Y+25, on, AlignR)
	if w.shield > 0 {
		mono(screen, "+"+fmtNum(w.shield), 9, r.X+r.W-10, r.Y+9, modDefs[5].Col, AlignR)
	}

	r = R{242, 5, 170, 38}
	plate(screen, r, "CASH", colGold)
	coinIcon(screen, r.X+20, r.Y+25, 7)
	cs := 18.0
	if g.cashPulse > 0 {
		cs += g.cashPulse * 14
	}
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
	line(screen, Vec{PX, ArenaY}, Vec{PX, ScreenH}, 2, alpha(colAccent, 0.5))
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
		mono(screen, "LV "+itoa(w.lv[u]), 10, r.X+14+textW(d.Name, 15, true)+10, r.Y+16, alpha(tcol[g.tab], 0.9), AlignL)
		drawText(screen, upgDesc[u], 11, false, r.X+14, r.Y+28, colDim, AlignL)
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

func (g *Game) drawResults(dst *ebiten.Image) {
	g.dim(dst)
	w := g.w
	r := g.modal(dst, 620, 400, colBad, "CONNECTION TERMINATED")
	glitchText(dst, "SIGNAL LOST", 46, ScreenW/2, r.Y+66, g.t, colText)
	mono(dst, fmt.Sprintf("TIER %d  //  WAVE %d", w.tier+1, w.wave), 16, ScreenW/2, r.Y+112, colDim, AlignC)
	stats := [][2]string{
		{"ENEMIES DESTROYED", fmtNum(float64(w.kills))},
		{"DAMAGE DEALT", fmtNum(w.dmgDealt)},
		{"BEST WAVE (THIS TIER)", itoa(g.meta.Best[w.tier])},
	}
	for i, s := range stats {
		y := r.Y + 150 + float64(i)*24
		mono(dst, s[0], 12, r.X+80, y, colDim, AlignL)
		mono(dst, s[1], 13, r.X+r.W-80, y, colText, AlignR)
	}
	hatch(dst, r.X+40, r.Y+232, r.W-80, 6, 10, alpha(colCore, 0.3))
	coreIcon(dst, ScreenW/2-110, r.Y+268, 14)
	mono(dst, "+"+fmtNum(g.awarded)+" CORES", 30, ScreenW/2+14, r.Y+268, colCore, AlignC)
	a, b := resultsBtns()
	g.hbtn(dst, a, "RETRY  [ENTER]", 16, colGood, true, false)
	g.hbtn(dst, b, "COMMAND HUB", 16, colCore, true, false)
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
	left := "You control a single defense tower. It fires\n" +
		"automatically at anything in range.\n\n" +
		"Kills earn CASH. Spend it on upgrades in the\n" +
		"ATTACK, DEFENSE and UTILITY tabs. Prices rise\n" +
		"with every level, so balance your build.\n\n" +
		"Waves never stop and grow stronger. When the\n" +
		"tower falls you earn CORES. Spend them in the\n" +
		"COMMAND HUB on permanent upgrades, powerful\n" +
		"MODULES and harder TIERS with bigger rewards."
	drawText(dst, left, 14, false, r.X+30, r.Y+82, colText, AlignL)
	keys := [][2]string{{"1/2/3", "Switch tab"}, {"Q", "Buy amount"}, {"SPACE", "Pause"}, {"F", "Game speed"}, {"T", "Targeting mode"}, {"ESC", "Menu"}, {"F11", "Fullscreen"}}
	for i, k := range keys {
		y := r.Y + 96 + float64(i)*34
		kx := r.X + 520
		fillPoly(dst, chamferPts(kx, y-11, 64, 23, 5), holoFill2)
		strokePoly(dst, chamferPts(kx, y-11, 64, 23, 5), 1, alpha(colAccent, 0.6), true)
		mono(dst, k[0], 11, kx+32, y, colText, AlignC)
		mono(dst, k[1], 12, kx+76, y, colDim, AlignL)
	}
	mono(dst, "[ CLICK TO BEGIN ]", 14, ScreenW/2, r.Y+r.H-32, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignC)
}

// ---------- Title ----------

func (g *Game) drawTitle(screen *ebiten.Image) {
	screen.Fill(colBG)
	g.fx.Clear()
	hor := 410.0
	for i := 0; i < 14; i++ {
		f := math.Mod(float64(i)/14+g.t*0.05, 1)
		y := hor + (ScreenH-hor)*f*f
		line(screen, Vec{0, y}, Vec{ScreenW, y}, 1, alpha(colMag, 0.08+0.2*f))
	}
	for i := -12; i <= 12; i++ {
		line(screen, Vec{ScreenW/2 + float64(i)*20, hor}, Vec{ScreenW/2 + float64(i)*140, ScreenH}, 1, alpha(colMag, 0.15))
	}
	for i, s := range g.bgStars {
		if s.Y > hor {
			continue
		}
		tw := 0.4 + 0.6*math.Abs(math.Sin(g.t+float64(i)))
		circle(g.fx, s.X, s.Y, 1.2, alpha(colAccent, tw))
	}
	cx, cy := ScreenW/2.0, 140.0
	ringC(g.fx, cx, cy, 78+3*math.Sin(g.t*2), 2, alpha(colCore, 0.6))
	arc(g.fx, cx, cy, 90, g.t*0.6, g.t*0.6+1.6, 2, alpha(colMag, 0.7))
	arc(g.fx, cx, cy, 90, g.t*0.6+math.Pi, g.t*0.6+math.Pi+1.6, 2, alpha(colMag, 0.7))
	drawShadow(screen, sprBase, cx, cy, 140, 0)
	drawSprite(screen, sprBase, cx, cy, 140, 0, plainCS(), ebiten.BlendSourceOver)
	drawSprite(screen, sprCore, cx, cy, 60, g.t*0.5, plainCS(), ebiten.BlendSourceOver)
	drawSprite(screen, sprTurret, cx, cy, 98, g.t*0.7, plainCS(), ebiten.BlendSourceOver)
	drawTextOutlined(g.fx, "NEON BASTION", 66, true, cx, 256, colAccent, AlignC)
	screen.DrawImage(g.fx, nil)
	g.glow(g.fx, screen, 1.2)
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
		s := fmt.Sprintf("RUNS %d  //  BEST WAVE %d  //  KILLS %s  //  CORES %s", g.meta.Runs, g.meta.Best[0], fmtNum(float64(g.meta.Kills)), fmtNum(g.meta.Cores))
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
	names := []string{"WORKSHOP", "MODULES", "TIERS"}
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
				mono(screen, "UNLOCKED", 13, r.X+14, r.Y+r.H-18, colGood, AlignL)
			case maxed:
				mono(screen, fmt.Sprintf("LV %d  MAX", l), 13, r.X+14, r.Y+r.H-18, colGood, AlignL)
			default:
				if d.Max != 1 {
					lv := fmt.Sprintf("LV %d", l)
					if d.Max > 0 {
						lv += fmt.Sprintf("/%d", d.Max)
					}
					mono(screen, lv, 13, r.X+14, r.Y+r.H-18, colText, AlignL)
				}
				cc := colCore
				if !afford {
					cc = colBad
				}
				mono(screen, fmtNum(cost), 16, r.X+r.W-14, r.Y+r.H-18, cc, AlignR)
				coreIcon(screen, r.X+r.W-26-monoW(fmtNum(cost), 16), r.Y+r.H-18, 7)
			}
		}
	case 1:
		for i, d := range modDefs {
			r := modCard(i)
			l := m.Mod(d.ID)
			maxed := l >= d.Max
			cost := modCost(d, l)
			afford := !maxed && m.Cores >= cost
			g.card(screen, r, d.Col, afford, maxed, false)
			ic := d.Col
			if l == 0 {
				ic = scaleC(d.Col, 0.4)
			}
			ix, iy := r.X+40, r.Y+46
			fillPoly(screen, regPoly(ix, iy, 30, -math.Pi/2, 6), color.RGBA{8, 12, 28, 255})
			strokePoly(screen, regPoly(ix, iy, 30, -math.Pi/2, 6), 2, alpha(ic, 0.7), true)
			modIcon(g.fx, d.ID, ix, iy, ic, g.t*0.9)
			nameCol := colDim
			if l > 0 || afford {
				nameCol = colText
			}
			mono(screen, strings.ToUpper(d.Name), 16, r.X+80, r.Y+20, nameCol, AlignL)
			if l == 0 {
				mono(screen, "OFFLINE", 8, r.X+r.W-14, r.Y+20, alpha(colDim, 0.8), AlignR)
			} else {
				mono(screen, fmt.Sprintf("MK %d/%d", l, d.Max), 8, r.X+r.W-14, r.Y+20, d.Col, AlignR)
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
			mono(screen, hdr, 8, r.X+r.W-14, r.Y+92, alpha(d.Col, 0.8), AlignR)
			for k, st := range cur {
				y := r.Y + 106 + float64(k)*17
				drawTextOutlined(screen, st.Label, 11, false, r.X+14, y, colDim, AlignL)
				vc := colText
				if l == 0 {
					vc = colDim
				}
				right := r.X + r.W - 14
				if len(nxt) > k && nxt[k].Value != st.Value {
					mono(screen, "> "+nxt[k].Value, 8, right, y, colGood, AlignR)
					right -= monoW("> "+nxt[k].Value, 8) + 8
				}
				mono(screen, st.Value, 8, right, y, vc, AlignR)
			}
			mono(screen, strings.ToUpper(modNote(d.ID)), 8, r.X+14, r.Y+160, alpha(colDim, 0.7), AlignL)
			segBar(screen, r.X+14, r.Y+170, r.W-28, 4, d.Max, float64(l)/float64(d.Max), d.Col, color.RGBA{20, 28, 52, 255})
			if maxed {
				mono(screen, "FULLY UPGRADED", 13, r.X+14, r.Y+r.H-14, colGood, AlignL)
			} else {
				act := "UPGRADE"
				if l == 0 {
					act = "UNLOCK"
				}
				mono(screen, act, 12, r.X+14, r.Y+r.H-14, colText, AlignL)
				cc := colCore
				if !afford {
					cc = colBad
				}
				mono(screen, fmtNum(cost), 16, r.X+r.W-14, r.Y+r.H-14, cc, AlignR)
				coreIcon(screen, r.X+r.W-26-monoW(fmtNum(cost), 16), r.Y+r.H-14, 7)
			}
		}
	case 2:
		mono(screen, fmt.Sprintf("REACH WAVE %d ON A TIER TO UNLOCK THE NEXT. HIGHER TIERS: TOUGHER ENEMIES, FAR MORE CORES.", TierUnlockWave), 9, ScreenW/2, 132, colDim, AlignC)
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
			mono(screen, fmt.Sprintf("ENEMY HP x%g", t.HPMul), 11, r.X+r.W/2, r.Y+150, colText, AlignC)
			mono(screen, fmt.Sprintf("CORES x%g", t.CoreMul), 11, r.X+r.W/2, r.Y+172, colCore, AlignC)
			mono(screen, fmt.Sprintf("BEST WAVE %d", m.Best[i]), 11, r.X+r.W/2, r.Y+204, colDim, AlignC)
			if sel {
				mono(screen, "SELECTED", 12, r.X+r.W/2, r.Y+r.H-24, t.Col, AlignC)
			}
		}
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
	}
	for i, s := range rec {
		mono(screen, s, 12, st.X+16+float64(i%2)*270, st.Y+42+float64(i/2)*24, colText, AlignL)
	}
	g.hbtn(screen, hubSetBtn(), "", 12, colAccent, true, false)
	iconGear(screen, hubSetBtn().X+25, hubSetBtn().Y+45, colText, g.t)
	label := fmt.Sprintf("BATTLE  //  TIER %d", m.Tier+1)
	if m.Run != nil {
		label = fmt.Sprintf("RESUME  //  WAVE %d", m.Run.Wave)
	}
	g.hbtn(screen, battleBtn(), label, 16, colGood, true, false)

	screen.DrawImage(g.fx, nil)
	g.glow(g.fx, screen, 1.0)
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
