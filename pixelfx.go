package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pixel pipeline: the arena is drawn into half-resolution buffers and upscaled
// exactly 2x with nearest sampling, so every sprite, particle and shape shares
// one pixel grid. Translucent effects are turned into ordered-dither patterns and
// the bloom is computed at low resolution, then posterized into hard bands.

const (
	LoW = int(ArenaW / 2)
	LoH = int(ArenaH / 2)
)

// ditherSrc converts smooth alpha into a 4x4 Bayer pattern of opaque pixels.
const ditherSrc = `//kage:unit pixels
package main

var Palette [64]vec4
var Count int

func snapPal(rgb vec3) vec3 {
	best := Palette[0].rgb
	bd := 100.0
	for i := 0; i < 64; i++ {
		if i >= Count {
			break
		}
		d3 := rgb - Palette[i].rgb
		d := 0.3*d3.r*d3.r + 0.59*d3.g*d3.g + 0.11*d3.b*d3.b
		if d < bd {
			bd = d
			best = Palette[i].rgb
		}
	}
	return best
}

func bayer2(a vec2) float {
	a = floor(a)
	return fract(a.x/2 + a.y*a.y*0.75)
}

func bayer4(a vec2) float {
	return bayer2(0.5*a)*0.25 + bayer2(a)
}

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	if c.a < 0.02 {
		return vec4(0)
	}
	if c.a > 0.92 {
		return vec4(snapPal(c.rgb/c.a), 1)
	}
	if c.a >= 0.55 {
		return vec4(snapPal(c.rgb/c.a), 1)
	}
	if c.a < 0.22 {
		return vec4(0)
	}
	// one classic 50% checkerboard band instead of a speckled gradient
	p := floor(src)
	if mod(p.x+p.y, 2) > 0.5 {
		return vec4(0)
	}
	return vec4(snapPal(c.rgb/c.a), 1)
}
`

// posterSrc quantizes additive glow into a few hard steps with a dithered edge.
const posterSrc = `//kage:unit pixels
package main

func bayer2(a vec2) float {
	a = floor(a)
	return fract(a.x/2 + a.y*a.y*0.75)
}

func bayer4(a vec2) float {
	return bayer2(0.5*a)*0.25 + bayer2(a)
}

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	l := max(c.r, max(c.g, c.b))
	if l < 0.1 {
		return vec4(0)
	}
	// three hard bands; only the band edge gets a light ordered dither
	t := (bayer4(floor(src)) - 0.5) * 0.12
	band := clamp(floor((l+t)*3.0+0.35)/3.0, 0, 1)
	if band <= 0 {
		return vec4(0)
	}
	q := c.rgb / l * band
	return vec4(q, band)
}
`

// paletteSrc snaps every pixel of the sprite layer to the master palette.
const paletteSrc = `//kage:unit pixels
package main

var Palette [64]vec4
var Count int

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	if c.a < 0.01 {
		return vec4(0)
	}
	rgb := c.rgb / c.a
	best := Palette[0].rgb
	bd := 100.0
	for i := 0; i < 64; i++ {
		if i >= Count {
			break
		}
		d3 := rgb - Palette[i].rgb
		d := 0.3*d3.r*d3.r + 0.59*d3.g*d3.g + 0.11*d3.b*d3.b
		if d < bd {
			bd = d
			best = Palette[i].rgb
		}
	}
	return vec4(best, 1) * c.a
}
`

var ditherShader, posterShader, paletteShader *ebiten.Shader
var paletteUniform []float32

func init() {
	var err error
	if ditherShader, err = ebiten.NewShader([]byte(ditherSrc)); err != nil {
		panic(err)
	}
	if posterShader, err = ebiten.NewShader([]byte(posterSrc)); err != nil {
		panic(err)
	}
	if paletteShader, err = ebiten.NewShader([]byte(paletteSrc)); err != nil {
		panic(err)
	}
	paletteUniform = make([]float32, 64*4)
	for i, c := range masterPalette {
		if i >= 64 {
			break
		}
		paletteUniform[i*4] = float32(c.R) / 255
		paletteUniform[i*4+1] = float32(c.G) / 255
		paletteUniform[i*4+2] = float32(c.B) / 255
		paletteUniform[i*4+3] = 1
	}
}

type PixelBuffers struct {
	lo, fx, glow *ebiten.Image
	bloom        *Bloom
}

func newPixelBuffers() *PixelBuffers {
	return &PixelBuffers{
		lo:    ebiten.NewImage(LoW, LoH),
		fx:    ebiten.NewImage(LoW, LoH),
		glow:  ebiten.NewImage(LoW, LoH),
		bloom: NewBloomSize(LoW, LoH),
	}
}

// upscale draws a low-res buffer onto the screen at exactly 2x.
func upscale(screen, src *ebiten.Image, shader *ebiten.Shader, ox, oy float64, blend ebiten.Blend) {
	if shader == nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest, Blend: blend}
		op.GeoM.Scale(2, 2)
		op.GeoM.Translate(ox, oy)
		screen.DrawImage(src, op)
		return
	}
	op := &ebiten.DrawRectShaderOptions{Blend: blend}
	op.Images[0] = src
	if shader == paletteShader || shader == ditherShader {
		op.Uniforms = map[string]any{"Palette": paletteUniform, "Count": len(masterPalette)}
	}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(ox, oy)
	b := src.Bounds()
	screen.DrawRectShader(b.Dx(), b.Dy(), shader, op)
}

// snapShake turns a screen-space shake offset into whole art pixels.
func snapShake(v float64) float64 { return math.Round(v/2) * 2 }

func snap2(v float64) float64 { return math.Floor(v/2) * 2 }
