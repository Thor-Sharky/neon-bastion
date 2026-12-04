package main

import (
	"bytes"
	"embed"
	"io"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

const sampleRate = 44100

type Sound struct {
	ctx     *audio.Context
	clips   [NumSfx][]byte
	vols    [NumSfx]float64
	last    [NumSfx]time.Time
	gap     [NumSfx]time.Duration
	music   *audio.Player
	boss    *audio.Player
	menu    *audio.Player
	menuMix float64
	bossMix float64 // 0 = main track, 1 = boss track
	bossOn  bool
	sfxOn   bool
	musicOn bool
	sfxVol  float64
	musVol  float64
	active  int
}

func toPCM(s []float64) []byte {
	b := make([]byte, len(s)*4)
	for i, v := range s {
		if v > 1 {
			v = 1
		} else if v < -1 {
			v = -1
		}
		x := int16(v * 32000)
		b[i*4] = byte(x)
		b[i*4+1] = byte(x >> 8)
		b[i*4+2] = byte(x)
		b[i*4+3] = byte(x >> 8)
	}
	return b
}

// synth helpers
func gen(dur float64, f func(t, p float64) float64) []float64 {
	n := int(dur * sampleRate)
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / sampleRate
		out[i] = f(t, t/dur)
	}
	return out
}

func sq(ph float64) float64 {
	if math.Mod(ph, 1) < 0.5 {
		return 1
	}
	return -1
}
func tri(ph float64) float64 { p := math.Mod(ph, 1); return 4*math.Abs(p-0.5) - 1 }

func sweep(f0, f1, dur, vol float64, wave func(float64) float64) []float64 {
	ph := 0.0
	return gen(dur, func(t, p float64) float64 {
		f := f0 + (f1-f0)*p
		ph += f / sampleRate
		env := math.Pow(1-p, 2)
		return wave(ph) * env * vol
	})
}

func noise(dur, vol, lp float64) []float64 {
	r := rand.New(rand.NewSource(1))
	y := 0.0
	return gen(dur, func(t, p float64) float64 {
		y += (r.Float64()*2 - 1 - y) * lp
		return y * math.Pow(1-p, 2.5) * vol
	})
}

func mix(a ...[]float64) []float64 {
	n := 0
	for _, x := range a {
		if len(x) > n {
			n = len(x)
		}
	}
	out := make([]float64, n)
	for _, x := range a {
		for i, v := range x {
			out[i] += v
		}
	}
	return out
}

func seq(notes []float64, each, vol float64) []float64 {
	var out []float64
	for _, f := range notes {
		out = append(out, sweep(f, f, each, vol, tri)...)
	}
	return out
}

func sine(ph float64) float64 { return math.Sin(ph * 2 * math.Pi) }

func NewSound(sfxOn, musicOn bool) *Sound {
	s := &Sound{sfxOn: sfxOn, musicOn: musicOn, sfxVol: 1, musVol: 1}
	if os.Getenv("NB_NOAUDIO") != "" {
		return s
	}
	s.ctx = audio.NewContext(sampleRate)
	set := func(id Sfx, data []float64, vol float64, gapMs int) {
		s.clips[id] = toPCM(data)
		s.vols[id] = vol
		s.gap[id] = time.Duration(gapMs) * time.Millisecond
	}
	set(SfxShoot, sweep(1400, 700, 0.05, 0.5, sq), 0.10, 60)
	set(SfxHit, mix(sweep(180, 60, 0.18, 0.7, sine), noise(0.15, 0.5, 0.2)), 0.3, 70)
	set(SfxZap, mix(noise(0.12, 0.6, 0.9), sweep(2400, 1200, 0.1, 0.25, sq)), 0.18, 80)
	set(SfxPop, sweep(700, 200, 0.08, 0.6, tri), 0.22, 35)
	set(SfxCoin, mix(seq([]float64{1318, 1760}, 0.06, 0.5)), 0.25, 80)
	set(SfxBuy, sweep(500, 1100, 0.08, 0.6, tri), 0.3, 30)
	set(SfxUpgrade, seq([]float64{660, 880, 1320}, 0.05, 0.5), 0.3, 70)
	set(SfxHurt, mix(sweep(140, 70, 0.18, 0.7, sq), noise(0.12, 0.3, 0.1)), 0.22, 180)
	set(SfxWave, mix(seq([]float64{440, 554, 659}, 0.09, 0.45), sweep(220, 220, 0.35, 0.3, tri)), 0.35, 200)
	set(SfxBossDie, mix(sweep(120, 30, 0.9, 0.8, sine), noise(0.7, 0.6, 0.08), sweep(80, 40, 0.9, 0.3, sq)), 0.5, 200)
	set(SfxBoom, mix(sweep(90, 25, 1.0, 0.9, sine), noise(0.9, 0.8, 0.12)), 0.6, 200)
	set(SfxClick, sweep(1800, 1500, 0.025, 0.5, sq), 0.18, 20)
	set(SfxFrost, mix(noise(0.25, 0.4, 0.5), sweep(3000, 2000, 0.2, 0.08, sine)), 0.16, 120)
	set(SfxLaser, mix(sweep(300, 900, 1.2, 0.4, sq), sweep(150, 450, 1.2, 0.3, sine)), 0.25, 500)
	set(SfxMissile, mix(noise(0.3, 0.5, 0.3), sweep(600, 1200, 0.25, 0.2, sq)), 0.2, 150)
	set(SfxError, sweep(200, 150, 0.12, 0.5, sq), 0.2, 100)

	s.loadRecorded()
	var loop *audio.InfiniteLoop
	if b, err := audioFS.ReadFile("assets/audio/music.mp3"); err == nil {
		if st, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(b)); err == nil {
			loop = audio.NewInfiniteLoop(st, st.Length())
		}
	}
	if loop == nil {
		music := toPCM(makeMusic())
		loop = audio.NewInfiniteLoop(bytes.NewReader(music), int64(len(music)))
	}
	p, err := s.ctx.NewPlayer(loop)
	if err == nil {
		s.music = p
		p.SetVolume(0.32)
		if musicOn {
			p.Play()
		}
	}
	mm := toPCM(makeMusic())
	if mp, err := s.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(mm), int64(len(mm)))); err == nil {
		s.menu = mp
		mp.SetVolume(0)
	}
	bm := toPCM(makeBossMusic())
	if bp, err := s.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(bm), int64(len(bm)))); err == nil {
		s.boss = bp
		bp.SetVolume(0)
	}
	return s
}

// UpdateMusic crossfades between the menu, battle and boss tracks. Call once per frame.
func (s *Sound) UpdateMusic(menu, boss bool) {
	if s.music == nil {
		return
	}
	step := func(v *float64, on bool, up, down float64) {
		if on {
			*v = math.Min(1, *v+up)
		} else {
			*v = math.Max(0, *v-down)
		}
	}
	step(&s.menuMix, menu && s.menu != nil, 1.0/90, 1.0/60)
	step(&s.bossMix, boss && !menu && s.boss != nil, 1.0/90, 1.0/150)
	set := func(p *audio.Player, vol float64) {
		if p == nil {
			return
		}
		if vol > 0.0005 && !p.IsPlaying() {
			p.Play()
		} else if vol <= 0.0005 && p.IsPlaying() {
			p.Pause()
		}
		p.SetVolume(vol)
	}
	set(s.music, 0.45*s.musVol*(1-s.menuMix)*(1-0.85*s.bossMix))
	set(s.menu, 0.4*s.musVol*s.menuMix)
	set(s.boss, 0.5*s.musVol*s.bossMix*(1-s.menuMix))
}

// makeBossMusic synthesizes a driving 140 BPM boss loop (E minor).
func makeBossMusic() []float64 {
	bpm := 140.0
	beat := 60 / bpm
	bars := 8
	n := int(beat * 4 * float64(bars) * sampleRate)
	out := make([]float64, n)
	add := func(start float64, dur float64, f func(t float64) float64) {
		i0 := int(start * sampleRate)
		for i := 0; i < int(dur*sampleRate) && i0+i < n; i++ {
			out[i0+i] += f(float64(i) / sampleRate)
		}
	}
	saw := func(ph float64) float64 { return 2*(ph-math.Floor(ph)) - 1 }
	roots := []float64{41.2, 41.2, 32.7, 36.71} // E1 E1 C1 D1
	for bar := 0; bar < bars; bar++ {
		r := roots[bar%4]
		for b := 0; b < 4; b++ {
			t0 := (float64(bar*4 + b)) * beat
			// kick
			add(t0, 0.22, func(t float64) float64 {
				f := 50 + 90*math.Exp(-t*30)
				return 0.9 * math.Sin(2*math.Pi*f*t) * math.Exp(-t*14)
			})
			// snare on 2 and 4
			if b%2 == 1 {
				add(t0, 0.18, func(t float64) float64 {
					return (rand.Float64()*2 - 1) * 0.35 * math.Exp(-t*22)
				})
			}
			// off-beat hats
			add(t0+beat/2, 0.04, func(t float64) float64 {
				return (rand.Float64()*2 - 1) * 0.12 * math.Exp(-t*90)
			})
			// 16th-note bass arpeggio
			pattern := []float64{0, 12, 7, 12}
			for k := 0; k < 4; k++ {
				f := r * 2 * math.Pow(2, pattern[k]/12)
				add(t0+float64(k)*beat/4, beat/4, func(t float64) float64 {
					env := math.Exp(-t * 9)
					return 0.22 * env * (0.6*saw(f*t) + 0.4*sq(f*t*0.5))
				})
			}
		}
		// alarm lead stab at the start of every other bar
		if bar%2 == 0 {
			f := r * 16
			add(float64(bar*4)*beat, beat*1.5, func(t float64) float64 {
				vib := 1 + 0.01*math.Sin(2*math.Pi*6*t)
				return 0.07 * math.Exp(-t*1.5) * (sq(f*vib*t) + 0.5*sq(f*1.5*vib*t))
			})
		}
	}
	// soft clip
	for i, v := range out {
		out[i] = math.Tanh(v * 1.1)
	}
	return out
}

func (s *Sound) Play(id Sfx) {
	if !s.sfxOn || s.ctx == nil || s.clips[id] == nil {
		return
	}
	now := time.Now()
	if now.Sub(s.last[id]) < s.gap[id] {
		return
	}
	s.last[id] = now
	p := s.ctx.NewPlayerFromBytes(s.clips[id])
	p.SetVolume(s.vols[id] * s.sfxVol)
	p.Play()
}

func (s *Sound) SetMusic(on bool) {
	s.musicOn = on
	if s.music == nil {
		return
	}
	if on {
		s.music.Play()
	} else {
		s.music.Pause()
	}
}

// ambient synthwave loop
func makeMusic() []float64 {
	bpm := 100.0
	beat := 60 / bpm
	bars := 8
	total := beat * 4 * float64(bars)
	n := int(total * sampleRate)
	out := make([]float64, n)
	// chord roots (A minor-ish progression): Am F C G
	roots := []float64{110, 87.31, 130.81, 98}
	chords := [][]float64{{0, 3, 7, 10}, {0, 4, 7, 11}, {0, 4, 7, 9}, {0, 4, 7, 10}}
	semi := func(f float64, s float64) float64 { return f * math.Pow(2, s/12) }
	for bar := 0; bar < bars; bar++ {
		ci := (bar / 2) % 4
		root := roots[ci]
		bs := float64(bar) * beat * 4
		// pad
		for _, iv := range chords[ci] {
			f := semi(root*2, float64(iv))
			start := int(bs * sampleRate)
			ln := int(beat * 4 * sampleRate)
			for i := 0; i < ln && start+i < n; i++ {
				t := float64(i) / sampleRate
				p := float64(i) / float64(ln)
				env := math.Min(1, p*6) * math.Min(1, (1-p)*4)
				v := (sine(f*t) + 0.3*sine(f*1.003*t) + 0.15*tri(f*2*t)) * env * 0.035
				out[start+i] += v
			}
		}
		// bass on eighths
		for e := 0; e < 8; e++ {
			f := root
			if e%4 == 3 {
				f = semi(root, 7)
			}
			start := int((bs + float64(e)*beat/2) * sampleRate)
			ln := int(beat / 2 * sampleRate)
			for i := 0; i < ln && start+i < n; i++ {
				t := float64(i) / sampleRate
				p := float64(i) / float64(ln)
				out[start+i] += tri(f*t) * math.Pow(1-p, 1.5) * 0.12
			}
		}
		// arpeggio sixteenths
		for s16 := 0; s16 < 16; s16++ {
			iv := chords[ci][[]int{0, 1, 2, 3, 2, 1, 2, 3}[s16%8]]
			oct := 4.0
			if s16 >= 8 && bar%2 == 1 {
				oct = 8
			}
			f := semi(root*oct, float64(iv))
			start := int((bs + float64(s16)*beat/4) * sampleRate)
			ln := int(beat / 4 * sampleRate * 0.9)
			for i := 0; i < ln && start+i < n; i++ {
				t := float64(i) / sampleRate
				p := float64(i) / float64(ln)
				out[start+i] += sq(f*t) * math.Pow(1-p, 3) * 0.022
			}
		}
		// soft kick on beats, hat on offbeats
		for b := 0; b < 4; b++ {
			start := int((bs + float64(b)*beat) * sampleRate)
			ln := int(0.18 * sampleRate)
			ph := 0.0
			for i := 0; i < ln && start+i < n; i++ {
				p := float64(i) / float64(ln)
				ph += (110 - 70*p) / sampleRate
				out[start+i] += sine(ph) * math.Pow(1-p, 2) * 0.22
			}
		}
	}
	r := rand.New(rand.NewSource(3))
	for h := 0; h < bars*8; h++ {
		if h%2 == 0 {
			continue
		}
		start := int(float64(h) * beat / 2 * sampleRate)
		ln := int(0.04 * sampleRate)
		prev := 0.0
		for i := 0; i < ln && start+i < n; i++ {
			p := float64(i) / float64(ln)
			x := r.Float64()*2 - 1
			out[start+i] += (x - prev) * math.Pow(1-p, 2) * 0.03
			prev = x
		}
	}
	// simple echo for space
	d := int(beat * 0.75 * sampleRate)
	for i := d; i < n; i++ {
		out[i] += out[i-d] * 0.25
	}
	return out
}

// SetVolumes applies master/music/sfx volume (0..1).
func (s *Sound) SetVolumes(master, music, sfx float64) {
	s.sfxVol = master * sfx
	s.musVol = master * music
	s.sfxOn = s.sfxVol > 0.001
	if s.music == nil {
		return
	}
	s.UpdateMusic(s.menuMix > 0.5, s.bossMix > 0.5)
}

// Recorded sound effects (generated with ElevenLabs) are embedded in the binary.
// Any missing file falls back to the procedural synth version.
//
//go:embed assets/audio
var audioFS embed.FS

var recorded = map[Sfx]struct {
	name string
	vol  float64
	gap  int
}{
	SfxShoot:   {"shoot", 0.18, 70},
	SfxHit:     {"hit", 0.3, 80},
	SfxZap:     {"zap", 0.35, 90},
	SfxPop:     {"pop", 0.28, 45},
	SfxBuy:     {"buy", 0.45, 40},
	SfxUpgrade: {"upgrade", 0.55, 100},
	SfxHurt:    {"hurt", 0.4, 200},
	SfxWave:    {"wave", 0.5, 300},
	SfxBossDie: {"bossdie", 0.75, 300},
	SfxBoom:    {"boom", 0.55, 200},
	SfxClick:   {"click", 0.4, 30},
	SfxFrost:   {"frost", 0.45, 200},
	SfxLaser:   {"laser", 0.45, 800},
	SfxMissile: {"missile", 0.4, 200},
	SfxError:   {"error", 0.45, 120},
}

func (s *Sound) loadRecorded() {
	for id, r := range recorded {
		b, err := audioFS.ReadFile("assets/audio/" + r.name + ".mp3")
		if err != nil {
			continue
		}
		st, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(b))
		if err != nil {
			continue
		}
		pcm, err := io.ReadAll(st)
		if err != nil || len(pcm) == 0 {
			continue
		}
		s.clips[id] = pcm
		s.vols[id] = r.vol
		s.gap[id] = time.Duration(r.gap) * time.Millisecond
	}
}
