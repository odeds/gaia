package editor

import (
	"fmt"
	"image/color"
	"strings"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	panelWidth = 280
	rowHeight  = 28
	listTop    = 174
)

type Editor struct {
	catalog    *assets.Catalog
	levels     *level.Manager
	camera     *camera.Camera
	sprites    []assets.Sprite
	pixel      *ebiten.Image
	active     bool
	selectedID string
	listOffset int
	status     string
}

func New(catalog *assets.Catalog, levels *level.Manager, view *camera.Camera) *Editor {
	sprites := catalog.Sprites()
	selectedID := ""
	for _, sprite := range sprites {
		if !sprite.Atlas && !sprite.Background {
			selectedID = sprite.ID
			break
		}
	}
	if selectedID == "" && len(sprites) > 0 {
		selectedID = sprites[0].ID
	}
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)
	return &Editor{
		catalog:    catalog,
		levels:     levels,
		camera:     view,
		sprites:    sprites,
		pixel:      pixel,
		selectedID: selectedID,
		status:     "Click a sprite, then click the level to place it.",
	}
}

func (e *Editor) Toggle() {
	e.active = !e.active
}

func (e *Editor) Active() bool {
	return e.active
}

func (e *Editor) PanelWidth() int {
	return panelWidth
}

func (e *Editor) Update(screenWidth, screenHeight int) error {
	mouseX, mouseY := ebiten.CursorPosition()
	panelX := max(0, screenWidth-panelWidth)
	_, wheelY := ebiten.Wheel()
	if mouseX >= panelX && mouseY >= listTop && mouseY < screenHeight {
		e.listOffset -= int(wheelY * 3)
		e.clampListOffset(screenHeight)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		return e.selectFrame(max(0, e.levels.CurrentFrameIndex()-1))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		return e.selectFrame(min(len(e.levels.Current().Frames)-1, e.levels.CurrentFrameIndex()+1))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) {
		if err := e.levels.AddFrame(); err != nil {
			return e.setError(err)
		}
		e.status = fmt.Sprintf("Added frame %d and autosaved.", e.levels.CurrentFrameIndex()+1)
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if mouseX >= panelX {
			return e.handlePanelClick(mouseX, mouseY, panelX, screenHeight)
		}
		sprite, exists := e.catalog.Sprite(e.selectedID)
		if !exists {
			return fmt.Errorf("selected editor asset %q is missing", e.selectedID)
		}
		worldX, worldY := e.camera.ScreenToWorld(float64(mouseX), float64(mouseY))
		scale := 1.0
		if sprite.Atlas {
			scale = 0.25
		}
		worldX -= float64(sprite.Image.Bounds().Dx()) * scale / 2
		worldY -= float64(sprite.Image.Bounds().Dy()) * scale / 2
		if err := e.levels.AddPlacement(sprite.ID, worldX, worldY, scale); err != nil {
			return e.setError(err)
		}
		e.status = "Placed " + sprite.Name + " (autosaved)."
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && mouseX < panelX {
		worldX, worldY := e.camera.ScreenToWorld(float64(mouseX), float64(mouseY))
		placements := e.levels.CurrentFrame().Placements
		for index := len(placements) - 1; index >= 0; index-- {
			placement := placements[index]
			sprite, exists := e.catalog.Sprite(placement.AssetID)
			if !exists {
				return fmt.Errorf("placed editor asset %q is missing", placement.AssetID)
			}
			right := placement.X + float64(sprite.Image.Bounds().Dx())*placement.Scale
			bottom := placement.Y + float64(sprite.Image.Bounds().Dy())*placement.Scale
			if worldX >= placement.X && worldX <= right && worldY >= placement.Y && worldY <= bottom {
				if err := e.levels.RemovePlacement(index); err != nil {
					return e.setError(err)
				}
				e.status = "Removed sprite (autosaved)."
				break
			}
		}
	}
	return nil
}

func (e *Editor) handlePanelClick(x, y, panelX, screenHeight int) error {
	if y >= 46 && y < 78 {
		target := level.CircusID
		if x >= panelX+140 {
			target = level.DoughnutID
		}
		if err := e.levels.SelectLevel(target); err != nil {
			return e.setError(err)
		}
		e.status = "Editing " + e.levels.Current().Name + "."
		return nil
	}
	if y >= 90 && y < 126 {
		switch {
		case x < panelX+90:
			return e.selectFrame(max(0, e.levels.CurrentFrameIndex()-1))
		case x < panelX+180:
			return e.selectFrame(min(len(e.levels.Current().Frames)-1, e.levels.CurrentFrameIndex()+1))
		default:
			if err := e.levels.AddFrame(); err != nil {
				return e.setError(err)
			}
			e.status = fmt.Sprintf("Added frame %d and autosaved.", e.levels.CurrentFrameIndex()+1)
		}
		return nil
	}
	if y < listTop {
		return nil
	}
	row := (y - listTop) / rowHeight
	index := e.listOffset + row
	if index >= 0 && index < len(e.sprites) && y < screenHeight-44 {
		e.selectedID = e.sprites[index].ID
		e.status = "Selected " + e.sprites[index].Name + "."
	}
	return nil
}

func (e *Editor) selectFrame(index int) error {
	if err := e.levels.SelectFrame(index); err != nil {
		return e.setError(err)
	}
	e.status = fmt.Sprintf("Frame %d of %d.", index+1, len(e.levels.Current().Frames))
	return nil
}

func (e *Editor) setError(err error) error {
	e.status = "Save failed: " + err.Error()
	return err
}

func (e *Editor) clampListOffset(screenHeight int) {
	visibleRows := max(0, (screenHeight-listTop-48)/rowHeight)
	maximum := max(0, len(e.sprites)-visibleRows)
	e.listOffset = min(max(e.listOffset, 0), maximum)
}

func (e *Editor) Draw(screen *ebiten.Image, screenWidth, screenHeight int) {
	panelX := max(0, screenWidth-panelWidth)
	e.fill(screen, float32(panelX), 0, float32(screenWidth-panelX), float32(screenHeight), color.RGBA{R: 29, G: 35, B: 52, A: 255})
	e.fill(screen, float32(panelX), 0, 2, float32(screenHeight), color.RGBA{R: 244, G: 180, B: 72, A: 255})
	ebitenutil.DebugPrintAt(screen, "LEVEL EDITOR [TAB]", panelX+14, 14)

	levelButtonColor := color.RGBA{R: 65, G: 80, B: 111, A: 255}
	e.fill(screen, float32(panelX+10), 44, 124, 32, levelButtonColor)
	e.fill(screen, float32(panelX+146), 44, 124, 32, levelButtonColor)
	ebitenutil.DebugPrintAt(screen, "CIRCUS", panelX+24, 55)
	ebitenutil.DebugPrintAt(screen, "DOUGHNUT", panelX+156, 55)

	e.fill(screen, float32(panelX+10), 88, 78, 34, color.RGBA{R: 65, G: 80, B: 111, A: 255})
	e.fill(screen, float32(panelX+96), 88, 78, 34, color.RGBA{R: 65, G: 80, B: 111, A: 255})
	e.fill(screen, float32(panelX+182), 88, 88, 34, color.RGBA{R: 65, G: 80, B: 111, A: 255})
	ebitenutil.DebugPrintAt(screen, "< PREV", panelX+19, 100)
	ebitenutil.DebugPrintAt(screen, "NEXT >", panelX+104, 100)
	ebitenutil.DebugPrintAt(screen, "+ FRAME", panelX+190, 100)
	ebitenutil.DebugPrintAt(screen,
		fmt.Sprintf("Frame %d / %d", e.levels.CurrentFrameIndex()+1, len(e.levels.Current().Frames)),
		panelX+14, 132)

	e.fill(screen, float32(panelX+8), 156, float32(panelWidth-16), 1, color.RGBA{R: 100, G: 113, B: 140, A: 255})
	ebitenutil.DebugPrintAt(screen, "ASSETS (scroll to browse)", panelX+14, listTop-14)
	visibleRows := max(0, (screenHeight-listTop-48)/rowHeight)
	for row := 0; row < visibleRows; row++ {
		index := e.listOffset + row
		if index >= len(e.sprites) {
			break
		}
		sprite := e.sprites[index]
		y := listTop + row*rowHeight
		if sprite.ID == e.selectedID {
			e.fill(screen, float32(panelX+8), float32(y-2), float32(panelWidth-16), rowHeight, color.RGBA{R: 89, G: 105, B: 139, A: 255})
		}
		label := strings.ReplaceAll(sprite.Name, "_", " ")
		if sprite.Atlas {
			label = "[ATLAS] " + label
		} else if sprite.Background {
			label = "[BG] " + label
		}
		ebitenutil.DebugPrintAt(screen, truncate(label, 31), panelX+14, y+6)
	}
	e.fill(screen, float32(panelX+8), float32(screenHeight-43), float32(panelWidth-16), 1, color.RGBA{R: 100, G: 113, B: 140, A: 255})
	ebitenutil.DebugPrintAt(screen, truncate(e.status, 35), panelX+12, screenHeight-32)
}

func (e *Editor) fill(screen *ebiten.Image, x, y, width, height float32, tint color.Color) {
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(float64(width), float64(height))
	options.GeoM.Translate(float64(x), float64(y))
	options.ColorScale.ScaleWithColor(tint)
	screen.DrawImage(e.pixel, options)
}

func truncate(value string, maxLength int) string {
	if len(value) <= maxLength {
		return value
	}
	return value[:maxLength-3] + "..."
}
