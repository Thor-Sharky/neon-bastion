package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	setX = ScreenW/2 - 400.0
	setY = ScreenH/2 - 300.0
	setW = 800.0
	setH = 600.0
)

func sliderR(i int) R { return R{setX + 240, setY + 108 + float64(i)*44, 400, 24} }
func resArrows() (R, R) {
	return R{setX + 240, setY + 268, 40, 36}, R{setX + 600, setY + 268, 40, 36}
}

type toggleOpt struct {
	label string
	get   func(s *Settings) *bool
}

var toggles = []toggleOpt{
	{"Fullscreen  [F11]", func(s *Settings) *bool { return &s.Fullscreen }},
	{"VSync", func(s *Settings) *bool { return &s.VSync }},
	{"Glow / Bloom", func(s *Settings) *bool { return &s.Glow }},
	{"Scanlines", func(s *Settings) *bool { return &s.Scan }},
	{"Screen Shake", func(s *Settings) *bool { return &s.Shake }},
	{"Damage Numbers", func(s *Settings) *bool { return &s.DmgNums }},
	{"Show FPS", func(s *Settings) *bool { return &s.ShowFPS }},
	{"Reduce Flashing", func(s *Settings) *bool { return &s.NoFlash }},
	{"Large Text", func(s *Settings) *bool { return &s.LargeText }},
	{"Colour-blind Palette", func(s *Settings) *bool { return &s.CBPalette }},
}

func toggleR(i int) R {
	col := i % 2
	row := i / 2
	return R{setX + 40 + float64(col)*370, setY + 344 + float64(row)*37, 350, 32}
}
func setCloseBtn() R { return R{setX + setW/2 - 110, setY + setH - 66, 220, 44} }

func (g *Game) updateSettings() {
	if g.wipeOpen {
		g.updateWipe()
		return
	}
	if g.setPage == 1 {
		g.updateControls()
		return
	}
	s := &g.meta.Set
	if g.click && wipeBtn().In(g.mx, g.my) {
		g.wipeOpen, g.wipeHold = true, 0
		g.sfx(SfxError)
		return
	}
	if g.click && ctrlBtn().In(g.mx, g.my) {
		g.setPage = 1
		g.sfx(SfxClick)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.click && setCloseBtn().In(g.mx, g.my) {
		g.settings = false
		g.meta.Save()
		g.sfx(SfxClick)
		return
	}
	vals := []*float64{&s.Master, &s.Music, &s.Sfx}
	if g.click {
		for i := range vals {
			r := sliderR(i)
			if (R{r.X - 8, r.Y - 8, r.W + 16, r.H + 16}).In(g.mx, g.my) {
				g.drag = i
			}
		}
	}
	if g.drag >= 0 && g.down {
		r := sliderR(g.drag)
		*vals[g.drag] = math.Max(0, math.Min(1, (g.mx-r.X)/r.W))
		g.snd.SetVolumes(s.Master, s.Music, s.Sfx)
	}
	if !g.down && g.drag == -1 && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		g.sfx(SfxClick)
	}
	if !g.click {
		return
	}
	l, r := resArrows()
	if l.In(g.mx, g.my) || r.In(g.mx, g.my) {
		d := 1
		if l.In(g.mx, g.my) {
			d = len(resolutions) - 1
		}
		s.Res = (s.Res + d) % len(resolutions)
		s.Fullscreen = false
		g.applySettings(true)
		g.sfx(SfxClick)
		return
	}
	for i, t := range toggles {
		if toggleR(i).In(g.mx, g.my) {
			p := t.get(s)
			*p = !*p
			g.applySettings(i == 0)
			g.sfx(SfxClick)
			return
		}
	}
}

func (g *Game) drawSettings(dst *ebiten.Image) {
	g.dim(dst)
	s := &g.meta.Set
	holoPanel(dst, setX, setY, setW, setH, 24, color.RGBA{8, 12, 30, 250}, colAccent)
	tw := monoW("SYSTEM CONFIG", 11)
	fillPoly(dst, []Vec{{setX + 30, setY}, {setX + 50 + tw, setY}, {setX + 42 + tw, setY + 18}, {setX + 22, setY + 18}}, colAccent)
	mono(dst, "SYSTEM CONFIG", 11, setX+36, setY+9, color.RGBA{6, 8, 20, 255}, AlignL)
	if g.setPage == 1 {
		g.drawControls(dst)
		return
	}
	mono(dst, "SETTINGS", 28, setX+setW/2, setY+48, colText, AlignC)

	sectionHeader(dst, "AUDIO", setX+40, setY+86, setW-80, colAccent)
	names := []string{"MASTER", "MUSIC", "EFFECTS"}
	vals := []float64{s.Master, s.Music, s.Sfx}
	for i, v := range vals {
		r := sliderR(i)
		mono(dst, names[i], 13, setX+60, r.Y+r.H/2, colText, AlignL)
		segBar(dst, r.X, r.Y+4, r.W, r.H-8, 25, v, colAccent, color.RGBA{24, 32, 60, 255})
		kx := r.X + r.W*v
		pts := regPoly(kx, r.Y+r.H/2, 11, -math.Pi/2, 6)
		fillPoly(dst, pts, color.RGBA{12, 18, 40, 255})
		strokePoly(dst, pts, 2, colWhite, true)
		mono(dst, fmt.Sprintf("%3d%%", int(math.Round(v*100))), 13, r.X+r.W+60, r.Y+r.H/2, colAccent, AlignR)
	}

	sectionHeader(dst, "DISPLAY", setX+40, setY+244, setW-80, colAccent)
	l, rr := resArrows()
	mono(dst, "RESOLUTION", 13, setX+60, l.Y+l.H/2, colText, AlignL)
	g.hbtn(dst, l, "<", 16, colAccent, true, false)
	g.hbtn(dst, rr, ">", 16, colAccent, true, false)
	res := resolutions[s.Res]
	label := fmt.Sprintf("%d x %d", res[0], res[1])
	if s.Fullscreen {
		label = "FULLSCREEN"
	}
	fillPoly(dst, chamferPts(l.X+48, l.Y, rr.X-l.X-56, 36, 8), holoFill2)
	mono(dst, label, 16, (l.X+rr.X+rr.W)/2, l.Y+18, colText, AlignC)

	sectionHeader(dst, "OPTIONS", setX+40, setY+324, setW-80, colAccent)
	for i, t := range toggles {
		r := toggleR(i)
		on := *t.get(s)
		hover := r.In(g.mx, g.my)
		fill := holoFill2
		if hover {
			fill = lerpC(holoFill2, colAccent, 0.15)
		}
		fillPoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 8), fill)
		strokePoly(dst, chamferPts(r.X, r.Y, r.W, r.H, 8), 1, alpha(colAccent, 0.4), true)
		mono(dst, t.label, 13, r.X+16, r.Y+r.H/2, colText, AlignL)
		// switch
		sx := r.X + r.W - 60
		sy := r.Y + r.H/2
		fillPoly(dst, chamferPts(sx, sy-9, 46, 18, 5), color.RGBA{24, 32, 60, 255})
		if on {
			fillPoly(dst, chamferPts(sx+24, sy-7, 20, 14, 4), colGood)
		} else {
			fillPoly(dst, chamferPts(sx+2, sy-7, 20, 14, 4), colDim)
		}
	}
	g.hbtn(dst, setCloseBtn(), "SAVE / CLOSE", 16, colGood, true, false)
	g.hbtn(dst, ctrlBtn(), "CONTROLS", 16, colAccent, true, false)
	g.hbtn(dst, wipeBtn(), "WIPE SAVE DATA", 16, colBad, true, false)
	if g.wipeOpen {
		g.drawWipe(dst)
	}
}
