package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	_ "image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

// Pixel-art sprites, drawn at native resolution on an exact grid by
// tools/pixelart.py with one shared palette. One sprite pixel is one pixel of the
// half-resolution arena buffer. Rotations are precomputed with RotSprite so turning
// sprites keep clean pixel clusters instead of resampling blur.
//
//go:embed assets/sprites/*.png
var spriteFS embed.FS

// Sprite is a native-resolution image with its animation frames, emissive masks
// and RotSprite rotations.
type Sprite struct {
	frames, emis []*ebiten.Image   // animation frames and their emissive masks
	rots, rotsE  [][]*ebiten.Image // per frame: rotSteps angles
	w, h         int
	img          *ebiten.Image // frame 0
}

const rotSteps = 32

var (
	sprEnemy                                                          = map[EnemyKind]*Sprite{}
	sprBoss                                                           = map[int]*Sprite{}
	sprBase, sprTurret, sprCore, sprCoin, sprPlate, sprBolt, sprCache *Sprite
	sprFloor                                                          *ebiten.Image
	glowTex                                                           *ebiten.Image
	sprBoom                                                           [2][6]*ebiten.Image
)

func decodePNG(name string) *image.RGBA {
	b, err := spriteFS.ReadFile("assets/sprites/" + name + ".png")
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := image.NewRGBA(img.Bounds())
	for y := r.Rect.Min.Y; y < r.Rect.Max.Y; y++ {
		for x := r.Rect.Min.X; x < r.Rect.Max.X; x++ {
			r.Set(x, y, img.At(x, y))
		}
	}
	return r
}

// scale2x doubles an image with the Scale2x rule (keeps hard pixel edges).
func scale2x(src *image.RGBA) *image.RGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w*2, h*2))
	at := func(x, y int) color.RGBA {
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x >= w {
			x = w - 1
		}
		if y >= h {
			y = h - 1
		}
		return src.RGBAAt(x, y)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			B, D, E, F, H := at(x, y-1), at(x-1, y), at(x, y), at(x+1, y), at(x, y+1)
			e0, e1, e2, e3 := E, E, E, E
			if B != H && D != F {
				if D == B {
					e0 = D
				}
				if B == F {
					e1 = F
				}
				if D == H {
					e2 = D
				}
				if H == F {
					e3 = F
				}
			}
			dst.SetRGBA(2*x, 2*y, e0)
			dst.SetRGBA(2*x+1, 2*y, e1)
			dst.SetRGBA(2*x, 2*y+1, e2)
			dst.SetRGBA(2*x+1, 2*y+1, e3)
		}
	}
	return dst
}

// rotSprite precomputes rotSteps rotations of a pixel image (RotSprite-style:
// upscale 8x with Scale2x, rotate with nearest sampling, shrink back to 1x).
func rotSprite(src *image.RGBA) []*ebiten.Image {
	big := scale2x(scale2x(scale2x(src)))
	w, h := src.Rect.Dx(), src.Rect.Dy()
	S := int(math.Ceil(math.Hypot(float64(w), float64(h)))) + 2
	if S%2 != w%2 {
		S++
	}
	out := make([]*ebiten.Image, rotSteps)
	for k := 0; k < rotSteps; k++ {
		a := float64(k) / rotSteps * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		dst := image.NewRGBA(image.Rect(0, 0, S, S))
		for y := 0; y < S; y++ {
			for x := 0; x < S; x++ {
				// centre of output pixel, rotated back into source space
				dx := float64(x) + 0.5 - float64(S)/2
				dy := float64(y) + 0.5 - float64(S)/2
				sx := ca*dx + sa*dy + float64(w)/2
				sy := -sa*dx + ca*dy + float64(h)/2
				bx, by := int(math.Floor(sx*8)), int(math.Floor(sy*8))
				if bx < 0 || by < 0 || bx >= w*8 || by >= h*8 {
					continue
				}
				dst.SetRGBA(x, y, big.RGBAAt(bx, by))
			}
		}
		cleanOrphans(dst)
		out[k] = ebiten.NewImageFromImage(dst)
	}
	return out
}

func loadSprite(name string, rotate bool) *Sprite {
	var names []string
	for f := 0; f < 8; f++ {
		n := name + "_f" + string(rune('0'+f))
		if _, err := spriteFS.ReadFile("assets/sprites/" + n + ".png"); err != nil {
			break
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		names = []string{name}
	}
	s := &Sprite{}
	for _, n := range names {
		a := decodePNG(n)
		if a == nil {
			return nil
		}
		s.w, s.h = a.Rect.Dx(), a.Rect.Dy()
		s.frames = append(s.frames, ebiten.NewImageFromImage(a))
		var rs []*ebiten.Image
		if rotate {
			rs = rotSprite(a)
			// pre-shaded quarter-turn facings replace the rotated copies: their light
			// stays top-left instead of turning with the sprite
			for q := 1; q <= 3; q++ {
				if f := decodePNG(n + "_r" + string(rune('0'+q))); f != nil {
					rs[q*rotSteps/4] = ebiten.NewImageFromImage(f)
				}
			}
		}
		s.rots = append(s.rots, rs)
		en := n + "_e"
		if len(names) > 1 {
			en = n + "e"
		}
		var em *ebiten.Image
		var re []*ebiten.Image
		if e := decodePNG(en); e != nil {
			em = ebiten.NewImageFromImage(e)
			if rotate {
				re = rotSprite(e)
				for q := 1; q <= 3; q++ {
					if f := decodePNG(n + "_r" + string(rune('0'+q)) + "e"); f != nil {
						re[q*rotSteps/4] = ebiten.NewImageFromImage(f)
					}
				}
			}
		}
		s.emis = append(s.emis, em)
		s.rotsE = append(s.rotsE, re)
	}
	s.img = s.frames[0]
	return s
}

func init() {
	for k, n := range map[EnemyKind]string{EGrunt: "grunt", ERunner: "runner", ETank: "tank", EGunner: "gunner", ESwarm: "mite", EBoss: "boss", ESplitter: "splitter", EBomber: "bomber", EPhaser: "phaser"} {
		if s := loadSprite(n, true); s != nil {
			sprEnemy[k] = s
		}
	}
	sprBoss[BossOverlord] = sprEnemy[EBoss]
	sprBoss[BossJuggernaut] = loadSprite("juggernaut", true)
	sprBoss[BossWarden] = loadSprite("warden", true)
	sprBase = loadSprite("base", false)
	sprTurret = loadSprite("turret", true)
	sprCore = loadSprite("core", true)
	sprCoin = loadSprite("coin", false)
	sprPlate = loadSprite("plate", true)
	sprBolt = loadSprite("bolt", true)
	sprCache = loadSprite("cache", true)
	for i := 0; i < 6; i++ {
		for k, tag := range []string{"s", "l"} {
			if b := decodePNG("boom_" + tag + "_" + string(rune('0'+i))); b != nil {
				sprBoom[k][i] = ebiten.NewImageFromImage(b)
			}
		}
	}
	if f := decodePNG("floor"); f != nil {
		sprFloor = ebiten.NewImageFromImage(f)
	}

	// soft radial glow, only used for UI-space effects (title, hub)
	const n = 64
	rgba := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(x)-n/2+0.5, float64(y)-n/2+0.5) / (n / 2)
			a := math.Max(0, 1-d)
			a = a * a * (3 - 2*a)
			v := uint8(255 * a)
			rgba.SetRGBA(x, y, color.RGBA{v, v, v, v})
		}
	}
	glowTex = ebiten.NewImageFromImage(rgba)
}

// frame picks the image for an animation frame and rotation angle.
func (s *Sprite) frame(rot float64, fr int, emissive bool) *ebiten.Image {
	if s == nil || len(s.frames) == 0 {
		return nil
	}
	fr = ((fr % len(s.frames)) + len(s.frames)) % len(s.frames)
	base, set := s.frames[fr], s.rots[fr]
	if emissive {
		base, set = s.emis[fr], s.rotsE[fr]
	}
	if base == nil {
		return nil
	}
	if len(set) == 0 {
		return base
	}
	k := int(math.Round(rot/(2*math.Pi)*rotSteps)) % rotSteps
	if k < 0 {
		k += rotSteps
	}
	return set[k]
}

// pixelScale is the whole-number scale a sprite is drawn at: 1 inside the world
// buffer, and the nearest integer to the requested size in screen space (UI).
func pixelScale(s *Sprite, size float64) float64 {
	if xf.on {
		return xf.k
	}
	return math.Max(1, math.Round(size/float64(s.w)))
}

// drawSpr draws a pixel sprite centred at (x,y) on the pixel grid.
func drawSpr(dst *ebiten.Image, s *Sprite, x, y, size, rot float64, fr int, cs ebiten.ColorScale, blend ebiten.Blend) {
	img := s.frame(rot, fr, false)
	drawPix(dst, img, s, x, y, size, cs, blend)
}

// drawSprE draws the sprite's emissive mask (into the glow layer).
func drawSprE(dst *ebiten.Image, s *Sprite, x, y, size, rot float64, fr int, a float32) {
	if s == nil {
		return
	}
	img := s.frame(rot, fr, true)
	var cs ebiten.ColorScale
	cs.ScaleAlpha(a)
	drawPix(dst, img, s, x, y, size, cs, ebiten.BlendSourceOver)
}

func drawPix(dst, img *ebiten.Image, s *Sprite, x, y, size float64, cs ebiten.ColorScale, blend ebiten.Blend) {
	if img == nil {
		return
	}
	sc := pixelScale(s, size)
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest, Blend: blend}
	op.GeoM.Scale(sc, sc)
	if xf.on {
		X := math.Floor((x+xf.ox)*xf.s-w/2)*xf.k + xf.px
		Y := math.Floor((y+xf.oy)*xf.s-h/2)*xf.k + xf.py
		op.GeoM.Translate(X, Y)
	} else {
		op.GeoM.Translate(math.Floor(x-w*sc/2), math.Floor(y-h*sc/2))
	}
	op.ColorScale = cs
	dst.DrawImage(img, op)
}

// drawSprWhite draws a solid white silhouette (1-2 frame hit flash).
func drawSprWhite(dst *ebiten.Image, s *Sprite, x, y, size, rot float64, fr int, a float64) {
	img := s.frame(rot, fr, false)
	if img == nil {
		return
	}
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	var cm colorm.ColorM
	cm.Scale(0, 0, 0, a)
	cm.Translate(a, a, a, 0)
	op := &colorm.DrawImageOptions{Filter: ebiten.FilterNearest}
	sc := pixelScale(s, size)
	op.GeoM.Scale(sc, sc)
	if xf.on {
		op.GeoM.Translate(math.Floor((x+xf.ox)*xf.s-w/2)*xf.k+xf.px, math.Floor((y+xf.oy)*xf.s-h/2)*xf.k+xf.py)
	} else {
		op.GeoM.Translate(math.Floor(x-w*sc/2), math.Floor(y-h*sc/2))
	}
	colorm.DrawImage(dst, img, cm, op)
}

// drawSprFlat draws the sprite's silhouette in one solid colour (afterimages).
func drawSprFlat(dst *ebiten.Image, s *Sprite, x, y, rot float64, fr int, c color.RGBA) {
	img := s.frame(rot, fr, false)
	if img == nil {
		return
	}
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	var cm colorm.ColorM
	cm.Scale(0, 0, 0, 1)
	cm.Translate(float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, 0)
	op := &colorm.DrawImageOptions{Filter: ebiten.FilterNearest}
	if xf.on {
		op.GeoM.Scale(xf.k, xf.k)
		op.GeoM.Translate(math.Floor((x+xf.ox)*xf.s-w/2)*xf.k+xf.px, math.Floor((y+xf.oy)*xf.s-h/2)*xf.k+xf.py)
	} else {
		op.GeoM.Translate(math.Floor(x-w/2), math.Floor(y-h/2))
	}
	colorm.DrawImage(dst, img, cm, op)
}

// drawSprShadow drops a hard 1px-offset shadow below the sprite.
func drawSprShadow(dst *ebiten.Image, s *Sprite, x, y, size, rot float64) {
	var cs ebiten.ColorScale
	cs.Scale(0, 0, 0, 0.3) // soft contact shadow: a dark disc read as a hole
	off := 2.0 / math.Max(xf.s, 0.5)
	if !xf.on {
		off = 2 * pixelScale(s, size)
	}
	drawSpr(dst, s, x+off, y+off*1.5, size, rot, 0, cs, ebiten.BlendSourceOver)
}

func plainCS() ebiten.ColorScale { return ebiten.ColorScale{} }

func tintCS(c color.RGBA, a float32) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	cs.ScaleAlpha(a)
	return cs
}

// glowDot: inside the world buffer a hard-edged stepped disc (pixel style);
// in screen space a soft glow (title and hub decoration only).
func glowDot(dst *ebiten.Image, x, y, r float64, c color.RGBA, a float32) {
	if xf.on {
		rr := r * 0.45
		circle(dst, x, y, rr, alpha(c, float64(a)*0.5))
		circle(dst, x, y, rr*0.5, alpha(lerpC(c, colWhite, 0.5), float64(a)))
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
	w := float64(glowTex.Bounds().Dx())
	s := r * 2 / w
	op.GeoM.Translate(-w/2, -w/2)
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(x, y)
	op.ColorScale = tintCS(c, a)
	dst.DrawImage(glowTex, op)
}

// cleanOrphans is the RotSprite touch-up pass: a pixel whose four neighbours all
// share one other colour is rotation noise, so it takes that colour (or is cleared
// when the neighbours are empty).
func cleanOrphans(img *image.RGBA) {
	b := img.Bounds()
	src := image.NewRGBA(b)
	copy(src.Pix, img.Pix)
	for y := b.Min.Y + 1; y < b.Max.Y-1; y++ {
		for x := b.Min.X + 1; x < b.Max.X-1; x++ {
			c := src.RGBAAt(x, y)
			n := [4]color.RGBA{src.RGBAAt(x+1, y), src.RGBAAt(x-1, y), src.RGBAAt(x, y+1), src.RGBAAt(x, y-1)}
			if n[0] == n[1] && n[1] == n[2] && n[2] == n[3] && n[0] != c {
				img.SetRGBA(x, y, n[0])
			}
		}
	}
}

// drawSprRim draws a 1-art-pixel dark silhouette ring under a sprite so overlapping units
// in a pack stay separate shapes instead of merging into one blob.
func drawSprRim(dst *ebiten.Image, s *Sprite, x, y, rot float64, fr int) {
	var cs ebiten.ColorScale
	cs.Scale(0.04, 0.04, 0.09, 1)
	o := 2.0
	for _, d := range [][2]float64{{-o, 0}, {o, 0}, {0, -o}, {0, o}} {
		drawSpr(dst, s, x+d[0], y+d[1], 0, rot, fr, cs, ebiten.BlendSourceOver)
	}
}
