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

type preparedPlacement struct {
	index     int
	placement level.Placement
	sprite    assets.Sprite
	width     float64
	height    float64
}

type Renderer struct {
	catalog           *assets.Catalog
	parallax          []preparedPlacement
	world             []preparedPlacement
	framePlacements   *level.Placement
	framePlacementLen int
	framePrepared     bool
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
	r.prepare(frame)
	r.drawPlacements(screen, r.parallax, screenW, view, clock, hidden, nil)
	r.drawPlacements(screen, r.world, screenW, view, clock, hidden, decorate)
}

func (r *Renderer) prepare(frame level.Frame) {
	var placements *level.Placement
	if len(frame.Placements) > 0 {
		placements = &frame.Placements[0]
	}
	if r.framePrepared && r.framePlacements == placements && r.framePlacementLen == len(frame.Placements) {
		return
	}

	r.parallax = r.parallax[:0]
	r.world = r.world[:0]
	for index, placement := range frame.Placements {
		sprite, exists := r.catalog.Sprite(placement.AssetID)
		if !exists {
			continue
		}
		bounds := sprite.Image.Bounds()
		prepared := preparedPlacement{
			index: index, placement: placement, sprite: sprite,
			width: float64(bounds.Dx()), height: float64(bounds.Dy()),
		}
		if placement.Parallax > 0 {
			r.parallax = append(r.parallax, prepared)
		} else {
			r.world = append(r.world, prepared)
		}
	}
	r.framePlacements = placements
	r.framePlacementLen = len(frame.Placements)
	r.framePrepared = true
}

func (r *Renderer) drawPlacements(screen *ebiten.Image, placements []preparedPlacement, screenW float64, view camera.Camera, clock float64, hidden map[int]bool, decorate Decorator) {
	for _, prepared := range placements {
		if hidden[prepared.index] {
			continue
		}
		placement := prepared.placement
		dx, dy := placement.Offset(clock)
		x, y := view.WorldToScreen(placement.X+dx, placement.Y+dy)
		if placement.Parallax > 0 {
			x = placement.X - view.X*placement.Parallax
			y = placement.Y - view.Y*placement.Parallax
		}
		w, h := prepared.width, prepared.height
		if x > screenW+50 || x+w*placement.Scale < -50 {
			continue
		}
		var t Transform
		if decorate != nil {
			t = decorate(prepared.index, placement, prepared.sprite)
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
		screen.DrawImage(prepared.sprite.Image, options)
	}
}
