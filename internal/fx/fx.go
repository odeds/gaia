// Package fx draws short-lived eye candy: sparkles, hearts, dust puffs,
// floating "+1" popups and treats flying up to the counter.
package fx

import (
	"image/color"
	"math"
	"math/rand"

	"gaia.com/internal/camera"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type kind int

const (
	sparkle kind = iota
	heart
	dust
)

type particle struct {
	kind                  kind
	x, y, vx, vy, gravity float64
	age, life, size       float64
	rot, spin             float64
	tint                  color.RGBA
}

type popup struct {
	text      string
	x, y, age float64
	rtl       bool
	tint      color.RGBA
	size      float64
}

// ring is an expanding, fading circle (a pickup "pop", a double jump).
type ring struct {
	x, y, radius, age, life float64
	tint                    color.RGBA
}

type flyer struct {
	img              *ebiten.Image
	sx, sy, tx, ty   float64
	age, life, scale float64
}

// TextFunc draws centred text; fx uses it for popups so it does not need fonts.
type TextFunc func(screen *ebiten.Image, s string, x, y, size, alpha, scale float64, rtl bool, tint color.Color)

type FX struct {
	parts   []particle
	popups  []popup
	flyers  []flyer
	rings   []ring
	shake   float64
	rng     *rand.Rand
	star    *ebiten.Image
	heart   *ebiten.Image
	dot     *ebiten.Image
	Arrived int // flyers that reached the counter since the last Update
}

// New takes the sprites used for sparkles and hearts.
func New(star, heartImg *ebiten.Image) *FX {
	return &FX{rng: rand.New(rand.NewSource(7)), star: star, heart: heartImg, dot: softDot()}
}

func (f *FX) Clear() {
	f.parts, f.popups, f.flyers, f.rings = f.parts[:0], f.popups[:0], f.flyers[:0], f.rings[:0]
	f.shake = 0
}

// Ring pops an expanding circle out of (x, y) in world space.
func (f *FX) Ring(x, y, radius float64, tint color.RGBA) {
	f.rings = append(f.rings, ring{x: x, y: y, radius: radius, life: 0.4, tint: tint})
}

// Trail drops a few small, slow sparkles at (x, y): a glittering wake.
func (f *FX) Trail(x, y float64) {
	for i := 0; i < 2; i++ {
		f.parts = append(f.parts, particle{
			kind: sparkle, x: x + 24*f.rng.Float64() - 12, y: y + 24*f.rng.Float64() - 12,
			vx: 30*f.rng.Float64() - 15, vy: 20 * f.rng.Float64(), gravity: 40,
			life: 0.35 + 0.25*f.rng.Float64(), size: 8 + 8*f.rng.Float64(),
			rot: f.rng.Float64() * 6, spin: 4*f.rng.Float64() - 2,
			tint: sparkleTints[f.rng.Intn(len(sparkleTints))],
		})
	}
}

// Firework bursts a ring of sparkles of one colour, with a ring, at (x, y).
func (f *FX) Firework(x, y float64) {
	tint := fireworkTints[f.rng.Intn(len(fireworkTints))]
	const n = 22
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * (float64(i) + f.rng.Float64()*0.4) / n
		v := 260 + 60*f.rng.Float64()
		f.parts = append(f.parts, particle{
			kind: sparkle, x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a) * v, gravity: 220,
			life: 0.8 + 0.3*f.rng.Float64(), size: 14 + 8*f.rng.Float64(),
			rot: f.rng.Float64() * 6, spin: 6*f.rng.Float64() - 3, tint: tint,
		})
	}
	f.Ring(x, y, 120, tint)
}

// Light tints: they multiply the yellow star sprite, so deep colours go muddy.
var fireworkTints = []color.RGBA{{255, 190, 225, 255}, {255, 255, 210, 255}, {200, 240, 255, 255}, {220, 255, 200, 255}, {235, 210, 255, 255}}

// Shake jolts the camera; strength is in pixels and fades quickly.
func (f *FX) Shake(strength float64) { f.shake = math.Max(f.shake, strength) }

// ShakeOffset is the camera jolt for this frame.
func (f *FX) ShakeOffset() (float64, float64) {
	if f.shake < 0.3 {
		return 0, 0
	}
	return (f.rng.Float64()*2 - 1) * f.shake, (f.rng.Float64()*2 - 1) * f.shake
}

var sparkleTints = []color.RGBA{{255, 236, 120, 255}, {255, 255, 255, 255}, {255, 190, 230, 255}, {170, 230, 255, 255}}

// Sparkles bursts n little stars out of (x, y) in world space.
func (f *FX) Sparkles(x, y float64, n int, speed float64) {
	for i := 0; i < n; i++ {
		a := f.rng.Float64() * 2 * math.Pi
		v := speed * (0.4 + 0.6*f.rng.Float64())
		f.parts = append(f.parts, particle{
			kind: sparkle, x: x, y: y, vx: math.Cos(a) * v, vy: math.Sin(a)*v - 60, gravity: 260,
			life: 0.5 + 0.4*f.rng.Float64(), size: 12 + 12*f.rng.Float64(),
			rot: f.rng.Float64() * 6, spin: 6*f.rng.Float64() - 3,
			tint: sparkleTints[f.rng.Intn(len(sparkleTints))],
		})
	}
}

// Hearts float a few hearts up from (x, y).
func (f *FX) Hearts(x, y float64, n int) {
	for i := 0; i < n; i++ {
		f.parts = append(f.parts, particle{
			kind: heart, x: x + 30*f.rng.Float64() - 15, y: y, vx: 80*f.rng.Float64() - 40, vy: -90 - 80*f.rng.Float64(),
			gravity: -40, life: 1.0 + 0.5*f.rng.Float64(), size: 22 + 12*f.rng.Float64(),
			rot: 0.4*f.rng.Float64() - 0.2, tint: color.RGBA{255, 255, 255, 255},
		})
	}
}

// Dust kicks up soft puffs at the feet (landing, take-off).
func (f *FX) Dust(x, y float64, n int) {
	for i := 0; i < n; i++ {
		dir := float64(i%2*2 - 1)
		f.parts = append(f.parts, particle{
			kind: dust, x: x + dir*10, y: y - 4, vx: dir * (40 + 70*f.rng.Float64()), vy: -20 - 30*f.rng.Float64(),
			gravity: 30, life: 0.35 + 0.2*f.rng.Float64(), size: 16 + 12*f.rng.Float64(),
			tint: color.RGBA{255, 250, 235, 255},
		})
	}
}

// Popup floats a short text (e.g. "+1") up from (x, y) in world space.
func (f *FX) Popup(x, y float64, text string, rtl bool, tint color.RGBA, size float64) {
	f.popups = append(f.popups, popup{text: text, x: x, y: y, rtl: rtl, tint: tint, size: size})
}

// Fly sends img from screen point (sx, sy) to (tx, ty) along an arc.
func (f *FX) Fly(img *ebiten.Image, sx, sy, tx, ty, scale float64) {
	f.flyers = append(f.flyers, flyer{img: img, sx: sx, sy: sy, tx: tx, ty: ty, life: 0.6, scale: scale})
}

func (f *FX) Update(dt float64) {
	f.Arrived = 0
	f.shake *= math.Exp(-14 * dt)
	rings := f.rings[:0]
	for _, r := range f.rings {
		r.age += dt
		if r.age < r.life {
			rings = append(rings, r)
		}
	}
	f.rings = rings
	parts := f.parts[:0]
	for _, p := range f.parts {
		p.age += dt
		if p.age >= p.life {
			continue
		}
		p.vy += p.gravity * dt
		p.x += p.vx * dt
		p.y += p.vy * dt
		p.vx *= math.Exp(-1.5 * dt)
		p.rot += p.spin * dt
		parts = append(parts, p)
	}
	f.parts = parts
	popups := f.popups[:0]
	for _, p := range f.popups {
		p.age += dt
		if p.age < 1.0 {
			popups = append(popups, p)
		}
	}
	f.popups = popups
	flyers := f.flyers[:0]
	for _, fl := range f.flyers {
		fl.age += dt
		if fl.age >= fl.life {
			f.Arrived++
			continue
		}
		flyers = append(flyers, fl)
	}
	f.flyers = flyers
}

func (f *FX) Draw(screen *ebiten.Image, view camera.Camera, drawText TextFunc) {
	for _, r := range f.rings {
		t := r.age / r.life
		x, y := view.WorldToScreen(r.x, r.y)
		c := r.tint
		a := 1 - t
		c = color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(255 * a)}
		vector.StrokeCircle(screen, float32(x), float32(y), float32(r.radius*easeOut(t)), float32(2+6*(1-t)), c, true)
	}
	for _, p := range f.parts {
		t := p.age / p.life
		img := f.star
		alpha := 1 - t*t
		size := p.size
		switch p.kind {
		case heart:
			img = f.heart
			size *= 0.6 + 0.4*math.Min(1, p.age*6)
		case dust:
			img = f.dot
			size *= 1 + t
			alpha = 0.55 * (1 - t)
		case sparkle:
			size *= 1 - 0.5*t
		}
		if img == nil {
			continue
		}
		b := img.Bounds()
		sc := size / float64(max(b.Dx(), b.Dy()))
		x, y := view.WorldToScreen(p.x, p.y)
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		o.GeoM.Rotate(p.rot)
		o.GeoM.Scale(sc, sc)
		o.GeoM.Translate(x, y)
		o.ColorScale.ScaleWithColor(p.tint)
		o.ColorScale.ScaleAlpha(float32(alpha))
		screen.DrawImage(img, o)
	}
	for _, p := range f.popups {
		x, y := view.WorldToScreen(p.x, p.y-70*easeOut(p.age))
		pop := 1 + 0.4*math.Max(0, 1-p.age*6)
		drawText(screen, p.text, x, y, p.size, math.Min(1, 3*(1-p.age)), pop, p.rtl, p.tint)
	}
	for _, fl := range f.flyers {
		t := easeIn(fl.age / fl.life)
		x := fl.sx + (fl.tx-fl.sx)*t
		y := fl.sy + (fl.ty-fl.sy)*t - 120*math.Sin(math.Pi*t)
		b := fl.img.Bounds()
		sc := fl.scale * (1 - 0.45*t)
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		o.GeoM.Rotate(4 * t)
		o.GeoM.Scale(sc, sc)
		o.GeoM.Translate(x, y)
		screen.DrawImage(fl.img, o)
	}
}

func easeOut(t float64) float64 { t = math.Min(1, t); return 1 - (1-t)*(1-t) }
func easeIn(t float64) float64  { t = math.Min(1, t); return t * t * (3 - 2*t) }

func softDot() *ebiten.Image {
	const size = 32
	img := ebiten.NewImage(size, size)
	pix := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := (float64(x) + 0.5 - size/2) / (size / 2)
			dy := (float64(y) + 0.5 - size/2) / (size / 2)
			a := math.Max(0, 1-math.Sqrt(dx*dx+dy*dy))
			v := byte(a * 255)
			i := (y*size + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, v // premultiplied white
		}
	}
	img.WritePixels(pix)
	return img
}
