package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Controller support: the left stick (or d-pad) drives a virtual cursor that works
// on every screen, A clicks, and face buttons map to the main actions.

type Pad struct {
	id     ebiten.GamepadID
	on     bool
	cursor Vec
	used   bool // a pad was the most recent input device
	raw    Vec  // last real mouse position
}

var padIDs []ebiten.GamepadID

func (g *Game) updatePad() (click bool) {
	padIDs = ebiten.AppendGamepadIDs(padIDs[:0])
	p := &g.pad
	if raw := (Vec{g.mx, g.my}); raw != p.raw {
		p.raw = raw
		p.used = false // the real mouse moved: it takes over again
	}
	p.on = false
	for _, id := range padIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			p.id, p.on = id, true
			break
		}
	}
	if !p.on {
		p.used = false
		return false
	}
	ax := ebiten.StandardGamepadAxisValue(p.id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	ay := ebiten.StandardGamepadAxisValue(p.id, ebiten.StandardGamepadAxisLeftStickVertical)
	btn := func(b ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(p.id, b) }
	if btn(ebiten.StandardGamepadButtonLeftLeft) {
		ax = -1
	}
	if btn(ebiten.StandardGamepadButtonLeftRight) {
		ax = 1
	}
	if btn(ebiten.StandardGamepadButtonLeftTop) {
		ay = -1
	}
	if btn(ebiten.StandardGamepadButtonLeftBottom) {
		ay = 1
	}
	if math.Hypot(ax, ay) > 0.18 {
		if !p.used {
			p.cursor = Vec{g.mx, g.my}
		}
		p.used = true
		sp := 9.0
		if btn(ebiten.StandardGamepadButtonFrontBottomRight) { // hold RT for precision
			sp = 3.5
		}
		p.cursor.X = math.Max(0, math.Min(ScreenW-1, p.cursor.X+ax*math.Abs(ax)*sp*1.6))
		p.cursor.Y = math.Max(0, math.Min(ScreenH-1, p.cursor.Y+ay*math.Abs(ay)*sp*1.6))
	}
	jp := func(b ebiten.StandardGamepadButton) bool {
		return inpututil.IsStandardGamepadButtonJustPressed(p.id, b)
	}
	if jp(ebiten.StandardGamepadButtonRightBottom) {
		p.used = true
		click = true
	}
	if p.used {
		g.mx, g.my = p.cursor.X, p.cursor.Y
		g.down = btn(ebiten.StandardGamepadButtonRightBottom)
	}
	if g.scene == SceneGame && g.w != nil && g.ov == OvNone && !g.settings {
		w := g.w
		switch {
		case jp(ebiten.StandardGamepadButtonRightRight): // B
			w.ActivateOD()
		case jp(ebiten.StandardGamepadButtonRightLeft): // X
			w.SetFrame((w.frameID + 1) % NumFrame)
		case jp(ebiten.StandardGamepadButtonRightTop): // Y
			if w.drafting {
				w.reroll()
			} else {
				g.tryStrike()
			}
		case jp(ebiten.StandardGamepadButtonFrontTopLeft):
			g.tab = (g.tab + 2) % 3
		case jp(ebiten.StandardGamepadButtonFrontTopRight):
			g.tab = (g.tab + 1) % 3
		}
	}
	if jp(ebiten.StandardGamepadButtonCenterRight) { // Start
		g.padMenu = true
	}
	return click
}

// drawPadCursor draws the virtual cursor when a controller is driving it.
func (g *Game) drawPadCursor(dst *ebiten.Image) {
	if !g.pad.used {
		return
	}
	x, y := snap(g.mx), snap(g.my)
	fillPoly(dst, []Vec{{x, y}, {x + 14, y + 10}, {x + 6, y + 11}, {x + 3, y + 18}}, colWhite)
	strokePoly(dst, []Vec{{x, y}, {x + 14, y + 10}, {x + 6, y + 11}, {x + 3, y + 18}}, 1.5, colBG, true)
}
