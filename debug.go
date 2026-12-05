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
var dbgMouse = Vec{-1, -1} // cursor override for autopilot screenshots

func (g *Game) debugUpdate() {
	if shotDir == "" {
		return
	}
	if pendingShot != "" {
		return // wait until the requested frame has been captured
	}
	debugFrame++
	f := debugFrame
	switch f {
	case 3:
		pendingShot = "title"
	case 5:
		g.meta.Cores = 240
		g.meta.Runs = 4
		g.meta.Ws = map[string]int{"w_dmg": 6, "w_hp": 5, "w_rate": 3, "w_auto": 1, "w_speed2": 1, "w_speed3": 1, "w_cash": 2, "w_reroll": 1}
		g.meta.Mods = map[string]int{"orbit": 4, "chain": 3, "nova": 2, "missile": 2, "shield": 1}
		g.meta.Equip = []string{"orbit", "chain", "missile"}
		g.meta.Ach = map[string]bool{"w5": true, "w10": true, "boss1": true, "m_mods3": true}
		g.meta.Seen = map[string]bool{"heavy": true, "pierce": true, "f_tesla": true, "volatile": true}
		g.meta.Best[0] = 31
		g.meta.SeenHelp = true
		g.meta.Tips = 0xff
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
		g.w.perks = map[string]int{"heavy": 2, "pierce": 1, "volatile": 1, "f_tesla": 1, "siphon": 1}
		g.w.perkLog = []string{"heavy", "pierce", "heavy", "volatile", "f_tesla", "siphon"}
		g.w.cash = 1234
		g.cashShown = 1234
		g.w.wave = 18
		g.w.nextWaveQuiet()
		g.w.od = 1
		g.w.frameID = FrSiege
		g.meta.Speed = 3
	case 100:
		for i := 0; i < 4; i++ {
			e := g.w.spawnAt(EGrunt, TowerPos.Add(Vec{-300 + float64(i)*60, -220}))
			g.w.makeElite(e, 1+i)
		}
		g.w.spawnAt(ESplitter, TowerPos.Add(Vec{280, 150}))
		g.w.spawnAt(EBomber, TowerPos.Add(Vec{300, -60}))
		g.w.spawnAt(EPhaser, TowerPos.Add(Vec{-320, 160}))
		g.w.caches = []*Cache{{Pos: TowerPos.Add(Vec{-250, 60}), Vel: Vec{20, 5}}}
	case 128:
		e := g.w.spawnAt(ETank, TowerPos.Add(Vec{-300, 210}))
		g.w.makeElite(e, AffShield)
		e.Speed, e.HP, e.MaxHP = 0, 1e9, 1e9
		dbgMouse = e.Pos
	case 130:
		pendingShot = "game"
	case 132:
		dbgMouse = Vec{-1, -1}
	case 140:
		g.w.ActivateOD()
	case 150:
		pendingShot = "game_od"
	case 151:
		g.w.tier = 4
	case 152:
		applyPalette(true)
	case 154:
		pendingShot = "game_cb"
	case 156:
		applyPalette(false)
		g.w.tier = 0
	case 160:
		g.w.openDraft()
		g.w.draft = []string{"f_frost", "salvo", "fortify"}
		g.w.perks["orbit"] = 0
	case 175:
		pendingShot = "draft"
	case 178:
		g.w.pick(0)
		g.w.bossOrder = []int{BossJuggernaut, BossJuggernaut, BossJuggernaut}
		g.meta.Speed = 1
		g.w.wave = 29
		g.w.nextWaveQuiet()
		g.w.waveT = 1
		g.meta.Tips &^= TipBoss
	case 200:
		g.w.spawn(EBoss)
		for _, e := range g.w.enemies {
			if e.Boss {
				e.BossType = BossJuggernaut
				e.Pos = TowerPos.Add(Vec{-330, -200})
				e.Tele = 3
				e.Phase = 9
			}
		}
	case 208:
		g.w.strikeCD = 0
		g.w.CallStrike(TowerPos.Add(Vec{150, 170}))
		g.mx, g.my = 640, 600
	case 215:
		pendingShot = "boss"
	case 220:
		g.mileQueue = []MileDef{mileDefs[4]}
		g.mileT = 0
	case 232:
		pendingShot = "milestone"
	case 236:
		g.w.killedBy = "BOMBER"
		g.w.time = 754
		g.w.dmgBy = [NumSrc]float64{SrcTower: 5e5, SrcOrbit: 1.2e5, SrcChain: 9e4, SrcMissile: 7e4, SrcPerk: 6e4, SrcOD: 4e4}
		g.w.dmgDealt = 8.8e5
		g.runMiles = []MileDef{mileDefs[4]}
		g.finishRun()
	case 240:
		pendingShot = "results"
	case 244:
		g.saveAll()
		g.scene = SceneHub
		g.hubTab = 0
		g.ov = OvNone
		g.mileQueue = nil
	case 247:
		pendingShot = "hub_ws"
	case 250:
		g.hubTab = 1
	case 254:
		pendingShot = "hub_mod"
	case 257:
		g.hubTab = 2
		g.meta.Proto[PrHP] = true
		g.meta.Proto[PrBlind] = true
	case 260:
		pendingShot = "hub_tier"
	case 263:
		g.hubTab = 3
	case 266:
		pendingShot = "hub_rec"
	case 267:
		largeText = true
		g.hubTab = 1
	case 268:
		pendingShot = "hub_large"
	case 269:
		largeText = g.meta.Set.LargeText
		g.ov = OvHelp
		g.scene = SceneGame
		g.startRun(false)
		g.ov = OvHelp
	case 273:
		pendingShot = "help"
	case 276:
		g.ov = OvNone
		g.settings = true
		g.setPage = 1
		g.rebind = "strike"
	case 279:
		pendingShot = "controls"
	case 282:
		g.settings = false
		g.setPage = 0
		g.rebind = ""
		g.ov = OvVictory
	case 286:
		pendingShot = "victory"
	case 288:
		g.ov = OvNone
		g.settings = true
	case 290:
		pendingShot = "settings"
	case 292:
		g.wipeOpen, g.wipeHold = true, 0.8
	case 294:
		pendingShot = "wipe"
	case 296:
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
