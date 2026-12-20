// Package progress tracks what Gaia has collected and whether she reached the
// finish. It is pure logic (no window), so it can be unit tested.
package progress

import (
	"gaia.com/internal/level"
)

// SpriteInfo is what progress needs to know about a sprite.
type SpriteInfo struct {
	Width, Height float64
	Collectible   bool
	Finish        bool
}

// Rect is an axis-aligned box in world coordinates.
type Rect struct{ X0, Y0, X1, Y1 float64 }

func (r Rect) Overlaps(o Rect) bool {
	return r.X0 < o.X1 && r.X1 > o.X0 && r.Y0 < o.Y1 && r.Y1 > o.Y0
}

type Item struct {
	Index int
	Rect  Rect
}

// PlacementRect is the world rectangle of a placement.
func PlacementRect(p level.Placement, s SpriteInfo) Rect {
	return Rect{p.X, p.Y, p.X + s.Width*p.Scale, p.Y + s.Height*p.Scale}
}

// GaiaRect is Gaia's pickup box given her feet position.
func GaiaRect(x, feetY float64) Rect {
	return Rect{x - 38, feetY - 112, x + 38, feetY}
}

type Progress struct {
	collected map[string]map[int]bool
	Stars     int
}

func New() *Progress {
	return &Progress{collected: map[string]map[int]bool{}}
}

// BuildTargets resolves collectible and finish geometry once for a level.
func BuildTargets(placements []level.Placement, info func(string) (SpriteInfo, bool)) ([]Item, []Rect) {
	var items []Item
	var finishes []Rect
	for index, placement := range placements {
		if placement.Parallax > 0 {
			continue
		}
		s, ok := info(placement.AssetID)
		if !ok {
			continue
		}
		rect := PlacementRect(placement, s)
		if s.Collectible {
			items = append(items, Item{Index: index, Rect: rect})
		}
		if s.Finish {
			finishes = append(finishes, rect)
		}
	}
	return items, finishes
}

// Hidden returns the collected placement indexes for a level (do not mutate).
func (p *Progress) Hidden(levelID string) map[int]bool {
	return p.collected[levelID]
}

// Collect marks every overlapping collectible as taken and returns the
// placement indexes picked up just now. Collected state is runtime-only,
// never saved.
func (p *Progress) Collect(levelID string, placements []level.Placement, info func(string) (SpriteInfo, bool), gaia Rect) []int {
	items, _ := BuildTargets(placements, info)
	return p.CollectItems(levelID, items, gaia)
}

// CollectItems marks overlapping indexed items as taken and returns their
// placement indexes.
func (p *Progress) CollectItems(levelID string, items []Item, gaia Rect) []int {
	var got []int
	for _, item := range items {
		if p.collected[levelID][item.Index] {
			continue
		}
		if !item.Rect.Overlaps(gaia) {
			continue
		}
		if p.collected[levelID] == nil {
			p.collected[levelID] = map[int]bool{}
		}
		p.collected[levelID][item.Index] = true
		got = append(got, item.Index)
	}
	p.Stars += len(got)
	return got
}

// ReachedFinish reports whether Gaia touches any finish placement.
func ReachedFinish(placements []level.Placement, info func(string) (SpriteInfo, bool), gaia Rect) bool {
	_, finishes := BuildTargets(placements, info)
	return ReachedFinishRects(finishes, gaia)
}

// ReachedFinishRects reports whether Gaia touches any cached finish rectangle.
func ReachedFinishRects(finishes []Rect, gaia Rect) bool {
	for _, finish := range finishes {
		if finish.Overlaps(gaia) {
			return true
		}
	}
	return false
}

// Reset clears everything for a replay.
func (p *Progress) Reset() {
	p.collected = map[string]map[int]bool{}
	p.Stars = 0
}
