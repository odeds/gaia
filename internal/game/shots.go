package game

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"gaia.com/internal/player"
	"github.com/hajimehoshi/ebiten/v2"
)

// Shot is one scripted screenshot: Gaia is dropped at X in Level and the
// game runs for Frames updates before the screen is saved.
type Shot struct {
	Level  string
	X      float64
	Frames int
	Name   string
	Right  bool // hold the right arrow
	Up     bool // hold the up arrow (climb)
	Down   bool // hold the down arrow (climb down from a ladder top)
	// HoldFrom delays holding Up/Down until this update (0: from the start).
	HoldFrom int
	JumpAt   int // press jump on this update (0: never)
	// JumpAgainAt presses jump a second time (the double jump).
	JumpAgainAt int
}

type shooter struct {
	*Game
	dir   string
	shots []Shot
	index int
	tick  int
}

func (s *shooter) Update() error {
	if s.index >= len(s.shots) {
		return ebiten.Termination
	}
	shot := s.shots[s.index]
	if s.tick == 0 {
		if err := s.startLevel(shot.Level, false); err != nil {
			return err
		}
		s.players.Teleport(shot.X, 200)
		tick := &s.tick
		s.input = func() player.Input {
			return player.Input{Right: shot.Right, Up: shot.Up && *tick >= shot.HoldFrom, Down: shot.Down && *tick >= shot.HoldFrom, Jump: shot.JumpAt > 0 && *tick == shot.JumpAt || shot.JumpAgainAt > 0 && *tick == shot.JumpAgainAt}
		}
	}
	s.tick++
	return s.Game.Update()
}

func (s *shooter) Draw(screen *ebiten.Image) {
	s.Game.Draw(screen)
	if s.index >= len(s.shots) || s.tick < s.shots[s.index].Frames {
		return
	}
	b := screen.Bounds()
	img := image.NewRGBA(b)
	screen.ReadPixels(img.Pix)
	path := filepath.Join(s.dir, s.shots[s.index].Name+".png")
	if f, err := os.Create(path); err == nil {
		_ = png.Encode(f, img)
		_ = f.Close()
		fmt.Println("wrote", path)
	}
	s.index++
	s.tick = 0
}

// RunShots renders each shot to dir/<name>.png and exits. Developer tool for
// checking level layout without playing (see cmd/shots).
func RunShots(dir string, shots []Shot) error {
	g, err := NewGame()
	if err != nil {
		return err
	}
	g.sfx.Muted = true
	ebiten.SetWindowSize(g.width, g.height)
	ebiten.SetWindowTitle("Gaia shots")
	return ebiten.RunGame(&shooter{Game: g, dir: dir, shots: shots})
}
