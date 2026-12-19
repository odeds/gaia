package assets

import (
	"embed"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"io/fs"
	"path"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed animations/*/*/animation.json animations/*/*/frames/*.png circus doughnut fonts regions.json
var files embed.FS

// HebrewFont returns the embedded Fredoka variable font: rounded, playful and
// with Hebrew glyphs (SIL OFL, see fonts/OFL.txt).
func HebrewFont() ([]byte, error) {
	return files.ReadFile("fonts/Fredoka.ttf")
}

type Sprite struct {
	ID          string
	Name        string
	Image       *ebiten.Image
	Background  bool
	Solid       bool
	Collectible bool
	Finish      bool
	Bouncy      bool // trampolines and spring pads launch Gaia high
	Climbable   bool // ladders and climbing walls
	Ladder      bool // a climbable ladder (rungs), climbed facing it; else a climbing wall
	Hoop        bool // jump through it for a bonus
	Critter     bool // drawn as a living, hopping animal instead of a prop
	Sway        bool // balloons and flags gently sway
	// SurfaceTop is how far below the sprite's top edge (in source pixels)
	// the walkable surface starts, so characters stand on the grass or
	// frosting rather than on the transparent margin or the flowers above
	// it. For a ladder it is the top rung; for a climbing wall its top.
	SurfaceTop float64
	// SurfaceLeft and SurfaceRight are the visible left and right edges of
	// that surface (source pixels from the sprite's left edge), so nobody
	// stands on the see-through margin beside it.
	SurfaceLeft, SurfaceRight float64
	// FeetRow is the lowest clearly opaque row (source pixels) of critters,
	// so animals stand on the ground rather than on their soft glow.
	FeetRow float64
}

type Animation struct {
	Character string
	Action    string
	Frames    []*ebiten.Image
	FrameRate int
	// Bottoms holds, per frame, the lowest opaque row (in frame pixels):
	// where the feet are, so every frame can be planted on the ground.
	Bottoms []float64
}

type Catalog struct {
	images     map[string]*ebiten.Image
	decoded    map[string]image.Image // source pixels, used only while loading
	sprites    map[string]Sprite
	animations map[string]Animation
}

type animationManifest struct {
	Character  string   `json:"character"`
	Action     string   `json:"action"`
	FrameCount int      `json:"frame_count"`
	FramePaths []string `json:"frame_paths"`
	FrameRate  int      `json:"frame_rate"`
}

type regionManifest struct {
	Sprites []region `json:"sprites"`
}

type region struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Atlas       string `json:"atlas"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Background  bool   `json:"background"`
	Solid       bool   `json:"solid"`
	Collectible bool   `json:"collectible"`
	Finish      bool   `json:"finish"`
	Bouncy      bool   `json:"bouncy"`
	Climbable   bool   `json:"climbable"`
	Ladder      bool   `json:"ladder"`
	Hoop        bool   `json:"hoop"`
	Critter     bool   `json:"critter"`
	Sway        bool   `json:"sway"`
	// SurfaceY, when set, is the walking line in source pixels from the
	// sprite's top, for sprites whose top is covered in opaque leaves and
	// flowers that the measurement cannot tell from the ground under them.
	SurfaceY *float64 `json:"surface_y"`
}

func Load() (*Catalog, error) {
	return LoadFrom(files)
}

func LoadFrom(source fs.FS) (*Catalog, error) {
	catalog := &Catalog{
		images:     make(map[string]*ebiten.Image),
		decoded:    make(map[string]image.Image),
		sprites:    make(map[string]Sprite),
		animations: make(map[string]Animation),
	}

	if err := fs.WalkDir(source, ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Ext(filePath) != ".png" {
			return nil
		}
		file, err := source.Open(filePath)
		if err != nil {
			return fmt.Errorf("open image %q: %w", filePath, err)
		}
		decoded, _, decodeErr := image.Decode(file)
		closeErr := file.Close()
		if decodeErr != nil {
			return fmt.Errorf("decode image %q: %w", filePath, decodeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close image %q: %w", filePath, closeErr)
		}
		key := strings.TrimSuffix(filePath, path.Ext(filePath))
		catalog.images[key] = ebiten.NewImageFromImage(decoded)
		catalog.decoded[key] = decoded
		return nil
	}); err != nil {
		return nil, fmt.Errorf("load image assets: %w", err)
	}
	if len(catalog.images) == 0 {
		return nil, fmt.Errorf("no PNG images found in asset filesystem")
	}

	if err := catalog.loadAnimations(source); err != nil {
		return nil, err
	}
	if err := catalog.loadRegions(source); err != nil {
		return nil, err
	}
	catalog.decoded = nil
	return catalog, nil
}

func (c *Catalog) loadAnimations(source fs.FS) error {
	return fs.WalkDir(source, "animations", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || path.Base(filePath) != "animation.json" {
			return nil
		}
		data, err := fs.ReadFile(source, filePath)
		if err != nil {
			return fmt.Errorf("read animation manifest %q: %w", filePath, err)
		}
		var manifest animationManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return fmt.Errorf("decode animation manifest %q: %w", filePath, err)
		}
		if manifest.Character == "" || manifest.Action == "" || manifest.FrameCount <= 0 ||
			manifest.FrameCount != len(manifest.FramePaths) {
			return fmt.Errorf("invalid animation manifest %q: character, action, and matching positive frame count are required", filePath)
		}
		key := animationKey(manifest.Character, manifest.Action)
		if _, exists := c.animations[key]; exists {
			return fmt.Errorf("duplicate animation %q in %q", key, filePath)
		}
		frames := make([]*ebiten.Image, 0, len(manifest.FramePaths))
		bottoms := make([]float64, 0, len(manifest.FramePaths))
		for _, framePath := range manifest.FramePaths {
			frameKey := strings.TrimSuffix(framePath, path.Ext(framePath))
			frame, exists := c.images[frameKey]
			if !exists {
				return fmt.Errorf("animation %q references missing frame %q", key, framePath)
			}
			frames = append(frames, frame)
			bottoms = append(bottoms, opaqueBottom(c.decoded[frameKey]))
		}
		if manifest.FrameRate <= 0 {
			manifest.FrameRate = 10
		}
		c.animations[key] = Animation{
			Character: manifest.Character,
			Action:    manifest.Action,
			Frames:    frames,
			FrameRate: manifest.FrameRate,
			Bottoms:   bottoms,
		}
		return nil
	})
}

func (c *Catalog) loadRegions(source fs.FS) error {
	data, err := fs.ReadFile(source, "regions.json")
	if err != nil {
		return fmt.Errorf("read atlas region manifest: %w", err)
	}
	var manifest regionManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("decode atlas region manifest: %w", err)
	}

	for _, item := range manifest.Sprites {
		if item.ID == "" || item.Name == "" || item.Width <= 0 || item.Height <= 0 {
			return fmt.Errorf("invalid atlas region %q: id, name, and positive dimensions are required", item.ID)
		}
		if _, exists := c.sprites[item.ID]; exists {
			return fmt.Errorf("duplicate sprite ID %q in atlas region manifest", item.ID)
		}
		atlas, exists := c.images[strings.TrimSuffix(item.Atlas, path.Ext(item.Atlas))]
		if !exists {
			return fmt.Errorf("sprite %q references missing atlas %q", item.ID, item.Atlas)
		}
		bounds := atlas.Bounds()
		rect := image.Rect(item.X, item.Y, item.X+item.Width, item.Y+item.Height)
		if item.X < 0 || item.Y < 0 || !rect.In(bounds) {
			return fmt.Errorf("sprite %q region %v exceeds atlas bounds %v", item.ID, rect, bounds)
		}
		cropped, ok := atlas.SubImage(rect).(*ebiten.Image)
		if !ok {
			return fmt.Errorf("sprite %q region could not be cropped", item.ID)
		}
		source := c.decoded[strings.TrimSuffix(item.Atlas, path.Ext(item.Atlas))]
		surfaceTop, surfaceLeft, surfaceRight := 0.0, 0.0, float64(item.Width)
		if item.Solid || item.Bouncy {
			surfaceTop = surfaceRow(source, rect)
			surfaceLeft, surfaceRight = surfaceSpan(source, rect, surfaceTop)
		}
		if item.Climbable {
			surfaceTop = climbTop
			if item.Ladder {
				// Stand on the top rung, between the posts and their caps.
				surfaceTop = topRungRow(source, rect) + rungSink
				surfaceLeft, surfaceRight = float64(item.Width)/4, float64(item.Width)*3/4
			}
		}
		if item.SurfaceY != nil {
			surfaceTop = *item.SurfaceY
		}
		feetRow := float64(item.Height)
		if item.Critter {
			feetRow = feetRowIn(source, rect)
		}
		c.sprites[item.ID] = Sprite{
			FeetRow:     feetRow,
			ID:          item.ID,
			Name:        item.Name,
			Image:       cropped,
			Background:  item.Background,
			Solid:       item.Solid || item.Bouncy,
			Collectible: item.Collectible,
			Finish:      item.Finish,
			Bouncy:      item.Bouncy,
			Climbable:   item.Climbable,
			Ladder:      item.Ladder,
			Hoop:        item.Hoop,
			Critter:     item.Critter,
			Sway:        item.Sway,
			SurfaceTop:  surfaceTop,
			SurfaceLeft: surfaceLeft, SurfaceRight: surfaceRight,
		}
	}
	return nil
}

func (c *Catalog) Animation(character, action string) (Animation, bool) {
	animation, ok := c.animations[animationKey(character, action)]
	return animation, ok
}

func (c *Catalog) Sprite(id string) (Sprite, bool) {
	sprite, ok := c.sprites[id]
	return sprite, ok
}

func (c *Catalog) HasSprite(id string) bool {
	_, ok := c.sprites[id]
	return ok
}

func animationKey(character, action string) string {
	return character + "/" + action
}

// opaqueBottom returns one past the lowest row with a clearly opaque pixel.
func opaqueBottom(img image.Image) float64 {
	if img == nil {
		return 0
	}
	b := img.Bounds()
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				return float64(y - b.Min.Y + 1)
			}
		}
	}
	return float64(b.Dy())
}

// surfaceRow finds the first row of rect (from the top) where most of the
// middle half is solid. The atlases have soft glows and grass tufts above the
// real walking surface; this skips them.
func surfaceRow(img image.Image, rect image.Rectangle) float64 {
	if img == nil {
		return 0
	}
	x0, x1 := rect.Min.X+rect.Dx()/4, rect.Max.X-rect.Dx()/4
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		solid := 0
		for x := x0; x < x1; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				solid++
			}
		}
		if solid*10 >= (x1-x0)*6 {
			return float64(y - rect.Min.Y)
		}
	}
	return 0
}

const (
	// climbTop is where feet go on a climbing wall, below its rounded top.
	climbTop = 6.0
	// rungSink plants feet a little into a rung's rounded top edge.
	rungSink = 2.0
)

// topRungRow finds the first row of rect (from the top) where the middle
// third, between a ladder's posts, is solid: the top rung. The posts and
// their caps stick up above it.
func topRungRow(img image.Image, rect image.Rectangle) float64 {
	if img == nil {
		return 0
	}
	x0, x1 := rect.Min.X+rect.Dx()/3, rect.Max.X-rect.Dx()/3
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		solid := 0
		for x := x0; x < x1; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				solid++
			}
		}
		if solid*10 >= (x1-x0)*9 {
			return float64(y - rect.Min.Y)
		}
	}
	return 0
}

// surfaceBand is how many source rows below the surface line count as the
// walkable top: rounded tops (trampoline rims, cloud puffs) are only a few
// pixels wide on their very first row.
const surfaceBand = 8

// surfaceSpan returns the leftmost and one-past-rightmost opaque columns
// (relative to rect) in the band of rows just below the surface line.
func surfaceSpan(img image.Image, rect image.Rectangle, top float64) (float64, float64) {
	if img == nil {
		return 0, float64(rect.Dx())
	}
	left, right := rect.Dx(), -1
	y0 := rect.Min.Y + int(top)
	for y := y0; y < min(y0+surfaceBand, rect.Max.Y); y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				left, right = min(left, x-rect.Min.X), max(right, x-rect.Min.X)
			}
		}
	}
	if right < left {
		return 0, float64(rect.Dx())
	}
	return float64(left), float64(right + 1)
}

// feetRowIn returns one past the lowest row of rect with a few solid pixels.
func feetRowIn(img image.Image, rect image.Rectangle) float64 {
	if img == nil {
		return float64(rect.Dy())
	}
	for y := rect.Max.Y - 1; y >= rect.Min.Y; y-- {
		solid := 0
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0xC000 {
				solid++
			}
		}
		if solid >= 4 {
			return float64(y - rect.Min.Y + 1)
		}
	}
	return float64(rect.Dy())
}
