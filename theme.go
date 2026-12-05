package main

import "image/color"

var (
	colBG     = color.RGBA{7, 9, 20, 255}
	colPanel  = color.RGBA{12, 16, 34, 255}
	colPanel2 = color.RGBA{20, 26, 52, 255}
	colLine   = color.RGBA{40, 60, 110, 255}
	colText   = color.RGBA{220, 230, 255, 255}
	colDim    = color.RGBA{158, 166, 190, 255}
	colGold   = color.RGBA{255, 210, 60, 255}
	colGood   = color.RGBA{90, 255, 160, 255}
	colBad    = color.RGBA{255, 80, 100, 255}
	colCore   = color.RGBA{90, 230, 255, 255}
	colAccent = color.RGBA{60, 180, 255, 255}
	colWhite  = color.RGBA{255, 255, 255, 255}
	colMag    = color.RGBA{255, 70, 220, 255}
	colOrange = color.RGBA{255, 150, 50, 255}
	holoFill  = color.RGBA{10, 15, 34, 235}
	holoFill2 = color.RGBA{16, 24, 52, 245}
)

// applyPalette swaps the red/green signal colours for an orange/blue pair that stays
// distinguishable with the common forms of colour blindness.
func applyPalette(cb bool) {
	if cb {
		colGood = pal(color.RGBA{80, 175, 255, 255})
		colBad = pal(color.RGBA{255, 140, 30, 255})
	} else {
		colGood = pal(color.RGBA{90, 255, 160, 255})
		colBad = pal(color.RGBA{255, 80, 100, 255})
	}
}
