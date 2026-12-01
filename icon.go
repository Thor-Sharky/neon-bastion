package main

import (
	"image"
	"image/color"
	"math"
)

func inPoly(x, y float64, pts []Vec) bool {
	in := false
	j := len(pts) - 1
	for i := range pts {
		if (pts[i].Y > y) != (pts[j].Y > y) && x < (pts[j].X-pts[i].X)*(y-pts[i].Y)/(pts[j].Y-pts[i].Y)+pts[i].X {
			in = !in
		}
		j = i
	}
	return in
}

func makeIcon(n int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	s := float64(n)
	c := s / 2
	outer := regPoly(c, c, s*0.47, math.Pi/6, 6)
	mid := regPoly(c, c, s*0.38, math.Pi/6, 6)
	inner := regPoly(c, c, s*0.24, 0, 6)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			d := math.Hypot(fx-c, fy-c) / (s / 2)
			var col color.RGBA
			switch {
			case d < 0.12:
				col = color.RGBA{255, 255, 255, 255}
			case inPoly(fx, fy, inner) && !inPoly(fx, fy, regPoly(c, c, s*0.17, 0, 6)):
				col = color.RGBA{255, 70, 220, 255}
			case inPoly(fx, fy, mid):
				col = color.RGBA{10, 16, 40, 255}
			case inPoly(fx, fy, outer):
				col = color.RGBA{60, 200, 255, 255}
			}
			img.SetRGBA(x, y, col)
		}
	}
	return img
}

func makeIcons() []image.Image {
	return []image.Image{makeIcon(16), makeIcon(32), makeIcon(48), makeIcon(64)}
}
