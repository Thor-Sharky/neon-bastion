package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strings"
)

const (
	dt      = 1.0 / 60.0
	ScreenW = 1280
	ScreenH = 720
	ArenaX  = 0.0
	ArenaY  = 48.0
	ArenaW  = 840.0
	ArenaH  = 672.0
	TowerR  = 50.0
	WaveLen = 24.0
	OrbitR  = 104.0
)

var TowerPos = Vec{ArenaX + ArenaW/2, ArenaY + ArenaH/2}

type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec      { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec      { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(s float64) Vec  { return Vec{a.X * s, a.Y * s} }
func (a Vec) Len() float64       { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func (a Vec) Norm() Vec {
	l := a.Len()
	if l == 0 {
		return Vec{}
	}
	return Vec{a.X / l, a.Y / l}
}

type Enemy struct {
	Kind    EnemyKind
	Pos     Vec
	HP      float64
	MaxHP   float64
	Dmg     float64
	Speed   float64
	Cash    float64
	Size    float64
	AtkCD   float64
	Hit     float64
	HitCD   float64 // hit flash cooldown so constant fire never whites a unit out
	badge   bool    // draw this elite's affix badge in the late pass
	pips    bool    // draw this elite's corner pips in the late pass
	SlowF   float64
	SlowT   float64
	OrbT    float64
	Pending float64 // damage already in flight toward this enemy
	Spin    float64
	Age     float64
	Dead    bool
	Boss    bool
	Ranged  bool

	Elite     bool
	Affix     int
	Shield    float64 // elite shield, absorbs damage first
	MaxShield float64
	Gen       int // split generation
	BossType  int
	Phase     float64 // ability timer
	Tele      float64 // juggernaut telegraph
	Dash      float64 // juggernaut charge
	DashDir   Vec
	Barrier   float64 // warden barrier
	Blink     float64 // phaser blink flash
}

type Proj struct {
	Pos    Vec
	Vel    Vec
	Target *Enemy
	Dmg    float64
	Speed  float64
	Splash float64
	Bounce int
	Pierce int
	Kind   int // 0 bolt, 1 missile, 2 enemy shot
	Col    color.RGBA
	Life   float64
	Dead   bool
	Trail  []Vec
	Pend   float64 // damage reserved on Target
}

type Particle struct {
	Pos, Vel Vec
	Life     float64
	Max      float64
	Size     float64
	Col      color.RGBA
	Ring     bool
	Shard    bool
	Rot      float64
	RotV     float64
}

// Decal is a scorch mark left on the floor by a destroyed enemy.
type Decal struct {
	Pos       Vec
	Life, Max float64
	Size      float64
	Col       color.RGBA
}

type FloatText struct {
	Pos  Vec
	Text string
	Life float64
	Col  color.RGBA
	Big  bool
	Crit bool
	Val  float64 // damage numbers: running total so nearby hits merge into one figure
	Tgt  *Enemy  // damage numbers stay centred over the unit they belong to
}

type Beam struct {
	Pts  []Vec
	Life float64
	Max  float64
	Col  color.RGBA
	W    float64
}

// Event is a visual cue emitted by the simulation for the renderer (grid ripples, coins...).
type EvKind int

const (
	EvShot EvKind = iota
	EvHit
	EvKill
	EvBlast
	EvPull
	EvBossDie
	EvCoin
	EvHurt
)

type Event struct {
	Kind EvKind
	Pos  Vec
	Mag  float64
}

type Spawn struct {
	Kind EnemyKind
	At   float64
}

type Sfx int

const (
	SfxShoot Sfx = iota
	SfxHit
	SfxZap
	SfxPop
	SfxCoin
	SfxBuy
	SfxUpgrade
	SfxHurt
	SfxWave
	SfxBossDie
	SfxBoom
	SfxClick
	SfxFrost
	SfxLaser
	SfxError
	SfxMissile
	NumSfx
)

// damage sources, for the run report
const (
	SrcTower = iota
	SrcOrbit
	SrcChain
	SrcNova
	SrcMissile
	SrcShock
	SrcShield
	SrcRay
	SrcHole
	SrcPerk
	SrcThorns
	SrcOD
	SrcStrike
	NumSrc
)

var srcNames = []string{"TOWER BOLTS", "ORBITAL BLADES", "ARC DISCHARGE", "CRYO NOVA", "SWARM MISSILES", "SHOCKWAVE", "AEGIS", "DEATH RAY", "SINGULARITY", "OVERCLOCKS", "THORNS & ARMOR", "OVERDRIVE", "ORBITAL STRIKE"}

func srcCol(s int) color.RGBA {
	switch {
	case s == SrcTower:
		return colAccent
	case s >= SrcOrbit && s <= SrcHole:
		return modDefs[s-SrcOrbit].Col
	case s == SrcPerk:
		return colMag
	case s == SrcThorns:
		return colGood
	case s == SrcStrike:
		return colWhite
	}
	return colOrange
}

// wave themes
const (
	ThNone = iota
	ThSwarm
	ThRush
	ThArmored
	ThElite
	ThPhase
	NumTheme
)

var themeNames = []string{"", "SWARM INCOMING", "RUSH WAVE", "ARMORED COLUMN", "ELITE SQUAD", "PHASE STORM"}

type World struct {
	meta  *Meta
	tier  int
	equip map[string]bool
	prot  [NumProto]bool

	lv      [NumUpg]int
	cash    float64
	hp      float64
	shield  float64
	shieldT float64
	barrier float64

	wave    int
	waveT   float64
	theme   int
	queue   []Spawn
	enemies []*Enemy
	projs   []*Proj
	parts   []Particle
	texts   []FloatText
	beams   []Beam

	atkCD   float64
	lock    *Enemy
	barrel  int
	angle   float64
	recoil  float64
	modCD   map[string]float64
	orbAng  float64
	rayT    float64
	rayAng  float64
	holeT   float64
	holePos Vec
	novaT   float64
	shockT  float64
	shock2T float64

	// overclocks
	perks      map[string]int
	perkLog    []string
	draft      []string
	drafting   bool
	draftT     float64
	draftsDone int
	rerolls    int

	// overdrive (active ability)
	od    float64
	odT   float64
	odMax float64

	// orbital strike (aimed active ability)
	strikeCD   float64
	strikeT    float64 // telegraph countdown
	strikePos  Vec
	strikeLeft int // remaining impacts (Cluster Strike)
	strikes    int

	frameID    int
	frameT     float64
	frameSwaps int
	adaptT     float64
	dpsHist    [180]float64 // damage dealt per step, ring buffer (3 s)
	dpsIdx     int
	dpsLast    float64

	decals []Decal

	caches   []*Cache
	cacheGot int
	frenzyT  float64

	focusTgt    *Enemy
	focusN      int
	shotN       int
	depth       int
	barrierUsed bool

	seed      int64
	bossOrder []int
	daily     string // date key when this is a Daily Ops run

	time       float64
	kills      int
	bossKills  int
	runCores   float64
	shake      float64
	hurtFlash  float64
	waveFlash  float64
	over       bool
	autoT      float64
	dmgDealt   float64
	dmgBy      [NumSrc]float64
	hurtWave   bool // took hull damage this wave
	flawless   int  // boss waves cleared without hull damage
	bossFlawOK bool
	killedBy   string
	odUses     int
	cashEarned float64

	events []Event

	sfx func(Sfx)
	rng *rand.Rand
}

func NewWorld(m *Meta, tier int, sfx func(Sfx)) *World {
	return newWorldSeeded(m, tier, rand.Int63(), m.Proto, "", sfx)
}

// NewDailyWorld starts today's Daily Ops run.
func NewDailyWorld(m *Meta, key string, sfx func(Sfx)) *World {
	return newWorldSeeded(m, dailyTier(m), dailySeed(key), dailyProtocols(key), key, sfx)
}

func newWorldSeeded(m *Meta, tier int, seed int64, prot [NumProto]bool, daily string, sfx func(Sfx)) *World {
	w := &World{meta: m, tier: tier, sfx: sfx, rng: rand.New(rand.NewSource(seed)), modCD: map[string]float64{}, perks: map[string]int{}, seed: seed}
	w.equip = map[string]bool{}
	for _, id := range m.Equipped() {
		w.equip[id] = true
	}
	w.prot = prot
	w.daily = daily
	w.bossOrder = shuffledBosses(rand.New(rand.NewSource(seed ^ 0x5bd1e995)))
	free := 2 * m.W("w_free")
	w.lv[UDamage] = free
	w.lv[UHealth] = free
	w.cash = m.StartCash()
	w.hp = w.maxHP()
	w.shield = w.maxShield()
	w.rerolls = 1 + m.W("w_reroll") + m.RerollBonus()
	if w.proto(PrBlind) {
		w.rerolls = 0
	}
	w.wave = 0
	w.nextWave()
	for _, md := range modDefs {
		w.modCD[md.ID] = 3 + w.rng.Float64()*3
	}
	return w
}

func LoadWorld(m *Meta, rs *RunSave, sfx func(Sfx)) *World {
	w := NewWorld(m, rs.Tier, sfx)
	for i := range w.lv {
		w.lv[i] = rs.Levels[i]
	}
	w.cash, w.kills, w.runCores = rs.Cash, rs.Kills, rs.Cores
	if rs.Seed != 0 {
		w.seed = rs.Seed
		w.bossOrder = shuffledBosses(rand.New(rand.NewSource(w.seed ^ 0x5bd1e995)))
	}
	if rs.Perks != nil {
		w.perks = map[string]int{}
		for k, v := range rs.Perks {
			if _, ok := perkIndex[k]; ok {
				w.perks[k] = v
			}
		}
		w.perkLog = append([]string(nil), rs.PerkLog...)
		w.draftsDone = len(w.perkLog)
		w.rerolls = rs.Rerolls
		w.prot = rs.Proto
	}
	w.od, w.time, w.bossKills = rs.OD, rs.Time, rs.BossKills
	defer func() { w.dpsLast = w.dmgDealt }()
	w.daily = rs.Daily
	for i := 0; i < len(rs.DmgBy) && i < NumSrc; i++ {
		w.dmgBy[i] = rs.DmgBy[i]
		w.dmgDealt += rs.DmgBy[i]
	}
	w.hp = w.maxHP()
	w.shield = w.maxShield()
	w.wave = rs.Wave - 1
	w.drafting = false
	w.nextWaveQuiet()
	if len(rs.Draft) > 0 {
		w.draft = append([]string(nil), rs.Draft...)
		w.drafting = true
	}
	return w
}

func (w *World) ToSave() *RunSave {
	rs := &RunSave{Tier: w.tier, Wave: w.wave, Cash: w.cash, Kills: w.kills, Cores: w.runCores,
		Seed: w.seed, Rerolls: w.rerolls, Daily: w.daily, Proto: w.prot, OD: w.od, Time: w.time, BossKills: w.bossKills}
	rs.Levels = append([]int(nil), w.lv[:]...)
	rs.Perks = map[string]int{}
	for k, v := range w.perks {
		rs.Perks[k] = v
	}
	rs.PerkLog = append([]string(nil), w.perkLog...)
	rs.DmgBy = append([]float64(nil), w.dmgBy[:]...)
	if w.drafting {
		rs.Draft = append([]string(nil), w.draft...)
	}
	return rs
}

func (w *World) modLv(id string) int {
	if !w.equip[id] {
		return 0
	}
	return w.meta.Mod(id)
}

func (w *World) proto(i int) bool { return w.prot[i] }

func (w *World) protoBonus() float64 {
	b := 0.0
	for i, on := range w.prot {
		if on {
			b += protoDefs[i].Bonus
		}
	}
	return b
}

// ---------- Stats ----------

func (w *World) L(u Upg) float64 { return float64(w.lv[u]) }

func growth(l float64) float64 { return (1 + 0.4*l) * math.Pow(1.03, l) }

func (w *World) statAt(u Upg, l float64) float64 {
	m := w.meta
	switch u {
	case UDamage:
		return breakMul(l) * 3 * growth(l) * m.DmgMul() * (1 + 0.25*w.perkF("heavy")) * (1 + 0.5*w.perkF("glass"))
	case URate:
		return (1 + 0.05*l) * (1 + 0.04*float64(m.W("w_rate"))) * (1 + 0.15*w.perkF("rapid")) / (1 + 0.08*w.perkF("heavy"))
	case UCritC:
		return 0.01 * l
	case UCritF:
		return 1.5 + 0.1*l + 0.1*float64(m.W("w_crit"))
	case URange:
		return (210 + 4*l + 5*float64(m.W("w_range"))) * (1 + 0.12*w.perkF("sniper"))
	case UMulti:
		return 0.01 * l
	case UBounce:
		return 0.02 * l
	case UHealth:
		v := breakMul(l) * 100 * growth(l) * m.HPMul() * (1 + 0.25*w.perkF("fortify")) * math.Pow(0.7, w.perkF("glass"))
		if w.proto(PrHull) {
			v *= 0.6
		}
		return v
	case URegen:
		return breakMul(l) * 1.0 * growth(l) * m.RegenMul() * (1 + 0.6*w.perkF("nanoforge"))
	case UDefense:
		return math.Min(0.7, 0.008*l+0.01*float64(m.W("w_def")))
	case UThorns:
		return 0.25 * l
	case ULifesteal:
		return 0.002 * l
	case UKnock:
		return 0.01 * l
	case UCash:
		return (1 + 0.06*l) * m.CashMul() * (1 + 0.2*w.perkF("bounty")) * w.cashProto()
	case UWaveCash:
		return 4 * l * cashScale(w.wave) * m.CashMul() * w.cashProto()
	case UInterest:
		return 0.01*l + 0.04*w.perkF("compound")
	case UCoreBonus:
		return (1 + 0.03*l) * (1 + 0.25*w.perkF("harvest"))
	case UFree:
		return 0.01 * l
	}
	return 0
}

func (w *World) cashProto() float64 {
	if w.proto(PrCash) {
		return 0.7
	}
	return 1
}

// Breakpoints: every 25 levels of Damage, Health and Regeneration multiply the stat by breakFactor.
const breakEvery = 25

func breakMul(l float64) float64 { return math.Pow(breakFactor, math.Floor(l/breakEvery)) }

const breakFactor = 1.25

func hasBreakpoints(u Upg) bool { return u == UDamage || u == UHealth || u == URegen }

func (w *World) stat(u Upg) float64 { return w.statAt(u, w.L(u)) }

func (w *World) maxHP() float64 { return w.stat(UHealth) }
func (w *World) rng_() float64  { return w.stat(URange) * w.frame().Range }

// dmg is the tower's live damage per bolt (includes Overdrive).
func (w *World) dmg() float64 {
	d := w.stat(UDamage)
	if w.odT > 0 {
		d *= 1.25
	}
	if w.frenzyT > 0 {
		d *= 1.5
	}
	d *= w.frame().Dmg
	if w.adaptT > 0 {
		d *= 1.3
	}
	return d
}

func (w *World) fireRate() float64 {
	r := w.stat(URate) * w.frameRate()
	if w.odT > 0 {
		r *= 1.6
	}
	return r
}

func (w *World) maxShield() float64 {
	l := w.modLv("shield")
	if l == 0 {
		return 0
	}
	return w.maxHP() * shieldFrac(l) * (1 + 0.5*w.perkF("m_shield"))
}

func (w *World) UpgCost(u Upg, lvl int) float64 {
	d := upgDefs[u]
	base := lvl
	if u == UDamage || u == UHealth {
		base -= 2 * w.meta.W("w_free") // free levels don't raise prices
		if base < 0 {
			base = 0
		}
	}
	mul := w.meta.CostMul() * math.Pow(0.88, w.perkF("market"))
	return math.Max(1, math.Floor(d.Base*math.Pow(d.Growth, float64(base))*mul))
}

func (w *World) Maxed(u Upg) bool {
	return upgDefs[u].Max > 0 && w.lv[u] >= upgDefs[u].Max
}

// Buy buys up to n levels (n<0 = as many as affordable). Returns levels bought.
func (w *World) Buy(u Upg, n int) int {
	bought := 0
	oldMax := w.maxHP()
	for (n < 0 || bought < n) && !w.Maxed(u) {
		c := w.UpgCost(u, w.lv[u])
		if w.cash < c {
			break
		}
		w.cash -= c
		w.lv[u]++
		bought++
		if w.rng.Float64() < w.stat(UFree) && !w.Maxed(u) {
			w.lv[u]++
			w.addText(TowerPos.Add(Vec{0, -50}), "FREE UPGRADE!", color.RGBA{120, 255, 160, 255}, false)
		}
		if bought > 5000 {
			break
		}
	}
	if bought > 0 {
		if u == UHealth {
			w.hp = math.Min(w.maxHP(), w.hp+w.maxHP()-oldMax)
		}
		w.recoil = 0.3
	}
	return bought
}

// cost of buying n levels (n<0 = max affordable); returns cost and count
func (w *World) BulkCost(u Upg, n int) (float64, int) {
	total, cnt := 0.0, 0
	l := w.lv[u]
	for (n < 0 || cnt < n) && !(upgDefs[u].Max > 0 && l >= upgDefs[u].Max) {
		c := w.UpgCost(u, l)
		if n < 0 && total+c > w.cash {
			break
		}
		total += c
		cnt++
		l++
		if cnt > 5000 {
			break
		}
	}
	if n < 0 && cnt == 0 && !w.Maxed(u) {
		return w.UpgCost(u, w.lv[u]), 1
	}
	return total, cnt
}

// ---------- Waves ----------

func (w *World) bossEvery() int {
	if w.tier >= 4 {
		return 5
	}
	return 10
}

func (w *World) isBossWave(n int) bool { return n > 0 && n%w.bossEvery() == 0 }

// bossTypeFor returns the archetype of the boss on wave n.
func (w *World) bossTypeFor(n int) int {
	i := n/w.bossEvery() - 1
	if i < 0 {
		i = 0
	}
	if i < NumBoss {
		return w.bossOrder[i%NumBoss]
	}
	r := rand.New(rand.NewSource(w.seed + int64(n)*31))
	return r.Intn(NumBoss)
}

func (w *World) nextWave() {
	if w.wave > 0 {
		inc := math.Floor(w.stat(UWaveCash))
		capMul := 1.0 + float64(w.perk("compound"))
		cap := 200 * cashScale(w.wave) * w.meta.CashMul() * capMul
		interest := math.Floor(math.Min(w.cash*w.stat(UInterest), cap))
		bonus := math.Floor(5 * cashScale(w.wave) * w.meta.CashMul() * w.cashProto())
		total := inc + interest + bonus
		w.cash += total
		w.cashEarned += total
		w.addText(TowerPos.Add(Vec{0, -80}), "WAVE "+itoa(w.wave)+" CLEARED  +$"+fmtNum(total), color.RGBA{120, 255, 200, 255}, true)
		if w.wave > w.meta.Best[w.tier] {
			w.meta.Best[w.tier] = w.wave
		}
		w.meta.BestAny = max(w.meta.BestAny, w.wave)
		if w.isBossWave(w.wave) && !w.hurtWave && w.bossFlawOK {
			w.flawless++
		}
	}
	cleared := w.wave
	w.nextWaveQuiet()
	if w.isBossWave(w.wave) {
		w.sfx(SfxBoom)
	} else if w.wave > 1 {
		w.sfx(SfxWave)
	}
	if draftAfter(cleared) {
		w.openDraft()
	}
}

func (w *World) nextWaveQuiet() {
	w.wave++
	w.waveT = 0
	w.waveFlash = 2.2
	w.hurtWave = false
	w.bossFlawOK = true
	w.barrierUsed = false
	w.queue = w.buildWave(w.wave)
	if w.perk("m_shield") > 0 {
		w.shield = w.maxShield()
	}
}

func (w *World) unlockAt(base int) int {
	n := base - 3*w.tier
	if n < 2 {
		n = 2
	}
	return n
}

func (w *World) buildWave(n int) []Spawn {
	r := rand.New(rand.NewSource(w.seed + int64(n)*7919))
	var q []Spawn
	count := 8 + n
	if count > 80 {
		count = 80
	}
	if w.tier >= 3 {
		count = count * 14 / 10
	}
	spread := 17.0
	w.theme = ThNone
	boss := w.isBossWave(n)
	if boss {
		bosses := 1 + n/40
		for i := 0; i < bosses; i++ {
			q = append(q, Spawn{EBoss, 0.5 + float64(i)*2})
		}
		count /= 2
	} else if n >= 6 && r.Float64() < 0.35 {
		w.theme = 1 + r.Intn(NumTheme-1)
		if w.theme == ThPhase && n < w.unlockAt(18) {
			w.theme = ThRush
		}
	}
	for i := 0; i < count; i++ {
		k := EGrunt
		roll := r.Float64()
		switch {
		case n >= w.unlockAt(18) && roll < 0.06:
			k = EPhaser
		case n >= w.unlockAt(14) && roll < 0.13:
			k = EBomber
		case n >= w.unlockAt(11) && roll < 0.21:
			k = ESplitter
		case n >= 3 && roll < 0.36:
			k = ERunner
		case n >= 6 && roll < 0.47:
			k = ETank
		case n >= 8 && roll < 0.57:
			k = EGunner
		}
		switch w.theme {
		case ThRush:
			if r.Float64() < 0.6 {
				k = ERunner
				if n >= w.unlockAt(14) && r.Float64() < 0.4 {
					k = EBomber
				}
			}
		case ThArmored:
			if r.Float64() < 0.5 {
				k = ETank
			}
		case ThPhase:
			if r.Float64() < 0.5 {
				k = EPhaser
			}
		}
		q = append(q, Spawn{k, float64(i) / float64(count) * spread})
	}
	mites := 0
	if n%5 == 0 && n >= 5 {
		mites = count
	}
	if w.theme == ThSwarm {
		mites += count * 2
	}
	for i := 0; i < mites; i++ {
		q = append(q, Spawn{ESwarm, 3 + r.Float64()*12})
	}
	// sort by time
	for i := 1; i < len(q); i++ {
		for j := i; j > 0 && q[j].At < q[j-1].At; j-- {
			q[j], q[j-1] = q[j-1], q[j]
		}
	}
	return q
}

func borderPoint(r *rand.Rand) Vec {
	per := 2 * (ArenaW + ArenaH)
	d := r.Float64() * per
	switch {
	case d < ArenaW:
		return Vec{ArenaX + d, ArenaY - 10}
	case d < ArenaW+ArenaH:
		return Vec{ArenaX + ArenaW + 10, ArenaY + d - ArenaW}
	case d < 2*ArenaW+ArenaH:
		return Vec{ArenaX + d - ArenaW - ArenaH, ArenaY + ArenaH + 10}
	}
	return Vec{ArenaX - 10, ArenaY + d - 2*ArenaW - ArenaH}
}

func (w *World) eliteChance() float64 {
	start := 12
	if w.tier >= 1 {
		start = 5
	}
	if w.wave < start {
		return 0
	}
	c := math.Min(0.2, 0.03+0.004*float64(w.wave-start))
	if w.proto(PrElite) {
		c *= 3
	}
	if w.tier >= 5 {
		c *= 2
	}
	if w.theme == ThElite {
		c += 0.3
	}
	return math.Min(0.6, c)
}

func (w *World) spawn(k EnemyKind) {
	e := w.spawnAt(k, borderPoint(w.rng))
	if k != EBoss && k != ESwarm && w.rng.Float64() < w.eliteChance() {
		w.makeElite(e, 1+w.rng.Intn(NumAff-1))
	}
	if k == EBoss {
		e.BossType = w.bossTypeFor(w.wave)
		e.Phase = 3
		switch e.BossType {
		case BossJuggernaut:
			e.HP *= 1.3
			e.MaxHP = e.HP
		case BossWarden:
			e.HP *= 1.1
			e.MaxHP = e.HP
		}
	}
}

func (w *World) spawnAt(k EnemyKind, p Vec) *Enemy {
	def := enemyDefs[k]
	tm := tierDefs[w.tier].HPMul
	hp := def.HP * hpScale(w.wave) * tm
	if w.wave > 12 {
		hp *= math.Pow(1.08, float64(w.wave-12))
	}
	if w.wave > 60 {
		hp *= math.Pow(1.10, float64(w.wave-60)) // soft cap keeps late runs from dragging
	}
	if w.proto(PrHP) {
		hp *= 1.6
	}
	sp := def.Speed * (1 + math.Min(float64(w.wave), 100)*0.004) * (0.9 + w.rng.Float64()*0.2)
	if w.tier >= 2 {
		sp *= 1.15
	}
	if w.proto(PrSpeed) {
		sp *= 1.25
	}
	e := &Enemy{
		Kind: k, Pos: p, HP: hp, MaxHP: hp,
		Dmg:   def.Dmg * dmgScale(w.wave) * math.Sqrt(tm),
		Speed: sp,
		Cash:  def.Cash * cashScale(w.wave) * (1 + 0.5*float64(w.tier)),
		Size:  def.Size, SlowF: 1, Boss: k == EBoss, Ranged: k == EGunner,
		Spin: w.rng.Float64() * 6, AtkCD: 0.5, Phase: 1 + w.rng.Float64()*2,
	}
	w.enemies = append(w.enemies, e)
	return e
}

func (w *World) makeElite(e *Enemy, aff int) {
	e.Elite = true
	e.Affix = aff
	e.HP *= 3.5
	e.MaxHP = e.HP
	e.Cash *= 4
	e.Size *= 1.3
	e.Dmg *= 1.5
	switch aff {
	case AffHaste:
		e.Speed *= 1.5
	case AffShield:
		e.MaxShield = e.MaxHP * 0.6
		e.Shield = e.MaxShield
	}
}

// ---------- Simulation ----------

func (w *World) Step() {
	if w.over {
		w.updateFX()
		return
	}
	if w.drafting {
		return
	}
	w.time += dt
	w.waveT += dt
	if w.waveFlash > 0 {
		w.waveFlash -= dt
	}
	if w.hurtFlash > 0 {
		w.hurtFlash -= dt
	}
	if w.recoil > 0 {
		w.recoil -= dt
	}
	if w.odT > 0 {
		w.odT -= dt
	}
	for len(w.queue) > 0 && w.queue[0].At <= w.waveT {
		w.spawn(w.queue[0].Kind)
		w.queue = w.queue[1:]
	}
	// clear the field early -> next wave starts after a short breather
	if len(w.queue) == 0 && len(w.enemies) == 0 && w.waveT > 2 && w.waveT < WaveLen-1.2 {
		w.waveT = WaveLen - 1.2
	}
	if w.waveT >= WaveLen {
		w.nextWave()
		if w.drafting {
			return
		}
	}

	// regen + shield
	mh := w.maxHP()
	w.hp = math.Min(mh, w.hp+w.stat(URegen)*w.frame().Regen*dt)
	if ms := w.maxShield(); ms > 0 {
		if w.shieldT > 0 {
			w.shieldT -= dt
		} else {
			w.shield = math.Min(ms, w.shield+ms*shieldRegen*dt)
		}
	}

	w.updateStrike()
	w.updateFrame()
	w.updateCaches()
	w.updateEnemies()
	w.separateEnemies()
	w.updateTower()
	w.updateModules()
	w.updateProjs()

	n := 0
	for _, e := range w.enemies {
		if !e.Dead {
			w.enemies[n] = e
			n++
		}
	}
	for i := n; i < len(w.enemies); i++ {
		w.enemies[i] = nil
	}
	w.enemies = w.enemies[:n]

	w.dpsHist[w.dpsIdx] = w.dmgDealt - w.dpsLast
	w.dpsLast = w.dmgDealt
	w.dpsIdx = (w.dpsIdx + 1) % len(w.dpsHist)

	if w.meta.AutoBuy && w.meta.Has("w_auto") {
		w.autoT += dt
		if w.autoT >= 0.5 {
			w.autoT = 0
			w.autoBuy()
		}
	}
	w.updateFX()
}

func (w *World) autoBuy() {
	best := Upg(-1)
	bc := math.Inf(1)
	for u := Upg(0); u < NumUpg; u++ {
		if !w.meta.AutoTab[upgDefs[u].Tab] || w.Maxed(u) {
			continue
		}
		if c := w.UpgCost(u, w.lv[u]); c < bc {
			bc, best = c, u
		}
	}
	if best >= 0 && w.cash >= bc {
		w.Buy(best, 1)
	}
}

// DPS is the damage dealt per second over the last three seconds.
func (w *World) DPS() float64 {
	t := 0.0
	for _, v := range w.dpsHist {
		t += v
	}
	return t / (float64(len(w.dpsHist)) * dt)
}

// ---------- Orbital Strike ----------

func (w *World) strikeMaxCD() float64 {
	return math.Max(8, 20-float64(w.meta.W("w_strike"))-2*w.perkF("p_strikecd"))
}

func (w *World) strikeDmg() float64 {
	return w.dmg() * 5 * (1 + 0.2*float64(w.meta.W("w_strike")))
}

const strikeR = 70.0

func (w *World) StrikeReady() bool {
	return w.strikeCD <= 0 && w.strikeT <= 0 && !w.over && !w.drafting
}

// CallStrike aims the orbital strike at p (arena coordinates).
func (w *World) CallStrike(p Vec) bool {
	if !w.StrikeReady() || p.X < ArenaX || p.X > ArenaX+ArenaW || p.Y < ArenaY || p.Y > ArenaY+ArenaH {
		return false
	}
	w.strikePos = p
	w.strikeT = 0.6
	w.strikeLeft = 1 + 2*w.perk("p_cluster")
	w.strikeCD = w.strikeMaxCD()
	w.strikes++
	w.sfx(SfxLaser)
	return true
}

func (w *World) updateStrike() {
	if w.strikeCD > 0 && w.strikeT <= 0 {
		w.strikeCD -= dt
	}
	if w.strikeT <= 0 {
		return
	}
	w.strikeT -= dt
	if w.strikeT > 0 {
		return
	}
	c := w.strikePos
	for _, e := range w.enemies {
		if e.Dead || e.Pos.Dist(c) > strikeR+e.Size {
			continue
		}
		w.damage(e, w.strikeDmg(), true, false, SrcStrike)
		if !e.Dead && !e.Boss {
			e.SlowF = math.Min(e.SlowF, 0.05)
			e.SlowT = math.Max(e.SlowT, 1.2)
		}
	}
	if w.perk("p_strikeod") > 0 {
		w.chargeOD(0.15 * w.perkF("p_strikeod"))
	}
	w.parts = append(w.parts, Particle{Pos: c, Life: 0.45, Max: 0.45, Size: strikeR * 1.3, Col: colWhite, Ring: true})
	w.parts = append(w.parts, Particle{Pos: c, Life: 0.6, Max: 0.6, Size: strikeR * 0.9, Col: colCore, Ring: true})
	w.burst(c, colCore, 40, 300, 3)
	w.burst(c, colWhite, 20, 200, 2)
	w.emit(EvBlast, c, 2.5)
	w.shake = math.Max(w.shake, 9)
	w.sfx(SfxBoom)
	w.strikeLeft--
	if w.strikeLeft > 0 {
		a := w.rng.Float64() * 2 * math.Pi
		w.strikePos = c.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(40))
		w.strikeT = 0.25
	}
}

// ---------- Overdrive ----------

func (w *World) odDuration() float64 { return 6 + 0.6*float64(w.meta.W("w_od")) }

func (w *World) chargeOD(a float64) {
	if w.odT > 0 {
		return
	}
	w.od = math.Min(1, w.od+a*(1+0.08*float64(w.meta.W("w_od"))))
}

// ActivateOD fires the tower's active ability. Returns false if not charged.
func (w *World) ActivateOD() bool {
	if w.od < 1 || w.odT > 0 || w.over || w.drafting {
		return false
	}
	w.od = 0
	w.odT = w.odDuration()
	w.odMax = w.odT
	w.odUses++
	w.meta.ODUses++
	r := w.rng_() * 0.75
	for _, e := range w.enemies {
		if !e.Dead && e.Pos.Dist(TowerPos) < r+e.Size {
			w.damage(e, w.dmg()*3, false, true, SrcOD)
			if !e.Dead && !e.Boss {
				e.Pos = e.Pos.Add(e.Pos.Sub(TowerPos).Norm().Mul(50))
			}
		}
	}
	for i := 0; i < 1; i++ { // one shock ring: concentric stacks muddied the tower
		w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.5 + float64(i)*0.15, Max: 0.5 + float64(i)*0.15, Size: r * (1 + float64(i)*0.2), Col: colODHot, Ring: true})
	}
	w.burst(TowerPos, colODHot, 24, 380, 3)
	w.emit(EvBlast, TowerPos, 3)
	w.shake = math.Max(w.shake, 10)
	w.addText(TowerPos.Add(Vec{0, -90}), "OVERDRIVE!", colODHot, true)
	w.sfx(SfxBoom)
	return true
}

// ---------- Enemies ----------

// separateEnemies nudges overlapping small units apart so packs stay readable: a soft
// push of a few px per second that never changes who reaches the tower first.
func (w *World) separateEnemies() {
	n := len(w.enemies)
	if n > 160 {
		return
	}
	for _, k := range w.caches { // caches are obstacles: units slide off the gold frame
		for _, a := range w.enemies {
			if a.Dead || a.Boss {
				continue
			}
			d := a.Pos.Sub(k.Pos)
			min := cacheR + 16 + spriteRadius(a) // clear of the octagon frame, not touching it
			if l := d.Len(); l > 0.01 && l < min {
				a.Pos = a.Pos.Add(d.Mul((min - l) / l * 0.3))
			}
		}
	}
	for i := 0; i < n; i++ {
		a := w.enemies[i]
		if a.Dead {
			continue
		}
		for j := i + 1; j < n; j++ {
			b := w.enemies[j]
			if b.Dead || (a.Boss && b.Boss) {
				continue
			}
			d := a.Pos.Sub(b.Pos)
			min := spriteRadius(a) + spriteRadius(b) + 6 // the drawn footprint plus rims, big hulls included
			if l := d.Len(); l > 0.01 && l < min {
				push := d.Mul((min - l) / l * 0.15)
				switch {
				case a.Boss: // bosses hold their line; small units slide off them fast enough
					b.Pos = b.Pos.Sub(push.Mul(4)) // that walking in beside one never leaves them stacked
				case b.Boss:
					a.Pos = a.Pos.Add(push.Mul(4))
				default:
					a.Pos = a.Pos.Add(push)
					b.Pos = b.Pos.Sub(push)
				}
			}
		}
	}
}

func (w *World) updateEnemies() {
	frostR, frostF := 0.0, 1.0
	if s := w.perkF("permafrost"); s > 0 {
		frostR, frostF = 140, 1-0.25*s
	}
	bossSpeed := 1.0
	if w.tier >= 5 {
		bossSpeed = 1.4
	}
	n := len(w.enemies)
	for i := 0; i < n; i++ {
		e := w.enemies[i]
		if e.Dead {
			continue
		}
		if e.Hit > 0 {
			e.Hit -= dt
		}
		if e.HitCD > 0 {
			e.HitCD -= dt
		}
		if e.OrbT > 0 {
			e.OrbT -= dt
		}
		if e.Blink > 0 {
			e.Blink -= dt
		}
		if e.SlowT > 0 {
			e.SlowT -= dt
			if e.SlowT <= 0 {
				e.SlowF = 1
			}
		}
		e.Spin += dt * 2
		e.Age += dt
		to := TowerPos.Sub(e.Pos)
		d := to.Len()
		if frostR > 0 && d < frostR+e.Size {
			e.SlowF = math.Min(e.SlowF, frostF)
			e.SlowT = math.Max(e.SlowT, 0.15)
		}
		if e.Affix == AffRegen && e.HP < e.MaxHP {
			e.HP = math.Min(e.MaxHP, e.HP+e.MaxHP*0.04*dt)
		}
		stop := TowerR + e.Size
		if e.Ranged {
			stop = 200
		}

		// special behaviours
		frozen := false
		switch {
		case e.Boss:
			e.Phase -= dt * bossSpeed
			switch e.BossType {
			case BossOverlord:
				if e.Phase <= 0 {
					e.Phase = 4.5
					for k := 0; k < 3; k++ {
						a := w.rng.Float64() * 2 * math.Pi
						m := w.spawnAt(ESwarm, e.Pos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(e.Size+10)))
						m.Cash *= 0.3
					}
					w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.4, Max: 0.4, Size: e.Size * 2.4, Col: bossCols[0], Ring: true})
				}
			case BossJuggernaut:
				if e.Dash > 0 {
					e.Dash -= dt
					step := e.Speed * 7 * dt
					e.Pos = e.Pos.Add(e.DashDir.Mul(math.Min(step, math.Max(0, d-stop))))
					if w.rng.Float64() < 0.5 {
						w.burst(e.Pos, bossCols[1], 2, 60, 2.5)
					}
					frozen = true
				} else if e.Tele > 0 {
					e.Tele -= dt
					frozen = true
					if e.Tele <= 0 {
						e.Dash = 0.6
						e.DashDir = to.Norm()
						w.shake = math.Max(w.shake, 4)
					}
				} else if e.Phase <= 0 && d > stop+60 {
					e.Phase = 5
					e.Tele = 1.0
					frozen = true
				}
			case BossWarden:
				if e.Barrier > 0 {
					e.Barrier -= dt
				} else if e.Phase <= 0 {
					e.Phase = 7
					e.Barrier = 2.5
					w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.5, Max: 0.5, Size: e.Size * 2.6, Col: bossCols[2], Ring: true})
				}
			}
		case e.Kind == EPhaser:
			e.Phase -= dt
			if e.Phase <= 0 && d > stop+40 {
				e.Phase = 3
				jump := math.Min(90, d-stop-10)
				w.burst(e.Pos, enemyDefs[EPhaser].Col, 6, 80, 2) // blink sparks, not a hollow ring that reads as a marker
				e.Pos = e.Pos.Add(to.Norm().Mul(jump))
				e.Blink = 0.3
				e.Pending = 0
			}
		}
		if frozen {
			continue
		}
		if d > stop {
			step := e.Speed * e.SlowF * dt
			e.Pos = e.Pos.Add(to.Norm().Mul(math.Min(step, d-stop)))
			continue
		}
		if e.Kind == EBomber {
			// detonate against the hull
			e.Dead = true
			w.killedBy = "BOMBER"
			w.hurt(e.Dmg)
			w.burst(e.Pos, enemyDefs[EBomber].Col, 30, 220, 3)
			w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.35, Max: 0.35, Size: 70, Col: enemyDefs[EBomber].Col, Ring: true})
			w.emit(EvBlast, e.Pos, 1)
			w.shake = math.Max(w.shake, 6)
			w.sfx(SfxBoom)
			continue
		}
		e.AtkCD -= dt
		if e.AtkCD > 0 {
			continue
		}
		if e.Ranged {
			e.AtkCD = 2
			w.projs = append(w.projs, &Proj{Pos: e.Pos, Vel: to.Norm().Mul(210), Dmg: e.Dmg, Kind: 2, Col: enemyDefs[e.Kind].Col, Life: 4})
			continue
		}
		e.AtkCD = 1
		w.killedBy = enemyName(e)
		w.hurt(e.Dmg)
		ref := w.stat(UThorns) + 2*w.perkF("spikes") + w.frame().Thorn
		if ref > 0 {
			w.damage(e, w.dmg()*ref, false, true, SrcThorns)
		}
		w.burst(TowerPos.Add(to.Norm().Mul(-TowerR)), enemyDefs[e.Kind].Col, 6, 90, 2)
	}
	// singularity pull
	if w.holeT > 0 {
		w.holeT -= dt
		w.emit(EvPull, w.holePos, 1)
		lv := w.modLv("hole")
		for _, e := range w.enemies {
			if e.Dead {
				continue
			}
			d := w.holePos.Sub(e.Pos)
			if d.Len() < holeRadius {
				if !e.Boss {
					e.Pos = e.Pos.Add(d.Norm().Mul(math.Min(d.Len(), 130*dt)))
				}
				w.damage(e, holeDPS(max(lv, 1))*w.dmg()*dt, false, true, SrcHole)
			}
		}
		if w.holeT <= 0 && w.perk("m_hole") > 0 {
			for _, e := range w.enemies {
				if !e.Dead && e.Pos.Dist(w.holePos) < holeRadius+e.Size {
					w.damage(e, w.dmg()*8, false, false, SrcHole)
				}
			}
			w.parts = append(w.parts, Particle{Pos: w.holePos, Life: 0.5, Max: 0.5, Size: holeRadius * 1.2, Col: modDefs[7].Col, Ring: true})
			w.burst(w.holePos, modDefs[7].Col, 50, 300, 3)
			w.emit(EvBlast, w.holePos, 2)
			w.shake = math.Max(w.shake, 8)
			w.sfx(SfxBoom)
		}
	}
}

func enemyName(e *Enemy) string {
	if e.Boss {
		return bossNames[e.BossType]
	}
	n := enemyDefs[e.Kind].Name
	if e.Elite {
		return affixNames[e.Affix] + " " + n
	}
	return n
}

func (w *World) hurt(d float64) {
	d *= 1 - math.Min(0.85, w.stat(UDefense)+w.frame().Armor)
	if w.barrier > 0 {
		a := math.Min(w.barrier, d)
		w.barrier -= a
		d -= a
	}
	if w.shield > 0 {
		a := math.Min(w.shield, d)
		w.shield -= a
		d -= a
		if w.shield <= 0 && w.perk("f_aegis") > 0 {
			w.shockwave(max(w.modLv("shock"), 1), 1)
		}
	}
	w.shieldT = shieldDelay
	if d <= 0 {
		return
	}
	w.hp -= d
	w.hurtWave = true
	w.bossFlawOK = w.bossFlawOK && !w.isBossWave(w.wave)
	w.hurtFlash = 0.25
	w.emit(EvHurt, TowerPos, d/w.maxHP())
	if d > w.maxHP()*0.02 {
		w.shake = math.Max(w.shake, 3)
	}
	w.sfx(SfxHurt)
	if w.perk("barrier") > 0 && !w.barrierUsed && w.hp > 0 && w.hp < w.maxHP()*0.3 {
		w.barrierUsed = true
		w.barrier = w.maxHP() * 0.5
		w.addText(TowerPos.Add(Vec{0, -60}), "LAST STAND!", colGood, true)
		w.parts = append(w.parts, Particle{Pos: TowerPos, Life: 0.5, Max: 0.5, Size: 120, Col: colGood, Ring: true})
	}
	if w.hp <= 0 {
		w.hp = 0
		w.over = true
		w.shake = 18
		w.burst(TowerPos, color.RGBA{255, 255, 255, 255}, 120, 420, 4)
		w.burst(TowerPos, color.RGBA{60, 200, 255, 255}, 80, 300, 5)
		w.shatter(TowerPos, color.RGBA{60, 230, 255, 255}, 26, 30)
		w.emit(EvBossDie, TowerPos, 2)
		w.sfx(SfxBoom)
	}
}

func (w *World) nearest(p Vec, r float64, skip map[*Enemy]bool) *Enemy {
	var best *Enemy
	bd := r
	for _, e := range w.enemies {
		if e.Dead || skip[e] {
			continue
		}
		if d := e.Pos.Dist(p) - e.Size; d < bd {
			bd, best = d, e
		}
	}
	return best
}

// ---------- Targeting ----------
//
// The tower locks onto one enemy and keeps firing at it until it dies or leaves
// range. Every bolt in flight reserves its damage on its target ("Pending"), so
// the tower never wastes shots on an enemy that is already going to die and
// moves on to the next one instead.

const (
	TgtClosest = iota
	TgtWeakest
	TgtStrongest
	TgtBoss
	NumTgt
)

var tgtNames = []string{"CLOSEST", "WEAKEST", "STRONGEST", "BOSS FIRST"}

func (e *Enemy) doomed() bool { return e.Pending >= e.HP+e.Shield }

func (w *World) inRange(e *Enemy, r float64) bool {
	return !e.Dead && e.Pos.Dist(TowerPos)-e.Size <= r
}

// score ranks a candidate under the current targeting mode (higher is better).
func (w *World) score(e *Enemy) float64 {
	d := e.Pos.Dist(TowerPos)
	switch w.meta.TargetMode {
	case TgtWeakest:
		return -(e.HP - e.Pending)
	case TgtStrongest:
		return e.HP - e.Pending
	case TgtBoss:
		s := -d
		if e.Boss {
			s += 1e9
		} else if e.Elite {
			s += 1e7
		} else if e.Ranged || e.Kind == ETank || e.Kind == EBomber {
			s += 1e6
		}
		return s
	}
	return -d
}

func (w *World) pickTarget(r float64, skip map[*Enemy]bool) *Enemy {
	var best *Enemy
	bs := math.Inf(-1)
	for _, e := range w.enemies {
		if skip[e] || !w.inRange(e, r) || e.doomed() {
			continue
		}
		if sc := w.score(e); sc > bs {
			bs, best = sc, e
		}
	}
	return best
}

func (w *World) updateTower() {
	w.atkCD -= dt
	r := w.rng_()
	l := w.lock
	if l != nil && (l.Dead || !w.inRange(l, r) || l.doomed()) {
		l = nil
	}
	// in Boss First mode, break off as soon as a boss comes into range
	if l != nil && w.meta.TargetMode == TgtBoss && !l.Boss {
		if b := w.pickTarget(r, nil); b != nil && b.Boss {
			l = b
		}
	}
	if l == nil {
		l = w.pickTarget(r, nil)
	}
	w.lock = l
	if l != nil {
		want := math.Atan2(l.Pos.Y-TowerPos.Y, l.Pos.X-TowerPos.X)
		diff := math.Remainder(want-w.angle, 2*math.Pi)
		w.angle += diff * math.Min(1, dt*18)
	}
	if w.atkCD > 0 || l == nil {
		return
	}
	w.atkCD = 1 / w.fireRate()
	if l == w.focusTgt {
		w.focusN++
	} else {
		w.focusTgt, w.focusN = l, 0
	}
	w.fire(l)
	skip := map[*Enemy]bool{l: true}
	if w.rng.Float64() < w.stat(UMulti) {
		extra := 1 + w.lv[UMulti]/10
		for i := 0; i < extra; i++ {
			t2 := w.pickTarget(r, skip)
			if t2 == nil {
				break
			}
			skip[t2] = true
			w.fire(t2)
		}
	}
	w.shotN++
	if s := w.perk("salvo"); s > 0 && w.shotN%(9-s) == 0 {
		for i := 0; i < 2; i++ {
			t2 := w.pickTarget(r, skip)
			if t2 == nil {
				t2 = l
			} else {
				skip[t2] = true
			}
			w.fire(t2)
		}
	}
	w.recoil = math.Max(w.recoil, 0.08)
	w.emit(EvShot, TowerPos, 1)
	w.sfx(SfxShoot)
}

// reserve / release a bolt's damage on its target
func (w *World) reserve(p *Proj, e *Enemy) {
	p.Target = e
	if e != nil {
		e.Pending += p.Dmg
		p.Pend = p.Dmg
	}
}

func (w *World) release(p *Proj) {
	if p.Target != nil && p.Pend > 0 {
		p.Target.Pending = math.Max(0, p.Target.Pending-p.Pend)
	}
	p.Pend = 0
}

// retarget finds a live, not-yet-doomed enemy near p for a bolt whose target died.
func (w *World) retarget(p Vec, r float64, skip *Enemy) *Enemy {
	var best *Enemy
	bd := r
	for _, e := range w.enemies {
		if e.Dead || e == skip || e.doomed() {
			continue
		}
		if d := e.Pos.Dist(p) - e.Size; d < bd {
			bd, best = d, e
		}
	}
	return best
}

func (w *World) boltDmg(tg *Enemy) float64 {
	d := w.dmg()
	if s := w.perkF("focus"); s > 0 && tg == w.focusTgt {
		d *= 1 + 0.05*s*math.Min(float64(w.focusN), 6)
	}
	if s := w.perkF("sniper"); s > 0 && tg.Pos.Dist(TowerPos) > w.rng_()*0.6 {
		d *= 1 + 0.2*s
	}
	return d
}

func (w *World) fire(tg *Enemy) {
	dir := tg.Pos.Sub(TowerPos).Norm()
	b := 0
	if w.rng.Float64() < w.stat(UBounce) {
		b = 1 + w.lv[UBounce]/10
	}
	pierce := w.perk("pierce")
	col := color.RGBA{60, 230, 255, 255}
	if w.odT > 0 {
		pierce++
		col = color.RGBA{0x9c, 0xf2, 0xff, 255} // hot white-cyan: player fire never wears enemy reds
	}
	// alternate between the turret's two front barrels
	w.barrel = 1 - w.barrel
	side := float64(w.barrel*2 - 1)
	perp := Vec{-dir.Y, dir.X}.Mul(side * 11)
	pr := &Proj{Pos: TowerPos.Add(dir.Mul(44)).Add(perp), Dmg: w.boltDmg(tg), Speed: 720, Bounce: b, Pierce: pierce, Kind: 0, Col: col, Life: 3}
	w.reserve(pr, tg)
	w.projs = append(w.projs, pr)
}

func (w *World) updateProjs() {
	for i := 0; i < len(w.projs); i++ {
		p := w.projs[i]
		if p.Dead {
			continue
		}
		p.Life -= dt
		if p.Life <= 0 {
			p.Dead = true
			w.release(p)
			continue
		}
		if len(p.Trail) > 6 {
			p.Trail = p.Trail[1:]
		}
		p.Trail = append(p.Trail, p.Pos)
		switch p.Kind {
		case 2: // enemy shot
			p.Pos = p.Pos.Add(p.Vel.Mul(dt))
			if p.Pos.Dist(TowerPos) < TowerR {
				p.Dead = true
				w.killedBy = "GUNNER FIRE"
				w.hurt(p.Dmg)
				w.burst(p.Pos, p.Col, 6, 80, 2)
			}
		default:
			if p.Target == nil || p.Target.Dead {
				w.release(p)
				var nt *Enemy
				if p.Kind == 0 {
					nt = w.retarget(p.Pos, 300, nil)
					w.reserve(p, nt)
				} else {
					nt = w.nearest(p.Pos, 300, nil)
					p.Target = nt
				}
				if nt == nil {
					p.Dead = true
					continue
				}
			}
			d := p.Target.Pos.Sub(p.Pos)
			step := p.Speed * dt
			if d.Len() <= step+p.Target.Size {
				p.Dead = true
				w.release(p)
				w.impact(p, p.Target)
			} else {
				if p.Kind == 1 {
					// missiles steer
					want := d.Norm().Mul(p.Speed)
					p.Vel = p.Vel.Add(want.Sub(p.Vel).Mul(math.Min(1, dt*6)))
					p.Pos = p.Pos.Add(p.Vel.Mul(dt))
				} else {
					p.Pos = p.Pos.Add(d.Norm().Mul(step))
				}
			}
		}
	}
	n := 0
	for _, p := range w.projs {
		if !p.Dead {
			w.projs[n] = p
			n++
		}
	}
	w.projs = w.projs[:n]
}

func (w *World) blast(c Vec, radius, dmg float64, col color.RGBA, src int, canCrit bool) {
	for _, o := range w.enemies {
		if !o.Dead && o.Pos.Dist(c) < radius+o.Size {
			w.damage(o, dmg, canCrit, false, src)
		}
	}
	ringNear := false
	for _, q := range w.parts {
		if q.Ring && q.Life > q.Max*0.4 && q.Pos.Dist(c) < 30 {
			ringNear = true // one live hit ring per spot: stacked rings hid the target
			break
		}
	}
	if !ringNear {
		w.parts = append(w.parts, Particle{Pos: c, Life: 0.3, Max: 0.3, Size: radius, Col: col, Ring: true})
	}
	w.burst(c, col, 10, 150, 3)
}

func (w *World) impact(p *Proj, e *Enemy) {
	if p.Kind == 1 {
		rad := p.Splash
		cryo := w.perk("f_cryo") > 0
		if cryo {
			rad *= 1.5
		}
		w.blast(e.Pos, rad, p.Dmg, p.Col, SrcMissile, true)
		if cryo {
			for _, o := range w.enemies {
				if !o.Dead && o.Pos.Dist(e.Pos) < rad+o.Size {
					o.SlowF = math.Min(o.SlowF, 0.4)
					o.SlowT = math.Max(o.SlowT, 2)
				}
			}
			w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.45, Max: 0.45, Size: rad, Col: modDefs[2].Col, Ring: true})
		}
		if s := w.perkF("m_missile"); s > 0 {
			for k := 0; k < 3; k++ {
				a := w.rng.Float64() * 2 * math.Pi
				c := e.Pos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(30 + w.rng.Float64()*20))
				w.blast(c, 30, p.Dmg*0.45*s, colGold, SrcMissile, false)
			}
		}
		w.emit(EvBlast, e.Pos, 0.6)
		w.sfx(SfxHit)
		return
	}
	src := SrcTower
	if w.odT > 0 {
		src = SrcOD
	}
	w.damage(e, p.Dmg, true, false, src)
	w.spark(e.Pos, p.Col)
	w.emit(EvHit, e.Pos, 1)
	if s := w.perkF("execute"); s > 0 && !e.Dead && !e.Boss && e.HP < e.MaxHP*0.12*s {
		w.addText(e.Pos.Add(Vec{0, -e.Size}), "EXECUTE", colMag, false)
		w.damage(e, e.HP+e.Shield+1, false, true, SrcPerk)
	}
	if !e.Dead && w.rng.Float64() < w.stat(UKnock) && !e.Boss {
		e.Pos = e.Pos.Add(e.Pos.Sub(TowerPos).Norm().Mul(26))
	}
	// arc discharge
	if lv := w.modLv("chain"); lv > 0 && w.rng.Float64() < chainChance(lv)+0.15*w.perkF("m_chain") {
		w.arc(e, chainJumps(lv)+2*w.perk("m_chain"), p.Dmg*chainDmg(lv), SrcChain, modDefs[1].Col)
	}
	if p.Bounce > 0 || p.Pierce > 0 {
		nx := w.retarget(e.Pos, 200, e)
		if nx != nil {
			bp := &Proj{Pos: e.Pos, Dmg: p.Dmg * 0.6, Speed: p.Speed, Col: color.RGBA{150, 255, 255, 255}, Life: 2}
			if p.Pierce > 0 {
				bp.Pierce = p.Pierce - 1
				bp.Bounce = p.Bounce
				bp.Col = p.Col
			} else {
				bp.Bounce = p.Bounce - 1
				bp.Dmg = p.Dmg * 0.75
			}
			w.reserve(bp, nx)
			w.projs = append(w.projs, bp)
		}
	}
}

// arc chains lightning from e through up to n nearby enemies.
func (w *World) arc(e *Enemy, n int, dmg float64, src int, col color.RGBA) {
	if w.depth > 2 {
		return
	}
	w.depth++
	hit := map[*Enemy]bool{e: true}
	cur := e
	pts := []Vec{e.Pos}
	for i := 0; i < n; i++ {
		nx := w.nearest(cur.Pos, 160, hit)
		if nx == nil {
			break
		}
		hit[nx] = true
		pts = append(pts, nx.Pos)
		w.damage(nx, dmg, false, false, src)
		cur = nx
	}
	if len(pts) > 1 {
		w.beams = append(w.beams, Beam{Pts: jagged(pts, w.rng), Life: 0.18, Max: 0.18, Col: col, W: 2.5})
		w.sfx(SfxZap)
	}
	w.depth--
}

func (w *World) damage(e *Enemy, d float64, canCrit, quiet bool, src int) {
	if e.Dead || d <= 0 {
		return
	}
	crit := false
	if canCrit && w.rng.Float64() < w.stat(UCritC) {
		d *= w.stat(UCritF)
		crit = true
	}
	if s := w.perkF("slayer"); s > 0 && (e.Boss || e.Elite) {
		d *= 1 + 0.35*s
	}
	if s := w.perkF("m_nova"); s > 0 && e.SlowT > 0 && e.SlowF < 1 {
		d *= 1 + 0.3*s
	}
	if e.Barrier > 0 {
		d *= 0.2
	}
	if e.Shield > 0 {
		a := math.Min(e.Shield, d)
		e.Shield -= a
		d -= a
		if e.Shield <= 0 {
			w.burst(e.Pos, affixCols[AffShield], 14, 160, 2.5)
		}
	}
	e.HP -= d
	if e.HitCD <= 0 {
		e.Hit, e.HitCD = 0.06, 0.25 // a short flash: units never sit grey and colourless
	}
	w.dmgDealt += d
	w.dmgBy[src] += d
	if ls := w.stat(ULifesteal); ls > 0 {
		w.hp = math.Min(w.maxHP(), w.hp+math.Min(d*ls, w.maxHP()*0.01))
	}
	if w.meta.Set.DmgNums && !quiet && len(w.texts) < 80 && (crit || w.rng.Float64() < 0.25) {
		c := color.RGBA{220, 230, 255, 255}
		if crit {
			c = color.RGBA{255, 230, 80, 255}
		}
		p := e.Pos.Add(Vec{0, -spriteRadius(e) - 28}) // centred above the hull bar: badges live at the corners
		merged := false
		for i := range w.texts {
			t := &w.texts[i]
			if t.Val > 0 && t.Life > 0.25 && t.Pos.Dist(p) < 56 {
				// one rising total per spot instead of a pile of overlapping figures
				t.Val += d
				t.Text = fmtNum(t.Val)
				t.Life = 0.6
				t.Tgt = e
				if crit {
					t.Crit, t.Col = true, c
				}
				merged = true
				break
			}
		}
		for k := 0; k < 1 && !merged; k++ { // one nudge at most: numbers stay near their target
			hit := false
			for _, t := range w.texts {
				if !t.Big && t.Life > 0.12 && math.Abs(t.Pos.X-p.X) < 40 && math.Abs(t.Pos.Y-p.Y) < 18 {
					hit = true
					break
				}
			}
			if !hit {
				break
			}
			p.Y -= 18
		}
		for k := 0; k < 1 && !merged; k++ {
			clear := true
			for _, o := range w.enemies {
				if o != e && !o.Dead && math.Abs(o.Pos.X-p.X) < o.Size+18 && math.Abs(o.Pos.Y-p.Y) < o.Size+8 {
					clear = false // keep plates off neighbouring units
					break
				}
			}
			if clear {
				break
			}
			p.Y -= 16
		}
		if !merged && !w.underTower(p) && d >= 1 {
			w.texts = append(w.texts, FloatText{Pos: p, Text: fmtNum(d), Life: 0.6, Col: c, Crit: crit, Val: d, Tgt: e})
		}
	}
	if crit && src == SrcTower && w.perk("critarc") > 0 {
		w.arc(e, 2, d*0.5*w.perkF("critarc"), SrcPerk, colGold)
	}
	if e.HP <= 0 {
		over := -e.HP
		w.kill(e)
		if s := w.perkF("overflow"); s > 0 && over > 0 && w.depth < 3 {
			if nx := w.nearest(e.Pos, 150, map[*Enemy]bool{e: true}); nx != nil {
				w.depth++
				w.beams = append(w.beams, Beam{Pts: []Vec{e.Pos, nx.Pos}, Life: 0.12, Max: 0.12, Col: colMag, W: 2})
				w.damage(nx, over*0.4*s, false, true, SrcPerk)
				w.depth--
			}
		}
	}
}

func (w *World) kill(e *Enemy) {
	e.Dead = true
	w.kills++
	w.meta.Kills++
	cash := e.Cash * w.stat(UCash)
	if s := w.perkF("jackpot"); s > 0 && w.rng.Float64() < 0.04*s {
		cash *= 10
		w.addText(e.Pos.Add(Vec{0, -20}), "JACKPOT!", colGold, false)
	}
	w.cash += cash
	w.cashEarned += cash
	def := enemyDefs[e.Kind]
	col := def.Col
	if e.Boss {
		col = bossCols[e.BossType]
	}
	// death in phases: a 1-frame white flash, shards and sparks, then a scorch decal
	w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.07, Max: 0.07, Size: e.Size * 1.1, Col: colWhite})
	if len(w.decals) >= 70 {
		w.decals = w.decals[1:]
	}
	w.decals = append(w.decals, Decal{Pos: e.Pos, Life: 5, Max: 5, Size: e.Size * 1.1, Col: col})
	w.burst(e.Pos, col, int(2+e.Size*0.25), 50+e.Size*6, 2.2)
	w.shatter(e.Pos, col, e.Size, 2+int(e.Size/6))
	w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.25, Max: 0.25, Size: e.Size * 2.2, Col: col, Ring: true})
	w.emit(EvKill, e.Pos, e.Size)
	if w.rng.Float64() < 0.35 || e.Boss || e.Elite {
		w.emit(EvCoin, e.Pos, cash)
	}
	switch {
	case e.Boss:
		w.chargeOD(0.25)
	case e.Elite:
		w.chargeOD(0.05)
	default:
		w.chargeOD(0.007)
	}
	if s := w.perkF("siphon"); s > 0 {
		w.hp = math.Min(w.maxHP(), w.hp+w.maxHP()*0.005*s)
	}
	// splitters and splitting elites break apart
	if e.Kind == ESplitter && e.Gen == 0 {
		for k := 0; k < 3; k++ {
			a := w.rng.Float64() * 2 * math.Pi
			m := w.spawnAt(ESwarm, e.Pos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(12)))
			m.Gen = 1
			m.Age = 0.3
		}
	}
	if e.Affix == AffSplit && e.Gen == 0 {
		for k := 0; k < 2; k++ {
			a := w.rng.Float64() * 2 * math.Pi
			c := w.spawnAt(e.Kind, e.Pos.Add(Vec{math.Cos(a), math.Sin(a)}.Mul(14)))
			c.Gen = 1
			c.HP = e.MaxHP * 0.3
			c.MaxHP = c.HP
			c.Size = def.Size
			c.Age = 0.3
		}
	}
	if s := w.perkF("volatile"); s > 0 && w.depth < 2 {
		w.depth++
		w.blast(e.Pos, 55+e.Size, math.Min(e.MaxHP*0.25, w.dmg()*2)*s, colOrange, SrcPerk, false)
		w.depth--
	}
	if e.Elite {
		// (no "ELITE DOWN" popup: it collided with damage numbers in the hottest spot;
		// the elite's burst and cash pay-out already say it)
	}
	if e.Boss {
		c := math.Floor((2 + float64(w.wave)/10) * tierDefs[w.tier].CoreMul)
		w.runCores += c
		w.bossKills++
		w.meta.BossKills++
		w.addText(e.Pos.Add(Vec{0, -30}), "+"+fmtNum(c)+" CORES", color.RGBA{90, 230, 255, 255}, true)
		w.shake = 12
		w.burst(e.Pos, color.RGBA{255, 255, 255, 255}, 60, 320, 4)
		w.parts = append(w.parts, Particle{Pos: e.Pos, Life: 0.6, Max: 0.6, Size: 120, Col: col, Ring: true})
		w.shatter(e.Pos, colWhite, 20, 24)
		w.emit(EvBossDie, e.Pos, 1)
		for i := 0; i < 12; i++ {
			w.emit(EvCoin, e.Pos, cash/12)
		}
		w.sfx(SfxBossDie)
	} else {
		w.sfx(SfxPop)
	}
}

func segDist(p, a, b Vec) float64 {
	ab := b.Sub(a)
	l2 := ab.X*ab.X + ab.Y*ab.Y
	if l2 == 0 {
		return p.Dist(a)
	}
	t := math.Max(0, math.Min(1, ((p.X-a.X)*ab.X+(p.Y-a.Y)*ab.Y)/l2))
	return p.Dist(a.Add(ab.Mul(t)))
}

func jagged(pts []Vec, r *rand.Rand) []Vec {
	out := []Vec{pts[0]}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		n := b.Sub(a)
		perp := Vec{-n.Y, n.X}.Norm()
		for s := 1; s < 4; s++ {
			f := float64(s) / 4
			out = append(out, a.Add(n.Mul(f)).Add(perp.Mul((r.Float64()-0.5)*14)))
		}
		out = append(out, b)
	}
	return out
}

// ---------- FX ----------

func (w *World) emit(k EvKind, p Vec, mag float64) {
	if len(w.events) < 400 {
		w.events = append(w.events, Event{k, p, mag})
	}
}

// shatter breaks an enemy outline into spinning shards.
func (w *World) shatter(p Vec, c color.RGBA, size float64, n int) {
	for i := 0; i < n && len(w.parts) < 1700; i++ {
		a := w.rng.Float64() * math.Pi * 2
		s := 60 + w.rng.Float64()*160
		l := 0.5 + w.rng.Float64()*0.5
		w.parts = append(w.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: size * (0.35 + w.rng.Float64()*0.4), Col: c, Shard: true, Rot: a, RotV: (w.rng.Float64() - 0.5) * 18})
	}
}

func (w *World) burst(p Vec, c color.RGBA, n int, speed, size float64) {
	for i := 0; i < n && len(w.parts) < 1600; i++ {
		a := w.rng.Float64() * math.Pi * 2
		s := speed * (0.3 + w.rng.Float64()*0.7)
		l := 0.3 + w.rng.Float64()*0.5
		w.parts = append(w.parts, Particle{Pos: p, Vel: Vec{math.Cos(a) * s, math.Sin(a) * s}, Life: l, Max: l, Size: size * (0.5 + w.rng.Float64()), Col: c})
	}
}

func (w *World) spark(p Vec, c color.RGBA) { w.burst(p, c, 3, 90, 1.8) }

func (w *World) addText(p Vec, s string, c color.RGBA, big bool) {
	if s == "+0" || s == "0" || s == "+$0" {
		return // zero-value popups are noise
	}
	l := 0.9
	if big {
		l = 2.0
	}
	// merge repeats ("ELITE DOWN" x3) instead of stacking them on top of each other
	for i := range w.texts {
		t := &w.texts[i]
		base := t.Text
		if k := strings.LastIndex(base, " x"); k > 0 {
			base = base[:k]
		}
		if base == s && t.Big == big && t.Pos.Dist(p) < 140 && t.Life > l*0.3 {
			n := 2
			if k := strings.LastIndex(t.Text, " x"); k > 0 {
				fmt.Sscanf(t.Text[k+2:], "%d", &n)
				n++
			}
			t.Text = fmt.Sprintf("%s x%d", s, n)
			t.Life = l
			return
		}
	}
	if !big && w.underTower(p) {
		p = TowerPos.Add(Vec{0, -(TowerR + 28)}) // never print over the tower sprite
	}
	if !big {
		// nudge upward off any small text already at this spot so numbers never overprint
		for k := 0; k < 3; k++ {
			hit := false
			for _, t := range w.texts {
				if !t.Big && t.Life > 0.12 && math.Abs(t.Pos.X-p.X) < (monoW(t.Text, 16)+monoW(s, 16))/2+6 && math.Abs(t.Pos.Y-p.Y) < 18 {
					hit = true
					break
				}
			}
			if !hit {
				break
			}
			p.Y -= 18
		}
		// at most three small numbers per spot: retire the oldest so bursts stay legible
		near, oi, ol := 0, -1, 9.0
		for i, t := range w.texts {
			if !t.Big && t.Life > 0.12 && t.Pos.Dist(p) < 60 {
				near++
				if t.Life < ol {
					oi, ol = i, t.Life
				}
			}
		}
		if near >= 3 && oi >= 0 {
			w.texts[oi].Life = 0.01
		}
	}
	if big {
		nb := 0
		for _, t := range w.texts {
			if t.Big && t.Life > 0.12 {
				nb++
			}
		}
		limit := 2
		if w.waveFlash > 0 && w.isBossWave(w.wave) {
			limit = 1 // the boss warning is already on screen: one callout beside it
		}
		for nb >= limit { // retire the oldest live announcements until there is room
			oi, ol := -1, 9.0
			for i, t := range w.texts {
				if t.Big && t.Life > 0.12 && t.Life < ol {
					oi, ol = i, t.Life
				}
			}
			if oi < 0 {
				break
			}
			w.texts[oi].Life = 0.01
			nb--
		}
		// announcements live in a fixed band under the wave banner, one slot each,
		// so they never sit on the tower or on top of combat
		used := map[int]bool{}
		for _, t := range w.texts {
			if t.Big && t.Life > 0.12 {
				used[int(math.Round((t.Pos.Y-(ArenaY+100))/30))] = true
			}
		}
		slot := 0
		for used[slot] && slot < 1 {
			slot++
		}
		p = Vec{ArenaW / 2, ArenaY + 100 + float64(slot)*30}
	}
	w.texts = append(w.texts, FloatText{Pos: p, Text: s, Life: l, Col: c, Big: big})
}

func (w *World) updateFX() {
	n := 0
	for i := range w.parts {
		p := &w.parts[i]
		p.Life -= dt
		if p.Life <= 0 {
			continue
		}
		p.Pos = p.Pos.Add(p.Vel.Mul(dt))
		p.Vel = p.Vel.Mul(0.93)
		p.Rot += p.RotV * dt
		w.parts[n] = *p
		n++
	}
	w.parts = w.parts[:n]
	n = 0
	for i := range w.texts {
		t := &w.texts[i]
		t.Life -= dt
		if t.Life <= 0 {
			continue
		}
		if t.Big {
			// announcements hold their slot
		} else {
			t.Pos.Y -= 45 * dt
			if t.Tgt != nil && !t.Tgt.Dead {
				t.Pos.X = t.Tgt.Pos.X // keep the plate centred over its unit's bar
			} else if t.Tgt != nil && t.Life > 0.2 {
				t.Life = 0.2 // its unit died: the number leaves quickly instead of floating alone
			}
		}
		w.texts[n] = *t
		n++
	}
	w.texts = w.texts[:n]
	n = 0
	for i := range w.beams {
		b := &w.beams[i]
		b.Life -= dt
		if b.Life > 0 {
			w.beams[n] = *b
			n++
		}
	}
	w.beams = w.beams[:n]
	n = 0
	for i := range w.decals {
		d := &w.decals[i]
		d.Life -= dt
		if d.Life > 0 {
			w.decals[n] = *d
			n++
		}
	}
	w.decals = w.decals[:n]
	w.shake *= 0.9
	if w.shake < 0.1 {
		w.shake = 0
	}
}

// ---------- Rewards ----------

func (w *World) PendingCores() float64 {
	wv := float64(w.wave - 1)
	base := math.Floor(0.8 * math.Pow(math.Max(0, wv), 1.35))
	bonus := 1 + w.protoBonus()
	if w.daily != "" {
		bonus += dailyBonus
	}
	return math.Floor((base*tierDefs[w.tier].CoreMul + w.runCores) * w.stat(UCoreBonus) * w.meta.CoreMul() * bonus)
}

// underCallout reports whether p sits inside an active announcement's backing strip.
func (w *World) underCallout(p Vec) bool {
	for _, t := range w.texts {
		if t.Big && t.Life > 0.12 && math.Abs(p.Y-t.Pos.Y) < 30 && math.Abs(p.X-t.Pos.X) < monoW(t.Text, 24)/2+20 {
			return true
		}
	}
	return false
}

// underTower reports whether p would print on top of the tower sprite.
func (w *World) underTower(p Vec) bool { return p.Dist(TowerPos) < TowerR+16 }

// newestCallout reports whether t is the most recent live announcement.
func (w *World) newestCallout(t FloatText) bool {
	for _, o := range w.texts {
		if o.Big && o.Life > 0.12 && o.Life > t.Life {
			return false
		}
	}
	return true
}

// colODHot is overdrive's own hot yellow-white; orange belongs to bombers and the cache.
var colODHot = color.RGBA{0x9c, 0xf2, 0xff, 255} // cyan-white: yellow already means cache, coins and fast elites

// spriteRadius is the larger of a unit's hit size and its drawn half-width in world px.
func spriteRadius(e *Enemy) float64 {
	r := e.Size
	s := sprEnemy[e.Kind]
	if e.Boss {
		s = sprBoss[e.BossType]
	}
	if s != nil {
		k := 0.9
		if e.Boss {
			k = 1.15 // boss hulls are square-ish: cover their corners so nothing overlaps them
		}
		r = math.Max(r, float64(s.w)*k)
	}
	if e.Elite {
		r += 8 // elite pips and shield arc are part of the footprint
	}
	return r
}
