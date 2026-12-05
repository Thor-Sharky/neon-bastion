package main

import (
	"bytes"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// AA toggles anti-aliasing; disabled for dense world rendering to keep draw calls batched.
var AA = false

// xf is the world transform. While the arena is drawn it maps world coordinates
// onto the half-resolution pixel buffer, snapping everything to whole pixels so
// shapes, particles and sprites all share one pixel grid.
type xform struct {
	on     bool
	ox, oy float64 // added before scaling
	s      float64 // world -> art pixels
	k      float64 // art pixel -> output pixels (1 in the buffer, 2 on screen)
	px, py float64 // output offset
}

var xf xform

// worldXF draws into the half-resolution arena buffer.
func worldXF() xform { return xform{on: true, ox: -ArenaX, oy: -ArenaY, s: 0.5, k: 1} }

// screenXF draws arena-space overlays straight onto the screen on the same 2px grid.
func screenXF(shx, shy float64) xform {
	return xform{on: true, ox: -ArenaX, oy: -ArenaY, s: 0.5, k: 2, px: ArenaX + shx, py: ArenaY + shy}
}

// tp maps a point; snapped to art-pixel centres for crisp strokes.
func tp(x, y float64) (float32, float32) {
	if !xf.on {
		return float32(x), float32(y)
	}
	return float32((math.Floor((x+xf.ox)*xf.s)+0.5)*xf.k + xf.px), float32((math.Floor((y+xf.oy)*xf.s)+0.5)*xf.k + xf.py)
}

// tl maps a length (radius, width), at least `min` art pixels.
func tl(v float64, min float64) float32 {
	if !xf.on {
		return float32(v)
	}
	return float32(math.Max(min, math.Round(v*xf.s)) * xf.k)
}

var (
	whiteImg = ebiten.NewImage(3, 3)
	whiteSub *ebiten.Image

	fontReg  *text.GoTextFaceSource
	fontBold *text.GoTextFaceSource
	faces    = map[string]*text.GoTextFace{}
)

func init() {
	whiteImg.Fill(color.White)
	whiteSub = whiteImg.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	var err error
	fontReg, err = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err)
	}
	fontBold, err = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		panic(err)
	}
}

// silkSize snaps a requested size onto Silkscreen's 8px design grid.
func silkSize(size float64) float64 {
	switch {
	case size >= 44:
		return 48
	case size >= 30:
		return 32
	case size >= 20:
		return 32 // 4x, not 24: an 8px pixel font at 24 drew 3px pixels off the 2px grid
	case size >= 11:
		return 16
	}
	return 8
}

// tinySize snaps body text onto Tiny5's 8px design grid at even multiples, so its
// pixels are exactly 2x2 screen pixels like the world art (4x4 for big text).
func tinySize(size float64) float64 {
	if size >= 26 {
		return 32
	}
	return 16
}

func face(size float64, bold bool) *text.GoTextFace {
	if bold {
		return cachedFace(srcSilk, silkSize(size))
	}
	return cachedFace(srcTiny, tinySize(size))
}

// premultiplied color with alpha
func alpha(c color.RGBA, a float64) color.RGBA {
	if a < 0 {
		a = 0
	} else if a > 1 {
		a = 1
	}
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(float64(c.A) * a)}
}

func scaleC(c color.RGBA, s float64) color.RGBA {
	f := func(v uint8) uint8 { return uint8(math.Min(255, float64(v)*s)) }
	return color.RGBA{f(c.R), f(c.G), f(c.B), c.A}
}

func lerpC(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

func drawPath(dst *ebiten.Image, p *vector.Path, c color.Color, stroke float32) {
	var vs []ebiten.Vertex
	var is []uint16
	if stroke > 0 {
		vs, is = p.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{Width: stroke, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound})
	} else {
		vs, is = p.AppendVerticesAndIndicesForFilling(nil, nil)
	}
	r, g, b, a := c.RGBA()
	for i := range vs {
		vs[i].SrcX, vs[i].SrcY = 1.5, 1.5
		vs[i].ColorR = float32(r) / 0xffff
		vs[i].ColorG = float32(g) / 0xffff
		vs[i].ColorB = float32(b) / 0xffff
		vs[i].ColorA = float32(a) / 0xffff
	}
	op := &ebiten.DrawTrianglesOptions{AntiAlias: AA, ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}
	if stroke <= 0 {
		op.FillRule = ebiten.FillRuleNonZero
	}
	dst.DrawTriangles(vs, is, whiteImg, op)
}

func polyPath(pts []Vec, closed bool) *vector.Path {
	p := &vector.Path{}
	for i, v := range pts {
		x, y := tp(v.X, v.Y)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	if closed {
		p.Close()
	}
	return p
}

func regPoly(cx, cy, r, rot float64, sides int) []Vec {
	pts := make([]Vec, sides)
	for i := range pts {
		a := rot + float64(i)/float64(sides)*math.Pi*2
		pts[i] = Vec{cx + math.Cos(a)*r, cy + math.Sin(a)*r}
	}
	return pts
}

func fillPoly(dst *ebiten.Image, pts []Vec, c color.Color) { drawPath(dst, polyPath(pts, true), c, 0) }
func strokePoly(dst *ebiten.Image, pts []Vec, w float32, c color.Color, closed bool) {
	drawPath(dst, polyPath(pts, closed), c, tl(float64(w), 1))
}

func circle(dst *ebiten.Image, x, y, r float64, c color.Color) {
	X, Y := tp(x, y)
	vector.DrawFilledCircle(dst, X, Y, tl(r, 0.5), c, AA)
}
func ringC(dst *ebiten.Image, x, y, r, w float64, c color.Color) {
	X, Y := tp(x, y)
	vector.StrokeCircle(dst, X, Y, tl(r, 1), tl(w, 1), c, AA)
}
func line(dst *ebiten.Image, a, b Vec, w float64, c color.Color) {
	ax, ay := tp(a.X, a.Y)
	bx, by := tp(b.X, b.Y)
	vector.StrokeLine(dst, ax, ay, bx, by, tl(w, 1), c, AA)
}
func rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	if xf.on {
		X := math.Floor((x+xf.ox)*xf.s)*xf.k + xf.px
		Y := math.Floor((y+xf.oy)*xf.s)*xf.k + xf.py
		vector.DrawFilledRect(dst, float32(X), float32(Y), tl(w, 1), tl(h, 1), c, false)
		return
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

func rrPath(x, y, w, h, r float64) *vector.Path {
	X, Y, W, H, R := float32(x), float32(y), float32(w), float32(h), float32(r)
	p := &vector.Path{}
	p.MoveTo(X+R, Y)
	p.LineTo(X+W-R, Y)
	p.ArcTo(X+W, Y, X+W, Y+R, R)
	p.LineTo(X+W, Y+H-R)
	p.ArcTo(X+W, Y+H, X+W-R, Y+H, R)
	p.LineTo(X+R, Y+H)
	p.ArcTo(X, Y+H, X, Y+H-R, R)
	p.LineTo(X, Y+R)
	p.ArcTo(X, Y, X+R, Y, R)
	p.Close()
	return p
}

func rrect(dst *ebiten.Image, x, y, w, h, r float64, fill color.Color) {
	drawPath(dst, rrPath(x, y, w, h, r), fill, 0)
}
func rrectStroke(dst *ebiten.Image, x, y, w, h, r, sw float64, c color.Color) {
	drawPath(dst, rrPath(x, y, w, h, r), c, float32(sw))
}

const (
	AlignL = text.AlignStart
	AlignC = text.AlignCenter
	AlignR = text.AlignEnd
)

func drawText(dst *ebiten.Image, s string, size float64, bold bool, x, y float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	op.LineSpacing = size * 1.3
	text.Draw(dst, s, face(size, bold), op)
}

// text with dark outline, vertically centered at y
func drawTextOutlined(dst *ebiten.Image, s string, size float64, bold bool, x, y float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	f := face(size, bold)
	for _, o := range [][2]float64{{-1.5, 0}, {1.5, 0}, {0, -1.5}, {0, 1.5}} {
		op.GeoM.Reset()
		op.GeoM.Translate(math.Round(x+o[0]), math.Round(y+o[1]))
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(color.RGBA{0, 0, 0, 200})
		text.Draw(dst, s, f, op)
	}
	op.GeoM.Reset()
	op.GeoM.Translate(math.Round(x), math.Round(y))
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func textW(s string, size float64, bold bool) float64 {
	w, _ := text.Measure(s, face(size, bold), 0)
	return w
}

// icons
func coinIcon(dst *ebiten.Image, x, y, r float64) {
	circle(dst, x, y, r, color.RGBA{255, 200, 40, 255})
	circle(dst, x, y, r*0.65, color.RGBA{200, 140, 20, 255})
	circle(dst, x-r*0.2, y-r*0.2, r*0.25, color.RGBA{255, 240, 160, 255})
}

func heartIcon(dst *ebiten.Image, x, y, r float64) {
	c := color.RGBA{255, 70, 100, 255}
	circle(dst, x-r*0.45, y-r*0.2, r*0.55, c)
	circle(dst, x+r*0.45, y-r*0.2, r*0.55, c)
	fillPoly(dst, []Vec{{x - r, y - 0.05*r}, {x + r, y - 0.05*r}, {x, y + r}}, c)
}

func coreIcon(dst *ebiten.Image, x, y, r float64) {
	fillPoly(dst, regPoly(x, y, r, math.Pi/6, 6), color.RGBA{30, 120, 160, 255})
	strokePoly(dst, regPoly(x, y, r, math.Pi/6, 6), 2, color.RGBA{90, 230, 255, 255}, true)
	circle(dst, x, y, r*0.35, color.RGBA{200, 250, 255, 255})
}

func waveIcon(dst *ebiten.Image, x, y, r float64) {
	fillPoly(dst, []Vec{{x - r, y - r*0.8}, {x + r, y}, {x - r, y + r*0.8}}, color.RGBA{255, 90, 110, 255})
}

func lockIcon(dst *ebiten.Image, x, y, r float64, c color.RGBA) {
	ringC(dst, x, y-r*0.5, r*0.55, 2, c)
	rrect(dst, x-r*0.8, y-r*0.3, r*1.6, r*1.2, 2, c)
}

// ---------- Bloom ----------

type Bloom struct {
	half, quarter, eighth *ebiten.Image
}

func NewBloom() *Bloom { return NewBloomSize(ScreenW, ScreenH) }

func NewBloomSize(w, h int) *Bloom {
	return &Bloom{
		half:    ebiten.NewImage(w/2, h/2),
		quarter: ebiten.NewImage(w/4, h/4),
		eighth:  ebiten.NewImage(w/8, h/8),
	}
}

func (b *Bloom) Apply(src, dst *ebiten.Image, strength float32) {
	down := func(from, to *ebiten.Image) {
		to.Clear()
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(0.5, 0.5)
		to.DrawImage(from, op)
	}
	down(src, b.half)
	down(b.half, b.quarter)
	down(b.quarter, b.eighth)
	up := func(img *ebiten.Image, s float64, a float32) {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
		op.GeoM.Scale(s, s)
		op.ColorScale.ScaleAlpha(a)
		dst.DrawImage(img, op)
	}
	up(b.half, 2, 0.35*strength)
	up(b.quarter, 4, 0.55*strength)
	up(b.eighth, 8, 0.7*strength)
}
