// Package sfx synthesizes the game's little sound effects (no audio files):
// chimes for treats, a boing for trampolines, a squeak for bunnies, and a
// music-box "Happy Birthday" for the finale.
package sfx

import (
	"encoding/binary"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

type Sound int

const (
	Jump Sound = iota
	Land
	Boing
	Hoop
	Bunny
	Fanfare
	Birthday
	DoubleJump
	Pop    // a firework or a combo
	Whoosh // a running footstep is silent; this is the double jump's flip
	soundCount
)

// collectNotes is a pentatonic run: quick pickups climb the scale.
var collectNotes = []float64{72, 74, 76, 79, 81, 84, 86, 88}

type Player struct {
	ctx            *audio.Context
	sounds         [soundCount][]byte
	collect        [][]byte
	collectPlayers []*audio.Player
	Muted          bool
	music          *audio.Player
}

func New() *Player {
	p := &Player{ctx: audio.CurrentContext()}
	if p.ctx == nil {
		p.ctx = audio.NewContext(sampleRate)
	}
	p.sounds[Jump] = render(0.16, func(t float64) float64 {
		f := 380 + 900*t
		return 0.18 * square(f*t) * env(t, 0.005, 0.16)
	})
	p.sounds[Land] = render(0.08, func(t float64) float64 {
		return 0.25 * math.Sin(2*math.Pi*(110-300*t)*t) * env(t, 0.002, 0.08)
	})
	p.sounds[Boing] = render(0.5, func(t float64) float64 {
		f := 160 + 420*(1-math.Exp(-9*t)) + 25*math.Sin(2*math.Pi*14*t)
		return 0.4 * math.Sin(2*math.Pi*f*t) * env(t, 0.005, 0.5)
	})
	p.sounds[Bunny] = render(0.22, func(t float64) float64 {
		chirp := math.Mod(t, 0.11)
		f := 1500 + 2200*chirp
		return 0.18 * math.Sin(2*math.Pi*f*t) * env(chirp, 0.003, 0.1)
	})
	p.sounds[DoubleJump] = render(0.22, func(t float64) float64 {
		f := 620 + 1500*t
		return 0.14 * (square(f*t) + 0.5*math.Sin(2*math.Pi*2*f*t)) * env(t, 0.004, 0.22)
	})
	p.sounds[Pop] = melody([]note{{84, 0.05}, {88, 0.05}, {91, 0.2}}, 0.22)
	p.sounds[Hoop] = melody([]note{{72, 0.07}, {76, 0.07}, {79, 0.07}, {84, 0.3}}, 0.32)
	p.sounds[Fanfare] = melody([]note{{67, 0.12}, {72, 0.12}, {76, 0.12}, {79, 0.22}, {76, 0.1}, {79, 0.5}}, 0.32)
	// Happy Birthday (traditional melody, public domain), in 3/4 at ~110 bpm.
	const b = 0.36
	p.sounds[Birthday] = melody([]note{
		{67, b * 0.75}, {67, b * 0.25}, {69, b}, {67, b}, {72, b}, {71, b * 2},
		{67, b * 0.75}, {67, b * 0.25}, {69, b}, {67, b}, {74, b}, {72, b * 2},
		{67, b * 0.75}, {67, b * 0.25}, {79, b}, {76, b}, {72, b}, {71, b}, {69, b * 2},
		{77, b * 0.75}, {77, b * 0.25}, {76, b}, {72, b}, {74, b}, {72, b * 3},
	}, 0.3)
	for _, n := range collectNotes {
		f := midi(n)
		p.collect = append(p.collect, render(0.35, func(t float64) float64 {
			return 0.22 * (math.Sin(2*math.Pi*f*t) + 0.4*math.Sin(4*math.Pi*f*t)) * env(t, 0.003, 0.35)
		}))
	}
	p.collectPlayers = make([]*audio.Player, len(p.collect))
	for i, sound := range p.collect {
		p.collectPlayers[i] = p.ctx.NewPlayerFromBytes(sound)
	}
	return p
}

// Play starts a one-shot effect.
func (p *Player) Play(s Sound) {
	if p == nil || p.Muted {
		return
	}
	pl := p.ctx.NewPlayerFromBytes(p.sounds[s])
	if s == Birthday {
		p.music = pl
	}
	pl.Play()
}

// Collect plays a chime; combo raises the pitch for quick successive pickups.
func (p *Player) Collect(combo int) {
	if p == nil || p.Muted {
		return
	}
	index := min(combo, len(p.collectPlayers)-1)
	player := p.collectPlayers[index]
	if player.IsPlaying() {
		p.ctx.NewPlayerFromBytes(p.collect[index]).Play()
		return
	}
	if err := player.Rewind(); err != nil {
		log.Printf("rewind collectible sound: %v", err)
		return
	}
	player.Play()
}

// StopMusic silences the birthday song (when a new game starts).
func (p *Player) StopMusic() {
	if p != nil && p.music != nil {
		p.music.PauseAndStopReading()
		p.music = nil
	}
}

type note struct {
	midi, seconds float64
}

func midi(n float64) float64 { return 440 * math.Pow(2, (n-69)/12) }

// melody renders notes with a soft music-box timbre.
func melody(notes []note, volume float64) []byte {
	total := 0.0
	for _, n := range notes {
		total += n.seconds
	}
	total += 0.6
	samples := make([]float64, int(total*sampleRate))
	start := 0.0
	for _, n := range notes {
		f := midi(n.midi)
		length := n.seconds + 0.5
		i0 := int(start * sampleRate)
		for i := 0; i < int(length*sampleRate) && i0+i < len(samples); i++ {
			t := float64(i) / sampleRate
			v := math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(4*math.Pi*f*t) + 0.12*math.Sin(6*math.Pi*f*t)
			samples[i0+i] += volume * v * env(t, 0.004, length)
		}
		start += n.seconds
	}
	return encode(samples)
}

func render(seconds float64, wave func(t float64) float64) []byte {
	samples := make([]float64, int(seconds*sampleRate))
	for i := range samples {
		samples[i] = wave(float64(i) / sampleRate)
	}
	return encode(samples)
}

// env is a quick attack then an exponential-ish fade to zero at length.
func env(t, attack, length float64) float64 {
	if t < attack {
		return t / attack
	}
	if t >= length {
		return 0
	}
	x := (t - attack) / (length - attack)
	return (1 - x) * math.Exp(-3*x)
}

func square(phase float64) float64 {
	if math.Mod(phase, 1) < 0.5 {
		return 1
	}
	return -1
}

// encode converts mono samples to 16-bit little-endian stereo.
func encode(samples []float64) []byte {
	out := make([]byte, len(samples)*4)
	for i, s := range samples {
		v := int16(max(-1, min(1, s)) * 32000)
		binary.LittleEndian.PutUint16(out[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(out[i*4+2:], uint16(v))
	}
	return out
}
