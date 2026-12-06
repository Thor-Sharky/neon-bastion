package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Scene int

const (
	SceneTitle Scene = iota
	SceneGame
	SceneHub
)

type Overlay int

const (
	OvNone Overlay = iota
	OvResults
	OvMenu
	OvHelp
	OvConfirmEnd
	OvVictory
)

type R struct{ X, Y, W, H float64 }

func (r R) In(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }

type Game struct {
	tipR R // last drawn enemy tooltip, so damage numbers stay off its edge
	meta  *Meta
	snd   *Sound
	w     *World
	fx    *ebiten.Image
	spr   *ebiten.Image
	bloom *Bloom
	ovl   *Overlays

	scene    Scene
	ov       Overlay
	settings bool // settings modal open
	paused   bool
	tab      int
	buyN     int
	hubTab   int

	mx, my        float64
	click, rclick bool
	down          bool
	drag          int // active slider id (-1 none)
	t             float64

	awarded   float64
	lastSaveW int
	toastMsg  string
	toastT    float64
	parts     []Particle
	labGain   float64
	bgStars   []Vec

	grid      *FieldGrid
	orbs      []Orb
	hitstop   int
	flash     float64
	cashShown float64
	cashPulse float64
	rowFlash  [8]float64

	mileQueue []MileDef // milestone banners waiting to show
	mileT     float64
	runMiles  []MileDef // milestones earned during the current run
	tipMsg    string
	tipT      float64
	lastWave  int
	setPage   int // 0 settings, 1 controls
	pad       Pad
	pix       *PixelBuffers
	hud       *ebiten.Image
	booms     []Boom
	wipeOpen  bool
	wipeHold  float64
	padMenu   bool
	rebind    string // action waiting for a key
	wasDraft  bool
}

// onboarding tips (bitmask in Meta.Tips)
const (
	TipBuy = 1 << iota
	TipDraft
	TipOD
	TipElite
	TipBoss
	TipHub
	TipStrike
	TipStrikeReady
	TipCache
	TipCacheSeen
	TipFrame
)

func (g *Game) tip(bit int, msg string) {
	if g.meta.Tips&bit != 0 {
		return
	}
	g.meta.Tips |= bit
	g.tipMsg, g.tipT = msg, 7
}

func (g *Game) awardMilestones() {
	var w *World
	if g.scene == SceneGame {
		w = g.w
	}
	got := checkMilestones(g.meta, w)
	if len(got) == 0 {
		return
	}
	g.mileQueue = append(g.mileQueue, got...)
	if g.scene == SceneGame {
		g.runMiles = append(g.runMiles, got...)
	}
	g.meta.Save()
}

func (g *Game) updateMilestoneBanner() {
	if g.scene == SceneGame && g.w != nil && g.w.drafting {
		return
	}

	if g.scene == SceneGame && g.w != nil && g.w.waveFlash > 0 && g.mileT > 3.0 {
		return // hold the toast until the wave banner clears the top strip
	}
	if g.mileT > 0 {
		g.mileT -= 1.0 / 60
		if g.mileT <= 0 && len(g.mileQueue) > 0 {
			g.mileQueue = g.mileQueue[1:]
		}
		return
	}
	if len(g.mileQueue) > 0 {
		g.mileT = 3.2
		g.sfx(SfxUpgrade)
	}
}

// Boom is a playing explosion animation (purely visual).
type Boom struct {
	Pos Vec
	T   float64
	Big bool
}

const boomFrame = 0.05

// Orb is a purely visual cash pickup that flies from a kill into the cash counter.
type Orb struct {
	Pos, Vel Vec
	Age      float64
}

var cashTarget = Vec{262, 30}

func (g *Game) consumeEvents() {
	w := g.w
	for _, ev := range w.events {
		switch ev.Kind {
		case EvShot:
			g.grid.Impulse(TowerPos, 30, 80)
		case EvHit:
			g.grid.Impulse(ev.Pos, 22, 46)
		case EvKill:
			g.grid.Impulse(ev.Pos, 50+ev.Mag*4, 60+ev.Mag*3)
			crowded := false
			for _, b := range g.booms {
				if b.T < boomFrame*3 && b.Pos.Dist(ev.Pos) < 26 {
					crowded = true // one burst per spot: overlapping puffs turn to mush
					break
				}
			}
			if len(g.booms) < 60 && !crowded {
				g.booms = append(g.booms, Boom{Pos: ev.Pos, Big: ev.Mag >= 14})
			}
		case EvBlast:
			g.grid.Impulse(ev.Pos, 160*ev.Mag, 110*ev.Mag)
		case EvPull:
			g.grid.Impulse(ev.Pos, -14, 170)
		case EvBossDie:
			g.grid.Impulse(ev.Pos, 520*ev.Mag, 320)
			for k := 0; k < 4; k++ {
				a := rand.Float64() * 2 * math.Pi
				g.booms = append(g.booms, Boom{Pos: ev.Pos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(24)), Big: true, T: -float64(k) * 0.08})
			}
			g.hitstop = 7
			g.flash = 0.5
		case EvHurt:
			g.grid.Impulse(TowerPos, 40+400*ev.Mag, 120)
		case EvCoin:
			if len(g.orbs) < 70 {
				a := rand.Float64() * math.Pi * 2
				sp := 80 + rand.Float64()*120
				g.orbs = append(g.orbs, Orb{Pos: ev.Pos, Vel: Vec{math.Cos(a) * sp, math.Sin(a) * sp}})
			}
		}
	}
	w.events = w.events[:0]
}

func (g *Game) updateVisuals() {
	nb := 0
	for _, b := range g.booms {
		b.T += 1.0 / 60
		if b.T < boomFrame*6 {
			g.booms[nb] = b
			nb++
		}
	}
	g.booms = g.booms[:nb]
	const fdt = 1.0 / 60
	g.grid.Update()
	n := 0
	for i := range g.orbs {
		o := &g.orbs[i]
		o.Age += fdt
		if o.Age < 0.22 {
			o.Vel = o.Vel.Mul(0.9)
		} else {
			to := cashTarget.Sub(o.Pos)
			d := to.Len()
			if d < 16 {
				g.cashPulse = 0.18
				continue
			}
			o.Vel = o.Vel.Mul(0.86).Add(to.Norm().Mul(2600 * fdt * math.Min(3, o.Age*2)))
		}
		o.Pos = o.Pos.Add(o.Vel.Mul(fdt))
		g.orbs[n] = *o
		n++
	}
	g.orbs = g.orbs[:n]
	diff := g.w.cash - g.cashShown
	g.cashShown += diff * 0.18
	if math.Abs(diff) < 0.5 {
		g.cashShown = g.w.cash
	}
	if g.cashPulse > 0 {
		g.cashPulse -= fdt
	}
	if g.flash > 0 {
		g.flash -= fdt
	}
	for i := range g.rowFlash {
		if g.rowFlash[i] > 0 {
			g.rowFlash[i] -= fdt
		}
	}
}

func NewGame() *Game {
	g := &Game{meta: loadMeta(), fx: ebiten.NewImage(ScreenW, ScreenH), spr: ebiten.NewImage(ScreenW, ScreenH), bloom: NewBloom(), ovl: makeOverlays(), buyN: 1, drag: -1}
	g.snd = NewSound(true, true)
	g.pix = newPixelBuffers()
	for i := 0; i < 90; i++ {
		g.bgStars = append(g.bgStars, Vec{rand.Float64() * ScreenW, rand.Float64() * ScreenH})
	}
	g.applySettings(true)
	return g
}

func (g *Game) sfx(s Sfx)      { g.snd.Play(s) }
func (g *Game) toast(s string) { g.toastMsg, g.toastT = s, 2.2 }

func (g *Game) applySettings(window bool) {
	s := g.meta.Set
	largeText = s.LargeText
	applyPalette(s.CBPalette)
	g.snd.SetVolumes(s.Master, s.Music, s.Sfx)
	ebiten.SetVsyncEnabled(s.VSync)
	if window {
		ebiten.SetFullscreen(s.Fullscreen)
		if !s.Fullscreen {
			r := resolutions[s.Res]
			ebiten.SetWindowSize(r[0], r[1])
		}
	}
}

// ---------- Run management ----------

func (g *Game) startRun(resume bool) {
	if resume && g.meta.Run != nil {
		g.w = LoadWorld(g.meta, g.meta.Run, g.sfx)
	} else {
		g.w = NewWorld(g.meta, g.meta.Tier, g.sfx)
		g.meta.Run = g.w.ToSave()
	}
	g.scene = SceneGame
	g.ov = OvNone
	g.awarded = -1
	g.paused = false
	g.lastSaveW = g.w.wave
	g.grid = NewFieldGrid()
	g.orbs = nil
	g.booms = nil
	g.cashShown = g.w.cash
	if g.meta.Speed > g.meta.MaxSpeed() {
		g.meta.Speed = 1
	}
	g.runMiles = nil
	g.lastWave = g.w.wave
	if !g.meta.SeenHelp {
		g.ov = OvHelp
	}
	g.meta.Save()
	g.sfx(SfxWave)
}

func (g *Game) startDaily() {
	key := dailyKey(time.Now())
	g.startRun(false)
	g.w = NewDailyWorld(g.meta, key, g.sfx)
	g.meta.Run = g.w.ToSave()
	g.cashShown = g.w.cash
	g.lastWave = g.w.wave
	g.meta.Save()
}

func (g *Game) finishRun() {
	w := g.w
	if w.daily != "" {
		if g.meta.DailyBest == nil {
			g.meta.DailyBest = map[string]int{}
		}
		g.meta.DailyBest[w.daily] = max(g.meta.DailyBest[w.daily], w.wave)
	}
	c := w.PendingCores()
	g.awarded = c
	g.meta.Cores += c
	g.meta.CoresTotal += c
	g.meta.Runs++
	g.meta.Run = nil
	g.labGain = c
	g.meta.PlayTime += w.time
	g.awardMilestones()
	g.meta.Save()
	g.ov = OvResults
}

func (g *Game) saveAll() {
	if g.w != nil && !g.w.over && g.awarded < 0 {
		g.meta.Run = g.w.ToSave()
	}
	g.meta.Save()
}

// ---------- Update ----------

func (g *Game) Update() error {
	g.t += 1.0 / 60
	x, y := ebiten.CursorPosition()
	g.mx, g.my = float64(x), float64(y)
	if dbgMouse.X >= 0 {
		g.mx, g.my = dbgMouse.X, dbgMouse.Y
	}
	g.click = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	g.rclick = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	g.down = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if g.updatePad() {
		g.click = true
	}
	if !g.down {
		g.drag = -1
	}
	if g.scene != SceneGame || g.ov != OvNone {
		g.padMenu = false
	}
	g.debugUpdate()
	if ebiten.IsWindowBeingClosed() {
		g.saveAll()
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		g.meta.Set.Fullscreen = !g.meta.Set.Fullscreen
		g.applySettings(true)
	}
	if g.toastT > 0 {
		g.toastT -= 1.0 / 60
	}
	if g.tipT > 0 {
		g.tipT -= 1.0 / 60
	}
	g.updateMilestoneBanner()
	g.updateParts()
	if g.settings {
		g.updateSettings()
		if g.scene == SceneGame && g.w != nil && !g.paused && g.ov == OvNone {
			// keep simulating behind settings only when explicitly unpaused
		}
		return nil
	}
	inMenu := g.scene != SceneGame
	g.snd.UpdateMusic(inMenu, !inMenu && g.w != nil && g.w.bossAlive() && !g.w.over)
	switch g.scene {
	case SceneTitle:
		return g.updateTitle()
	case SceneHub:
		g.updateHub()
	case SceneGame:
		g.updateGame()
	}
	return nil
}

func (g *Game) updateParts() {
	n := 0
	for i := range g.parts {
		p := &g.parts[i]
		p.Life -= 1.0 / 60
		p.Pos = p.Pos.Add(p.Vel.Mul(1.0 / 60))
		p.Vel = p.Vel.Mul(0.94)
		if p.Life > 0 {
			g.parts[n] = *p
			n++
		}
	}
	g.parts = g.parts[:n]
}

func (g *Game) celebrate(p Vec, c color.RGBA) {
	for j := 0; j < 30; j++ {
		a := rand.Float64() * math.Pi * 2
		s := 80 + rand.Float64()*220
		l := 0.4 + rand.Float64()*0.5
		g.parts = append(g.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: 2 + rand.Float64()*2, Col: c})
	}
	g.parts = append(g.parts, Particle{Pos: p, Life: 0.45, Max: 0.45, Size: 90, Col: c, Ring: true})
}

func (g *Game) updateGame() {
	w := g.w
	jp := inpututil.IsKeyJustPressed
	switch g.ov {
	case OvResults:
		w.Step()
		g.consumeEvents()
		g.updateVisuals()
		a, b := resultsBtns()
		if g.click && a.In(g.mx, g.my) || jp(ebiten.KeyEnter) {
			g.sfx(SfxClick)
			g.startRun(false)
		} else if g.click && b.In(g.mx, g.my) {
			g.sfx(SfxClick)
			g.w = nil
			g.scene = SceneHub
			g.ov = OvNone
		}
		return
	case OvVictory:
		if g.click || jp(ebiten.KeyEnter) || jp(ebiten.KeyEscape) {
			g.ov = OvNone
			g.sfx(SfxClick)
		}
		return
	case OvHelp:
		if g.click || jp(ebiten.KeyEscape) || jp(ebiten.KeySpace) || jp(ebiten.KeyEnter) {
			g.ov = OvNone
			g.meta.SeenHelp = true
			g.sfx(SfxClick)
		}
		return
	case OvConfirmEnd:
		a, b := confirmBtns()
		if g.click && a.In(g.mx, g.my) || jp(ebiten.KeyEnter) {
			g.finishRun()
			g.sfx(SfxUpgrade)
		} else if g.click && b.In(g.mx, g.my) || jp(ebiten.KeyEscape) {
			g.ov = OvMenu
			g.sfx(SfxClick)
		}
		return
	case OvMenu:
		bs := menuBtns()
		switch {
		case jp(ebiten.KeyEscape) || g.click && bs[0].In(g.mx, g.my):
			g.ov = OvNone
		case g.click && bs[1].In(g.mx, g.my):
			g.settings = true
		case g.click && bs[2].In(g.mx, g.my):
			g.ov = OvHelp
		case g.click && bs[3].In(g.mx, g.my):
			g.ov = OvConfirmEnd
		case g.click && bs[4].In(g.mx, g.my):
			g.saveAll()
			g.scene = SceneTitle
			g.ov = OvNone
		default:
			return
		}
		g.sfx(SfxClick)
		return
	}

	// keys
	if jp(ebiten.KeyEscape) || g.padMenu {
		g.padMenu = false
		g.ov = OvMenu
		g.sfx(SfxClick)
		return
	}
	if w.drafting {
		g.updateDraft()
		g.consumeEvents()
		g.updateVisuals()
		return
	}
	if g.pressed("od") {
		if w.ActivateOD() {
			g.flash = 0.25
			g.hitstop = 3
		} else {
			g.sfx(SfxError)
		}
	}
	if jp(ebiten.KeyP) || g.pressed("pause") {
		g.paused = !g.paused
	}
	if g.pressed("speed") {
		g.cycleSpeed()
	}
	if g.pressed("target") {
		g.cycleTarget()
	}
	for i, k := range []string{"tab1", "tab2", "tab3"} {
		if g.pressed(k) {
			g.tab = i
			g.sfx(SfxClick)
		}
	}
	if g.pressed("buy") {
		ns := []int{1, 10, 100, -1}
		for i, n := range ns {
			if n == g.buyN {
				g.buyN = ns[(i+1)%4]
				break
			}
		}
		g.sfx(SfxClick)
	}
	if g.click {
		g.gameClick()
	}
	if g.pressed("strike") {
		g.tryStrike()
	}
	if g.pressed("frame") {
		if !w.SetFrame((w.frameID + 1) % NumFrame) {
			g.sfx(SfxError)
		}
	}

	if !g.paused {
		if g.hitstop > 0 {
			g.hitstop--
		} else {
			for i := 0; i < g.meta.Speed; i++ {
				w.Step()
			}
		}
	}
	g.consumeEvents()
	g.updateVisuals()
	if !g.meta.Won && w.tier == len(tierDefs)-1 && w.wave >= VictoryWave && !w.over {
		g.meta.Won = true
		g.ov = OvVictory
		g.awardMilestones()
		g.meta.Save()
		g.sfx(SfxBossDie)
	}
	if w.over && g.awarded < 0 {
		g.finishRun()
		g.sfx(SfxBossDie)
	}
	if !w.over && w.wave != g.lastSaveW {
		g.lastSaveW = w.wave
		g.saveAll()
		g.awardMilestones()
	}
	g.gameTips()
}

func (g *Game) gameTips() {
	w := g.w
	if w.over {
		return
	}
	switch {
	case g.meta.Runs == 0 && w.wave == 1:
		g.tip(TipBuy, "Spend CASH on DAMAGE and HEALTH in the panel on the right")
	case w.wave >= 4 && w.frameSwaps == 0 && g.meta.Runs < 3:
		g.tip(TipFrame, "TOWER FRAMES: press [C] or click SGE / RPD / BLW to change stance")
	case len(w.caches) > 0:
		g.tip(TipCacheSeen, "SUPPLY CACHE spotted! Click it before it leaves the arena")
	case w.wave >= 2 && w.StrikeReady():
		g.tip(TipStrikeReady, "ORBITAL STRIKE ready: click anywhere in the arena to call it in")
	case w.od >= 1:
		g.tip(TipOD, "OVERDRIVE charged! Press [E] or click the gauge to unleash it")
	case w.isBossWave(w.wave) && w.bossAlive():
		g.tip(TipBoss, "Each boss type has a mechanic - watch for its warning signs")
	}
	if w.drafting {
		g.tip(TipDraft, "OVERCLOCK: pick one card. Cards stack and combine with modules")
	}
	for _, e := range w.enemies {
		if e.Elite {
			g.tip(TipElite, "ELITES are tougher and carry an affix - but pay 4x cash")
			break
		}
	}
}

func (g *Game) tryStrike() {
	w := g.w
	p := Vec{g.mx, g.my}
	if w.CallStrike(p) {
		g.tip(TipStrike, "Strikes stun regular enemies for a moment - aim at packs and elites")
	} else if g.mx < ArenaW && g.my > ArenaY && !w.StrikeReady() && w.strikeT <= 0 {
		g.sfx(SfxError)
	}
}

func strikeBtn() R     { return R{ArenaW/2 + 6, ScreenH - 50, 160, 40} }
func frameBtn(i int) R { return R{12 + float64(i)*50, ScreenH - 78, 46, 24} }

func draftCard(i, n int) R {
	cw := math.Min(236, (ArenaW-80)/float64(n)-14)
	total := float64(n)*cw + float64(n-1)*16
	x := ArenaX + (ArenaW-total)/2 + float64(i)*(cw+16)
	return R{x, ArenaY + 150, cw, 300}
}

func draftRerollBtn() R { return R{ArenaW/2 - 210, ArenaY + 476, 200, 40} }
func draftAutoBtn() R   { return R{ArenaW/2 + 10, ArenaY + 476, 200, 40} }
func odBtn() R          { return R{ArenaW/2 - 166, ScreenH - 50, 160, 40} }

func (g *Game) updateDraft() {
	w := g.w
	n := len(w.draft)
	for i, k := range []string{"tab1", "tab2", "tab3", "card4"} {
		if i < n && (g.pressed(k) || g.click && draftCard(i, n).In(g.mx, g.my)) {
			w.pick(i)
			g.flash = 0.2
			g.saveAll()
			g.awardMilestones()
			return
		}
	}
	if g.pressed("reroll") || g.click && draftRerollBtn().In(g.mx, g.my) {
		if w.reroll() {
			g.sfx(SfxClick)
		} else {
			g.sfx(SfxError)
		}
	}
	if g.click && draftAutoBtn().In(g.mx, g.my) {
		if !g.meta.Has("w_autodraft") {
			g.toast("Unlock Auto-Draft in the Workshop")
			g.sfx(SfxError)
		} else {
			g.meta.AutoDraft = !g.meta.AutoDraft
			g.sfx(SfxClick)
		}
	}
	w.draftT += 1.0 / 60
	if g.meta.Has("w_autodraft") && g.meta.AutoDraft && w.draftT > 6 {
		w.autoPick()
		g.saveAll()
		g.awardMilestones()
	}
}

func (g *Game) cycleTarget() {
	g.meta.TargetMode = (g.meta.TargetMode + 1) % NumTgt
	g.w.lock = nil
	g.sfx(SfxClick)
}

func (g *Game) cycleSpeed() {
	opts := []int{1, 2, 3, 5}
	for i, s := range opts {
		if s == g.meta.Speed {
			n := opts[(i+1)%len(opts)]
			if n > g.meta.MaxSpeed() {
				n = 1
			}
			g.meta.Speed = n
			break
		}
	}
	g.sfx(SfxClick)
}

func (g *Game) gameClick() {
	w := g.w
	mx, my := g.mx, g.my
	for i, r := range speedBtns() {
		if r.In(mx, my) {
			if i == 0 {
				g.paused = !g.paused
			} else {
				s := []int{1, 2, 3, 5}[i-1]
				if s <= g.meta.MaxSpeed() {
					g.meta.Speed, g.paused = s, false
				} else {
					g.toast("Unlock faster speeds in the Workshop")
					g.sfx(SfxError)
					return
				}
			}
			g.sfx(SfxClick)
			return
		}
	}
	if odBtn().In(mx, my) {
		if w.ActivateOD() {
			g.flash = 0.25
			g.hitstop = 3
		} else {
			g.toast("Overdrive charges as you destroy enemies")
			g.sfx(SfxError)
		}
		return
	}
	setB, menuB := topIcons()
	if setB.In(mx, my) {
		g.settings = true
		g.sfx(SfxClick)
		return
	}
	if menuB.In(mx, my) {
		g.ov = OvMenu
		g.sfx(SfxClick)
		return
	}
	for i := 0; i < 3; i++ {
		if tabBtn(i).In(mx, my) {
			g.tab = i
			g.sfx(SfxClick)
			return
		}
	}
	for i, n := range []int{1, 10, 100, -1} {
		if buyBtn(i).In(mx, my) {
			g.buyN = n
			g.sfx(SfxClick)
			return
		}
	}
	if autoTabBtn().In(mx, my) {
		if !g.meta.Has("w_auto") {
			g.toast("Unlock Auto-Buy in the Workshop")
			g.sfx(SfxError)
			return
		}
		g.meta.AutoTab[g.tab] = !g.meta.AutoTab[g.tab]
		g.sfx(SfxClick)
		return
	}
	if targetBtn().In(mx, my) {
		g.cycleTarget()
		return
	}
	a, b := panelBottomBtns()
	if a.In(mx, my) {
		if !g.meta.Has("w_auto") {
			g.toast("Unlock Auto-Buy in the Workshop")
			g.sfx(SfxError)
			return
		}
		g.meta.AutoBuy = !g.meta.AutoBuy
		g.sfx(SfxClick)
		return
	}
	if b.In(mx, my) {
		g.ov = OvConfirmEnd
		g.sfx(SfxClick)
		return
	}
	for i := 0; i < NumFrame; i++ {
		if frameBtn(i).In(mx, my) {
			if !w.SetFrame(i) && i != w.frameID {
				g.toast("Frame is reconfiguring")
				g.sfx(SfxError)
			}
			return
		}
	}
	if strikeBtn().In(mx, my) {
		if !w.StrikeReady() {
			g.toast("Orbital Strike is recharging")
			g.sfx(SfxError)
		} else {
			g.toast("Click in the arena to aim the strike")
		}
		return
	}
	if mx < ArenaW && my > ArenaY {
		if w.CollectCache(Vec{mx, my}) >= 0 {
			g.tip(TipCache, "Caches drop cash, rerolls, Overdrive, Frenzy or a free strike")
			return
		}
		if !(mx < 330 && my < ArenaY+80) { // perk chip area
			g.tryStrike()
		}
		return
	}
	for i, u := range tabUpgs(g.tab) {
		if upgBtn(i).In(mx, my) {
			n := w.Buy(u, g.buyN)
			if n > 0 {
				g.sfx(SfxBuy)
				g.rowFlash[i] = 0.35
				r := upgBtn(i)
				g.parts = append(g.parts, Particle{Pos: Vec{r.X + r.W/2, r.Y + r.H/2}, Life: 0.3, Max: 0.3, Size: 50, Col: colGood, Ring: true})
			} else {
				g.sfx(SfxError)
			}
			return
		}
	}
}

func tabUpgs(tab int) []Upg {
	var out []Upg
	for u := Upg(0); u < NumUpg; u++ {
		if upgDefs[u].Tab == tab {
			out = append(out, u)
		}
	}
	return out
}

// ---------- Layout ----------

const PX = 840.0

func speedBtns() []R {
	var out []R
	for i := 0; i < 5; i++ {
		out = append(out, R{560 + float64(i)*52, 8, 48, 32})
	}
	return out
}
func topIcons() (R, R) { return R{ScreenW - 96, 8, 42, 32}, R{ScreenW - 50, 8, 42, 32} }
func tabBtn(i int) R   { return R{PX + 10 + float64(i)*143, 58, 138, 38} }
func buyBtn(i int) R   { return R{PX + 10 + float64(i)*62, 104, 58, 28} }
func autoTabBtn() R    { return R{PX + 266, 104, 164, 28} }
func upgRow(i int) R   { return R{PX + 10, 142 + float64(i)*70, 420, 64} }
func upgBtn(i int) R   { r := upgRow(i); return R{r.X + r.W - 140, r.Y + 8, 132, r.H - 16} }
func targetBtn() R     { return R{PX + 10, 634, 420, 32} }

func panelBottomBtns() (R, R) {
	return R{PX + 10, 672, 206, 40}, R{PX + 224, 672, 206, 40}
}
func resultsBtns() (R, R) { return R{ScreenW/2 - 250, 572, 240, 50}, R{ScreenW/2 + 10, 572, 240, 50} }
func confirmBtns() (R, R) { return R{ScreenW/2 - 210, 420, 200, 50}, R{ScreenW/2 + 10, 420, 200, 50} }
func menuBtns() []R {
	var out []R
	for i := 0; i < 5; i++ {
		out = append(out, R{ScreenW/2 - 150, 222 + float64(i)*60, 300, 48})
	}
	return out
}

// ---------- Title ----------

func titleBtns() []R {
	var out []R
	for i := 0; i < 4; i++ {
		out = append(out, R{ScreenW/2 - 170, 360 + float64(i)*66, 340, 54})
	}
	return out
}

func (g *Game) updateTitle() error {
	bs := titleBtns()
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	switch {
	case g.click && bs[0].In(g.mx, g.my) || enter:
		g.sfx(SfxBuy)
		if g.meta.Run != nil {
			g.startRun(true)
		} else if g.meta.Runs == 0 {
			g.startRun(false)
		} else {
			g.scene = SceneHub
		}
	case g.click && bs[1].In(g.mx, g.my):
		g.sfx(SfxClick)
		g.scene = SceneHub
	case g.click && bs[2].In(g.mx, g.my):
		g.sfx(SfxClick)
		g.settings = true
	case g.click && bs[3].In(g.mx, g.my) || inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.saveAll()
		return ebiten.Termination
	}
	return nil
}

func (g *Game) Layout(w, h int) (int, int) { return ScreenW, ScreenH }

func main() {
	ebiten.SetWindowSize(ScreenW, ScreenH)
	ebiten.SetWindowTitle("Neon Bastion")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowIcon(makeIcons())
	g := NewGame()
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}

// hoverEnemy reports whether the cursor is over an enemy (an enemy tooltip is open).
func (g *Game) hoverEnemy() bool {
	if g.w == nil || g.mx > ArenaW || g.my < ArenaY {
		return false
	}
	for _, e := range g.w.enemies {
		if !e.Dead && e.Pos.Dist(Vec{g.mx, g.my}) < e.Size+8 {
			return true
		}
	}
	return false
}
