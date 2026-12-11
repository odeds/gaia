package level

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	CircusID         = "circus"
	DoughnutID       = "doughnut"
	DefaultWidth     = 4096
	DefaultHeight    = 720
	autosaveFileMode = 0o644
)

type Placement struct {
	AssetID string  `json:"asset_id"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Scale   float64 `json:"scale"`
	// Parallax scrolls the placement at this fraction of camera speed.
	// Zero (omitted) means a normal world-locked placement.
	Parallax float64 `json:"parallax,omitempty"`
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

type Manager struct {
	dir         string
	validSprite func(string) bool
	levels      map[string]*Level
	currentID   string
	frameIndex  int
}

func NewManager(dir string, validSprite func(string) bool) (*Manager, error) {
	if validSprite == nil {
		return nil, errors.New("sprite validator is required")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create level directory %q: %w", dir, err)
	}
	manager := &Manager{
		dir:         dir,
		validSprite: validSprite,
		levels:      make(map[string]*Level),
		currentID:   CircusID,
	}
	for _, id := range []string{CircusID, DoughnutID} {
		level, err := manager.loadOrCreate(id)
		if err != nil {
			return nil, err
		}
		manager.levels[id] = level
	}
	return manager, nil
}

func (m *Manager) loadOrCreate(id string) (*Level, error) {
	filePath := m.filePath(id)
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		level := defaultLevel(id)
		if err := validate(level, m.validSprite); err != nil {
			return nil, err
		}
		if err := writeLevel(filePath, level); err != nil {
			return nil, err
		}
		return level, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read level %q: %w", id, err)
	}
	var level Level
	if err := json.Unmarshal(data, &level); err != nil {
		return nil, fmt.Errorf("decode level %q: %w", id, err)
	}
	if level.ID != id {
		return nil, fmt.Errorf("level file %q has ID %q, want %q", filePath, level.ID, id)
	}
	if err := validate(&level, m.validSprite); err != nil {
		return nil, fmt.Errorf("validate level %q: %w", id, err)
	}
	return &level, nil
}

func defaultLevel(id string) *Level {
	name := "Circus"
	if id == DoughnutID {
		name = "Doughnut"
	}
	return &Level{
		ID:     id,
		Name:   name,
		Width:  DefaultWidth,
		Height: DefaultHeight,
		Frames: []Frame{{Placements: []Placement{}}},
	}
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
				math.IsNaN(placement.Parallax) || math.IsInf(placement.Parallax, 0) || placement.Parallax < 0 {
				return fmt.Errorf("frame %d placement %d has invalid position or scale", frameIndex, placementIndex)
			}
		}
	}
	return nil
}

func (m *Manager) Current() *Level {
	return m.levels[m.currentID]
}

func (m *Manager) CurrentID() string {
	return m.currentID
}

func (m *Manager) CurrentFrameIndex() int {
	return m.frameIndex
}

func (m *Manager) CurrentFrame() Frame {
	return m.Current().Frames[m.frameIndex]
}

func (m *Manager) SelectLevel(id string) error {
	if _, exists := m.levels[id]; !exists {
		return fmt.Errorf("unknown level %q", id)
	}
	m.currentID = id
	m.frameIndex = 0
	return nil
}

func (m *Manager) AddPlacement(assetID string, x, y, scale float64) error {
	if !m.validSprite(assetID) {
		return fmt.Errorf("unknown asset %q", assetID)
	}
	placement := Placement{AssetID: assetID, X: x, Y: y, Scale: scale}
	if err := validate(&Level{
		Name:   "placement",
		Width:  1,
		Height: 1,
		Frames: []Frame{{Placements: []Placement{placement}}},
	}, m.validSprite); err != nil {
		return err
	}
	frame := &m.Current().Frames[m.frameIndex]
	frame.Placements = append(frame.Placements, placement)
	return m.SaveCurrent()
}

func (m *Manager) RemovePlacement(index int) error {
	frame := &m.Current().Frames[m.frameIndex]
	if index < 0 || index >= len(frame.Placements) {
		return fmt.Errorf("placement index %d is out of range", index)
	}
	frame.Placements = append(frame.Placements[:index], frame.Placements[index+1:]...)
	return m.SaveCurrent()
}

func (m *Manager) AddFrame() error {
	current := m.Current().Frames[m.frameIndex]
	placements := append([]Placement(nil), current.Placements...)
	m.Current().Frames = append(m.Current().Frames, Frame{Placements: placements})
	m.frameIndex = len(m.Current().Frames) - 1
	return m.SaveCurrent()
}

func (m *Manager) SelectFrame(index int) error {
	if index < 0 || index >= len(m.Current().Frames) {
		return fmt.Errorf("frame index %d is out of range", index)
	}
	m.frameIndex = index
	return nil
}

func (m *Manager) SaveCurrent() error {
	if err := validate(m.Current(), m.validSprite); err != nil {
		return fmt.Errorf("refuse to save invalid level %q: %w", m.currentID, err)
	}
	return writeLevel(m.filePath(m.currentID), m.Current())
}

func (m *Manager) filePath(id string) string {
	return filepath.Join(m.dir, id+".json")
}

func writeLevel(filePath string, level *Level) error {
	tempFile, err := os.CreateTemp(filepath.Dir(filePath), "."+filepath.Base(filePath)+"-*.tmp")
	if err != nil {
		return fmt.Errorf("create level autosave for %q: %w", filePath, err)
	}
	tempName := tempFile.Name()
	defer os.Remove(tempName)

	encoder := json.NewEncoder(tempFile)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(level); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("encode level %q: %w", filePath, err)
	}
	if err := tempFile.Chmod(autosaveFileMode); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("set permissions on level %q: %w", filePath, err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close level autosave %q: %w", filePath, err)
	}
	if err := os.Rename(tempName, filePath); err != nil {
		return fmt.Errorf("replace level file %q: %w", filePath, err)
	}
	return nil
}
