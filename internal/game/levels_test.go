package game

import (
	"math"
	"testing"

	"gaia.com/assets"
	"gaia.com/internal/level"
	"gaia.com/internal/player"
	"gaia.com/internal/progress"
	leveldata "gaia.com/levels"
)

type surface struct {
	x0, x1, top float64
	// high is the highest a gliding platform's top gets (top is its lowest);
	// for a still one it equals top.
	high   float64
	bouncy bool
	ladder bool
	bottom float64 // ladders: where the climb starts
}

func loadLevels(t *testing.T) (*assets.Catalog, *level.Manager) {
	t.Helper()
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	manager, err := level.NewManagerFrom(leveldata.Files, catalog.HasSprite)
	if err != nil {
		t.Fatal(err)
	}
	return catalog, manager
}

// reach is how far up and across Gaia can get from a surface, with a margin.
func reach(s surface) (up, across float64) {
	airTime := 2 * -player.JumpVelocity / player.Gravity
	if s.bouncy {
		return player.BounceApex() - 30, 0.8 * 2 * -player.BounceVelocity / player.Gravity * player.MoveSpeed
	}
	return player.JumpApex() - 16, 0.8 * airTime * player.MoveSpeed
}

func TestLevelsAreCompletable(t *testing.T) {
	catalog, manager := loadLevels(t)
	floor := float64(level.DefaultHeight) - player.GroundInset
	for _, id := range []string{level.CircusID, level.DoughnutID} {
		if err := manager.SelectLevel(id); err != nil {
			t.Fatal(err)
		}
		lvl := manager.Current()
		placements := manager.CurrentFrame().Placements
		info := func(assetID string) (progress.SpriteInfo, bool) {
			s, ok := catalog.Sprite(assetID)
			if !ok {
				return progress.SpriteInfo{}, false
			}
			b := s.Image.Bounds()
			return progress.SpriteInfo{Width: float64(b.Dx()), Height: float64(b.Dy()), Collectible: s.Collectible, Finish: s.Finish}, true
		}

		// Surfaces Gaia can stand on, found by walking out from the floor.
		surfaces := []surface{{x0: 0, x1: float64(lvl.Width), top: floor, high: floor}}
		bunnies := 0
		for _, p := range placements {
			s, _ := catalog.Sprite(p.AssetID)
			if s.Critter {
				bunnies++
			}
			if p.Parallax > 0 || !s.Solid && !s.Climbable {
				continue
			}
			i, _ := info(p.AssetID)
			r := progress.PlacementRect(p, i)
			top := r.Y0 + s.SurfaceTop*p.Scale
			x0, x1 := r.X0+s.SurfaceLeft*p.Scale, r.X0+s.SurfaceRight*p.Scale
			high := top
			if p.Moves() {
				// Wait for it: it can be boarded anywhere along its path.
				x0, x1 = x0+math.Min(0, p.MoveX), x1+math.Max(0, p.MoveX)
				top, high = top+math.Max(0, p.MoveY), top+math.Min(0, p.MoveY)
			}
			if top < floor-1 {
				surfaces = append(surfaces, surface{x0: x0, x1: x1, top: top, high: high, bouncy: s.Bouncy, ladder: s.Climbable, bottom: r.Y1})
			}
		}
		reachable := map[int]bool{0: true}
		for changed := true; changed; {
			changed = false
			for i, a := range surfaces {
				if reachable[i] {
					continue
				}
				for j, b := range surfaces {
					if !reachable[j] {
						continue
					}
					gap := math.Max(a.x0-b.x1, b.x0-a.x1)
					up, across := reach(b)
					climb := a.ladder && gap < 0 && a.bottom >= b.top-up && a.bottom <= b.top+40
					if climb || gap <= across && b.high-a.top <= up {
						reachable[i], changed = true, true
						break
					}
				}
			}
		}
		for i, s := range surfaces {
			if !reachable[i] {
				t.Errorf("%s: platform at x=%.0f top=%.0f cannot be reached", id, s.x0, s.top)
			}
		}

		finishes, collectibles := 0, 0
		for _, p := range placements {
			i, _ := info(p.AssetID)
			if !i.Collectible && !i.Finish {
				continue
			}
			if i.Finish {
				finishes++
			} else {
				collectibles++
			}
			r := progress.PlacementRect(p, i)
			ok := false
			for k, s := range surfaces {
				up, _ := reach(s)
				if reachable[k] && r.X1 > s.x0-20 && r.X0 < s.x1+20 && r.Y0 < s.top && r.Y1 > s.high-player.BodyHeight-up {
					ok = true
					break
				}
			}
			if !ok {
				t.Errorf("%s: %s at (%.0f,%.0f) cannot be reached", id, p.AssetID, p.X, p.Y)
			}
			if r.X1 > float64(lvl.Width) {
				t.Errorf("%s: %s at x=%.0f sticks out of the level", id, p.AssetID, p.X)
			}
		}
		if finishes != 1 {
			t.Errorf("%s has %d finish props, want exactly 1", id, finishes)
		}
		if collectibles < 90 {
			t.Errorf("%s has only %d collectibles, want at least 90", id, collectibles)
		}
		if bunnies < 10 {
			t.Errorf("%s has only %d bunnies, want at least 10", id, bunnies)
		}
		if lvl.Width < 17000 {
			t.Errorf("%s is %d px wide, want a long level (at least 17000)", id, lvl.Width)
		}
		gliders := 0
		for _, p := range placements {
			if p.Moves() {
				gliders++
			}
		}
		if gliders < 3 {
			t.Errorf("%s has %d gliding platforms, want at least 3", id, gliders)
		}
		t.Logf("%s: %d px, %d surfaces, %d collectibles, %d bunnies, %d gliders", id, lvl.Width, len(surfaces), collectibles, bunnies, gliders)
	}
}
