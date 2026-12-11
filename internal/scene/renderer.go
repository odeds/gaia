package scene

import (
	"image/color"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
)

type Renderer struct {
	catalog *assets.Catalog
}

func NewRenderer(catalog *assets.Catalog) *Renderer {
	return &Renderer{catalog: catalog}
}

func (r *Renderer) Draw(screen *ebiten.Image, frame level.Frame, view camera.Camera) {
	screen.Fill(color.RGBA{R: 137, G: 207, B: 235, A: 255})
	for _, placement := range frame.Placements {
		sprite, exists := r.catalog.Sprite(placement.AssetID)
		if !exists {
			continue
		}
		x, y := view.WorldToScreen(placement.X, placement.Y)
		options := &ebiten.DrawImageOptions{}
		options.GeoM.Scale(placement.Scale, placement.Scale)
		options.GeoM.Translate(x, y)
		screen.DrawImage(sprite.Image, options)
	}
}
