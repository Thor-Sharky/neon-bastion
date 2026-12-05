package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// FieldGrid is a reactive energy lattice behind the arena. Each node is held to its
// rest position by a spring and coupled to its neighbours, so impulses from shots,
// explosions and abilities travel across it as ripples.
type FieldGrid struct {
	cols, rows int
	gap        float64
	rest       []Vec
	d, v       []Vec
}

const gridGap = 32.0

func NewFieldGrid() *FieldGrid {
	g := &FieldGrid{gap: gridGap}
	g.cols = int(math.Floor(ArenaW/gridGap)) + 1
	g.rows = int(math.Floor(ArenaH/gridGap)) + 1
	n := g.cols * g.rows
	g.rest = make([]Vec, n)
	g.d = make([]Vec, n)
	g.v = make([]Vec, n)
	ox := ArenaX + (ArenaW-float64(g.cols-1)*gridGap)/2
	oy := ArenaY + (ArenaH-float64(g.rows-1)*gridGap)/2
	for y := 0; y < g.rows; y++ {
		for x := 0; x < g.cols; x++ {
			g.rest[y*g.cols+x] = Vec{ox + float64(x)*gridGap, oy + float64(y)*gridGap}
		}
	}
	return g
}

// Impulse pushes nodes within radius away from p (negative force pulls inward).
func (g *FieldGrid) Impulse(p Vec, force, radius float64) {
	r2 := radius * radius
	for i, rp := range g.rest {
		q := rp.Add(g.d[i])
		dx, dy := q.X-p.X, q.Y-p.Y
		dd := dx*dx + dy*dy
		if dd > r2 || dd < 1 {
			continue
		}
		dist := math.Sqrt(dd)
		f := force * (1 - dist/radius)
		g.v[i].X += dx / dist * f
		g.v[i].Y += dy / dist * f
	}
}

func (g *FieldGrid) Update() {
	const k = 32.0   // pull back to rest
	const c = 60.0   // neighbour coupling
	const damp = 0.9 // per frame
	const step = 1.0 / 60
	cols, rows := g.cols, g.rows
	for y := 1; y < rows-1; y++ {
		for x := 1; x < cols-1; x++ {
			i := y*cols + x
			d := g.d[i]
			lap := g.d[i-1].Add(g.d[i+1]).Add(g.d[i-cols]).Add(g.d[i+cols]).Sub(d.Mul(4))
			acc := d.Mul(-k).Add(lap.Mul(c))
			g.v[i] = g.v[i].Add(acc.Mul(step)).Mul(damp)
		}
	}
	for i := range g.d {
		g.d[i] = g.d[i].Add(g.v[i].Mul(step))
		if l := g.d[i].Len(); l > 40 {
			g.d[i] = g.d[i].Mul(40 / l)
		}
	}
}

// Draw renders the lattice on dst; strongly excited segments also go to glow so they bloom.
func (g *FieldGrid) Draw(dst, glow *ebiten.Image, base color.RGBA, off Vec, t float64) {
	cols, rows := g.cols, g.rows
	pos := func(i int) Vec { return g.rest[i].Add(g.d[i]).Add(off) }
	seg := func(i, j int) {
		a, b := pos(i), pos(j)
		e := math.Min(1, (g.d[i].Len()+g.d[j].Len())/22)
		// gentle ambient shimmer radiating from the tower
		m := (a.Add(b)).Mul(0.5)
		dist := m.Dist(TowerPos)
		wave := 0.5 + 0.5*math.Sin(dist*0.03-t*2)
		if e < 0.12 {
			return // at rest the floor's hex plates are the only line system
		}
		_ = wave
		al := math.Min(0.22, 0.12*e)
		line(dst, a, b, 1, alpha(lerpC(base, colWhite, e*0.3), al))
		if e > 0.75 && glow != nil {
			line(glow, a, b, 1, alpha(base, (e-0.75)*0.6))
		}
	}
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			i := y*cols + x
			if x+1 < cols {
				seg(i, i+1)
			}
			if y+1 < rows {
				seg(i, i+cols)
			}
		}
	}
}
