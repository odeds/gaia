// Package hud draws Hebrew text, the star counter and the confetti used by
// the birthday celebration.
package hud

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"gaia.com/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/text/language"
)

type HUD struct {
	source *text.GoTextFaceSource
	pixel  *ebiten.Image
	// Fixed screen width the layout is designed for; text never grows past it.
	ScreenWidth float64
}

func New() (*HUD, error) {
	data, err := assets.HebrewFont()
	if err != nil {
		return nil, fmt.Errorf("read embedded font: %w", err)
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse embedded font: %w", err)
	}
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)
	return &HUD{source: source, pixel: pixel, ScreenWidth: 1280}, nil
}

func (h *HUD) face(size float64, rtl bool) *text.GoTextFace {
	face := &text.GoTextFace{Source: h.source, Size: size}
	face.SetVariation(text.MustParseTag("wght"), 650)
	if rtl {
		face.Direction = text.DirectionRightToLeft
		face.Language = language.Hebrew
	}
	return face
}

// Style controls how Text draws a string.
type Style struct {
	Size      float64
	Fill      color.Color
	Outline   color.Color // nil: the default dark plum
	NoOutline bool
	RTL       bool    // Hebrew
	Scale     float64 // pop-in animation; 0 means 1
	Alpha     float64 // 0 means fully opaque
	// MaxWidth shrinks the text to fit; 0 means 90% of the screen.
	MaxWidth float64
}

var defaultOutline = color.RGBA{70, 24, 84, 255}

// Text draws s centred on (cx, cy) with a thick rounded outline and a soft
// drop shadow so it reads on any background. Long strings are shrunk to fit
// the screen, so Hebrew titles can never run off the edge.
func (h *HUD) Text(screen *ebiten.Image, s string, cx, cy float64, st Style) {
	size := st.Size
	maxWidth := st.MaxWidth
	if maxWidth <= 0 {
		maxWidth = h.ScreenWidth * 0.9
	}
	face := h.face(size, st.RTL)
	if w, _ := text.Measure(s, face, 0); w > maxWidth {
		size *= maxWidth / w
		face = h.face(size, st.RTL)
	}
	scale := st.Scale
	if scale <= 0 {
		scale = 1
	}
	alpha := st.Alpha
	if alpha <= 0 {
		alpha = 1
	}
	outline := st.Outline
	if outline == nil {
		outline = defaultOutline
	}
	draw := func(dx, dy float64, c color.Color, a float64) {
		o := &text.DrawOptions{}
		// Centre in both directions; for right-to-left text "start" would
		// mean the right edge, which pushed titles off the left of the screen.
		o.PrimaryAlign = text.AlignCenter
		o.SecondaryAlign = text.AlignCenter
		o.GeoM.Scale(scale, scale)
		o.GeoM.Translate(cx+dx*scale, cy+dy*scale)
		o.ColorScale.ScaleWithColor(c)
		o.ColorScale.ScaleAlpha(float32(a))
		o.Filter = ebiten.FilterLinear
		text.Draw(screen, s, face, o)
	}
	r := max(2, size*0.075)
	draw(0, r*1.6, color.RGBA{30, 10, 40, 255}, alpha*0.35)
	if !st.NoOutline {
		const steps = 16
		for i := 0; i < steps; i++ {
			a := 2 * math.Pi * float64(i) / steps
			draw(math.Cos(a)*r, math.Sin(a)*r, outline, alpha)
		}
	}
	draw(0, 0, st.Fill, alpha)
}

// RoundRect fills a rounded rectangle.
func RoundRect(screen *ebiten.Image, x, y, w, hgt, r float32, c color.Color) {
	vector.FillRect(screen, x+r, y, w-2*r, hgt, c, true)
	vector.FillRect(screen, x, y+r, r, hgt-2*r, c, true)
	vector.FillRect(screen, x+w-r, y+r, r, hgt-2*r, c, true)
	for _, p := range [][2]float32{{x + r, y + r}, {x + w - r, y + r}, {x + r, y + hgt - r}, {x + w - r, y + hgt - r}} {
		vector.FillCircle(screen, p[0], p[1], r, c, true)
	}
}

// Counter is one icon+number pill in the top-left corner.
type Counter struct {
	Icon  *ebiten.Image
	Value string
	Pop   float64 // 0..1, bumps the icon when the value just changed
	Tint  color.Color
}

// DrawCounters draws the collected-items pills down the top-left corner.
func (h *HUD) DrawCounters(screen *ebiten.Image, counters []Counter) {
	x, y := 16.0, 14.0
	for _, c := range counters {
		face := h.face(40, false)
		tw, _ := text.Measure(c.Value, face, 0)
		w := 84 + tw
		RoundRect(screen, float32(x), float32(y), float32(w), 64, 32, color.RGBA{70, 24, 84, 170})
		if c.Icon != nil {
			const iconSize = 50.0
			b := c.Icon.Bounds()
			sc := iconSize / float64(max(b.Dx(), b.Dy())) * (1 + 0.35*c.Pop)
			o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			o.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
			o.GeoM.Rotate(0.25 * c.Pop)
			o.GeoM.Scale(sc, sc)
			o.GeoM.Translate(x+38, y+32)
			if c.Tint != nil {
				o.ColorScale.ScaleWithColor(c.Tint)
			}
			screen.DrawImage(c.Icon, o)
		}
		o := &text.DrawOptions{}
		o.SecondaryAlign = text.AlignCenter
		o.GeoM.Translate(x+70, y+31)
		o.ColorScale.ScaleWithColor(color.White)
		text.Draw(screen, c.Value, face, o)
		y += 74
	}
}

// DrawProgress draws the journey bar along the top: the finish at the far
// end (pulsing as she nears it) and a little Gaia sliding along as she goes.
func (h *HUD) DrawProgress(screen *ebiten.Image, fraction float64, gaia, finish *ebiten.Image, pulse float64) {
	const w, y = 440.0, 34.0
	x0 := h.ScreenWidth/2 - w/2
	fraction = min(max(fraction, 0), 1)
	RoundRect(screen, float32(x0-8), float32(y-13), float32(w+16), 26, 13, color.RGBA{70, 24, 84, 170})
	RoundRect(screen, float32(x0), float32(y-6), float32(w), 12, 6, color.RGBA{255, 255, 255, 70})
	if fraction > 0.02 {
		RoundRect(screen, float32(x0), float32(y-6), float32(w*fraction), 12, 6, color.RGBA{255, 214, 90, 255})
	}
	drawIcon := func(img *ebiten.Image, cx, cy, size float64) {
		if img == nil {
			return
		}
		b := img.Bounds()
		sc := size / float64(max(b.Dx(), b.Dy()))
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		o.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		o.GeoM.Scale(sc, sc)
		o.GeoM.Translate(cx, cy)
		screen.DrawImage(img, o)
	}
	drawIcon(finish, x0+w+30, y, 58*(1+0.06*pulse))
	drawIcon(gaia, x0+w*fraction, y-8, 64)
}

type confetto struct {
	x, y, vx, vy, spin, size float64
	tint                     color.RGBA
}

// Confetti is a simple falling-paper particle burst.
type Confetti struct {
	pieces []confetto
	rng    *rand.Rand
}

func NewConfetti() *Confetti { return &Confetti{rng: rand.New(rand.NewSource(6))} }

func (c *Confetti) Burst(width int, count int) {
	palette := []color.RGBA{{255, 94, 140, 255}, {255, 205, 60, 255}, {90, 200, 250, 255}, {150, 220, 90, 255}, {190, 120, 255, 255}}
	for i := 0; i < count; i++ {
		c.pieces = append(c.pieces, confetto{
			x: c.rng.Float64() * float64(width), y: -20 - c.rng.Float64()*300,
			vx: c.rng.Float64()*80 - 40, vy: 120 + c.rng.Float64()*160,
			spin: c.rng.Float64() * 6, size: 8 + c.rng.Float64()*8,
			tint: palette[c.rng.Intn(len(palette))],
		})
	}
}

func (c *Confetti) Update(delta float64, width, height int) {
	for i := range c.pieces {
		p := &c.pieces[i]
		p.x += p.vx * delta
		p.y += p.vy * delta
		p.spin += 4 * delta
		if p.y > float64(height)+20 {
			p.y = -20
			p.x = c.rng.Float64() * float64(width)
		}
	}
}

func (c *Confetti) Clear() { c.pieces = c.pieces[:0] }

func (c *Confetti) Draw(screen *ebiten.Image, pixel *ebiten.Image) {
	for _, p := range c.pieces {
		o := &ebiten.DrawImageOptions{}
		o.GeoM.Scale(p.size, p.size*0.55)
		o.GeoM.Rotate(p.spin)
		o.GeoM.Translate(p.x, p.y)
		o.ColorScale.ScaleWithColor(p.tint)
		screen.DrawImage(pixel, o)
	}
}

// Pixel exposes the shared 1x1 white image.
func (h *HUD) Pixel() *ebiten.Image { return h.pixel }
