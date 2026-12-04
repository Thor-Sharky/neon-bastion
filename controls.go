package main

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Rebindable controls. Esc (menu) and F11 (fullscreen) stay fixed.

type ActionDef struct {
	ID    string
	Label string
	Def   ebiten.Key
}

var actionDefs = []ActionDef{
	{"od", "OVERDRIVE", ebiten.KeyE},
	{"strike", "ORBITAL STRIKE (AT CURSOR)", ebiten.KeyS},
	{"reroll", "REROLL DRAFT", ebiten.KeyR},
	{"pause", "PAUSE", ebiten.KeySpace},
	{"speed", "GAME SPEED", ebiten.KeyF},
	{"target", "TARGETING MODE", ebiten.KeyT},
	{"buy", "BUY AMOUNT", ebiten.KeyQ},
	{"tab1", "TAB 1 / CARD 1", ebiten.Key1},
	{"tab2", "TAB 2 / CARD 2", ebiten.Key2},
	{"tab3", "TAB 3 / CARD 3", ebiten.Key3},
	{"card4", "CARD 4", ebiten.Key4},
}

func (g *Game) key(id string) ebiten.Key {
	if k, ok := g.meta.Set.Keys[id]; ok {
		return ebiten.Key(k)
	}
	for _, a := range actionDefs {
		if a.ID == id {
			return a.Def
		}
	}
	return ebiten.KeyF24
}

func (g *Game) pressed(id string) bool { return inpututil.IsKeyJustPressed(g.key(id)) }

func keyName(k ebiten.Key) string {
	s := strings.ToUpper(k.String())
	s = strings.TrimPrefix(s, "DIGIT")
	return s
}

func ctrlRow(i int) R { return R{setX + 60, setY + 96 + float64(i)*36, setW - 120, 30} }
func ctrlBtn() R      { return R{setX + 40, setY + setH - 66, 200, 44} }
func ctrlResetBtn() R { return R{setX + setW - 240, setY + setH - 66, 200, 44} }

func (g *Game) updateControls() {
	if g.rebind != "" {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.rebind = ""
			return
		}
		for _, k := range inpututil.AppendJustPressedKeys(nil) {
			if k == ebiten.KeyF11 {
				continue
			}
			if g.meta.Set.Keys == nil {
				g.meta.Set.Keys = map[string]int{}
			}
			// swap with any action already using this key
			for _, a := range actionDefs {
				if a.ID != g.rebind && g.key(a.ID) == k {
					g.meta.Set.Keys[a.ID] = int(g.key(g.rebind))
				}
			}
			g.meta.Set.Keys[g.rebind] = int(k)
			g.rebind = ""
			g.sfx(SfxClick)
			return
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.click && ctrlBtn().In(g.mx, g.my) {
		g.setPage = 0
		g.sfx(SfxClick)
		return
	}
	if !g.click {
		return
	}
	if ctrlResetBtn().In(g.mx, g.my) {
		g.meta.Set.Keys = nil
		g.sfx(SfxClick)
		return
	}
	if setCloseBtn().In(g.mx, g.my) {
		g.setPage = 0
		g.settings = false
		g.meta.Save()
		g.sfx(SfxClick)
		return
	}
	for i, a := range actionDefs {
		if ctrlRow(i).In(g.mx, g.my) {
			g.rebind = a.ID
			g.sfx(SfxClick)
			return
		}
	}
}

func (g *Game) drawControls(dst *ebiten.Image) {
	mono(dst, "CONTROLS", 28, setX+setW/2, setY+48, colText, AlignC)
	sectionHeader(dst, "CLICK AN ACTION, THEN PRESS A KEY", setX+40, setY+76, setW-80, colAccent)
	for i, a := range actionDefs {
		r := ctrlRow(i)
		hover := r.In(g.mx, g.my)
		fill := holoFill2
		if g.rebind == a.ID {
			fill = scaleC(colGold, 0.3)
		} else if hover {
			fill = lerpC(holoFill2, colAccent, 0.15)
		}
		fillPoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 6), fill)
		strokePoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 6), 1, alpha(colAccent, 0.4), true)
		mono(dst, a.Label, 16, r.X+16, r.Y+r.H/2, colText, AlignL)
		kn := keyName(g.key(a.ID))
		kc := colGood
		if g.rebind == a.ID {
			kn, kc = "PRESS A KEY...", colGold
		}
		mono(dst, kn, 16, r.X+r.W-16, r.Y+r.H/2, kc, AlignR)
	}
	mono(dst, "ESC MENU AND F11 FULLSCREEN ARE FIXED. LEFT-CLICK IN THE ARENA ALSO FIRES THE STRIKE.", 8, setX+setW/2, setY+setH-84, colDim, AlignC)
	g.hbtn(dst, ctrlBtn(), "< BACK", 16, colAccent, true, false)
	g.hbtn(dst, setCloseBtn(), "SAVE & CLOSE", 16, colGood, true, false)
	g.hbtn(dst, ctrlResetBtn(), "RESET KEYS", 16, colBad, true, false)
	_ = color.RGBA{}
}
