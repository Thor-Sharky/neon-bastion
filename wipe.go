package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Wiping save data: reached from Settings, confirmed by holding a button so it
// can't happen by accident. Audio, display and control settings are kept.

const wipeHoldTime = 1.5

func wipeBtn() R        { return R{setX + setW - 240, setY + setH - 66, 200, 44} }
func wipeConfirmBtn() R { return R{ScreenW/2 - 230, ScreenH/2 + 50, 220, 50} }
func wipeCancelBtn() R  { return R{ScreenW/2 + 10, ScreenH/2 + 50, 220, 50} }

func (g *Game) updateWipe() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.click && wipeCancelBtn().In(g.mx, g.my) {
		g.wipeOpen, g.wipeHold = false, 0
		g.sfx(SfxClick)
		return
	}
	if g.down && wipeConfirmBtn().In(g.mx, g.my) {
		g.wipeHold += 1.0 / 60
		if g.wipeHold >= wipeHoldTime {
			g.wipeData()
		}
	} else {
		g.wipeHold = 0
	}
}

// wipeData resets all progress to a fresh profile, keeping the player's settings.
func (g *Game) wipeData() {
	set := g.meta.Set
	m := newMeta()
	m.Set = set
	g.meta = m
	m.Save()
	g.w = nil
	g.wipeOpen, g.wipeHold = false, 0
	g.settings = false
	g.setPage = 0
	g.ov = OvNone
	g.paused = false
	g.scene = SceneTitle
	g.mileQueue, g.runMiles = nil, nil
	g.labGain = 0
	g.toast("All progress wiped")
	g.sfx(SfxBoom)
}

func (g *Game) drawWipe(dst *ebiten.Image) {
	rect(dst, 0, 0, ScreenW, ScreenH, color.RGBA{10, 0, 4, 200})
	r := R{ScreenW/2 - 300, ScreenH/2 - 150, 600, 290}
	holoPanel(dst, r.X, r.Y, r.W, r.H, 20, color.RGBA{24, 6, 12, 250}, colBad)
	mono(dst, "WIPE ALL PROGRESS?", 24, ScreenW/2, r.Y+44, colBad, AlignC)
	lines := []string{
		"Cores, workshop, modules, tiers, milestones, records",
		"and any run in progress will be permanently deleted.",
		"Your audio, display and control settings are kept.",
	}
	for i, l := range lines {
		drawTextOutlined(dst, l, 15, false, ScreenW/2, r.Y+92+float64(i)*24, colText, AlignC)
	}
	mono(dst, "THIS CANNOT BE UNDONE", 8, ScreenW/2, r.Y+176, alpha(colBad, 0.6+0.4*math.Sin(g.t*5)), AlignC)
	cb := wipeConfirmBtn()
	g.hbtn(dst, cb, "", 16, colBad, true, false)
	if g.wipeHold > 0 {
		f := math.Min(1, g.wipeHold/wipeHoldTime)
		fillPoly(dst, chamferPts(cb.X+3, cb.Y+3, math.Max(10, (cb.W-6)*f), cb.H-6, 6), alpha(colBad, 0.55))
	}
	mono(dst, "HOLD TO WIPE", 16, cb.X+cb.W/2, cb.Y+cb.H/2, colText, AlignC)
	g.hbtn(dst, wipeCancelBtn(), "CANCEL", 16, colGood, true, false)
}
