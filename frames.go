package main

import (
	"image/color"
	"math"
)

// Frames are stances the single tower can reconfigure between mid-run.
// Each trades one strength for another, so reading the field and switching
// at the right moment is a skill.

const (
	FrBalanced = iota
	FrSiege
	FrRapid
	FrBulwark
	NumFrame
)

type FrameDef struct {
	Name  string
	Short string
	Desc  string
	Dmg   float64
	Rate  float64
	Range float64
	Armor float64 // added damage reduction
	Thorn float64 // extra thorns (x tower damage)
	Regen float64
	Col   color.RGBA
}

var frameDefs = []FrameDef{
	{"BALANCED", "BAL", "No modifiers", 1, 1, 1, 0, 0, 1, color.RGBA{90, 230, 255, 255}},
	{"SIEGE", "SGE", "x1.7 damage, x0.6 fire rate, +25% range", 1.7, 0.6, 1.25, 0, 0, 1, color.RGBA{255, 120, 80, 255}},
	{"RAPID", "RPD", "x0.55 damage, x1.8 fire rate, -15% range", 0.55, 1.8, 0.85, 0, 0, 1, color.RGBA{255, 230, 90, 255}},
	{"BULWARK", "BLW", "+25% armor, x2 regen, +3x thorns, x0.75 fire rate, -20% range", 1, 0.75, 0.8, 0.25, 3, 2, color.RGBA{90, 255, 170, 255}},
}

const frameSwapTime = 1.5

func (w *World) frame() FrameDef { return frameDefs[w.frameID] }

// SetFrame starts reconfiguring the tower into frame f.
func (w *World) SetFrame(f int) bool {
	if f < 0 || f >= NumFrame || f == w.frameID || w.frameT > 0 || w.over || w.drafting {
		return false
	}
	w.frameID = f
	w.frameT = frameSwapTime
	w.frameSwaps++
	w.meta.FrameSwaps++
	if w.perk("p_adapt") > 0 {
		w.adaptT = 4
	}
	c := frameDefs[f].Col
	w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.4, Max: 0.4, Size: 90, Col: c, Ring: true})
	w.addText(TowerPos.Add(Vec{0, -64}), frameDefs[f].Name+" FRAME", c, false)
	w.sfx(SfxUpgrade)
	return true
}

// frameMul returns the live multipliers (reconfiguring halves fire rate briefly).
func (w *World) frameRate() float64 {
	r := w.frame().Rate
	if w.frameT > 0 {
		r *= 0.5
	}
	return r
}

func (w *World) updateFrame() {
	if w.frameT > 0 {
		w.frameT = math.Max(0, w.frameT-dt)
	}
	if w.adaptT > 0 {
		w.adaptT -= dt
	}
}
