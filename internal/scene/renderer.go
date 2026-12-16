package scene

import (
	"image/color"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
)

// Transform animates one placement for a frame: an offset, a squash or
// stretch, a tilt and a brightness boost, around the sprite's bottom centre
// (or its centre with PivotCenter). The zero value draws it unchanged.
type Transform struct {
	DX, DY         float64
	ScaleX, ScaleY float64 // 0 means 1
	Rotate         float64
	Bright         float64 // 0 means 1; above 1 glows
	PivotCenter    bool
	Hidden         bool
}

// Decorator returns the animation for a placement; nil draws everything still.
type Decorator func(index int, placement level.Placement, sprite assets.Sprite) Transform

type Renderer struct {
	catalog *assets.Catalog
}

func NewRenderer(catalog *assets.Catalog) *Renderer {
	return &Renderer{catalog: catalog}
}

// Draw paints the sky colour, then parallax layers (placements with a
// Parallax factor, back to front in list order), then world-locked placements.
// Placements whose index is in hidden (collected items) are skipped; gliding
// platforms are drawn where they are at clock (seconds into the level).
func (r *Renderer) Draw(screen *ebiten.Image, frame level.Frame, view camera.Camera, clock float64, hidden map[int]bool, decorate Decorator) {
	screen.Fill(color.RGBA{R: 137, G: 207, B: 235, A: 255})
	screenW := float64(screen.Bounds().Dx())
	for _, parallaxPass := range []bool{true, false} {
		for index, placement := range frame.Placements {
			if (placement.Parallax > 0) != parallaxPass || hidden[index] {
				continue
			}
			sprite, exists := r.catalog.Sprite(placement.AssetID)
			if !exists {
				continue
			}
			dx, dy := placement.Offset(clock)
			x, y := view.WorldToScreen(placement.X+dx, placement.Y+dy)
			if placement.Parallax > 0 {
				x = placement.X - view.X*placement.Parallax
				y = placement.Y - view.Y*placement.Parallax
			}
			b := sprite.Image.Bounds()
			w, h := float64(b.Dx()), float64(b.Dy())
			if x > screenW+50 || x+w*placement.Scale < -50 {
				continue // off screen
			}
			var t Transform
			if decorate != nil && placement.Parallax == 0 {
				t = decorate(index, placement, sprite)
			}
			if t.Hidden {
				continue
			}
			sx, sy := t.ScaleX, t.ScaleY
			if sx == 0 {
				sx = 1
			}
			if sy == 0 {
				sy = 1
			}
			px, py := w/2, h
			if t.PivotCenter {
				py = h / 2
			}
			options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			options.GeoM.Translate(-px, -py)
			options.GeoM.Scale(sx, sy)
			options.GeoM.Rotate(t.Rotate)
			options.GeoM.Translate(px, py)
			options.GeoM.Scale(placement.Scale, placement.Scale)
			options.GeoM.Translate(x+t.DX, y+t.DY)
			if t.Bright > 0 && t.Bright != 1 {
				options.ColorScale.Scale(float32(t.Bright), float32(t.Bright), float32(t.Bright), 1)
			}
			screen.DrawImage(sprite.Image, options)
		}
	}
}
