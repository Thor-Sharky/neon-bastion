package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	holoFill  = color.RGBA{10, 15, 34, 235}
	holoFill2 = color.RGBA{16, 24, 52, 245}
	colMag    = color.RGBA{255, 70, 220, 255}
	colOrange = color.RGBA{255, 150, 50, 255}
)

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.scene {
	case SceneTitle:
		g.drawTitle(screen)
	case SceneLab:
		g.drawLab(screen)
	case SceneGame:
		g.drawGame(screen)
	}
	if g.toastT > 0 {
		a := math.Min(1, g.toastT*2)
		w := textW(g.toastMsg, 15, true) + 56
		x := (MapW - w) / 2
		if g.scene != SceneGame {
			x = (ScreenW - w) / 2
		}
		y := 60.0 - (1-a)*10
		fillPoly(screen, chamferPts(x, y, w, 34, 10), alpha(color.RGBA{36, 8, 20, 255}, 0.95*a))
		strokePoly(screen, chamferPts(x, y, w, 34, 10), 1.5, alpha(colBad, a), true)
		fillPoly(screen, []Vec{{x + 14, y + 9}, {x + 26, y + 25}, {x + 2, y + 25}}, alpha(colBad, a))
		drawTextOutlined(screen, g.toastMsg, 15, true, x+w/2+10, y+17, alpha(colText, a), AlignC)
	}
	g.ov2.Draw(screen, g.t)
	g.debugDraw(screen)
}

// chamfered holo button
func (g *Game) hbtn(dst *ebiten.Image, r R, label string, size float64, c color.RGBA, enabled, active bool) bool {
	hover := r.In(g.mx, g.my) && enabled
	ch := math.Min(10, r.H*0.3)
	pts := chamferPts(r.X, r.Y, r.W, r.H, ch)
	fill := holoFill2
	switch {
	case active:
		fill = scaleC(c, 0.32)
	case hover:
		fill = lerpC(holoFill2, c, 0.2)
	}
	fillPoly(dst, pts, fill)
	ec := alpha(c, 0.5)
	if !enabled {
		ec = alpha(colDim, 0.25)
	} else if hover || active {
		ec = c
	}
	strokePoly(dst, pts, 1.5, ec, true)
	if enabled {
		fillPoly(dst, []Vec{{r.X + 3, r.Y + ch + 2}, {r.X + 6, r.Y + ch - 1}, {r.X + 6, r.Y + r.H - 4}, {r.X + 3, r.Y + r.H - 4}}, ec)
	}
	if hover {
		line(dst, Vec{r.X + ch, r.Y + 2}, Vec{r.X + r.W - 4, r.Y + 2}, 1, alpha(colWhite, 0.4))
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

// ---------- Game ----------

func (g *Game) drawGame(screen *ebiten.Image) {
	w := g.w
	if g.selected != nil {
		g.radialT = math.Min(1, g.radialT+0.12)
	}
	sx, sy := 0.0, 0.0
	if w.shake > 0 {
		sx = (math.Sin(g.t*91) + math.Sin(g.t*53)) * w.shake * 0.5
		sy = (math.Cos(g.t*77) + math.Sin(g.t*61)) * w.shake * 0.5
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(sx, sy)
	screen.DrawImage(g.bg, op)

	if g.placing >= 0 {
		ac := alpha(colAccent, 0.2)
		for x := 0; x < GridW; x++ {
			for y := 0; y < GridH; y++ {
				if w.CanPlace(x, y) {
					c := gridCenter(x, y)
					for _, s := range [][4]float64{{-1, -1, 1, 0}, {-1, -1, 0, 1}, {1, 1, -1, 0}, {1, 1, 0, -1}} {
						p := Vec{c.X + s[0]*(Tile/2-3), c.Y + s[1]*(Tile/2-3)}
						line(screen, p, p.Add(Vec{s[2] * 7, s[3] * 7}), 1.5, ac)
					}
				}
			}
		}
	}

	g.fx.Clear()
	AA = false
	g.drawWorld(g.fx, w)
	AA = true
	screen.DrawImage(g.fx, op)
	g.bloom.Apply(g.fx, screen, 1.0)

	if g.selected != nil {
		t := g.selected
		r := w.towerRange(t)
		c := towerDefs[t.Kind].Col
		circle(screen, t.Pos.X, t.Pos.Y, r, alpha(c, 0.06))
		for i := 0; i < 48; i += 2 {
			a0 := float64(i)/48*math.Pi*2 + g.t*0.3
			a1 := float64(i+1)/48*math.Pi*2 + g.t*0.3
			line(screen, Vec{t.Pos.X + math.Cos(a0)*r, t.Pos.Y + math.Sin(a0)*r}, Vec{t.Pos.X + math.Cos(a1)*r, t.Pos.Y + math.Sin(a1)*r}, 2, alpha(c, 0.7))
		}
		brackets(screen, t.Pos.X-23, t.Pos.Y-23, 46, 46, 6, colWhite)
	}
	gx, gy, inMap := mouseCell(g.mx, g.my)
	if inMap && g.ov == OvNone {
		if g.aimOrbital {
			r := 2.6 * Tile
			circle(screen, g.mx, g.my, r, alpha(colOrange, 0.10))
			ringC(screen, g.mx, g.my, r, 2, alpha(colOrange, 0.4+0.4*math.Sin(g.t*10)))
			ringC(screen, g.mx, g.my, r*0.5, 1, alpha(colOrange, 0.5))
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + g.t
				d := Vec{math.Cos(a), math.Sin(a)}
				line(screen, Vec{g.mx, g.my}.Add(d.Mul(r-14)), Vec{g.mx, g.my}.Add(d.Mul(r+8)), 2.5, colOrange)
			}
			mono(screen, "TARGET LOCK", 11, g.mx, g.my-r-12, colOrange, AlignC)
		} else if g.placing >= 0 {
			c := gridCenter(gx, gy)
			ok := w.CanPlace(gx, gy) && w.gold >= w.buildCost(g.placing)
			col := colGood
			if !ok {
				col = colBad
			}
			r := w.rangeFor(g.placing, 1)
			circle(screen, c.X, c.Y, r, alpha(col, 0.07))
			ringC(screen, c.X, c.Y, r, 1.5, alpha(col, 0.5))
			drawTowerShape(screen, g.placing, c.X, c.Y, -math.Pi/2, alpha(towerDefs[g.placing].Col, 0.7), g.t, 0, false, false)
			brackets(screen, c.X-Tile/2+2, c.Y-Tile/2+2, Tile-4, Tile-4, 6, col)
		} else if t := w.grid[gx][gy]; t != nil && t != g.selected {
			ringC(screen, t.Pos.X, t.Pos.Y, w.towerRange(t), 1, alpha(towerDefs[t.Kind].Col, 0.35))
		}
	}

	g.drawWorldOverlay(screen, w)
	if g.selected != nil {
		g.drawRadial(screen, g.selected)
	}
	g.drawBanners(screen)
	g.drawTopBar(screen)
	g.drawPanel(screen)

	switch g.ov {
	case OvGameOver:
		g.drawGameOver(screen)
	case OvConfirm:
		g.drawConfirm(screen)
	case OvHelp:
		g.drawHelp(screen)
	case OvMenu:
		g.drawMenu(screen)
	}
}

func (g *Game) drawRadial(dst *ebiten.Image, t *Tower) {
	w := g.w
	e := 1 - (1-g.radialT)*(1-g.radialT)
	nodes := radialNodes(t)
	uc := w.upgradeCost(t)
	afford := w.gold >= uc
	modes := []string{"FIRST", "LAST", "STRONG", "CLOSE"}
	type nd struct {
		glyph, label string
		col          color.RGBA
		on           bool
	}
	nds := []nd{
		{"+", fmtNum(uc), colGood, afford},
		{"MAX", "", colGood, afford},
		{"$", fmtNum(w.sellValue(t)), colBad, true},
		{"T", modes[t.Mode], colAccent, t.Kind != TFrost && t.Kind != TMint},
	}
	ctr := t.Pos
	a0 := math.Atan2(nodes[0].Y-ctr.Y, nodes[0].X-ctr.X)
	a1 := math.Atan2(nodes[3].Y-ctr.Y, nodes[3].X-ctr.X)
	if a1 < a0 {
		a1 += 2 * math.Pi
	}
	var arc []Vec
	for i := 0; i <= 20; i++ {
		a := a0 + (a1-a0)*float64(i)/20
		arc = append(arc, Vec{ctr.X + math.Cos(a)*62*e, ctr.Y + math.Sin(a)*62*e})
	}
	strokePoly(dst, arc, 6, alpha(color.RGBA{6, 10, 24, 255}, 0.9), false)
	strokePoly(dst, arc, 1.5, alpha(towerDefs[t.Kind].Col, 0.6*e), false)
	for i, p := range nodes {
		n := nds[i]
		p = ctr.Add(p.Sub(ctr).Mul(e))
		hover := p.Dist(Vec{g.mx, g.my}) <= RadialR
		c := n.col
		if !n.on {
			c = colDim
		}
		pts := regPoly(p.X, p.Y, RadialR, -math.Pi/2, 6)
		fill := color.RGBA{8, 12, 28, 245}
		if hover && n.on {
			fill = scaleC(c, 0.4)
		}
		fillPoly(dst, pts, alpha(fill, e))
		strokePoly(dst, pts, 2, alpha(c, e), true)
		sz := 15.0
		if len(n.glyph) > 1 {
			sz = 10
		}
		mono(dst, n.glyph, sz, p.X, p.Y, alpha(colText, e), AlignC)
		if n.label != "" {
			mono(dst, n.label, 11, p.X, p.Y+RadialR+9, alpha(c, e), AlignC)
		}
	}
}

func (g *Game) drawBanners(dst *ebiten.Image) {
	w := g.w
	if w.waveFlash > 0 {
		a := math.Min(1, w.waveFlash)
		slide := math.Min(1, (2.5-w.waveFlash)*4)
		y := MapY + 70.0
		if w.wave%10 == 0 {
			bw := MapW * slide
			rect(dst, 0, y, bw, 64, alpha(color.RGBA{40, 6, 10, 255}, 0.85*a))
			hatch(dst, 0, y, bw, 10, 14, alpha(colBad, a))
			hatch(dst, 0, y+54, bw, 10, 14, alpha(colBad, a))
			glitchText(dst, "WARNING // OVERLORD INBOUND", 26, MapW/2, y+32, g.t, alpha(colBad, a))
		} else {
			bw := 420.0
			x := MapW/2 - bw/2
			holoPanel(dst, x, y, bw*slide, 54, 12, alpha(holoFill, a), alpha(colAccent, a))
			if slide > 0.9 {
				mono(dst, fmt.Sprintf("WAVE %03d", w.wave), 26, MapW/2, y+20, alpha(colText, a), AlignC)
				mono(dst, strings.ToUpper(waveLabel(w.wave)), 11, MapW/2, y+42, alpha(colAccent, a), AlignC)
			}
		}
	}
	if w.leakFlash > 0 {
		c := alpha(colBad, w.leakFlash*0.6)
		rect(dst, 0, MapY, MapW, 5, c)
		rect(dst, 0, ScreenH-5, MapW, 5, c)
		rect(dst, 0, MapY, 5, MapH, c)
		rect(dst, MapW-5, MapY, 5, MapH, c)
		mono(dst, "HULL BREACH", 14, 70, MapY+20, alpha(colBad, w.leakFlash*2), AlignC)
	}
	if w.overclockT > 0 {
		mono(dst, fmt.Sprintf(">> OVERCLOCK %.1fs <<", w.overclockT), 16, MapW/2, ScreenH-22, alpha(colWhite, 0.7+0.3*math.Sin(g.t*12)), AlignC)
	}
	if g.paused && g.ov == OvNone {
		rect(dst, 0, MapY, MapW, MapH, color.RGBA{0, 0, 10, 110})
		hatch(dst, 0, MapY+MapH/2-60, MapW, 12, 16, alpha(colAccent, 0.4))
		hatch(dst, 0, MapY+MapH/2+48, MapW, 12, 16, alpha(colAccent, 0.4))
		mono(dst, "SIMULATION PAUSED", 36, MapW/2, MapY+MapH/2-8, colText, AlignC)
		mono(dst, "[P] RESUME", 14, MapW/2, MapY+MapH/2+28, colDim, AlignC)
	}
}

func waveLabel(n int) string {
	switch {
	case n%10 == 0:
		return "An Overlord approaches - drops Cores"
	case n%4 == 0:
		return "Swarm signature detected"
	case n%5 == 0:
		return "Heavy armor - use Lancer or Railgun"
	}
	return "Hostiles inbound"
}

func plate(dst *ebiten.Image, r R, label string, c color.RGBA) {
	holoPanel(dst, r.X, r.Y, r.W, r.H, 8, holoFill, alpha(c, 0.8))
	mono(dst, label, 9, r.X+12, r.Y+9, alpha(c, 0.75), AlignL)
}

func (g *Game) drawTopBar(screen *ebiten.Image) {
	w := g.w
	rect(screen, 0, 0, ScreenW, MapY, color.RGBA{6, 8, 20, 255})
	line(screen, Vec{0, MapY - 1}, Vec{ScreenW, MapY - 1}, 1, alpha(colAccent, 0.5))

	r := R{6, 5, 214, 38}
	plate(screen, r, "HULL INTEGRITY", colBad)
	maxL := float64(g.meta.StartLives())
	frac := math.Min(1, float64(w.lives)/maxL)
	on := lerpC(colBad, colGood, frac)
	if w.lives <= 5 {
		on = lerpC(colBad, colWhite, 0.5+0.5*math.Sin(g.t*8))
	}
	segBar(screen, r.X+12, r.Y+20, 130, 11, 12, frac, on, color.RGBA{30, 20, 30, 255})
	mono(screen, itoa(w.lives), 20, r.X+r.W-12, r.Y+24, on, AlignR)

	r = R{226, 5, 190, 38}
	plate(screen, r, "CREDITS", colGold)
	coinIcon(screen, r.X+20, r.Y+25, 7)
	mono(screen, fmtNum(w.gold), 20, r.X+34, r.Y+25, colGold, AlignL)

	r = R{422, 5, 282, 38}
	plate(screen, r, fmt.Sprintf("WAVE %03d", w.wave), colAccent)
	base := (w.wave / 10) * 10
	if w.wave%10 == 0 && w.wave > 0 {
		base = w.wave - 10
	}
	tx := r.X + 92.0
	for i := 1; i <= 10; i++ {
		n := base + i
		x := tx + float64(i-1)*18
		y := r.Y + 19.0
		done := n < w.wave || (n == w.wave && !w.inWave)
		cur := n == w.wave && w.inWave
		if i == 10 {
			pts := regPoly(x+2, y, 8, -math.Pi/2, 6)
			fillPoly(screen, pts, scaleC(colBad, 0.3))
			strokePoly(screen, pts, 1.5, colBad, true)
			if done || cur {
				fillPoly(screen, pts, alpha(colBad, map[bool]float64{true: 1, false: 0.5 + 0.5*math.Sin(g.t*8)}[done]))
			}
			continue
		}
		c := alpha(colAccent, 0.25)
		if done {
			c = colAccent
		}
		if cur {
			c = lerpC(colAccent, colWhite, 0.5+0.5*math.Sin(g.t*8))
		}
		fillPoly(screen, []Vec{{x - 4, y - 6}, {x + 6, y - 6}, {x + 2, y + 6}, {x - 8, y + 6}}, c)
	}
	nb := (w.wave/10 + 1) * 10
	mono(screen, fmt.Sprintf("BOSS -%d", nb-w.wave), 9, r.X+12, r.Y+27, alpha(colBad, 0.8), AlignL)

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
			active = !g.paused && g.speed == s
			enabled = s <= g.maxSpeed()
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
			tc = alpha(colDim, 0.5)
		}
		mono(screen, labels[i], 14, b.X+b.W/2, b.Y+b.H/2, tc, AlignC)
	}

	r = R{PX + 6, 5, 170, 38}
	plate(screen, r, "CORES", colCore)
	coreIcon(screen, r.X+20, r.Y+25, 7)
	mono(screen, fmtNum(g.meta.Cores), 18, r.X+34, r.Y+25, colCore, AlignL)
	mono(screen, "+"+fmtNum(w.PendingCores()), 10, r.X+r.W-10, r.Y+9, alpha(colGood, 0.8), AlignR)
	sfxB, musB, menuB := topRightBtns()
	g.hbtn(screen, sfxB, "", 12, colAccent, true, false)
	iconSpeaker(screen, sfxB.X+sfxB.W/2-2, sfxB.Y+sfxB.H/2, colText, g.meta.Sfx)
	g.hbtn(screen, musB, "", 12, colAccent, true, false)
	iconNote(screen, musB.X+musB.W/2, musB.Y+musB.H/2, colText, g.meta.Music)
	g.hbtn(screen, menuB, "", 12, colAccent, true, false)
	iconMenu(screen, menuB.X+menuB.W/2+2, menuB.Y+menuB.H/2, colText)
}

func (g *Game) drawPanel(screen *ebiten.Image) {
	w := g.w
	rect(screen, PX, MapY, ScreenW-PX, ScreenH-MapY, color.RGBA{6, 8, 20, 255})
	for i := 0; i < 6; i++ {
		y := MapY + 40 + float64(i)*110
		line(screen, Vec{PX + 4, y}, Vec{PX + 30, y}, 1, alpha(colAccent, 0.15))
		line(screen, Vec{PX + 30, y}, Vec{PX + 40, y + 10}, 1, alpha(colAccent, 0.15))
	}
	sectionHeader(screen, "ARSENAL", PX+12, 64, 296, colAccent)

	g.hoverShop = -1
	for k := TowerKind(0); k < NumTowers; k++ {
		c := shopHex(k)
		def := towerDefs[k]
		unlocked := g.meta.Has(def.Unlock)
		cost := w.buildCost(k)
		afford := w.gold >= cost
		hover := inHex(g.mx, g.my, c.X, c.Y, HexR)
		if hover {
			g.hoverShop = k
		}
		pts := regPoly(c.X, c.Y, HexR, -math.Pi/2, 6)
		fill := holoFill2
		if g.placing == k {
			fill = scaleC(def.Col, 0.32)
		} else if hover && unlocked {
			fill = lerpC(holoFill2, def.Col, 0.18)
		}
		fillPoly(screen, pts, fill)
		ec := alpha(def.Col, 0.45)
		if !unlocked {
			ec = alpha(colDim, 0.2)
		} else if g.placing == k || hover {
			ec = def.Col
		}
		strokePoly(screen, pts, 2, ec, true)
		if g.placing == k {
			strokePoly(screen, regPoly(c.X, c.Y, HexR+4+math.Sin(g.t*6), -math.Pi/2, 6), 1, def.Col, true)
		}
		if !unlocked {
			lockIcon(screen, c.X, c.Y-2, 9, alpha(colDim, 0.5))
			mono(screen, "LOCKED", 9, c.X, c.Y+22, alpha(colDim, 0.6), AlignC)
			continue
		}
		col := def.Col
		if !afford {
			col = scaleC(col, 0.45)
		}
		drawTowerShape(screen, k, c.X, c.Y-7, -math.Pi/2, col, g.t, 0, false, false)
		gc := colGold
		if !afford {
			gc = colBad
		}
		mono(screen, fmtNum(cost), 11, c.X, c.Y+24, gc, AlignC)
		mono(screen, itoa(int(k)+1), 9, c.X, c.Y-HexR+8, alpha(colDim, 0.8), AlignC)
	}

	ib := dossierBox()
	holoPanel(screen, ib.X, ib.Y, ib.W, ib.H, 14, holoFill, alpha(colAccent, 0.7))
	switch {
	case g.selected != nil:
		g.drawTowerInfo(screen, g.selected)
	case g.hoverShop >= 0 || g.placing >= 0:
		k := g.hoverShop
		if k < 0 {
			k = g.placing
		}
		g.drawShopInfo(screen, k)
	default:
		g.drawRunInfo(screen)
	}

	ds := abilityDials()
	g.drawDial(screen, ds[0], "ORBITAL", "Q", "orbital", w.orbitalCD, 40, colOrange, g.aimOrbital)
	g.drawDial(screen, ds[1], "OVERCLK", "E", "overclock", w.overclockCD, 55, colWhite, w.overclockT > 0)

	nw, aw := waveBtns()
	can := w.CanStartWave()
	label := "LAUNCH WAVE  [SPACE]"
	if w.inWave && can {
		label = "CALL EARLY  [SPACE]"
	} else if !can {
		label = fmt.Sprintf("INCOMING  %d", len(w.queue))
	}
	g.hbtn(screen, nw, label, 14, colGood, can, false)
	g.toggle(screen, aw, "AUTO", g.meta.AutoWave, true, colGood)

	au, asc := bottomBtns()
	g.toggle(screen, au, "AUTO-UPG", g.meta.AutoUpg && g.meta.Has("autoupg"), g.meta.Has("autoupg"), colGold)
	g.hbtn(screen, asc, "", 13, colCore, w.wave >= 10, false)
	tc := colText
	if w.wave < 10 {
		tc = colDim
	}
	drawTextOutlined(screen, "ASCEND", 13, true, asc.X+asc.W/2-16, asc.Y+asc.H/2, tc, AlignC)
	mono(screen, "+"+fmtNum(w.PendingCores()), 12, asc.X+asc.W-12, asc.Y+asc.H/2, colCore, AlignR)
}

func (g *Game) toggle(dst *ebiten.Image, r R, label string, on, enabled bool, c color.RGBA) {
	g.hbtn(dst, r, "", 12, c, enabled, false)
	if !enabled {
		lockIcon(dst, r.X+18, r.Y+r.H/2+2, 6, alpha(colDim, 0.5))
	}
	tc := colText
	if !enabled {
		tc = colDim
	}
	mono(dst, label, 11, r.X+r.W/2-6, r.Y+r.H/2, tc, AlignC)
	lx := r.X + r.W - 12
	if on {
		circle(dst, lx, r.Y+r.H/2, 7, alpha(c, 0.3))
		circle(dst, lx, r.Y+r.H/2, 4, c)
	} else {
		ringC(dst, lx, r.Y+r.H/2, 4, 1.5, alpha(colDim, 0.6))
	}
}

func (g *Game) drawDial(dst *ebiten.Image, p Vec, name, key, id string, cd, maxCD float64, c color.RGBA, active bool) {
	has := g.meta.Has(id)
	frac := 1.0
	if cd > 0 {
		frac = 1 - cd/maxCD
	}
	if !has {
		frac = 0
	}
	ready := has && cd <= 0
	dc := c
	if !has {
		dc = colDim
	}
	dial(dst, p.X, p.Y, DialR, frac, dc, ready && !active, g.t)
	if active {
		circle(dst, p.X, p.Y, DialR-6, alpha(c, 0.5+0.3*math.Sin(g.t*10)))
	}
	if !has {
		lockIcon(dst, p.X, p.Y, 7, alpha(colDim, 0.6))
	} else {
		mono(dst, key, 16, p.X, p.Y, colText, AlignC)
	}
	tx := p.X + DialR + 14
	nc := colText
	if !has {
		nc = colDim
	}
	mono(dst, name, 12, tx, p.Y-8, nc, AlignL)
	switch {
	case !has:
		mono(dst, "RESEARCH", 10, tx, p.Y+8, alpha(colDim, 0.6), AlignL)
	case cd > 0:
		mono(dst, fmt.Sprintf("%02ds", int(math.Ceil(cd))), 11, tx, p.Y+8, colDim, AlignL)
	default:
		mono(dst, "READY", 11, tx, p.Y+8, c, AlignL)
	}
}

func (g *Game) statBar(dst *ebiten.Image, y float64, k, v, nxt string, frac, nfrac float64, c color.RGBA) {
	ib := dossierBox()
	mono(dst, k, 10, ib.X+14, y, colDim, AlignL)
	mono(dst, v, 12, ib.X+ib.W-14, y, colText, AlignR)
	if nxt != "" {
		mono(dst, "> "+nxt, 10, ib.X+ib.W-22-monoW(v, 12), y, colGood, AlignR)
	}
	if frac >= 0 {
		segBar(dst, ib.X+14, y+9, ib.W-28, 5, 20, nfrac, alpha(colGood, 0.6), color.RGBA{20, 28, 52, 255})
		segBar(dst, ib.X+14, y+9, ib.W-28, 5, 20, frac, c, color.RGBA{0, 0, 0, 0})
	}
}

func logFrac(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return 0.08 + 0.92*math.Mod(math.Log10(v), 3)/3
}

func (g *Game) drawTowerInfo(dst *ebiten.Image, t *Tower) {
	w := g.w
	def := towerDefs[t.Kind]
	ib := dossierBox()
	drawTowerShape(dst, t.Kind, ib.X+34, ib.Y+38, -math.Pi/2+math.Sin(g.t)*0.3, def.Col, g.t, 0, false, false)
	drawText(dst, strings.ToUpper(def.Name), 18, true, ib.X+64, ib.Y+16, def.Col, AlignL)
	mono(dst, fmt.Sprintf("MK-%d", t.Level), 13, ib.X+ib.W-14, ib.Y+26, colText, AlignR)
	rk := rankFor(t.Kills)
	for i := 0; i < 6; i++ {
		x := ib.X + 66 + float64(i)*13
		pts := []Vec{{x, ib.Y + 46}, {x + 9, ib.Y + 46}, {x + 4.5, ib.Y + 54}}
		if i < rk {
			fillPoly(dst, pts, colGold)
		} else {
			strokePoly(dst, pts, 1, alpha(colDim, 0.5), true)
		}
	}
	mono(dst, fmt.Sprintf("%s KILLS", fmtNum(float64(t.Kills))), 10, ib.X+ib.W-14, ib.Y+50, colGold, AlignR)
	line(dst, Vec{ib.X + 14, ib.Y + 66}, Vec{ib.X + ib.W - 14, ib.Y + 66}, 1, alpha(colAccent, 0.3))
	y := ib.Y + 84
	nt := *t
	nt.Level++
	c := def.Col
	if t.Kind == TMint {
		inc, ninc := w.mintIncome(t), w.mintIncome(&nt)
		g.statBar(dst, y, "OUTPUT/WAVE", fmtNum(inc), fmtNum(ninc), logFrac(inc), logFrac(ninc), c)
		g.statBar(dst, y+34, "INVESTED", fmtNum(t.Spent), "", -1, 0, c)
	} else {
		dl := "DAMAGE"
		if t.Kind == TLaser {
			dl = "BEAM DPS"
		}
		d, nd := w.towerDmg(t), w.towerDmg(&nt)
		g.statBar(dst, y, dl, fmtNum(d), fmtNum(nd), logFrac(d), logFrac(nd), c)
		if t.Kind == TLaser {
			g.statBar(dst, y+34, "RAMP", fmt.Sprintf("x%.1f", 1+t.Ramp), "", t.Ramp/4, t.Ramp/4, c)
		} else {
			r, nr := w.towerRate(t), w.towerRate(&nt)
			g.statBar(dst, y+34, "FIRE RATE", fmt.Sprintf("%.2f/s", r), fmt.Sprintf("%.2f", nr), math.Min(1, r/6), math.Min(1, nr/6), c)
		}
		rg, nrg := w.towerRange(t)/Tile, w.towerRange(&nt)/Tile
		g.statBar(dst, y+68, "RANGE", fmt.Sprintf("%.1f", rg), "", math.Min(1, rg/10), math.Min(1, nrg/10), c)
		extra := ""
		switch t.Kind {
		case TFrost:
			extra = fmt.Sprintf("SLOW %d%%", int(w.slowFor(t)*100))
		case TTesla:
			extra = fmt.Sprintf("CHAINS %d", w.chainsFor(t))
		case TCannon:
			extra = "SPLASH 1.25"
		case TRail, TLaser:
			extra = "ARMOR PIERCING"
		default:
			extra = "TARGET " + []string{"FIRST", "LAST", "STRONG", "CLOSE"}[t.Mode]
		}
		mono(dst, extra, 10, ib.X+14, y+104, alpha(c, 0.9), AlignL)
	}
	mono(dst, "[U] UPG  [T] TARGET  [DEL] SELL", 9, ib.X+ib.W/2, ib.Y+ib.H-14, alpha(colDim, 0.8), AlignC)
}

func (g *Game) drawShopInfo(dst *ebiten.Image, k TowerKind) {
	w := g.w
	def := towerDefs[k]
	ib := dossierBox()
	drawTowerShape(dst, k, ib.X+34, ib.Y+38, -math.Pi/2+math.Sin(g.t)*0.3, def.Col, g.t, 0, false, false)
	drawText(dst, strings.ToUpper(def.Name), 18, true, ib.X+64, ib.Y+16, def.Col, AlignL)
	coinIcon(dst, ib.X+72, ib.Y+52, 6)
	mono(dst, fmtNum(w.buildCost(k)), 13, ib.X+84, ib.Y+52, colGold, AlignL)
	line(dst, Vec{ib.X + 14, ib.Y + 70}, Vec{ib.X + ib.W - 14, ib.Y + 70}, 1, alpha(colAccent, 0.3))
	drawText(dst, def.Desc, 13, false, ib.X+14, ib.Y+80, colText, AlignL)
	if !g.meta.Has(def.Unlock) {
		hatch(dst, ib.X+14, ib.Y+140, ib.W-28, 10, 12, alpha(colBad, 0.5))
		mono(dst, "CLASSIFIED - RESEARCH REQUIRED", 11, ib.X+ib.W/2, ib.Y+168, colBad, AlignC)
		return
	}
	tmp := &Tower{Kind: k, Level: 1}
	y := ib.Y + 132
	if k == TMint {
		inc := w.mintIncome(tmp)
		g.statBar(dst, y, "OUTPUT/WAVE", fmtNum(inc), "", logFrac(inc), 0, def.Col)
		mono(dst, "EACH EXTRA MINT COSTS MORE", 10, ib.X+14, y+34, colDim, AlignL)
	} else {
		d := w.towerDmg(tmp)
		g.statBar(dst, y, "DAMAGE", fmtNum(d), "", logFrac(d), 0, def.Col)
		rg := w.rangeFor(k, 1) / Tile
		g.statBar(dst, y+34, "RANGE", fmt.Sprintf("%.1f", rg), "", rg/10, 0, def.Col)
	}
	mono(dst, fmt.Sprintf("HOTKEY [%d]   SHIFT = PLACE MANY", int(k)+1), 9, ib.X+ib.W/2, ib.Y+ib.H-14, alpha(colDim, 0.8), AlignC)
}

func (g *Game) drawRunInfo(dst *ebiten.Image) {
	w := g.w
	ib := dossierBox()
	sectionHeader(dst, "COMMAND LOG", ib.X+16, ib.Y+20, ib.W-32, colAccent)
	ncw := nextCoreWave(w)
	lines := [][2]string{
		{"SECTOR BEST", fmt.Sprintf("WAVE %d", g.meta.Best[w.sector])},
		{"KILLS", fmtNum(float64(w.kills))},
		{"INTEREST", fmt.Sprintf("%d%%/WAVE", int(math.Round(g.meta.Interest()*100)))},
		{"TOWERS ONLINE", itoa(len(w.towers))},
		{"CORES @ W" + itoa(ncw), "+" + fmtNum(math.Floor((coresForWave(ncw, w.sector)+w.runCores)*g.meta.CoreMul()))},
	}
	for i, l := range lines {
		y := ib.Y + 48 + float64(i)*24
		mono(dst, l[0], 11, ib.X+14, y, colDim, AlignL)
		mono(dst, l[1], 12, ib.X+ib.W-14, y, colText, AlignR)
		for x := ib.X + 20 + monoW(l[0], 11); x < ib.X+ib.W-20-monoW(l[1], 12); x += 6 {
			circle(dst, x, y+3, 0.8, alpha(colDim, 0.4))
		}
	}
	drawText(dst, "Click a tower to open its control ring.\nAscend to bank Cores for permanent power.", 12, false, ib.X+14, ib.Y+176, colDim, AlignL)
}

func nextCoreWave(w *World) int {
	cur := coresForWave(w.wave, w.sector)
	n := w.wave + 1
	for coresForWave(n, w.sector) <= cur && n < w.wave+100 {
		n++
	}
	return n
}

func (g *Game) dim(dst *ebiten.Image) {
	rect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{0, 2, 10, 175})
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

func (g *Game) drawGameOver(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 580, 330, colBad, "CONNECTION TERMINATED")
	glitchText(dst, "SIGNAL LOST", 46, ScreenW/2, r.Y+70, g.t, colText)
	mono(dst, fmt.Sprintf("BASTION FELL AT WAVE %03d", g.w.wave), 16, ScreenW/2, r.Y+120, colDim, AlignC)
	hatch(dst, r.X+40, r.Y+142, r.W-80, 6, 10, alpha(colCore, 0.3))
	coreIcon(dst, ScreenW/2-110, r.Y+180, 14)
	mono(dst, "+"+fmtNum(g.awarded)+" CORES", 30, ScreenW/2+14, r.Y+180, colCore, AlignC)
	mono(dst, "SPEND CORES IN THE RESEARCH MATRIX", 11, ScreenW/2, r.Y+214, colDim, AlignC)
	g.hbtn(dst, gameOverBtn(), "OPEN RESEARCH MATRIX", 16, colCore, true, false)
}

func (g *Game) drawConfirm(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 520, 260, colCore, "ASCENSION PROTOCOL")
	mono(dst, "ASCEND?", 34, ScreenW/2, r.Y+56, colCore, AlignC)
	drawTextOutlined(dst, "End this run and collect", 15, false, ScreenW/2, r.Y+98, colText, AlignC)
	mono(dst, "+"+fmtNum(g.w.PendingCores())+" CORES", 26, ScreenW/2, r.Y+132, colCore, AlignC)
	yes, no := confirmBtns()
	g.hbtn(dst, yes, "ASCEND  [ENTER]", 15, colCore, true, false)
	g.hbtn(dst, no, "KEEP FIGHTING", 15, colDim, true, false)
}

func (g *Game) drawMenu(dst *ebiten.Image) {
	g.dim(dst)
	g.modal(dst, 380, 380, colAccent, "SYSTEM")
	mono(dst, "PAUSED", 28, ScreenW/2, 210, colText, AlignC)
	labels := []string{"RESUME", "HOW TO PLAY", "RESEARCH MATRIX", "MAIN MENU"}
	for i, b := range menuBtns() {
		g.hbtn(dst, b, labels[i], 16, colAccent, true, false)
	}
}

func (g *Game) drawHelp(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 780, 520, colAccent, "FIELD MANUAL")
	mono(dst, "HOW TO PLAY", 28, ScreenW/2, r.Y+44, colAccent, AlignC)
	left := "Build towers beside the path to stop enemies\n" +
		"reaching your Core. Every kill earns credits.\n\n" +
		"Click a tower to open its control ring: upgrade,\n" +
		"max out, sell or change targeting. Towers gain\n" +
		"ranks from kills. Unspent credits earn interest.\n\n" +
		"Enemies grow stronger every wave. When you fall,\n" +
		"or choose to ASCEND, you earn CORES. Overlords\n" +
		"on every 10th wave drop bonus Cores.\n\n" +
		"Spend Cores in the RESEARCH MATRIX on permanent\n" +
		"upgrades, new towers, abilities and automation.\n" +
		"Then push further than before."
	drawText(dst, left, 14, false, r.X+30, r.Y+80, colText, AlignL)
	keys := [][2]string{{"1-7", "Pick tower"}, {"CLICK", "Place / select"}, {"SHIFT", "Place many"}, {"R-CLK", "Cancel"}, {"U / T", "Upgrade / Target"}, {"DEL", "Sell"}, {"SPACE", "Next wave"}, {"A", "Auto wave"}, {"F / P", "Speed / Pause"}, {"Q / E", "Abilities"}, {"M", "Music"}}
	for i, k := range keys {
		y := r.Y + 92 + float64(i)*28
		kx := r.X + 500
		fillPoly(dst, chamferPts(kx, y-10, 58, 21, 5), holoFill2)
		strokePoly(dst, chamferPts(kx, y-10, 58, 21, 5), 1, alpha(colAccent, 0.6), true)
		mono(dst, k[0], 11, kx+29, y, colText, AlignC)
		mono(dst, k[1], 11, kx+70, y, colDim, AlignL)
	}
	mono(dst, "[ CLICK ANYWHERE TO BEGIN ]", 14, ScreenW/2, r.Y+r.H-30, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignC)
}

// ---------- Title ----------

func (g *Game) drawTitle(screen *ebiten.Image) {
	screen.Fill(colBG)
	g.fx.Clear()
	hor := 420.0
	for i := 0; i < 14; i++ {
		f := math.Mod(float64(i)/14+g.t*0.05, 1)
		y := hor + (ScreenH-hor)*f*f
		line(screen, Vec{0, y}, Vec{ScreenW, y}, 1, alpha(colMag, 0.08+0.2*f))
	}
	for i := -12; i <= 12; i++ {
		line(screen, Vec{ScreenW/2 + float64(i)*20, hor}, Vec{ScreenW/2 + float64(i)*140, ScreenH}, 1, alpha(colMag, 0.15))
	}
	for _, p := range g.titleParts {
		f := p.Life / p.Max
		circle(g.fx, p.Pos.X, p.Pos.Y, p.Size, alpha(p.Col, math.Min(1, f*2)))
	}
	cx, cy := ScreenW/2.0, 140.0
	for i := 0; i < 3; i++ {
		r := 64 - float64(i)*17
		rot := g.t * (0.4 + float64(i)*0.3) * float64(1-2*(i%2))
		strokePoly(g.fx, regPoly(cx, cy, r, rot, 6), 3, []color.RGBA{colAccent, colMag, colCore}[i], true)
	}
	circle(g.fx, cx, cy, 8+2*math.Sin(g.t*3), colWhite)
	drawTextOutlined(g.fx, "NEON BASTION", 66, true, cx, 256, colAccent, AlignC)
	screen.DrawImage(g.fx, nil)
	g.bloom.Apply(g.fx, screen, 1.2)
	glitchText(screen, "NEON BASTION", 66, cx, 256, g.t, color.RGBA{225, 245, 255, 255})
	hatch(screen, cx-300, 302, 120, 8, 8, alpha(colAccent, 0.5))
	hatch(screen, cx+180, 302, 120, 8, 8, alpha(colAccent, 0.5))
	mono(screen, "TOWER DEFENSE // INCREMENTAL", 15, cx, 306, colDim, AlignC)

	bs := titleBtns()
	first := "NEW RUN"
	if g.meta.Run != nil {
		first = fmt.Sprintf("CONTINUE  //  WAVE %d", g.meta.Run.Wave)
	} else if g.meta.Runs > 0 {
		first = "DEPLOY"
	}
	g.hbtn(screen, bs[0], first, 19, colGood, true, false)
	g.hbtn(screen, bs[1], "RESEARCH MATRIX", 19, colCore, true, false)
	g.hbtn(screen, bs[2], "QUIT", 19, colDim, true, false)
	if g.meta.Runs > 0 {
		s := fmt.Sprintf("RUNS %d  //  BEST WAVE %d  //  KILLS %s  //  CORES %s", g.meta.Runs, g.meta.Best[0], fmtNum(float64(g.meta.TotalKills)), fmtNum(g.meta.Cores))
		mono(screen, s, 12, cx, ScreenH-28, colDim, AlignC)
	}
	mono(screen, "v1.0", 10, ScreenW-14, ScreenH-14, alpha(colDim, 0.5), AlignR)
}

// ---------- Lab ----------

func (g *Game) drawLab(screen *ebiten.Image) {
	screen.Fill(colBG)
	g.fx.Clear()
	for i := 1; i <= 5; i++ {
		r := float64(i)*78 + 34
		var pts []Vec
		for a := 0.0; a <= math.Pi*2+0.05; a += 0.05 {
			pts = append(pts, Vec{LabCX + math.Cos(a)*r*1.2, LabCY + math.Sin(a)*r*0.86})
		}
		strokePoly(screen, pts, 1, alpha(colCore, 0.07), false)
	}
	sw := g.t * 0.6
	for i := 0; i < 12; i++ {
		a := sw - float64(i)*0.03
		line(screen, Vec{LabCX, LabCY}, Vec{LabCX + math.Cos(a)*560, LabCY + math.Sin(a)*370}, 2, alpha(colCore, 0.05*(1-float64(i)/12)))
	}

	hoverID := labHit(g.mx, g.my)
	for bi, b := range labBranches {
		prev := Vec{LabCX, LabCY}
		prevOwned := true
		for d, id := range b.IDs {
			p := labNodePos(bi, d)
			owned := g.meta.L(id) > 0
			c := alpha(colDim, 0.25)
			if prevOwned {
				c = alpha(colCore, 0.5)
			}
			if owned {
				c = colCore
				line(g.fx, prev, p, 2, alpha(colCore, 0.6))
				f := math.Mod(g.t*0.8+float64(d)*0.3+float64(bi)*0.17, 1)
				q := prev.Add(p.Sub(prev).Mul(f))
				circle(g.fx, q.X, q.Y, 2.5, colWhite)
			}
			line(screen, prev, p, 2, c)
			prev = p
			prevOwned = owned
		}
		lp := labNodePos(bi, 3)
		dir := lp.Sub(Vec{LabCX, LabCY}).Norm()
		lbl := lp.Add(Vec{-dir.Y, dir.X}.Mul(-52))
		if dir.X < -0.5 {
			lbl = lp.Add(Vec{0, 46})
		}
		mono(screen, b.Name, 11, lbl.X, lbl.Y, alpha(colCore, 0.7), AlignC)
	}
	strokePoly(g.fx, regPoly(LabCX, LabCY, 40, g.t*0.4, 6), 3, colCore, true)
	strokePoly(g.fx, regPoly(LabCX, LabCY, 28, -g.t*0.7, 6), 2, colMag, true)
	circle(g.fx, LabCX, LabCY, 9+2*math.Sin(g.t*3), colWhite)

	for bi, b := range labBranches {
		for di, id := range b.IDs {
			p := labNodePos(bi, di)
			d := metaDefs[metaIndex(id)]
			l := g.meta.L(id)
			maxed := d.Max > 0 && l >= d.Max
			avail := g.labAvailable(id)
			cost := metaCost(d, l)
			afford := avail && !maxed && g.meta.Cores >= cost
			hover := id == hoverID
			c := colCore
			if d.Max == 1 {
				c = colMag
			}
			pts := regPoly(p.X, p.Y, LabNode, -math.Pi/2, 6)
			fill := color.RGBA{10, 14, 32, 255}
			switch {
			case maxed:
				fill = scaleC(colGood, 0.22)
			case l > 0:
				fill = scaleC(c, 0.2)
			}
			if hover && afford {
				fill = lerpC(fill, c, 0.35)
			}
			fillPoly(screen, pts, fill)
			ec := alpha(colDim, 0.3)
			switch {
			case maxed:
				ec = colGood
			case afford:
				ec = alpha(c, 0.7+0.3*math.Sin(g.t*4+float64(di)))
				strokePoly(g.fx, pts, 2, alpha(c, 0.6), true)
			case avail:
				ec = alpha(c, 0.45)
			}
			strokePoly(screen, pts, 2, ec, true)
			gc := colText
			if !avail {
				gc = alpha(colDim, 0.5)
			}
			mono(screen, labGlyph[id], 11, p.X, p.Y-4, gc, AlignC)
			if d.Max == 1 {
				if maxed {
					mono(screen, "OK", 9, p.X, p.Y+11, colGood, AlignC)
				}
			} else {
				lc := colDim
				if l > 0 {
					lc = colGood
				}
				mono(screen, itoa(l), 10, p.X, p.Y+11, lc, AlignC)
				if d.Max > 0 {
					ringC(screen, p.X, p.Y, LabNode+5, 1, alpha(colDim, 0.25))
				}
				if d.Max > 0 && l > 0 {
					n := int(float64(l) / float64(d.Max) * 36)
					var arc []Vec
					for i := 0; i <= n; i++ {
						a := -math.Pi/2 + float64(i)/36*math.Pi*2
						arc = append(arc, Vec{p.X + math.Cos(a)*(LabNode+5), p.Y + math.Sin(a)*(LabNode+5)})
					}
					if len(arc) > 1 {
						strokePoly(screen, arc, 2, colGood, false)
					}
				}
			}
			if !avail {
				lockIcon(screen, p.X+LabNode-6, p.Y-LabNode+8, 4, alpha(colDim, 0.6))
			}
		}
	}

	g.hbtn(screen, labBackBtn(), "< BACK", 14, colDim, true, false)
	mono(screen, "R&D // RESEARCH MATRIX", 22, 142, 38, colCore, AlignL)
	hatch(screen, 142+monoW("R&D // RESEARCH MATRIX", 22)+14, 34, 200, 8, 8, alpha(colCore, 0.35))

	cr := R{990, 20, 270, 60}
	holoPanel(screen, cr.X, cr.Y, cr.W, cr.H, 12, holoFill, colCore)
	mono(screen, "CORES AVAILABLE", 9, cr.X+14, cr.Y+12, alpha(colCore, 0.7), AlignL)
	coreIcon(screen, cr.X+26, cr.Y+38, 11)
	mono(screen, fmtNum(g.meta.Cores), 24, cr.X+46, cr.Y+38, colCore, AlignL)
	if g.labGain > 0 {
		mono(screen, "+"+fmtNum(g.labGain), 13, cr.X+cr.W-14, cr.Y+38, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignR)
	}
	sectionHeader(screen, "THEATER", 994, 98, 262, colAccent)
	for i, s := range sectors {
		r := sectorBtn(i)
		r.Y += 8
		un := g.meta.SectorUnlocked(i)
		sel := g.meta.Sector == i
		if g.meta.Run != nil {
			sel = g.meta.Run.Sector == i
		}
		fill := holoFill
		if sel {
			fill = scaleC(s.Accent, 0.22)
		}
		ec := alpha(s.Accent, 0.5)
		if sel {
			ec = s.Accent
		}
		if !un {
			ec = alpha(colDim, 0.3)
		}
		holoPanel(screen, r.X, r.Y, r.W, r.H, 12, fill, ec)
		if !un {
			lockIcon(screen, r.X+24, r.Y+42, 8, alpha(colDim, 0.6))
			drawText(screen, s.Name, 14, true, r.X+44, r.Y+14, colDim, AlignL)
			mono(screen, fmt.Sprintf("REACH WAVE %d IN %s", s.UnlockAt, []string{"", "SECTOR I", "SECTOR II"}[i]), 10, r.X+44, r.Y+52, colDim, AlignL)
			continue
		}
		drawText(screen, s.Name, 14, true, r.X+16, r.Y+12, colText, AlignL)
		mono(screen, fmt.Sprintf("BEST WAVE %d", g.meta.Best[i]), 10, r.X+16, r.Y+44, colDim, AlignL)
		mono(screen, fmt.Sprintf("HP x%g  CORES x%g", s.HPMul, s.CoreMul), 10, r.X+16, r.Y+62, s.Accent, AlignL)
		if sel {
			fillPoly(screen, []Vec{{r.X + r.W - 26, r.Y + r.H/2 - 8}, {r.X + r.W - 12, r.Y + r.H/2}, {r.X + r.W - 26, r.Y + r.H/2 + 8}}, s.Accent)
		}
	}

	tip := R{990, 392, 270, 204}
	holoPanel(screen, tip.X, tip.Y, tip.W, tip.H, 12, holoFill, alpha(colCore, 0.6))
	if hoverID != "" {
		d := metaDefs[metaIndex(hoverID)]
		l := g.meta.L(hoverID)
		maxed := d.Max > 0 && l >= d.Max
		avail := g.labAvailable(hoverID)
		drawText(screen, d.Name, 17, true, tip.X+16, tip.Y+14, colText, AlignL)
		drawText(screen, d.Desc, 12, false, tip.X+16, tip.Y+42, colDim, AlignL)
		y := tip.Y + 84
		if d.Max != 1 {
			lv := fmt.Sprintf("LEVEL %d", l)
			if d.Max > 0 {
				lv += fmt.Sprintf(" / %d", d.Max)
				segBar(screen, tip.X+16, y+12, tip.W-32, 6, d.Max, float64(l)/float64(d.Max), colGood, color.RGBA{20, 28, 52, 255})
			}
			mono(screen, lv, 12, tip.X+16, y, colText, AlignL)
		}
		y += 44
		switch {
		case maxed:
			mono(screen, "COMPLETE", 16, tip.X+16, y, colGood, AlignL)
		case !avail:
			mono(screen, "REQUIRES "+strings.ToUpper(metaDefs[metaIndex(labPrereq(hoverID))].Name), 11, tip.X+16, y, colBad, AlignL)
		default:
			cost := metaCost(d, l)
			cc := colCore
			if g.meta.Cores < cost {
				cc = colBad
			}
			coreIcon(screen, tip.X+24, y, 8)
			mono(screen, fmtNum(cost), 18, tip.X+40, y, cc, AlignL)
			mono(screen, "[CLICK] RESEARCH", 10, tip.X+tip.W-16, y, alpha(colDim, 0.8), AlignR)
		}
	} else {
		mono(screen, "NODE DATA", 12, tip.X+16, tip.Y+20, alpha(colCore, 0.8), AlignL)
		drawText(screen, "Hover a node to inspect it.\nBranches unlock outward from\nthe core. Pink nodes are\none-time unlocks.", 12, false, tip.X+16, tip.Y+44, colDim, AlignL)
		mono(screen, fmt.Sprintf("RUNS %d // CORES EARNED %s", g.meta.Runs, fmtNum(g.meta.CoresTotal)), 10, tip.X+16, tip.Y+tip.H-22, alpha(colDim, 0.8), AlignL)
	}

	label := "DEPLOY  >>"
	if g.meta.Run != nil {
		label = fmt.Sprintf("RESUME  //  WAVE %d", g.meta.Run.Wave)
	}
	g.hbtn(screen, deployBtn(), label, 20, colGood, true, false)

	for _, p := range g.labParts {
		f := p.Life / p.Max
		if p.Ring {
			ringC(g.fx, p.Pos.X, p.Pos.Y, p.Size*(1-f), 3*f, alpha(p.Col, f))
		} else {
			circle(g.fx, p.Pos.X, p.Pos.Y, p.Size*f+0.5, alpha(p.Col, f))
		}
	}
	screen.DrawImage(g.fx, nil)
	g.bloom.Apply(g.fx, screen, 1.0)
}
