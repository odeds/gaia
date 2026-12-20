package progress

import (
	"testing"

	"gaia.com/internal/level"
)

func info(id string) (SpriteInfo, bool) {
	switch id {
	case "star":
		return SpriteInfo{Width: 50, Height: 50, Collectible: true}, true
	case "tent":
		return SpriteInfo{Width: 200, Height: 200, Finish: true}, true
	case "block":
		return SpriteInfo{Width: 100, Height: 100}, true
	}
	return SpriteInfo{}, false
}

func TestCollectOnceAndCount(t *testing.T) {
	placements := []level.Placement{
		{AssetID: "star", X: 100, Y: 500, Scale: 1},
		{AssetID: "star", X: 2000, Y: 500, Scale: 1},
		{AssetID: "block", X: 100, Y: 500, Scale: 1},
	}
	p := New()
	gaia := GaiaRect(120, 600)
	if got := p.Collect("circus", placements, info, gaia); len(got) != 1 || got[0] != 0 {
		t.Fatalf("first pass collected %v, want [0]", got)
	}
	if got := p.Collect("circus", placements, info, gaia); len(got) != 0 {
		t.Fatalf("second pass collected %v, want none", got)
	}
	if p.Stars != 1 || !p.Hidden("circus")[0] || p.Hidden("circus")[1] || p.Hidden("circus")[2] {
		t.Fatalf("unexpected state: stars=%d hidden=%v", p.Stars, p.Hidden("circus"))
	}
	if len(p.Hidden("doughnut")) != 0 {
		t.Fatal("levels must track collection separately")
	}
}

func TestReachedFinish(t *testing.T) {
	placements := []level.Placement{{AssetID: "tent", X: 3800, Y: 400, Scale: 1}}
	if ReachedFinish(placements, info, GaiaRect(3000, 698)) {
		t.Fatal("far away must not finish")
	}
	if !ReachedFinish(placements, info, GaiaRect(3850, 698)) {
		t.Fatal("touching the tent must finish")
	}
}

func TestBuildTargetsIndexesCollectiblesAndFinishes(t *testing.T) {
	placements := []level.Placement{
		{AssetID: "star", X: 100, Y: 500, Scale: 1},
		{AssetID: "star", X: 120, Y: 500, Scale: 1, Parallax: 0.3},
		{AssetID: "tent", X: 3800, Y: 400, Scale: 1},
	}
	items, finishes := BuildTargets(placements, info)
	if len(items) != 1 || items[0].Index != 0 || len(finishes) != 1 {
		t.Fatalf("built targets: items=%v finishes=%v", items, finishes)
	}

	p := New()
	if got := p.CollectItems("circus", items, GaiaRect(120, 600)); len(got) != 1 || got[0] != 0 {
		t.Fatalf("indexed collection = %v, want [0]", got)
	}
	if ReachedFinishRects(finishes, GaiaRect(3850, 698)) != ReachedFinish(placements, info, GaiaRect(3850, 698)) {
		t.Fatal("cached finish targets changed finish detection")
	}
}
