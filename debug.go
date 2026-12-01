package main

import (
	"runtime/pprof"
	"image"
	"image/png"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// Debug autopilot for automated screenshots (only active when NB_SHOTS is set).
var shotDir = os.Getenv("NB_SHOTS")
var debugFrame int

func (g *Game) debugUpdate() {
	if shotDir == "" {
		return
	}
	debugFrame++
	f := debugFrame
	if f%30 == 0 {
		println("frame", f, "fps", int(ebiten.ActualFPS()), "tps", int(ebiten.ActualTPS()))
	}
	switch {
	case f == 2:
		if p := os.Getenv("NB_PROF"); p != "" {
			fp, _ := os.Create(p)
			pprof.StartCPUProfile(fp)
		}
	case f == 200:
		pprof.StopCPUProfile()
	case f == 5:
		g.meta.Levels["laser"], g.meta.Levels["tesla"], g.meta.Levels["mint"], g.meta.Levels["rail"] = 1, 1, 1, 1
		g.meta.Levels["orbital"], g.meta.Levels["speed5"] = 1, 1
		g.meta.SeenHelp = true
	case f == 50:
		g.startRun(false)
		g.w.gold = 6000
		spots := [][3]int{{3, 4, 0}, {5, 6, 1}, {8, 9, 2}, {10, 5, 3}, {13, 8, 4}, {15, 4, 6}, {6, 1, 5}, {3, 8, 0}, {10, 9, 0}, {16, 9, 1}, {12, 1, 4}}
		for _, s := range spots {
			t := g.w.Place(TowerKind(s[2]), s[0], s[1])
			if t != nil {
				for i := 0; i < 4; i++ {
					g.w.Upgrade(t)
				}
			}
		}
		g.meta.AutoWave = true
		g.speed = 3
		g.w.wave = 8
	case f == 201:
		g.selected = g.w.towers[3]
		g.mx, g.my = 1060, 200
	}
}

func (g *Game) debugDraw(screen *ebiten.Image) {
	if shotDir == "" {
		return
	}
	for _, s := range []int{40, 150, 225} {
		if debugFrame == s {
			b := screen.Bounds()
			img := image.NewRGBA(b)
			screen.ReadPixels(img.Pix)
			fp, _ := os.Create(shotDir + "/shot" + strconv.Itoa(s) + ".png")
			png.Encode(fp, img)
			fp.Close()
		}
	}
	if debugFrame == 240 {
		g.scene = SceneLab
		g.meta.Cores = 50
		g.meta.Levels["dmg"], g.meta.Levels["gold"], g.meta.Levels["rate"] = 3, 2, 4
		g.meta.Runs = 3
		g.meta.Levels = map[string]int{"dmg": 3, "rate": 4, "gold": 2, "start": 1, "laser": 1, "speed3": 1, "tesla": 1, "lives": 2}
		g.labGain = 14
	}
	if debugFrame == 275 {
		b := screen.Bounds()
		img := image.NewRGBA(b)
		screen.ReadPixels(img.Pix)
		fp, _ := os.Create(shotDir + "/lab.png")
		png.Encode(fp, img)
		fp.Close()
		os.Exit(0)
	}
}
