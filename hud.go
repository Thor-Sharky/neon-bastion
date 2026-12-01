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

func monoFace(size float64) *text.GoTextFace {
	k := int(size * 10)
	if f, ok := monoFaces[k]; ok {
		return f
	}
	f := &text.GoTextFace{Source: fontMono, Size: size}
	monoFaces[k] = f
	return f
}

// mono text, vertically centered at y, with soft outline
func mono(dst *ebiten.Image, s string, size, x, y float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	f := monoFace(size)
	for _, o := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		op.GeoM.Reset()
		op.GeoM.Translate(x+o[0], y+o[1])
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(color.RGBA{0, 0, 0, 180})
		text.Draw(dst, s, f, op)
	}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func monoW(s string, size float64) float64 {
	w, _ := text.Measure(s, monoFace(size), 0)
	return w
}

// chamfered rectangle: top-left and bottom-right corners cut
func chamferPts(x, y, w, h, c float64) []Vec {
	return []Vec{{x + c, y}, {x + w, y}, {x + w, y + h - c}, {x + w - c, y + h}, {x, y + h}, {x, y + c}}
}

// holo panel: filled body, thin border, corner brackets
func holoPanel(dst *ebiten.Image, x, y, w, h, c float64, fill, edge color.RGBA) {
	pts := chamferPts(x, y, w, h, c)
	fillPoly(dst, pts, fill)
	strokePoly(dst, pts, 1, alpha(edge, 0.45), true)
	brackets(dst, x, y, w, h, c, edge)
}

func brackets(dst *ebiten.Image, x, y, w, h, c float64, edge color.RGBA) {
	l := math.Min(16, math.Min(w, h)*0.3)
	// top-right
	line(dst, Vec{x + w - l, y}, Vec{x + w, y}, 2, edge)
	line(dst, Vec{x + w, y}, Vec{x + w, y + l}, 2, edge)
	// bottom-left
	line(dst, Vec{x, y + h - l}, Vec{x, y + h}, 2, edge)
	line(dst, Vec{x, y + h}, Vec{x + l, y + h}, 2, edge)
	// chamfer accents
	line(dst, Vec{x, y + c}, Vec{x + c, y}, 2, edge)
	line(dst, Vec{x + w - c, y + h}, Vec{x + w, y + h - c}, 2, edge)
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
