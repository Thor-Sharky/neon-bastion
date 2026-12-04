package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func hubBackBtn() R     { return R{24, 18, 100, 36} }
func hubTabBtn(i int) R { return R{24 + float64(i)*176, 72, 170, 40} }
func wsCard(i int) R    { return R{24 + float64(i%5)*248, 126 + float64(i/5)*93, 240, 86} }
func modCard(i int) R   { return R{24 + float64(i%4)*310, 152 + float64(i/4)*218, 300, 210} }
func equipBtn(i int) R  { r := modCard(i); return R{r.X + 12, r.Y + r.H - 30, 92, 22} }
func tierCard(i int) R  { return R{24 + float64(i)*206, 136, 196, 232} }
func protoBtn(i int) R  { return R{24 + float64(i%3)*412, 412 + float64(i/3)*82, 404, 74} }
func battleBtn() R      { return R{ScreenW - 324, 600, 300, 90} }
func hubSetBtn() R      { return R{ScreenW - 324 - 58, 600, 50, 90} }

func modCost(d ModDef, lvl int) float64 {
	if lvl == 0 {
		return d.Unlock
	}
	return geoCost(d.UpBase, d.UpGrow, lvl-1)
}

func (g *Game) updateHub() {
	jp := inpututil.IsKeyJustPressed
	if jp(ebiten.KeyEscape) || g.click && hubBackBtn().In(g.mx, g.my) {
		g.sfx(SfxClick)
		g.scene = SceneTitle
		g.labGain = 0
		return
	}
	if jp(ebiten.KeyEnter) || g.click && battleBtn().In(g.mx, g.my) {
		g.labGain = 0
		g.startRun(g.meta.Run != nil)
		return
	}
	if !g.click {
		return
	}
	if dailyBtn().In(g.mx, g.my) {
		if m := g.meta; m.Run != nil {
			g.toast("Finish your current run first")
			g.sfx(SfxError)
			return
		}
		g.labGain = 0
		g.startDaily()
		return
	}
	if hubSetBtn().In(g.mx, g.my) {
		g.settings = true
		g.sfx(SfxClick)
		return
	}
	for i := 0; i < 4; i++ {
		if hubTabBtn(i).In(g.mx, g.my) {
			g.hubTab = i
			g.sfx(SfxClick)
			return
		}
	}
	m := g.meta
	switch g.hubTab {
	case 0:
		for i, d := range wsDefs {
			r := wsCard(i)
			if !r.In(g.mx, g.my) {
				continue
			}
			l := m.W(d.ID)
			if d.Max > 0 && l >= d.Max {
				g.sfx(SfxError)
				return
			}
			c := geoCost(d.Base, d.Growth, l)
			if m.Cores < c {
				g.toast("Not enough cores")
				g.sfx(SfxError)
				return
			}
			m.Cores -= c
			m.Ws[d.ID]++
			m.Save()
			g.sfx(SfxUpgrade)
			g.celebrate(Vec{g.mx, g.my}, colCore)
			g.awardMilestones()
			return
		}
	case 1:
		for i, d := range modDefs {
			r := modCard(i)
			if !r.In(g.mx, g.my) {
				continue
			}
			l := m.Mod(d.ID)
			if l > 0 && equipBtn(i).In(g.mx, g.my) {
				if m.Run != nil {
					g.toast("Loadout is locked during a run")
					g.sfx(SfxError)
				} else if m.ToggleEquip(d.ID) {
					m.Save()
					g.sfx(SfxClick)
				} else {
					g.toast("All module slots are full - unequip one first")
					g.sfx(SfxError)
				}
				return
			}
			if l >= d.Max {
				g.sfx(SfxError)
				return
			}
			c := modCost(d, l)
			if m.Cores < c {
				g.toast("Not enough cores")
				g.sfx(SfxError)
				return
			}
			m.Cores -= c
			m.Mods[d.ID]++
			if l == 0 && m.Run == nil && len(m.Equipped()) < m.ModSlots() {
				m.ToggleEquip(d.ID)
			}
			m.Save()
			g.sfx(SfxUpgrade)
			g.celebrate(Vec{g.mx, g.my}, d.Col)
			g.awardMilestones()
			return
		}
	case 2:
		for i := range tierDefs {
			if tierCard(i).In(g.mx, g.my) {
				if m.Run != nil {
					g.toast("Finish your current run first")
					g.sfx(SfxError)
				} else if m.TierUnlocked(i) {
					m.Tier = i
					g.sfx(SfxClick)
				} else {
					g.toast("Reach wave " + itoa(TierUnlockWave) + " on the previous tier")
					g.sfx(SfxError)
				}
				return
			}
		}
		for i := range protoDefs {
			if protoBtn(i).In(g.mx, g.my) {
				if m.Run != nil {
					g.toast("Finish your current run first")
					g.sfx(SfxError)
					return
				}
				m.Proto[i] = !m.Proto[i]
				m.Save()
				g.sfx(SfxClick)
				return
			}
		}
	}
}

func (m *Meta) protoBonus() float64 {
	b := 0.0
	for i, on := range m.Proto {
		if on {
			b += protoDefs[i].Bonus
		}
	}
	return b
}
