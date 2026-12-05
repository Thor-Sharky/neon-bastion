package main

import "image/color"

// Master palette, mirrored from tools/pixelart.py. Every sprite is drawn from it,
// and every code-side colour (themes, modules, enemies, effects) is snapped to it
// at start-up so the whole game shares one set of hues.
var masterPalette = func() []color.RGBA {
	hexes := []string{
		"0b0a16", "17142a", "26213e", "373452", "4f4e6a", "707086", "9e9ca8", "d6d0c8", // metal
		"0c2a3a", "12506a", "1a8aa8", "3cc8e6", "9cf2ff", // cyan
		"2a0a1c", "5c1230", "a8203f", "ec3a52", "ff8a8a", // red
		"3a1e08", "7a400e", "c87a14", "f4b42c", "ffe68a", // gold
		"0a2a1a", "146040", "22a860", "5ef08a", "c6ffd0", // green
		"1e0f3a", "42207a", "7a40c8", "b07cff", "e2c8ff", // violet
		"3a1408", "8a3010", "e0601c", "ff9a40", "ffd2a0", // orange
		"0a1840", "1a3c8a", "3a78e0", "7ab8ff", "d0e8ff", // blue
		"2a0a2e", "5c1660", "a8289a", "ec4ad8", "ffa8f4", // magenta
		"ffffff",
		"4a2840", "74405a", "a2607a", "cc90a2", "f0ccd0", // crimson-mauve hull
		"3a2c5a", "584a82", "7e6ea8", "aa9ccc", "dcd2ec", // plum hull
		"2a3a4c", "40586c", "60808e", "90aab0", "cce0dc", // slate hull
	}
	out := make([]color.RGBA, len(hexes))
	for i, h := range hexes {
		var v [3]uint8
		for k := 0; k < 3; k++ {
			var n uint8
			for _, ch := range h[k*2 : k*2+2] {
				n *= 16
				switch {
				case ch >= '0' && ch <= '9':
					n += uint8(ch - '0')
				default:
					n += uint8(ch-'a') + 10
				}
			}
			v[k] = n
		}
		out[i] = color.RGBA{v[0], v[1], v[2], 255}
	}
	return out
}()

// pal snaps a colour to the nearest master-palette entry (perceptually weighted).
func pal(c color.RGBA) color.RGBA {
	best, bd := c, 1e18
	for _, p := range masterPalette {
		dr := float64(c.R) - float64(p.R)
		dg := float64(c.G) - float64(p.G)
		db := float64(c.B) - float64(p.B)
		d := 0.3*dr*dr + 0.59*dg*dg + 0.11*db*db
		if d < bd {
			bd, best = d, p
		}
	}
	best.A = c.A
	return best
}

func init() {
	for _, p := range []*color.RGBA{&colBG, &colPanel, &colPanel2, &colLine, &colText, &colDim, &colGold, &colCore, &colAccent, &colMag, &colOrange} {
		*p = pal(*p)
	}
	for i := range modDefs {
		modDefs[i].Col = pal(modDefs[i].Col)
	}
	for k, d := range enemyDefs {
		d.Col = pal(d.Col)
		enemyDefs[k] = d
	}
	for i := range tierDefs {
		tierDefs[i].Col = pal(tierDefs[i].Col)
	}
	for _, s := range [][]color.RGBA{tierCols, bossCols, affixCols, rarCols} {
		for i := range s {
			s[i] = pal(s[i])
		}
	}
	for i := range frameDefs {
		frameDefs[i].Col = pal(frameDefs[i].Col)
	}
	cacheCol = pal(cacheCol)
}
