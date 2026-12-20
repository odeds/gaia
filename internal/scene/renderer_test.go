package scene

import (
	"testing"

	"gaia.com/assets"
	"gaia.com/internal/level"
)

func TestPrepareCachesSpriteLookupsAndSeparatesParallax(t *testing.T) {
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	renderer := NewRenderer(catalog)
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/star", X: 100, Y: 200, Scale: 1},
		{AssetID: "circus/star", X: 300, Y: 200, Scale: 1, Parallax: 0.3},
	}}

	renderer.prepare(frame)
	if len(renderer.world) != 1 || renderer.world[0].index != 0 {
		t.Fatalf("world placements = %v, want placement 0", renderer.world)
	}
	if len(renderer.parallax) != 1 || renderer.parallax[0].index != 1 {
		t.Fatalf("parallax placements = %v, want placement 1", renderer.parallax)
	}
	worldStorage := &renderer.world[0]

	renderer.prepare(frame)
	if &renderer.world[0] != worldStorage {
		t.Fatal("renderer rebuilt prepared placements for the same level frame")
	}
}
