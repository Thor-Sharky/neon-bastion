package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Scene int

const (
	SceneTitle Scene = iota
	SceneGame
	SceneLab
)

type Overlay int

const (
	OvNone Overlay = iota
	OvGameOver
	OvConfirm
	OvHelp
	OvMenu
)

type R struct{ X, Y, W, H float64 }

func (r R) In(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }

type Game struct {
	meta  *Meta
	snd   *Sound
	w     *World
	bg    *ebiten.Image
	fx    *ebiten.Image
	bloom *Bloom
	scene Scene
	ov    Overlay

	speed      int
	paused     bool
	placing    TowerKind
	selected   *Tower
	hoverShop  TowerKind
	aimOrbital bool

	mx, my        float64
	click, rclick bool
	t             float64

	awarded    float64
	lastSaveW  int
	toastMsg   string
	toastT     float64
	labParts   []Particle
	labGain    float64
	titleParts []Particle
	radialT    float64
	labHover   int
	ov2        *Overlays
	frameAcc   float64
}

func NewGame() *Game {
	g := &Game{meta: loadMeta(), fx: ebiten.NewImage(ScreenW, ScreenH), bloom: NewBloom(), ov2: makeOverlays(), labHover: -1, speed: 1, placing: -1, hoverShop: -1}
	g.snd = NewSound(g.meta.Sfx, g.meta.Music)
	return g
}

func (g *Game) sfx(s Sfx) { g.snd.Play(s) }

func (g *Game) toast(s string) { g.toastMsg, g.toastT = s, 2.2 }

// ---------- Run management ----------

func (g *Game) startRun(resume bool) {
	if resume && g.meta.Run != nil {
		g.w = LoadWorld(g.meta, g.meta.Run, g.sfx)
	} else {
		g.w = NewWorld(g.meta, g.meta.Sector, g.sfx)
		g.meta.Run = g.w.ToSave()
	}
	g.bg = makeBackground(g.w)
	g.scene = SceneGame
	g.ov = OvNone
	g.selected, g.placing, g.aimOrbital = nil, -1, false
	g.awarded = -1
	g.paused = false
	g.lastSaveW = g.w.wave
	if g.speed > g.maxSpeed() {
		g.speed = 1
	}
	if !g.meta.SeenHelp {
		g.ov = OvHelp
	}
	g.meta.Save()
}

func (g *Game) endRun() {
	w := g.w
	c := w.PendingCores()
	g.meta.Cores += c
	g.meta.CoresTotal += c
	g.meta.Runs++
	g.meta.Run = nil
	g.labGain = c
	g.meta.Save()
	g.w = nil
	g.scene = SceneLab
	g.ov = OvNone
	g.sfx(SfxUpgrade)
}

func (g *Game) saveAll() {
	if g.w != nil && !g.w.over {
		g.meta.Run = g.w.ToSave()
	}
	g.meta.Save()
}

func (g *Game) maxSpeed() int {
	switch {
	case g.meta.Has("speed5"):
		return 5
	case g.meta.Has("speed3"):
		return 3
	}
	return 2
}

// ---------- Update ----------

func (g *Game) Update() error {
	g.t += 1.0 / 60
	g.debugUpdate()
	x, y := ebiten.CursorPosition()
	g.mx, g.my = float64(x), float64(y)
	g.click = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	g.rclick = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	if ebiten.IsWindowBeingClosed() {
		g.saveAll()
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.meta.Music = !g.meta.Music
		g.snd.SetMusic(g.meta.Music)
	}
	if g.toastT > 0 {
		g.toastT -= 1.0 / 60
	}
	switch g.scene {
	case SceneTitle:
		return g.updateTitle()
	case SceneLab:
		g.updateLab()
	case SceneGame:
		g.updateGame()
	}
	return nil
}

func (g *Game) updateGame() {
	w := g.w
	switch g.ov {
	case OvGameOver:
		w.Step()
		if g.click && gameOverBtn().In(g.mx, g.my) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.sfx(SfxClick)
			g.w = nil
			g.scene = SceneLab
			g.ov = OvNone
		}
		return
	case OvConfirm:
		yes, no := confirmBtns()
		if g.click && yes.In(g.mx, g.my) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.endRun()
		} else if g.click && no.In(g.mx, g.my) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.sfx(SfxClick)
			g.ov = OvNone
		}
		return
	case OvHelp:
		if g.click || inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.ov = OvNone
			g.meta.SeenHelp = true
			g.sfx(SfxClick)
		}
		return
	case OvMenu:
		bs := menuBtns()
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.click && bs[0].In(g.mx, g.my) {
			g.ov = OvNone
			g.sfx(SfxClick)
		} else if g.click && bs[1].In(g.mx, g.my) {
			g.ov = OvHelp
		} else if g.click && bs[2].In(g.mx, g.my) {
			g.saveAll()
			g.scene = SceneLab
			g.ov = OvNone
			g.sfx(SfxClick)
		} else if g.click && bs[3].In(g.mx, g.my) {
			g.saveAll()
			g.scene = SceneTitle
			g.ov = OvNone
			g.sfx(SfxClick)
		}
		return
	}

	g.handleKeys()
	if g.click {
		g.handleClick()
	}
	if g.rclick {
		g.placing, g.selected, g.aimOrbital = -1, nil, false
	}

	if !g.paused {
		for i := 0; i < g.speed; i++ {
			w.Step()
		}
	}
	if g.selected != nil && w.grid[g.selected.GX][g.selected.GY] != g.selected {
		g.selected = nil
	}
	if w.over && g.awarded < 0 {
		c := w.PendingCores()
		g.awarded = c
		g.meta.Cores += c
		g.meta.CoresTotal += c
		g.meta.Runs++
		g.meta.Run = nil
		g.labGain = c
		g.meta.Save()
		g.ov = OvGameOver
		g.sfx(SfxBossDie)
	}
	if !w.inWave && !w.over && w.wave != g.lastSaveW {
		g.lastSaveW = w.wave
		g.saveAll()
	}
}

func (g *Game) handleKeys() {
	w := g.w
	jp := inpututil.IsKeyJustPressed
	for i := 0; i < int(NumTowers); i++ {
		if jp(ebiten.Key1 + ebiten.Key(i)) {
			g.selectShop(TowerKind(i))
		}
	}
	if jp(ebiten.KeySpace) {
		g.nextWave()
	}
	if jp(ebiten.KeyEscape) {
		if g.placing >= 0 || g.selected != nil || g.aimOrbital {
			g.placing, g.selected, g.aimOrbital = -1, nil, false
		} else {
			g.ov = OvMenu
		}
	}
	if jp(ebiten.KeyP) {
		g.paused = !g.paused
	}
	if jp(ebiten.KeyF) {
		g.cycleSpeed()
	}
	if jp(ebiten.KeyA) {
		g.meta.AutoWave = !g.meta.AutoWave
		g.sfx(SfxClick)
	}
	if jp(ebiten.KeyH) {
		g.ov = OvHelp
	}
	if jp(ebiten.KeyQ) {
		g.toggleOrbital()
	}
	if jp(ebiten.KeyE) {
		g.doOverclock()
	}
	if g.selected != nil {
		if jp(ebiten.KeyU) {
			g.upgradeSelected(false)
		}
		if jp(ebiten.KeyT) {
			g.cycleTarget()
		}
		if jp(ebiten.KeyDelete) || jp(ebiten.KeyBackspace) {
			w.Sell(g.selected)
			g.selected = nil
		}
	}
}

func (g *Game) cycleSpeed() {
	opts := []int{1, 2, 3, 5}
	for i, s := range opts {
		if s == g.speed {
			n := opts[(i+1)%len(opts)]
			if n > g.maxSpeed() {
				n = 1
			}
			g.speed = n
			break
		}
	}
	g.sfx(SfxClick)
}

func (g *Game) nextWave() {
	if g.w.CanStartWave() {
		g.w.StartWave()
	} else {
		g.sfx(SfxError)
	}
}

func (g *Game) selectShop(k TowerKind) {
	if !g.meta.Has(towerDefs[k].Unlock) {
		g.toast("Unlock " + towerDefs[k].Name + " in the Research Lab")
		g.sfx(SfxError)
		return
	}
	if g.placing == k {
		g.placing = -1
		return
	}
	g.placing = k
	g.selected = nil
	g.aimOrbital = false
	g.sfx(SfxClick)
}

func (g *Game) toggleOrbital() {
	w := g.w
	if !g.meta.Has("orbital") {
		g.toast("Unlock Orbital Strike in the Research Lab")
		g.sfx(SfxError)
		return
	}
	if w.orbitalCD > 0 {
		g.sfx(SfxError)
		return
	}
	g.aimOrbital = !g.aimOrbital
	g.placing = -1
}

func (g *Game) doOverclock() {
	if !g.meta.Has("overclock") {
		g.toast("Unlock Overclock in the Research Lab")
		g.sfx(SfxError)
		return
	}
	if !g.w.Overclock() {
		g.sfx(SfxError)
	}
}

func (g *Game) upgradeSelected(max bool) {
	t := g.selected
	n := 0
	for g.w.Upgrade(t) {
		n++
		if !max || n > 1000 {
			break
		}
	}
	if n > 0 {
		g.sfx(SfxUpgrade)
	} else {
		g.sfx(SfxError)
	}
}

func (g *Game) cycleTarget() {
	if g.selected.Kind == TFrost || g.selected.Kind == TMint {
		return
	}
	g.selected.Mode = (g.selected.Mode + 1) % 4
	g.sfx(SfxClick)
}

func mouseCell(mx, my float64) (int, int, bool) {
	if mx < MapX || my < MapY || mx >= MapX+MapW || my >= MapY+MapH {
		return 0, 0, false
	}
	return int((mx - MapX) / Tile), int((my - MapY) / Tile), true
}

func (g *Game) handleClick() {
	w := g.w
	mx, my := g.mx, g.my
	// radial menu around selected tower takes priority
	if g.selected != nil {
		for i, p := range radialNodes(g.selected) {
			if p.Dist(Vec{mx, my}) <= RadialR {
				switch i {
				case 0:
					g.upgradeSelected(false)
				case 1:
					g.upgradeSelected(true)
				case 2:
					w.Sell(g.selected)
					g.selected = nil
				case 3:
					g.cycleTarget()
				}
				return
			}
		}
	}
	// top bar
	sp := speedBtns()
	for i, r := range sp {
		if r.In(mx, my) {
			if i == 0 {
				g.paused = !g.paused
			} else {
				s := []int{1, 2, 3, 5}[i-1]
				if s <= g.maxSpeed() {
					g.speed, g.paused = s, false
				} else {
					g.toast("Unlock faster speeds in the Research Lab")
					g.sfx(SfxError)
					return
				}
			}
			g.sfx(SfxClick)
			return
		}
	}
	sfxB, musB, menuB := topRightBtns()
	if sfxB.In(mx, my) {
		g.meta.Sfx = !g.meta.Sfx
		g.snd.sfxOn = g.meta.Sfx
		g.sfx(SfxClick)
		return
	}
	if musB.In(mx, my) {
		g.meta.Music = !g.meta.Music
		g.snd.SetMusic(g.meta.Music)
		return
	}
	if menuB.In(mx, my) {
		g.ov = OvMenu
		g.sfx(SfxClick)
		return
	}
	// honeycomb shop
	for k := TowerKind(0); k < NumTowers; k++ {
		c := shopHex(k)
		if inHex(mx, my, c.X, c.Y, HexR) {
			g.selectShop(k)
			return
		}
	}
	for i, d := range abilityDials() {
		if d.Dist(Vec{mx, my}) <= DialR+8 {
			if i == 0 {
				g.toggleOrbital()
			} else {
				g.doOverclock()
			}
			return
		}
	}
	nw, aw := waveBtns()
	if nw.In(mx, my) {
		g.nextWave()
		return
	}
	if aw.In(mx, my) {
		g.meta.AutoWave = !g.meta.AutoWave
		g.sfx(SfxClick)
		return
	}
	au, asc := bottomBtns()
	if au.In(mx, my) {
		if !g.meta.Has("autoupg") {
			g.toast("Unlock the Auto-Upgrader in the Research Lab")
			g.sfx(SfxError)
		} else {
			g.meta.AutoUpg = !g.meta.AutoUpg
			g.sfx(SfxClick)
		}
		return
	}
	if asc.In(mx, my) {
		if w.wave >= 10 {
			g.ov = OvConfirm
			g.sfx(SfxClick)
		} else {
			g.toast("Ascension is available from wave 10")
			g.sfx(SfxError)
		}
		return
	}
	// map
	gx, gy, ok := mouseCell(mx, my)
	if !ok {
		return
	}
	if g.aimOrbital {
		if w.Orbital(Vec{mx, my}) {
			g.aimOrbital = false
		}
		return
	}
	if t := w.grid[gx][gy]; t != nil {
		if g.selected == t {
			g.selected = nil
		} else {
			g.selected = t
			g.radialT = 0
		}
		g.placing = -1
		g.sfx(SfxClick)
		return
	}
	if g.placing >= 0 {
		if !w.CanPlace(gx, gy) {
			g.sfx(SfxError)
			return
		}
		if w.gold < w.buildCost(g.placing) {
			g.toast("Not enough credits")
			g.sfx(SfxError)
			return
		}
		w.Place(g.placing, gx, gy)
		if !ebiten.IsKeyPressed(ebiten.KeyShift) {
			g.placing = -1
		}
		return
	}
	g.selected = nil
}

// ---------- Layout ----------

const (
	PX      = 960.0
	HexR    = 39.0
	HexS    = 42.0
	DialR   = 22.0
	RadialR = 19.0
)

func speedBtns() []R {
	var out []R
	for i := 0; i < 5; i++ {
		out = append(out, R{712 + float64(i)*48.6, 8, 46, 32})
	}
	return out
}
func topRightBtns() (R, R, R) {
	return R{PX + 182, 8, 40, 32}, R{PX + 226, 8, 40, 32}, R{PX + 270, 8, 44, 32}
}

func shopHex(k TowerKind) Vec {
	cx, cy := PX+160, 196.0
	dx, dy := math.Sqrt(3)*HexS, 1.5*HexS
	offs := []Vec{{0, 0}, {-dx / 2, -dy}, {dx / 2, -dy}, {dx, 0}, {dx / 2, dy}, {-dx / 2, dy}, {-dx, 0}}
	return Vec{cx + offs[k].X, cy + offs[k].Y}
}

func dossierBox() R { return R{PX + 8, 306, 304, 252} }
func abilityDials() []Vec {
	return []Vec{{PX + 38, 592}, {PX + 194, 592}}
}
func waveBtns() (R, R)   { return R{PX + 8, 626, 232, 40}, R{PX + 246, 626, 66, 40} }
func bottomBtns() (R, R) { return R{PX + 8, 674, 150, 38}, R{PX + 164, 674, 148, 38} }

// four action nodes arranged on an arc facing the map interior
func radialNodes(t *Tower) []Vec {
	ctr := Vec{MapX + MapW/2, MapY + MapH/2}
	base := math.Atan2(ctr.Y-t.Pos.Y, ctr.X-t.Pos.X)
	if t.Pos.Dist(ctr) < 60 {
		base = -math.Pi / 2
	}
	angs := []float64{-1.35, -0.45, 0.45, 1.35}
	out := make([]Vec, 4)
	for i, a := range angs {
		aa := base + a
		out[i] = Vec{t.Pos.X + math.Cos(aa)*62, t.Pos.Y + math.Sin(aa)*62}
	}
	return out
}

func gameOverBtn() R      { return R{ScreenW/2 - 140, 470, 280, 52} }
func confirmBtns() (R, R) { return R{ScreenW/2 - 210, 430, 200, 50}, R{ScreenW/2 + 10, 430, 200, 50} }
func menuBtns() []R {
	var out []R
	for i := 0; i < 4; i++ {
		out = append(out, R{ScreenW/2 - 150, 250 + float64(i)*64, 300, 50})
	}
	return out
}

// ---------- Title ----------

func titleBtns() []R {
	var out []R
	for i := 0; i < 3; i++ {
		out = append(out, R{ScreenW/2 - 170, 380 + float64(i)*72, 340, 58})
	}
	return out
}

func (g *Game) updateTitle() error {
	if len(g.titleParts) < 120 {
		c := []color.RGBA{colAccent, colCore, {255, 70, 220, 255}, colGold}[rand.Intn(4)]
		l := 4 + rand.Float64()*4
		g.titleParts = append(g.titleParts, Particle{Pos: Vec{rand.Float64() * ScreenW, ScreenH + 10}, Vel: Vec{(rand.Float64() - 0.5) * 20, -20 - rand.Float64()*60}, Life: l, Max: l, Size: 1 + rand.Float64()*3, Col: c})
	}
	n := 0
	for i := range g.titleParts {
		p := &g.titleParts[i]
		p.Life -= 1.0 / 60
		p.Pos = p.Pos.Add(p.Vel.Mul(1.0 / 60))
		if p.Life > 0 {
			g.titleParts[n] = *p
			n++
		}
	}
	g.titleParts = g.titleParts[:n]
	bs := titleBtns()
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	if g.click && bs[0].In(g.mx, g.my) || enter {
		g.sfx(SfxBuild)
		if g.meta.Run != nil {
			g.startRun(true)
		} else if g.meta.Runs == 0 {
			g.startRun(false)
		} else {
			g.scene = SceneLab
		}
	} else if g.click && bs[1].In(g.mx, g.my) {
		g.sfx(SfxClick)
		g.scene = SceneLab
	} else if g.click && bs[2].In(g.mx, g.my) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.saveAll()
		return ebiten.Termination
	}
	return nil
}

// ---------- Lab ----------

func (g *Game) updateLab() {
	n := 0
	for i := range g.labParts {
		p := &g.labParts[i]
		p.Life -= 1.0 / 60
		p.Pos = p.Pos.Add(p.Vel.Mul(1.0 / 60))
		p.Vel = p.Vel.Mul(0.94)
		if p.Life > 0 {
			g.labParts[n] = *p
			n++
		}
	}
	g.labParts = g.labParts[:n]
	if g.labGain > 0 {
		g.labGain -= 0 // shown until leaving
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.click && labBackBtn().In(g.mx, g.my) {
		g.sfx(SfxClick)
		g.scene = SceneTitle
		g.labGain = 0
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || g.click && deployBtn().In(g.mx, g.my) {
		g.labGain = 0
		g.sfx(SfxWave)
		g.startRun(g.meta.Run != nil)
		return
	}
	if !g.click {
		return
	}
	for i := range sectors {
		if sectorBtn(i).In(g.mx, g.my) {
			if g.meta.Run != nil {
				g.toast("Finish or ascend your current run first")
				g.sfx(SfxError)
			} else if g.meta.SectorUnlocked(i) {
				g.meta.Sector = i
				g.sfx(SfxClick)
			} else {
				g.sfx(SfxError)
			}
			return
		}
	}
	id := labHit(g.mx, g.my)
	if id == "" {
		return
	}
	d := metaDefs[metaIndex(id)]
	l := g.meta.L(d.ID)
	if d.Max > 0 && l >= d.Max {
		g.sfx(SfxError)
		return
	}
	if !g.labAvailable(id) {
		g.toast("Requires " + metaDefs[metaIndex(labPrereq(id))].Name)
		g.sfx(SfxError)
		return
	}
	c := metaCost(d, l)
	if g.meta.Cores < c {
		g.toast("Not enough cores")
		g.sfx(SfxError)
		return
	}
	g.meta.Cores -= c
	g.meta.Levels[d.ID]++
	g.meta.Save()
	g.sfx(SfxUpgrade)
	for j := 0; j < 36; j++ {
		a := rand.Float64() * math.Pi * 2
		s := 80 + rand.Float64()*240
		l := 0.4 + rand.Float64()*0.5
		g.labParts = append(g.labParts, Particle{Pos: Vec{g.mx, g.my}, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: 2 + rand.Float64()*2, Col: colCore})
	}
	g.labParts = append(g.labParts, Particle{Pos: Vec{g.mx, g.my}, Life: 0.45, Max: 0.45, Size: 90, Col: colCore, Ring: true})
}

func (g *Game) Layout(w, h int) (int, int) { return ScreenW, ScreenH }

func main() {
	ebiten.SetWindowSize(ScreenW, ScreenH)
	ebiten.SetWindowTitle("Neon Bastion - Tower Defense Incremental")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowIcon(makeIcons())
	g := NewGame()
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}
