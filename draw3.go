package main

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------- Overclock draft ----------

func (g *Game) drawDraft(dst *ebiten.Image) {
	w := g.w
	rect(dst, ArenaX, ArenaY, ArenaW, ArenaH, color.RGBA{2, 4, 14, 205})
	// (no hazard stripe: cut off at the panel edge it read as a render glitch)
	glitchText(dst, "OVERCLOCK", 32, ArenaW/2, ArenaY+104, g.t, color.RGBA{255, 200, 250, 255})
	mono(dst, "CHOOSE ONE UPGRADE FOR THIS RUN", 11, ArenaW/2, ArenaY+132, colDim, AlignC)
	n := len(w.draft)
	for i, id := range w.draft {
		g.drawPerkCard(dst, draftCard(i, n), id, i)
	}
	rb := draftRerollBtn()
	g.hbtn(dst, rb, "", 12, colAccent, w.rerolls > 0, false)
	mono(dst, fmt.Sprintf("REROLL [R]  x%d", w.rerolls), 12, rb.X+rb.W/2, rb.Y+rb.H/2, map[bool]color.RGBA{true: colText, false: colDim}[w.rerolls > 0], AlignC)
	ab := draftAutoBtn()
	has := g.meta.Has("w_autodraft")
	g.hbtn(dst, ab, "", 12, colGold, has, has && g.meta.AutoDraft)
	lbl := "AUTO-DRAFT"
	if has && g.meta.AutoDraft {
		lbl = fmt.Sprintf("AUTO-DRAFT  %.0fs", math.Max(0, 6-w.draftT))
	}
	if !has {
		lockIcon(dst, ab.X+18, ab.Y+20, 6, alpha(colDim, 0.6))
	}
	mono(dst, lbl, 12, ab.X+ab.W/2+6, ab.Y+ab.H/2, map[bool]color.RGBA{true: colText, false: colDim}[has], AlignC)
}

func (g *Game) drawPerkCard(dst *ebiten.Image, r R, id string, idx int) {
	w := g.w
	d := perkDef(id)
	rc := rarCols[d.Rarity]
	pc := perkCol(id)
	hover := r.In(g.mx, g.my)
	lift := 0.0
	if hover {
		lift = -6
	}
	// deal-in animation
	appear := math.Min(1, w.draftT*4-float64(idx)*0.35)
	if appear <= 0 {
		return
	}
	r.Y += lift + (1-appear)*40
	fill := holoFill2
	if hover {
		fill = lerpC(holoFill2, pc, 0.12)
	}
	holoPanel(dst, r.X, r.Y, r.W, r.H, 14, fill, alpha(rc, 0.5+0.5*appear))
	if d.Rarity == RarEpic {
		p := math.Mod(g.t*0.8, 1)
		strokePoly(dst, chamferPts(r.X-3, r.Y-3, r.W+6, r.H+6, 16), 1.5, alpha(rc, 0.6*(1-p)), true)
	}
	rect(dst, r.X+14, r.Y+12, r.W-28, 4, rc)
	mono(dst, rarNames[d.Rarity], 16, r.X+14, r.Y+30, rc, AlignL)
	mono(dst, tagNames[d.Tag], 16, r.X+r.W-14, r.Y+30, pc, AlignR)
	// emblem
	cx, cy := r.X+r.W/2, r.Y+82
	fillPoly(dst, regPoly(cx, cy, 30, -math.Pi/2, 6), color.RGBA{8, 12, 28, 255})
	strokePoly(dst, regPoly(cx, cy, 30, -math.Pi/2, 6), 2, pc, true)
	if len(d.Req) > 0 {
		for k, m := range d.Req {
			for _, md := range modDefs {
				if md.ID == m {
					off := 0.0
					if len(d.Req) == 2 {
						off = float64(k*2-1) * 12
					}
					xf = xform{on: true, s: 0.5, k: 2}
					modIcon(g.fx, md.ID, cx+off, cy, md.Col, g.t)
					xf = xform{}
				}
			}
		}
	} else if !drawPerkGlyph(dst, id, cx, cy, 4, pc) {
		mono(dst, perkAbbr(id), 24, cx, cy, pc, AlignC)
	}
	name := strings.ToUpper(d.Name)
	ns := 16.0
	if monoW(name, 16) > r.W-20 {
		ns = 8
	}
	mono(dst, name, ns, cx, r.Y+136, colText, AlignC)
	for k, ln := range strings.Split(d.Desc, "\n") {
		drawTextOutlined(dst, ln, 14, false, cx, r.Y+166+float64(k)*20, colText, AlignC)
	}
	if d.Tag == TagFusion {
		mono(dst, "FUSION FOUND", 16, cx, r.Y+218, rarCols[RarEpic], AlignC)
	} else if len(d.Req) > 0 {
		mono(dst, "BOOSTS A MODULE + OPENS FUSIONS", 8, cx, r.Y+218, alpha(pc, 0.9), AlignC)
	}
	own := w.perk(id)
	if d.Max > 1 {
		segBar(dst, r.X+20, r.Y+240, r.W-40, 6, d.Max, float64(own)/float64(d.Max), pc, color.RGBA{20, 28, 52, 255})
		mono(dst, fmt.Sprintf("OWNED %d/%d", own, d.Max), 16, cx, r.Y+256, colDim, AlignC)
	} else if !g.meta.Seen[id] {
		mono(dst, "NEW", 16, cx, r.Y+250, colGold, AlignC)
	}
	kb := R{cx - 18, r.Y + r.H - 32, 36, 22}
	fillPoly(dst, chamferPts(kb.X, kb.Y, kb.W, kb.H, 5), holoFill)
	strokePoly(dst, chamferPts(kb.X, kb.Y, kb.W, kb.H, 5), 1, alpha(pc, 0.7), true)
	mono(dst, itoa(idx+1), 12, cx, kb.Y+kb.H/2, colText, AlignC)
}

// ---------- in-run HUD additions ----------

func (g *Game) drawODButton(dst *ebiten.Image) {
	w := g.w
	b := odBtn()
	active := w.odT > 0
	ready := w.od >= 1 && !active
	c := colOrange
	pts := chamferPts(b.X, b.Y, b.W, b.H, 8)
	fillPoly(dst, pts, color.RGBA{14, 12, 24, 235})
	f := w.od
	if active {
		f = w.odT / math.Max(0.01, w.odMax)
	}
	if f > 0 {
		fillPoly(dst, chamferPts(b.X+3, b.Y+3, math.Max(10, (b.W-6)*f), b.H-6, 6), alpha(c, 0.35+0.25*boolF(ready)*math.Abs(math.Sin(g.t*5))))
	}
	ec := alpha(c, 0.5)
	if ready || active {
		ec = c
	}
	strokePoly(dst, pts, 2, ec, true)
	lbl := fmt.Sprintf("OVERDRIVE %d%%", int(f*100))
	if ready {
		lbl = "OVERDRIVE [E]"
		glowDot(g.fx, b.X+b.W/2, b.Y+b.H/2, 60, c, 0.25)
	} else if active {
		lbl = fmt.Sprintf("OVERDRIVE %.1fs", w.odT)
	}
	mono(dst, lbl, 12, b.X+b.W/2, b.Y+b.H/2, map[bool]color.RGBA{true: colText, false: colDim}[ready || active], AlignC)
}

func (g *Game) drawStrike(dst *ebiten.Image) {
	w := g.w
	b := strikeBtn()
	ready := w.StrikeReady()
	c := colCore
	pts := chamferPts(b.X, b.Y, b.W, b.H, 8)
	fillPoly(dst, pts, color.RGBA{14, 12, 24, 235})
	f := 1.0
	if !ready {
		f = 1 - w.strikeCD/w.strikeMaxCD()
	}
	fillPoly(dst, chamferPts(b.X+3, b.Y+3, math.Max(10, (b.W-6)*f), b.H-6, 6), alpha(c, 0.25+0.2*boolF(ready)*math.Abs(math.Sin(g.t*4))))
	ec := alpha(c, 0.5)
	if ready {
		ec = c
	}
	strokePoly(dst, pts, 2, ec, true)
	lbl := fmt.Sprintf("STRIKE %.0fs", math.Ceil(w.strikeCD))
	if ready {
		lbl = "STRIKE [" + keyName(g.key("strike")) + "]"
	}
	ls := 12.0
	if monoW(lbl, 12) > b.W-12 {
		ls = 8
	}
	mono(dst, lbl, ls, b.X+b.W/2, b.Y+b.H/2, map[bool]color.RGBA{true: colText, false: colDim}[ready], AlignC)
}

func boolF(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func perkChip(i int) R { return R{10 + float64(i%8)*38, ArenaY + 10 + float64(i/8)*30, 34, 26} }

func (g *Game) drawPerkChips(dst *ebiten.Image) {
	w := g.w
	ids := make([]string, 0, len(w.perks))
	for id := range w.perks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool { return perkIndex[ids[a]] < perkIndex[ids[b]] })
	var hov string
	for i, id := range ids {
		r := perkChip(i)
		pc := perkCol(id)
		fillPoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 5), color.RGBA{8, 12, 28, 220})
		strokePoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 5), 1.5, alpha(pc, 0.8), true)
		n := w.perks[id]
		if _, ok := perkGlyphs[id]; ok {
			gx := r.X + r.W/2
			if n > 1 {
				gx = r.X + 14
				mono(dst, itoa(n), 8, r.X+r.W-6, r.Y+r.H-8, colText, AlignR)
			}
			drawPerkGlyph(dst, id, gx, r.Y+r.H/2, 2, pc)
		} else if d := perkDef(id); len(d.Req) > 0 {
			// module overclocks and fusions show their module icon(s), like the draft card
			// chips are too small for two icons: show the first module, plus a fusion pip
			for _, md := range modDefs {
				if md.ID == d.Req[0] {
					miniModIcon(dst, md.ID, r.X+r.W/2, r.Y+r.H/2, md.Col, g.t)
				}
			}
			if len(d.Req) == 2 {
				rect(dst, r.X+r.W-8, r.Y+4, 4, 4, pc)
			}
			if n > 1 {
				mono(dst, itoa(n), 8, r.X+r.W-6, r.Y+r.H-8, colText, AlignR)
			}
		} else {
			mono(dst, perkAbbr(id), 8, r.X+r.W/2, r.Y+10, pc, AlignC)
			if n > 1 {
				mono(dst, "x"+itoa(n), 8, r.X+r.W/2, r.Y+20, colText, AlignC)
			}
		}
		if r.In(g.mx, g.my) {
			hov = id
		}
	}
	if hov != "" {
		d := perkDef(hov)
		lines := strings.Split(d.Desc, "\n")
		tw := monoW(strings.ToUpper(d.Name), 16)
		for _, l := range lines {
			tw = math.Max(tw, textW(l, 14, false))
		}
		x, y := g.mx+14, g.my+10
		h := 34 + float64(len(lines))*18
		holoPanel(dst, x, y, tw+28, h, 8, color.RGBA{8, 12, 30, 245}, perkCol(hov))
		mono(dst, strings.ToUpper(d.Name), 16, x+14, y+14, colText, AlignL)
		for k, l := range lines {
			drawTextOutlined(dst, l, 16, false, x+14, y+34+float64(k)*18, colDim, AlignL)
		}
	}
}

func (g *Game) drawGoal(dst *ebiten.Image) {
	nm := nextMilestone(g.meta)
	if nm == nil || g.ov != OvNone || g.settings {
		return // the ticker hides under modals instead of poking out above them
	}
	s := "NEXT GOAL: " + strings.ToUpper(nm.Desc)
	r := fmt.Sprintf("+%s", fmtNum(nm.Cores))
	x := ArenaW - 12.0
	y := ArenaY + 12.0
	coreIcon(dst, x-monoW(r, 16)-10, y, 6)
	mono(dst, r, 16, x, y, colCore, AlignR) // 2x type: same pixel size as the arena art
	mono(dst, s, 16, x-monoW(r, 16)-22, y, colDim, AlignR)
}

func (g *Game) drawTip(dst *ebiten.Image) {
	if g.tipT <= 0 || g.tipMsg == "" {
		return
	}
	a := math.Min(1, g.tipT*2) * math.Min(1, (7-g.tipT)*4)
	tw := textW(g.tipMsg, 15, false) + 60
	x := (ArenaW - tw) / 2
	y := ScreenH - 132.0
	holoPanel(dst, x, y, tw, 38, 8, alpha(color.RGBA{10, 20, 40, 255}, 0.92*a), alpha(colGold, a))
	mono(dst, "TIP", 8, x+18, y+19, alpha(colGold, a), AlignL)
	drawTextOutlined(dst, g.tipMsg, 15, false, x+44, y+19, alpha(colText, a), AlignL)
}

func (g *Game) drawMilestoneBanner(dst *ebiten.Image) {
	if g.mileT <= 0 || len(g.mileQueue) == 0 {
		return
	}
	if g.scene == SceneGame && g.w != nil && g.w.drafting {
		return
	}
	m := g.mileQueue[0]
	a := 1.0
	if g.mileT < 0.12 || g.mileT > 3.1 {
		return // hard pop in/out: no muddy half-faded text
	}
	cx := ArenaW / 2
	if g.scene != SceneGame {
		cx = ScreenW / 2
	}
	bw := 470.0
	x, y := cx-bw/2, ScreenH-166.0
	h := 74.0
	if g.scene == SceneGame {
		if g.w != nil && g.w.waveFlash > 0 {
			return // wave/boss banner owns the top strip for now
		}
		// top strip of the arena, right of the overclock chips: covers no buttons and
		// fades with the rest of the arena HUD when a unit passes under it
		bw, h = 460, 62
		x, y = 340, ArenaY+24
	} else {
		y = ArenaY + 150
	}
	if h < 70 {
		holoPanel(dst, x, y, bw, h, 10, alpha(color.RGBA{10, 26, 30, 255}, 0.95), colGood)
		mono(dst, "MILESTONE REACHED", 8, x+16, y+13, colGood, AlignL)
		mono(dst, strings.ToUpper(m.Name), 16, x+16, y+31, colText, AlignL)
		drawTextOutlined(dst, m.Desc, 14, false, x+16, y+50, colDim, AlignL)
		rs := "+" + fmtNum(m.Cores)
		mono(dst, rs, 16, x+bw-16, y+24, colCore, AlignR)
		coreIcon(dst, x+bw-28-monoW(rs, 16), y+24, 7)
		if m.Bonus != "" {
			mono(dst, m.Bonus, 8, x+bw-16, y+46, colGold, AlignR)
		}
		return
	}
	holoPanel(dst, x, y, bw, h, 12, alpha(color.RGBA{10, 26, 30, 255}, 0.95*a), alpha(colGood, a))
	mono(dst, "MILESTONE REACHED", 8, x+18, y+14, alpha(colGood, a), AlignL)
	mono(dst, strings.ToUpper(m.Name), 16, x+18, y+36, alpha(colText, a), AlignL)
	drawTextOutlined(dst, m.Desc, 14, false, x+18, y+58, alpha(colDim, a), AlignL)
	rs := "+" + fmtNum(m.Cores)
	mono(dst, rs, 16, x+bw-18, y+30, alpha(colCore, a), AlignR)
	coreIcon(dst, x+bw-30-monoW(rs, 16), y+30, 7)
	if m.Bonus != "" {
		mono(dst, m.Bonus, 8, x+bw-18, y+54, alpha(colGold, a), AlignR)
	}
}

// ---------- Run report ----------

func (g *Game) drawResults(dst *ebiten.Image) {
	g.dim(dst)
	w := g.w
	r := g.modal(dst, 1000, 560, colBad, "RUN REPORT")
	glitchText(dst, "SIGNAL LOST", 32, r.X+250, r.Y+48, g.t, colText)
	sub := fmt.Sprintf("TIER %d  //  WAVE %d  //  %s", w.tier+1, w.wave, fmtTime(w.time))
	if w.daily != "" {
		sub = "DAILY OPS " + w.daily + "  //  WAVE " + itoa(w.wave)
	}
	mono(dst, sub, 11, r.X+250, r.Y+80, colDim, AlignC)
	if w.killedBy != "" {
		mono(dst, "DESTROYED BY: "+strings.ToUpper(w.killedBy), 16, r.X+250, r.Y+100, alpha(colBad, 0.9), AlignC)
	}
	best := g.meta.Best[w.tier]
	stats := [][2]string{
		{"ENEMIES DESTROYED", fmtNum(float64(w.kills))},
		{"BOSSES DESTROYED", itoa(w.bossKills)},
		{"CASH EARNED", fmtNum(w.cashEarned)},
		{"OVERDRIVES", itoa(w.odUses)},
		{"BEST WAVE (THIS TIER)", itoa(best)},
	}
	for i, s := range stats {
		y := r.Y + 126 + float64(i)*22
		mono(dst, s[0], 16, r.X+40, y, lerpC(colDim, colText, 0.5), AlignL)
		mono(dst, s[1], 16, r.X+460, y, colText, AlignR)
	}
	if w.wave >= best && w.wave > 1 {
		mono(dst, "NEW", 16, r.X+400, r.Y+126+4*22, colGold, AlignR)
	}
	// damage by source
	sectionHeader(dst, "DAMAGE BY SOURCE", r.X+40, r.Y+250, 420, colAccent)
	type sv struct {
		s int
		v float64
	}
	var srcs []sv
	for s := 0; s < NumSrc; s++ {
		if w.dmgBy[s] > 0 {
			srcs = append(srcs, sv{s, w.dmgBy[s]})
		}
	}
	sort.Slice(srcs, func(a, b int) bool { return srcs[a].v > srcs[b].v })
	tot := math.Max(1, w.dmgDealt)
	for i, x := range srcs {
		if i >= 6 {
			break
		}
		y := r.Y + 276 + float64(i)*22
		f := x.v / tot
		mono(dst, srcNames[x.s], 16, r.X+40, y, colText, AlignL)
		rect(dst, r.X+200, y-5, 200, 10, color.RGBA{20, 28, 52, 255})
		rect(dst, r.X+200, y-5, 200*f, 10, srcCol(x.s))
		mono(dst, fmt.Sprintf("%.0f%%", f*100), 16, r.X+460, y, colDim, AlignR)
	}
	// right column: overclocks + rewards
	rx := r.X + 520.0
	sectionHeader(dst, fmt.Sprintf("OVERCLOCKS (%d)", len(w.perkLog)), rx, r.Y+40, 440, colMag)
	ids := map[string]bool{}
	k := 0
	for _, id := range w.perkLog {
		if ids[id] {
			continue
		}
		ids[id] = true
		cx := rx + float64(k%2)*222
		cy := r.Y + 66 + float64(k/2)*19
		if k >= 18 {
			break
		}
		label := perkDef(id).Name
		if n := w.perks[id]; n > 1 {
			label += " x" + itoa(n)
		}
		mono(dst, strings.ToUpper(label), 16, cx, cy, perkCol(id), AlignL) // same caps pixel font as the stats
		k++
	}
	if len(w.perkLog) == 0 {
		mono(dst, "NONE - SURVIVE TO WAVE 3 FOR YOUR FIRST DRAFT", 16, rx, r.Y+66, colDim, AlignL)
	}
	sectionHeader(dst, "REWARDS", rx, r.Y+250, 440, colCore)
	coreIcon(dst, rx+16, r.Y+292, 12)
	mono(dst, "+"+fmtNum(g.awarded)+" CORES", 24, rx+36, r.Y+292, colCore, AlignL)
	if pb := w.protoBonus(); pb > 0 {
		mono(dst, fmt.Sprintf("INCLUDES +%.0f%% PROTOCOL BONUS", pb*100), 16, rx, r.Y+318, colGold, AlignL)
	}
	y := r.Y + 340.0
	for i, m := range g.runMiles {
		if i >= 4 {
			break
		}
		mono(dst, "MILESTONE: "+strings.ToUpper(m.Name)+"  +"+fmtNum(m.Cores), 16, rx, y, colGood, AlignL)
		y += 18
	}
	if nm := nextMilestone(g.meta); nm != nil {
		mono(dst, "NEXT GOAL: "+strings.ToUpper(nm.Desc), 16, rx, r.Y+440, alpha(colDim, 0.9), AlignL)
	}
	mono(dst, "TIP: "+deathAdvice(w), 16, r.X+r.W/2, r.Y+r.H-96, alpha(colGold, 0.8), AlignC)
	a, b := resultsBtns()
	g.hbtn(dst, a, "RETRY  [ENTER]", 16, colGood, true, false)
	g.hbtn(dst, b, "COMMAND HUB", 16, colCore, true, false)
}

func fmtTime(s float64) string {
	m := int(s) / 60
	return fmt.Sprintf("%d:%02d", m, int(s)%60)
}

// deathAdvice gives a short, concrete pointer based on how the run ended.
func deathAdvice(w *World) string {
	switch {
	case w.killedBy == "BOMBER":
		return "BOMBERS DETONATE ON CONTACT - RANGE AND 'BOSS FIRST' TARGETING PICK THEM OFF"
	case w.killedBy == "GUNNER FIRE":
		return "GUNNERS SHOOT FROM RANGE - MORE RANGE OR ARMOR KEEPS THEM IN CHECK"
	case strings.Contains(w.killedBy, "JUGGERNAUT"):
		return "THE JUGGERNAUT CHARGES AFTER A WARNING LINE - SAVE OVERDRIVE FOR IT"
	case strings.Contains(w.killedBy, "WARDEN"):
		return "THE WARDEN'S BARRIER CUTS DAMAGE BY 80% - KEEP FIRING BETWEEN PHASES"
	case w.dmgBy[SrcTower] > w.dmgDealt*0.9:
		return "ALMOST ALL DAMAGE CAME FROM BOLTS - MODULES IN THE COMMAND HUB ADD AREA DAMAGE"
	case w.lv[UHealth] < w.lv[UDamage]/2:
		return "YOUR HULL FELL BEHIND YOUR DAMAGE - DEFENSE UPGRADES KEEP RUNS GOING"
	}
	return "SPEND CORES IN THE COMMAND HUB - EVERY RUN MAKES THE NEXT ONE STRONGER"
}

const VictoryWave = 50

func (g *Game) drawVictory(dst *ebiten.Image) {
	g.dim(dst)
	r := g.modal(dst, 820, 560, colGold, "TRANSMISSION")
	glitchText(dst, "THE BASTION ENDURES", 32, ScreenW/2, r.Y+70, g.t, color.RGBA{255, 235, 170, 255})
	lines := []string{
		"Fifty waves on the Apex tier. The swarm has nothing left to throw.",
		"One tower held the line - and every run before this one built it.",
		"",
		fmt.Sprintf("Runs: %d   Enemies destroyed: %s   Overclocks drafted: %d", g.meta.Runs+1, fmtNum(float64(g.meta.Kills)), g.meta.PerksTaken),
		"",
		"The waves continue for as long as you want to keep fighting.",
	}
	for i, l := range lines {
		drawTextOutlined(dst, l, 15, false, ScreenW/2, r.Y+126+float64(i)*24, colText, AlignC)
	}
	sectionHeader(dst, "CREDITS", r.X+60, r.Y+290, r.W-120, colGold)
	credits := []string{
		"DESIGN & CODE  //  Neon Bastion team, built with Go + Ebitengine",
		"PIXEL ART  //  sprites and arena floor by the project owner",
		"AUDIO  //  music and effects generated with ElevenLabs, boss track synthesized",
		"FONTS  //  Silkscreen and Pixelify Sans (SIL Open Font License)",
		"THANK YOU FOR PLAYING",
	}
	for i, c := range credits {
		mono(dst, c, 8, ScreenW/2, r.Y+322+float64(i)*24, map[bool]color.RGBA{true: colGold, false: colDim}[i == len(credits)-1], AlignC)
	}
	mono(dst, "[ CLICK TO KEEP FIGHTING ]", 16, ScreenW/2, r.Y+r.H-40, alpha(colGood, 0.6+0.4*math.Sin(g.t*4)), AlignC)
}

var enemyHint = map[EnemyKind]string{
	EGrunt:    "Walks in and rams the hull",
	ERunner:   "Fast and fragile",
	ETank:     "Slow and heavily armored",
	EGunner:   "Shoots at the hull from range",
	ESwarm:    "Weak, but comes in swarms",
	ESplitter: "Bursts into 3 mites when destroyed",
	EBomber:   "Explodes on contact - kill it early",
	EPhaser:   "Blinks toward the tower every few seconds",
}

var affixHint = []string{"", "+50% movement speed", "Repairs 4% of its hull per second", "Shield absorbs damage first", "Splits in two when destroyed"}

// drawEnemyTip explains whatever enemy is under the cursor.
func (g *Game) drawEnemyTip(dst *ebiten.Image) {
	w := g.w
	if g.mx > ArenaW || g.my < ArenaY || g.ov != OvNone || w.drafting {
		return
	}
	var e *Enemy
	for _, o := range w.enemies {
		if !o.Dead && o.Pos.Dist(Vec{g.mx, g.my}) < o.Size+8 {
			e = o
			break
		}
	}
	if e == nil {
		return
	}
	title := strings.ToUpper(enemyName(e))
	lines := []string{}
	if e.Boss {
		lines = append(lines, bossTip[e.BossType])
	} else {
		if !e.Elite {
			lines = append(lines, enemyHint[e.Kind]) // elites skip the flavour line: a shorter panel
		}
	}
	if e.Elite {
		lines = append(lines, "ELITE: "+affixHint[e.Affix]+" - pays 4x cash")
	}
	hull := fmt.Sprintf("Hull %s / %s", fmtNum(math.Max(0, e.HP)), fmtNum(e.MaxHP))
	if e.MaxShield > 0 {
		// hull and shield share one line: a shorter panel covers less of the lane
		hull += fmt.Sprintf("   Shield %s / %s", fmtNum(math.Max(0, e.Shield)), fmtNum(e.MaxShield))
	}
	lines = append(lines, hull)
	tw := monoW(title, 16)
	for _, l := range lines {
		tw = math.Max(tw, textW(l, 16, false))
	}
	x, y := snap2(g.mx+16), snap2(g.my+12)
	if g.mx < TowerPos.X || x+tw+28 > ArenaW {
		x = g.mx - tw - 44 // open away from the tower so the fight around it stays visible
	}
	if x < 4 {
		x = g.mx + 16
	}
	h := 34 + float64(len(lines))*18
	if y+h > ScreenH-140 { // never drop onto the bottom HUD band
		y = g.my - h - 12
	}
	// keep the panel off the hovered unit: try the four corners around it
	ext := e.Size * 2.6
	if s := sprEnemy[e.Kind]; s != nil {
		ext = math.Max(ext, float64(s.w)+30) // sprite half-width plus the badge outside it
	}
	box := R{e.Pos.X - ext - 8, e.Pos.Y - ext - 8, 2*ext + 16, 2*ext + 16} // includes elite arcs and badge
	pw := tw + 28
	tower := R{TowerPos.X - TowerR - 24, TowerPos.Y - TowerR - 24, 2 * (TowerR + 24), 2 * (TowerR + 24)}
	hit := func(b R, x, y float64) bool { return x < b.X+b.W && x+pw > b.X && y < b.Y+b.H && y+h > b.Y }
	overlaps := func(x, y float64) bool {
		if hit(box, x, y) || hit(tower, x, y) {
			return true
		}
		for _, o := range w.enemies {
			if or := spriteRadius(o) + 4; !o.Dead && o != e && hit(R{o.Pos.X - or, o.Pos.Y - or, 2 * or, 2 * or}, x, y) {
				return true
			}
		}
		return false
	}
	if overlaps(x, y) {
		cands := [][2]float64{{box.X + box.W + 6, box.Y}, {box.X + box.W + 6, box.Y - h + box.H}, {box.X - pw - 6, box.Y}, {box.X, box.Y - h - 6}, {box.X, box.Y + box.H + 6},
			{box.X - pw - 6, box.Y - h + box.H}, {box.X - pw/2, box.Y - h - 6}, {box.X + box.W - pw, box.Y - h - 6},
			{box.X + box.W + 6, box.Y + box.H/2 - h/2}, {box.X - pw - 6, box.Y + box.H/2 - h/2}, {box.X + box.W/2 - pw/2, box.Y + box.H + 6}}
		// then farther slots stepping away from the unit, so a crowd never ends up under the panel
		for _, d := range []float64{40, 80, 120} {
			cands = append(cands, [2]float64{box.X + box.W + 6 + d, box.Y}, [2]float64{box.X - pw - 6 - d, box.Y},
				[2]float64{box.X, box.Y - h - 6 - d}, [2]float64{box.X, box.Y + box.H + 6 + d})
		}
		// score every slot by how much unit area it would cover and take the lowest:
		// a crowd never ends up under the panel while open floor is available
		cands = append(cands, [2]float64{8, ArenaY + 8}, [2]float64{ArenaW - pw - 8, ArenaY + 8},
			[2]float64{8, ScreenH - h - 8}, [2]float64{ArenaW - pw - 8, ScreenH - h - 8})
		// plus a grid of slots around the unit, so open floor nearby is always found
		for gy := box.Y - h - 200; gy <= box.Y+box.H+200; gy += 24 {
			for gx := box.X - pw - 200; gx <= box.X+box.W+200; gx += 32 {
				cands = append(cands, [2]float64{gx, gy})
			}
		}
		cover := func(px, py float64) float64 {
			a := 0.0
			for _, k := range w.caches {
				ox := math.Min(px+pw, k.Pos.X+cacheR+12) - math.Max(px, k.Pos.X-cacheR-12)
				oy := math.Min(py+h, k.Pos.Y+cacheR+24) - math.Max(py, k.Pos.Y-cacheR-24)
				if ox > 0 && oy > 0 {
					a += ox * oy
				}
			}
			for _, o := range w.enemies {
				if o.Dead || o == e {
					continue
				}
				or := spriteRadius(o) + 4
				ox := math.Min(px+pw, o.Pos.X+or) - math.Max(px, o.Pos.X-or)
				oy := math.Min(py+h, o.Pos.Y+or) - math.Max(py, o.Pos.Y-or)
				if ox > 0 && oy > 0 {
					a += ox * oy
				}
			}
			return a
		}
		best := math.Inf(1)
		for k, c := range cands {
			if c[0] < 4 || c[0]+pw > ArenaW-4 || c[1] < ArenaY+4 || c[1]+h > ScreenH-4 || hit(box, c[0], c[1]) || hit(tower, c[0], c[1]) {
				continue
			}
			dd := math.Hypot(c[0]+pw/2-e.Pos.X, c[1]+h/2-e.Pos.Y)
			sc := 20*cover(c[0], c[1]) + 2*dd + float64(k) // covering any unit costs far more than walking a bit further
			if dd > pw/2+260 {
				sc += 1e7 // far slots only when nothing near fits at all: a long leader reads as a tracer
			}
			if sc < best {
				best, x, y = sc, c[0], c[1]
			}
		}
	}

	c := colDim // neutral frame: unit colours (often violet) stay for the units themselves
	x, y = snap2(x), snap2(y) // panel origin on the 2px grid
	out := dst
	covering := false
	for _, o := range w.enemies {
		if o.Dead || o == e {
			continue
		}
		// only a real overlap (a quarter of a small unit) turns the panel see-through
		or := tightHalf(o)
		ox := math.Min(x+pw, o.Pos.X+or) - math.Max(x, o.Pos.X-or)
		oy := math.Min(y+h, o.Pos.Y+or) - math.Max(y, o.Pos.Y-or)
		if ox > 6 && oy > 6 && ox*oy > 100 {
			covering = true // no clear slot: the panel turns see-through rather than hide a unit
		}
	}
	if covering {
		if tipBuf == nil {
			tipBuf = ebiten.NewImage(ScreenW, ScreenH)
		}
		tipBuf.Clear()
		out = tipBuf
	}
	// a stepped leader from the panel's nearest edge to the hovered unit, so it is clear
	// which unit the panel describes
	{
		px := math.Max(x, math.Min(e.Pos.X, x+tw+28))
		py := math.Max(y, math.Min(e.Pos.Y, y+h))
		dv := Vec{e.Pos.X - px, e.Pos.Y - py}
		if l := dv.Len(); l > tightHalf(e)+10 {
			end := Vec{px, py}.Add(dv.Mul((l - tightHalf(e) - 6) / l))
			// fixed 1-on 1-off art-pixel rhythm along the major axis: even dots
			d := end.Sub(Vec{px, py})
			steps := int(math.Max(math.Abs(d.X), math.Abs(d.Y)) / 4)
			for k := 0; k <= steps; k++ {
				q := Vec{px, py}.Add(d.Mul(float64(k) / math.Max(1, float64(steps))))
				over := false
				for _, o := range w.enemies {
					if o != e && !o.Dead && math.Abs(o.Pos.X-q.X) < tightHalf(o)+4 && math.Abs(o.Pos.Y-q.Y) < tightHalf(o)+4 {
						over = true // leave a gap over other units: the leader never seems to point at them
						break
					}
				}
				if !over {
					rect(dst, snap2(q.X), snap2(q.Y), 2, 2, colDim) // on even pixels; slate, not white (white is the reticle's)
				}
			}
		}
	}
	g.tipR = R{x, y, tw + 28, h}
	holoPanel(out, x, y, tw+28, h, 8, color.RGBA{8, 12, 30, 255}, c) // opaque when clear: no ghosts behind it
	mono(out, title, 16, x+14, y+14, colText, AlignL)
	for k, l := range lines {
		drawTextOutlined(out, l, 16, false, x+14, y+34+float64(k)*18, color.RGBA{0xb8, 0xc0, 0xd8, 255}, AlignL) // light body text
	}
	if covering {
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(0.85) // mostly opaque: text stays readable over a brief overlap
		dst.DrawImage(tipBuf, op)
	}
}

var tipBuf *ebiten.Image

var bossTip = []string{
	"Summons mites every few seconds",
	"Stops, flashes a lane, then charges the hull",
	"Raises a barrier that cuts damage by 80%",
}

func (g *Game) drawFrames(dst *ebiten.Image) {
	w := g.w
	hov := -1
	for i := 0; i < NumFrame; i++ {
		b := frameBtn(i)
		fd := frameDefs[i]
		act := w.frameID == i
		fill := color.RGBA{10, 14, 30, 230}
		if act {
			fill = scaleC(fd.Col, 0.35)
		} else if b.In(g.mx, g.my) {
			fill = lerpC(fill, fd.Col, 0.2)
		}
		pts := chamferPts(b.X, b.Y, b.W, b.H, 5)
		fillPoly(dst, pts, fill)
		ec := alpha(fd.Col, 0.45)
		if act {
			ec = fd.Col
		}
		strokePoly(dst, pts, 1.5, ec, true)
		mono(dst, fd.Short, 8, b.X+b.W/2, b.Y+b.H/2, map[bool]color.RGBA{true: colText, false: colDim}[act], AlignC)
		if b.In(g.mx, g.my) {
			hov = i
		}
	}
	if w.frameT > 0 {
		b := frameBtn(0)
		f := 1 - w.frameT/frameSwapTime
		rect(dst, b.X, b.Y-6, (frameBtn(NumFrame-1).X+46-b.X)*f, 3, w.frame().Col)
		mono(dst, "RECONFIGURING", 8, b.X, b.Y-14, alpha(w.frame().Col, 0.9), AlignL)
	} else {
		mono(dst, "FRAME ["+keyName(g.key("frame"))+"]", 8, frameBtn(0).X, frameBtn(0).Y-10, alpha(colDim, 0.8), AlignL)
	}
	mono(dst, "DPS "+fmtNum(w.DPS()), 8, frameBtn(NumFrame-1).X+46, frameBtn(0).Y-10, alpha(colAccent, 0.9), AlignR)
	if hov >= 0 {
		fd := frameDefs[hov]
		tw := math.Max(monoW(fd.Name+" FRAME", 16), textW(fd.Desc, 14, false)) + 28
		x, y := frameBtn(0).X, frameBtn(0).Y-78
		holoPanel(dst, x, y, tw, 52, 8, color.RGBA{8, 12, 30, 245}, fd.Col)
		mono(dst, fd.Name+" FRAME", 16, x+14, y+15, colText, AlignL)
		drawTextOutlined(dst, fd.Desc, 14, false, x+14, y+36, colDim, AlignL)
	}
}

// drawStrikeWorld draws the strike telegraph and aiming reticle on the arena grid.
func (g *Game) drawStrikeWorld(dst *ebiten.Image) {
	w := g.w
	ready := w.StrikeReady()
	// telegraph of an incoming strike
	charging := false
	for _, e := range w.enemies {
		if e.Boss && e.Tele > 0 {
			charging = true
		}
	}
	if w.strikeT > 0 {
		p := w.strikePos
		k := w.strikeT / 0.6
		// incoming strike: a dotted impact edge, a shrinking inner ring and a centre cross
		n := 36 // dots around the impact edge
		mc := color.RGBA{0xb0, 0x7c, 0xff, 255} // clear violet: apart from the mites' magenta and from white marks
		_ = charging // a lethal telegraph stays at full brightness, even during a boss charge
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			rect(dst, snap2(p.X+math.Cos(a)*strikeR)-1, snap2(p.Y+math.Sin(a)*strikeR)-1, 2, 2, mc)
		}
		// shrinking inner ring as 2-art-px dots on the grid (an anti-aliased circle was finer than the art)
		ir := strikeR * (0.3 + 0.7*k)
		ni := int(2 * math.Pi * ir / 6)
		for i := 0; i < ni; i++ {
			a := float64(i) / float64(ni) * 2 * math.Pi
			rect(dst, snap2(p.X+math.Cos(a)*ir)-2, snap2(p.Y+math.Sin(a)*ir)-2, 4, 4, mc)
		}
		rect(dst, snap2(p.X)-8, snap2(p.Y)-1, 16, 2, colWhite)
		rect(dst, snap2(p.X)-1, snap2(p.Y)-8, 2, 16, colWhite)
		if k < 0.5 { // the beam only drops in the last moment
			rect(dst, snap2(p.X)-2, snap2(p.Y-160), 4, 160, colMag) // solid 2-art-px beam on the grid
		}
	}
	// aiming reticle at the cursor
	if ready && g.mx < ArenaW && g.my > ArenaY && g.ov == OvNone && !g.paused && !g.hoverEnemy() {
		x, y := snap(g.mx), snap(g.my)
		// a violet crosshair: four ticks pointing in from the strike radius plus a centre dot.
		// L-corners belong to the target reticle only, diamonds to elites.
		pm := color.RGBA{0xff, 0xa8, 0xf4, 255} // pale magenta-white: phaser cores keep violet
		dk := color.RGBA{0x0b, 0x0a, 0x16, 255}
		d := snap2(float64(strikeR) * 0.6)
		x, y = snap2(x), snap2(y)
		for pass := 0; pass < 2; pass++ { // dark outline first, then 2-art-px violet strokes
			c, o := dk, 2.0
			if pass == 1 {
				c, o = pm, 0
			}
			rect(dst, x-d-o, y-2-o, 16+2*o, 4+2*o, c)
			rect(dst, x+d-16-o, y-2-o, 16+2*o, 4+2*o, c)
			rect(dst, x-2-o, y-d-o, 4+2*o, 16+2*o, c)
			rect(dst, x-2-o, y+d-16-o, 4+2*o, 16+2*o, c)
			rect(dst, x-2-o, y-2-o, 4+2*o, 4+2*o, c)
		}
	}
}

// arena HUD zones: widgets fade when a unit passes underneath so nothing is hidden
var hudZones = []R{
	{0, ScreenH - 100, 220, 100},            // frame buttons and module dials
	{ArenaW/2 - 176, ScreenH - 56, 352, 56}, // overdrive and strike gauges
	{0, ArenaY, 330, 80},                    // overclock chips
	{150, ScreenH - 136, 540, 44},           // tutorial tip bar
	{340, ArenaY + 24, 460, 62},             // milestone toast
	{ArenaW - 470, ArenaY, 470, 26},         // next-goal line
}

func (g *Game) drawArenaHUD(screen *ebiten.Image) {
	if g.hud == nil {
		g.hud = ebiten.NewImage(ScreenW, ScreenH)
	}
	g.hud.Clear()
	g.drawModuleHUD(g.hud)
	g.drawODButton(g.hud)
	g.drawFrames(g.hud)
	g.drawStrike(g.hud)
	bossBanner := g.w.waveFlash > 0 && g.w.isBossWave(g.w.wave)
	if !bossBanner {
		g.drawPerkChips(g.hud)
	}
	g.drawGoal(g.hud)
	if !g.hoverEnemy() && !bossBanner {
		g.drawTip(g.hud)
	}
	if g.scene == SceneGame {
		g.drawMilestoneBanner(g.hud)
	}
	a := float32(1)
	for _, e := range g.w.enemies {
		if e.Dead {
			continue
		}
		for _, z := range hudZones {
			if (R{z.X - e.Size - 12, z.Y - e.Size - 12, z.W + 2*e.Size + 24, z.H + 2*e.Size + 24}).In(e.Pos.X, e.Pos.Y) && (!z.In(g.mx, g.my) || g.hoverEnemy()) {
				a = 0 // hidden outright: faint ghosts read as dirt on the floor
			}
		}
	}
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(a)
	screen.DrawImage(g.hud, op)
}
