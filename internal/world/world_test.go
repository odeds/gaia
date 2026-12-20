package world

import (
	"math"
	"testing"

	"gaia.com/assets"
	"gaia.com/internal/level"
)

const floor = 600.0

func setup(t *testing.T, placements ...level.Placement) (*World, level.Frame) {
	t.Helper()
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	w := New(catalog)
	frame := level.Frame{Placements: placements}
	w.Reset(frame, 220, floor, false, nil)
	return w, frame
}

// flatGround with one platform at x 1000-1300, top 450.
func flatGround(x, y float64) float64 {
	if x > 1000 && x < 1300 && y <= 450 {
		return 450
	}
	return floor
}

func TestBunnyBecomesAFriendAndLandsWhereGaiaStands(t *testing.T) {
	w, frame := setup(t, level.Placement{AssetID: "circus/bunny", X: 600, Y: floor - BunnyFeetForTest(), Scale: bunnyScale})
	if len(w.bunnies) != 1 {
		t.Fatalf("wild bunnies = %d, want 1", len(w.bunnies))
	}
	var friends int
	// Gaia walks right past the bunny, jumps up onto the platform and waits.
	x, y := 300.0, floor
	for i := 0; i < 600; i++ {
		if x < 1150 {
			x += 4
		}
		if x > 950 && x < 1150 {
			y = 450 - 60*float64(1150-x)/200 // arcing up onto the platform
		}
		for _, e := range w.Update(1.0/60, x, y, false, frame, flatGround) {
			if e.Kind == NewFriend {
				friends++
			}
		}
	}
	if friends != 1 || w.Friends() != 1 {
		t.Fatalf("friend events=%d friends=%d, want 1", friends, w.Friends())
	}
	b := w.parade[0]
	if b.airborne || (b.y != 450 && b.y != floor) {
		t.Fatalf("parade bunny should rest on a surface: y=%v airborne=%v", b.y, b.airborne)
	}
}

func TestJumpingThroughAHoopGivesItsBonusOnce(t *testing.T) {
	w, frame := setup(t, level.Placement{AssetID: "circus/light-hoop", X: 500, Y: floor - 133, Scale: 1})
	cx, cy, _ := w.hoopRing(frame.Placements[0])
	feetY := cy + gaiaBodyHeight/2
	bonus := 0
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < 120; i++ { // 2 s apart, past the re-trigger delay
			for _, e := range w.Update(1.0/60, cx, feetY, i == 0, frame, flatGround) {
				if e.Kind == ThroughHoop {
					bonus += e.Bonus
				}
			}
		}
	}
	if bonus != hoopBonus {
		t.Fatalf("total hoop bonus = %d, want %d (once)", bonus, hoopBonus)
	}
	if got := w.Decorate(0, frame.Placements[0], mustSprite(t, w, "circus/light-hoop")); got.Bright <= 1 {
		t.Fatalf("hoops should glow, bright=%v", got.Bright)
	}
}

func TestBunnyPropIsDrawnAsACritterNotAStillSprite(t *testing.T) {
	w, frame := setup(t, level.Placement{AssetID: "circus/bunny", X: 600, Y: 545, Scale: bunnyScale})
	if got := w.Decorate(0, frame.Placements[0], mustSprite(t, w, "circus/bunny")); !got.Hidden {
		t.Fatal("the still bunny prop must be hidden: the world draws a hopping bunny there")
	}
}

func mustSprite(t *testing.T, w *World, id string) assets.Sprite {
	t.Helper()
	s, ok := w.catalog.Sprite(id)
	if !ok {
		t.Fatalf("missing sprite %s", id)
	}
	return s
}

func BunnyFeetForTest() float64 { return 91 * bunnyScale }

func TestParadeLinesUpBehindGaiaOnANewLevel(t *testing.T) {
	w, frame := setup(t)
	for i := 0; i < 5; i++ {
		w.parade = append(w.parade, &Bunny{friend: true, order: i})
	}
	ground := func(x, y float64) float64 { return floor }
	w.Reset(frame, 220, floor, true, ground)
	for i := 0; i < 60; i++ {
		w.Update(1.0/60, 220, floor, false, frame, ground)
	}
	for i, b := range w.parade {
		want := 220 - paradeStart - paradeSpacing*float64(i)
		if math.Abs(b.x-want) > 12 {
			t.Errorf("friend %d at x=%v, want lined up at %v", i, b.x, want)
		}
	}
}

func TestTrailPointFindsDistanceAlongCurvedPath(t *testing.T) {
	w, _ := setup(t)
	w.trail = w.trail[:0]
	w.appendTrailPoint(0, 0)
	w.appendTrailPoint(10, 0)
	w.appendTrailPoint(10, 10)

	for _, test := range []struct {
		distance float64
		want     point
	}{
		{distance: 5, want: point{x: 10, y: 5}},
		{distance: 15, want: point{x: 5, y: 0}},
		{distance: 25, want: point{x: 0, y: 0}},
	} {
		got, ok := w.trailPoint(test.distance)
		if !ok || math.Abs(got.x-test.want.x) > 1e-9 || math.Abs(got.y-test.want.y) > 1e-9 {
			t.Errorf("trailPoint(%v) = (%v, %v), want (%v, %v)", test.distance, got.x, got.y, test.want.x, test.want.y)
		}
	}
}

func TestWildBunnyStaysOnItsPlatform(t *testing.T) {
	w, frame := setup(t)
	// A narrow ledge, 60px wide, top 400, with the floor far below.
	ledge := func(x, y float64) float64 {
		if x+FootHalfWidth > 970 && x-FootHalfWidth < 1030 && y <= 400 {
			return 400
		}
		return floor
	}
	b := &Bunny{index: 0, x: 1000, y: 400, groundY: 400, homeX: 1000}
	w.bunnies = []*Bunny{b}
	for i := 0; i < 60*30; i++ {
		w.Update(1.0/60, 5000, floor, false, frame, ledge)
		if !b.airborne && b.y != 400 {
			t.Fatalf("wild bunny left its ledge: x=%v y=%v after %d updates", b.x, b.y, i)
		}
	}
}
