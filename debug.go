package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// Debug autopilot for automated screenshots (only active when NB_SHOTS is set).
var shotDir = os.Getenv("NB_SHOTS")
var debugFrame int
var pendingShot string

func (g *Game) debugUpdate() {
	if shotDir == "" {
		return
	}
	debugFrame++
	f := debugFrame
	switch f {
	case 3:
		pendingShot = "title"
	case 5:
		g.meta.Cores = 240
		g.meta.Runs = 4
		g.meta.Ws = map[string]int{"w_dmg": 6, "w_hp": 5, "w_rate": 3, "w_auto": 1, "w_speed2": 1, "w_speed3": 1, "w_cash": 2}
		g.meta.Mods = map[string]int{"orbit": 4, "chain": 3, "nova": 2, "missile": 2, "shield": 1}
		g.meta.Best[0] = 31
		g.meta.SeenHelp = true
		g.startRun(false)
		g.w.cash = 1e5
		for i := 0; i < 8; i++ {
			g.w.Buy(UDamage, 3)
			g.w.Buy(URate, 2)
			g.w.Buy(UHealth, 3)
			g.w.Buy(URegen, 2)
		}
		g.w.Buy(URange, 6)
		g.w.Buy(UCritC, 6)
		g.w.Buy(UMulti, 16)
		g.w.Buy(UDefense, 18)
		g.w.Buy(URegen, 10)
		g.w.cash = 1234
		g.cashShown = 1234
		g.w.wave = 19
		g.w.nextWave()
		g.meta.Speed = 3
	case 120:
		pendingShot = "game"
	case 150:
		pendingShot = "game2"
	case 170:
		g.tab = 1
		g.mx, g.my = 1100, 290
	case 172:
		pendingShot = "game_def"
	case 180:
		g.saveAll()
		g.scene = SceneHub
		g.hubTab = 0
	case 183:
		pendingShot = "hub_ws"
	case 186:
		g.hubTab = 1
	case 190:
		pendingShot = "hub_mod"
	case 193:
		g.hubTab = 2
	case 196:
		pendingShot = "hub_tier"
	case 199:
		g.settings = true
	case 202:
		pendingShot = "settings"
	case 206:
		os.Exit(0)
	}
}

func (g *Game) debugDraw(screen *ebiten.Image) {
	if shotDir == "" || pendingShot == "" {
		return
	}
	b := screen.Bounds()
	img := image.NewRGBA(b)
	screen.ReadPixels(img.Pix)
	fp, err := os.Create(filepath.Join(shotDir, pendingShot+".png"))
	if err == nil {
		png.Encode(fp, img)
		fp.Close()
	}
	pendingShot = ""
}
