package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	_ "image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pixel-art sprites and arena floor supplied by the project owner (see assets/sprites).
//
//go:embed assets/sprites/*.png
var spriteFS embed.FS

var (
	sprBoss                                                           = map[int]*ebiten.Image{}
	sprEnemy                                                          = map[EnemyKind]*ebiten.Image{}
	sprBase, sprTurret, sprCore, sprCoin, sprPlate, sprFloor, sprBolt *ebiten.Image
	glowTex                                                           *ebiten.Image
)

func loadSprite(name string) *ebiten.Image {
	b, err := spriteFS.ReadFile("assets/sprites/" + name + ".png")
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func init() {
	for k, n := range map[EnemyKind]string{EGrunt: "grunt", ERunner: "runner", ETank: "tank", EGunner: "gunner", ESwarm: "mite", EBoss: "boss", ESplitter: "splitter", EBomber: "bomber", EPhaser: "phaser"} {
		if s := loadSprite(n); s != nil {
			sprEnemy[k] = s
		}
	}
	sprBoss[BossJuggernaut] = loadSprite("juggernaut")
	sprBoss[BossWarden] = loadSprite("warden")
	sprBase = loadSprite("base")
	sprTurret = loadSprite("turret")
	sprCore = loadSprite("core")
	sprCoin = loadSprite("coin")
	sprPlate = loadSprite("plate")
	sprFloor = loadSprite("floor")
	sprBolt = loadSprite("bolt")

	// soft radial glow used for particles
	const n = 64
	rgba := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(x)-n/2+0.5, float64(y)-n/2+0.5) / (n / 2)
			a := math.Max(0, 1-d)
			a = a * a * (3 - 2*a) // smoothstep falloff
			v := uint8(255 * a)
			rgba.SetRGBA(x, y, color.RGBA{v, v, v, v})
		}
	}
	glowTex = ebiten.NewImageFromImage(rgba)
}

// drawSprite draws img centred at (x,y) scaled to `size` pixels wide and rotated by rot.
func drawSprite(dst, img *ebiten.Image, x, y, size, rot float64, cs ebiten.ColorScale, blend ebiten.Blend) {
	if img == nil {
		return
	}
	w := float64(img.Bounds().Dx())
	h := float64(img.Bounds().Dy())
	s := size / w
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: blend}
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Scale(s, s)
	op.GeoM.Rotate(rot)
	op.GeoM.Translate(x, y)
	op.ColorScale = cs
	dst.DrawImage(img, op)
}

func plainCS() ebiten.ColorScale { return ebiten.ColorScale{} }

func tintCS(c color.RGBA, a float32) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	cs.ScaleAlpha(a)
	return cs
}

// shadow draws a soft dark copy offset below the sprite for depth.
func drawShadow(dst, img *ebiten.Image, x, y, size, rot float64) {
	var cs ebiten.ColorScale
	cs.Scale(0, 0, 0, 0.45)
	drawSprite(dst, img, x+size*0.06, y+size*0.1, size*1.04, rot, cs, ebiten.BlendSourceOver)
}

func glowDot(dst *ebiten.Image, x, y, r float64, c color.RGBA, a float32) {
	drawSprite(dst, glowTex, x, y, r*2, 0, tintCS(c, a), ebiten.BlendLighter)
}
