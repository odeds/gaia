package level

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
)

const (
	CircusID      = "circus"
	DoughnutID    = "doughnut"
	DefaultHeight = 720
)

type Placement struct {
	AssetID string  `json:"asset_id"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Scale   float64 `json:"scale"`
	// Parallax scrolls the placement at this fraction of camera speed.
	// Zero (omitted) means a normal world-locked placement.
	Parallax float64 `json:"parallax,omitempty"`
	// A gliding platform travels from its position by (MoveX, MoveY) and
	// back every MoveSeconds, easing at both ends. Characters standing on it
	// ride along. Zero MoveSeconds (omitted) keeps it still.
	MoveX       float64 `json:"move_x,omitempty"`
	MoveY       float64 `json:"move_y,omitempty"`
	MoveSeconds float64 `json:"move_seconds,omitempty"`
}

// Moves reports whether the placement glides.
func (p Placement) Moves() bool { return p.MoveSeconds > 0 }

// Offset is how far a gliding placement has travelled from its position at
// time t (seconds since the level started).
func (p Placement) Offset(t float64) (float64, float64) {
	if p.MoveSeconds <= 0 {
		return 0, 0
	}
	s := 0.5 - 0.5*math.Cos(2*math.Pi*t/p.MoveSeconds)
	return p.MoveX * s, p.MoveY * s
}

type Frame struct {
	Placements []Placement `json:"placements"`
}

type Level struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Frames []Frame `json:"frames"`
}

// Manager holds the levels, read once from its filesystem. The game only
// plays the first frame of each level.
type Manager struct {
	source      fs.FS
	validSprite func(string) bool
	levels      map[string]*Level
	currentID   string
}

func NewManager(dir string, validSprite func(string) bool) (*Manager, error) {
	return NewManagerFrom(os.DirFS(dir), validSprite)
}

// NewManagerFrom loads and validates the game's levels from source.
func NewManagerFrom(source fs.FS, validSprite func(string) bool) (*Manager, error) {
	if source == nil {
		return nil, errors.New("level filesystem is required")
	}
	if validSprite == nil {
		return nil, errors.New("sprite validator is required")
	}
	manager := &Manager{
		source:      source,
		validSprite: validSprite,
		levels:      make(map[string]*Level),
		currentID:   CircusID,
	}
	for _, id := range []string{CircusID, DoughnutID} {
		level, err := manager.load(id)
		if err != nil {
			return nil, err
		}
		manager.levels[id] = level
	}
	return manager, nil
}

func (m *Manager) load(id string) (*Level, error) {
	filePath := id + ".json"
	data, err := fs.ReadFile(m.source, filePath)
	if err != nil {
		return nil, fmt.Errorf("read level %q: %w", id, err)
	}
	var level Level
	if err := json.Unmarshal(data, &level); err != nil {
		return nil, fmt.Errorf("decode level %q: %w", id, err)
	}
	if level.ID != id {
		return nil, fmt.Errorf("level file %q has ID %q, want %q", id, level.ID, id)
	}
	if err := validate(&level, m.validSprite); err != nil {
		return nil, fmt.Errorf("validate level %q: %w", id, err)
	}
	return &level, nil
}

func validate(level *Level, validSprite func(string) bool) error {
	if level.Name == "" || level.Width <= 0 || level.Height <= 0 || len(level.Frames) == 0 {
		return errors.New("name, positive dimensions, and at least one frame are required")
	}
	for frameIndex, frame := range level.Frames {
		for placementIndex, placement := range frame.Placements {
			if !validSprite(placement.AssetID) {
				return fmt.Errorf("frame %d placement %d references unknown asset %q", frameIndex, placementIndex, placement.AssetID)
			}
			if math.IsNaN(placement.X) || math.IsInf(placement.X, 0) ||
				math.IsNaN(placement.Y) || math.IsInf(placement.Y, 0) ||
				math.IsNaN(placement.Scale) || math.IsInf(placement.Scale, 0) || placement.Scale <= 0 ||
				math.IsNaN(placement.Parallax) || math.IsInf(placement.Parallax, 0) || placement.Parallax < 0 ||
				!finite(placement.MoveX) || !finite(placement.MoveY) || !finite(placement.MoveSeconds) || placement.MoveSeconds < 0 {
				return fmt.Errorf("frame %d placement %d has invalid position or scale", frameIndex, placementIndex)
			}
		}
	}
	return nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (m *Manager) Current() *Level {
	return m.levels[m.currentID]
}

func (m *Manager) CurrentID() string {
	return m.currentID
}

func (m *Manager) CurrentFrame() Frame {
	return m.Current().Frames[0]
}

func (m *Manager) SelectLevel(id string) error {
	if _, exists := m.levels[id]; !exists {
		return fmt.Errorf("unknown level %q", id)
	}
	m.currentID = id
	return nil
}
