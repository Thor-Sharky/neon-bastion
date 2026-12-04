package main

import (
	"bytes"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomonobold"
)

var fontMono *text.GoTextFaceSource
var monoFaces = map[int]*text.GoTextFace{}

func init() {
	var err error
	fontMono, err = text.NewGoTextFaceSource(bytes.NewReader(gomonobold.TTF))
	if err != nil {
		panic(err)
	}
}

// largeText swaps the smallest pixel labels for a taller, more legible face.
var largeText bool

func monoFace(size float64) *text.GoTextFace {
	if largeText && silkSize(size) == 8 {
		return cachedFace(srcPixBold, 13)
	}
	return cachedFace(srcSilk, silkSize(size))
}

// mono text, vertically centered at y, with soft outline
func mono(dst *ebiten.Image, s string, size, x, y float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	f := monoFace(size)
	for _, o := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		op.GeoM.Reset()
		op.GeoM.Translate(math.Round(x+o[0]), math.Round(y+o[1]))
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(color.RGBA{0, 0, 0, 180})
		text.Draw(dst, s, f, op)
	}
	op.GeoM.Reset()
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func monoW(s string, size float64) float64 {
	w, _ := text.Measure(s, monoFace(size), 0)
	return w
}

// pixel-art panel outline: top-left and bottom-right corners cut as 4px stairs
const pxStep = 4.0

func snap(v float64) float64 { return math.Round(v) }

func chamferPts(x, y, w, h, c float64) []Vec {
	x, y, w, h = snap(x), snap(y), snap(w), snap(h)
	n := int(c / pxStep)
	if n < 1 {
		n = 1
	}
	c = float64(n) * pxStep
	s := pxStep
	pts := []Vec{{x, y + c}}
	for i := 0; i < n; i++ {
		pts = append(pts, Vec{x + float64(i)*s, y + c - float64(i+1)*s}, Vec{x + float64(i+1)*s, y + c - float64(i+1)*s})
	}
	pts = append(pts, Vec{x + w, y}, Vec{x + w, y + h - c})
	for i := 0; i < n; i++ {
		pts = append(pts, Vec{x + w - float64(i)*s, y + h - c + float64(i+1)*s}, Vec{x + w - float64(i+1)*s, y + h - c + float64(i+1)*s})
	}
	pts = append(pts, Vec{x, y + h})
	return pts
}

// holo panel, pixel style: flat fill, 2px border, bevel highlight and shadow rows, corner studs
func holoPanel(dst *ebiten.Image, x, y, w, h, c float64, fill, edge color.RGBA) {
	x, y, w, h = snap(x), snap(y), snap(w), snap(h)
	pts := chamferPts(x, y, w, h, c)
	fillPoly(dst, pts, fill)
	cc := math.Max(pxStep, float64(int(c/pxStep))*pxStep)
	// bevel: light row under the top edge, dark row above the bottom edge
	rect(dst, x+cc, y+2, w-cc-2, 2, alpha(colWhite, 0.07))
	rect(dst, x+2, y+h-4, w-cc-2, 2, color.RGBA{0, 0, 0, 90})
	strokePoly(dst, pts, 2, alpha(edge, 0.7), true)
	brackets(dst, x, y, w, h, c, edge)
}

func brackets(dst *ebiten.Image, x, y, w, h, c float64, edge color.RGBA) {
	x, y, w, h = snap(x), snap(y), snap(w), snap(h)
	l := math.Min(12, math.Min(w, h)*0.3)
	l = float64(int(l/pxStep)) * pxStep
	// solid pixel corner studs
	rect(dst, x+w-l, y-1, l, 3, edge)
	rect(dst, x+w-2, y-1, 3, l, edge)
	rect(dst, x-1, y+h-l, 3, l, edge)
	rect(dst, x-1, y+h-2, l, 3, edge)
}

// diagonal hazard / hatch strip
func hatch(dst *ebiten.Image, x, y, w, h, gap float64, c color.RGBA) {
	for i := -h; i < w; i += gap {
		x0 := math.Max(x, x+i)
		x1 := math.Min(x+w, x+i+h)
		if x1 <= x0 {
			continue
		}
		// parallelogram slice clipped to rect
		a := Vec{x0, y + h - (x0 - (x + i))}
		b := Vec{x1, y + h - (x1 - (x + i))}
		line(dst, a, b, gap*0.35, c)
	}
}

// section header: "// TITLE" with hatch tail
func sectionHeader(dst *ebiten.Image, s string, x, y, w float64, c color.RGBA) {
	mono(dst, "// "+s, 12, x, y, c, AlignL)
	tw := monoW("// "+s, 12) + 8
	if w-tw > 10 {
		hatch(dst, x+tw, y-4, w-tw, 8, 6, alpha(c, 0.35))
	}
}

// circular cooldown dial
func dial(dst *ebiten.Image, cx, cy, r, frac float64, c color.RGBA, ready bool, t float64) {
	circle(dst, cx, cy, r, color.RGBA{10, 14, 30, 255})
	ringC(dst, cx, cy, r, 1.5, alpha(c, 0.3))
	if frac > 0 {
		n := int(48 * frac)
		pts := []Vec{}
		for i := 0; i <= n; i++ {
			a := -math.Pi/2 + float64(i)/48*math.Pi*2
			pts = append(pts, Vec{cx + math.Cos(a)*(r-3), cy + math.Sin(a)*(r-3)})
		}
		if len(pts) > 1 {
			strokePoly(dst, pts, 4, c, false)
		}
	}
	// tick marks
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * math.Pi * 2
		d := Vec{math.Cos(a), math.Sin(a)}
		line(dst, Vec{cx, cy}.Add(d.Mul(r+3)), Vec{cx, cy}.Add(d.Mul(r+6)), 1, alpha(c, 0.4))
	}
	if ready {
		ringC(dst, cx, cy, r+9+2*math.Sin(t*5), 1.5, alpha(c, 0.5+0.3*math.Sin(t*5)))
	}
}

// segmented bar (filled segments out of n)
func segBar(dst *ebiten.Image, x, y, w, h float64, n int, frac float64, on, off color.RGBA) {
	gap := 2.0
	sw := (w - gap*float64(n-1)) / float64(n)
	filled := frac * float64(n)
	for i := 0; i < n; i++ {
		sx := x + float64(i)*(sw+gap)
		pts := []Vec{{sx + 2, y}, {sx + sw, y}, {sx + sw - 2, y + h}, {sx, y + h}}
		c := off
		if float64(i) < filled {
			c = on
			if float64(i+1) > filled {
				c = lerpC(off, on, filled-float64(i))
			}
		}
		fillPoly(dst, pts, c)
	}
}

// hex hit test (pointy-top)
func inHex(px, py, cx, cy, r float64) bool {
	return inPoly(px, py, regPoly(cx, cy, r, -math.Pi/2, 6))
}

type Overlays struct {
	scan, vig *ebiten.Image
}

func makeOverlays() *Overlays {
	o := &Overlays{scan: ebiten.NewImage(ScreenW, ScreenH), vig: ebiten.NewImage(ScreenW, ScreenH)}
	for y := 0; y < ScreenH; y += 3 {
		rect(o.scan, 0, float64(y), ScreenW, 1, color.RGBA{0, 0, 0, 34})
	}
	for i := 0; i < 30; i++ {
		f := float64(i) / 30
		w := 60 * (1 - f)
		a := 0.035
		c := alpha(color.RGBA{0, 0, 0, 255}, a)
		rect(o.vig, 0, 0, w, ScreenH, c)
		rect(o.vig, ScreenW-w, 0, w, ScreenH, c)
		rect(o.vig, 0, 0, ScreenW, w*0.6, c)
		rect(o.vig, 0, ScreenH-w*0.6, ScreenW, w*0.6, c)
	}
	return o
}

func (o *Overlays) Draw(dst *ebiten.Image, t float64) {
	dst.DrawImage(o.vig, nil)
	dst.DrawImage(o.scan, nil)
	// slow sweeping scan band
	y := math.Mod(t*90, ScreenH+200) - 100
	for i := 0; i < 10; i++ {
		rect(dst, 0, y+float64(i)*4, ScreenW, 4, alpha(color.RGBA{60, 160, 255, 255}, 0.006*float64(6-abs(i-5))))
	}
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// icon glyphs for top-right buttons
func iconSpeaker(dst *ebiten.Image, cx, cy float64, c color.RGBA, on bool) {
	fillPoly(dst, []Vec{{cx - 9, cy - 4}, {cx - 5, cy - 4}, {cx, cy - 9}, {cx, cy + 9}, {cx - 5, cy + 4}, {cx - 9, cy + 4}}, c)
	if on {
		for i := 1; i <= 2; i++ {
			r := float64(i) * 5
			pts := []Vec{}
			for a := -0.8; a <= 0.81; a += 0.2 {
				pts = append(pts, Vec{cx + 1 + math.Cos(a)*r, cy + math.Sin(a)*r})
			}
			strokePoly(dst, pts, 1.8, c, false)
		}
	} else {
		line(dst, Vec{cx + 3, cy - 5}, Vec{cx + 11, cy + 5}, 2, colBad)
		line(dst, Vec{cx + 11, cy - 5}, Vec{cx + 3, cy + 5}, 2, colBad)
	}
}

func iconNote(dst *ebiten.Image, cx, cy float64, c color.RGBA, on bool) {
	circle(dst, cx-5, cy+6, 3.5, c)
	circle(dst, cx+5, cy+4, 3.5, c)
	line(dst, Vec{cx - 2, cy + 6}, Vec{cx - 2, cy - 8}, 2, c)
	line(dst, Vec{cx + 8, cy + 4}, Vec{cx + 8, cy - 10}, 2, c)
	line(dst, Vec{cx - 2, cy - 8}, Vec{cx + 8, cy - 10}, 3, c)
	if !on {
		line(dst, Vec{cx - 10, cy + 10}, Vec{cx + 10, cy - 10}, 2, colBad)
	}
}

func iconMenu(dst *ebiten.Image, cx, cy float64, c color.RGBA) {
	for i := -1; i <= 1; i++ {
		line(dst, Vec{cx - 9, cy + float64(i)*6}, Vec{cx + 9, cy + float64(i)*6}, 2.5, c)
	}
}

// glitchy title text (for SIGNAL LOST etc.)
func glitchText(dst *ebiten.Image, s string, size, x, y, t float64, c color.RGBA) {
	j := math.Sin(t*37) * 3
	if math.Sin(t*5.3) > 0.85 {
		j *= 4
	}
	drawTextOutlined(dst, s, size, true, x-j-2, y, alpha(color.RGBA{255, 40, 80, 255}, 0.7), AlignC)
	drawTextOutlined(dst, s, size, true, x+j+2, y, alpha(color.RGBA{40, 220, 255, 255}, 0.7), AlignC)
	drawTextOutlined(dst, s, size, true, x, y, c, AlignC)
}
