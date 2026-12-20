package player

import (
	"math"
	"testing"

	"gaia.com/assets"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
)

func loadCatalog(t *testing.T) *assets.Catalog {
	t.Helper()
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestLandsOnTheVisibleSurfaceOfASolidSprite(t *testing.T) {
	catalog := loadCatalog(t)
	players := &Players{catalog: catalog}
	sprite, _ := catalog.Sprite("circus/ground-long")
	if sprite.SurfaceTop < 10 {
		t.Fatalf("ground-long surface offset = %v, want the grass line below the tufts", sprite.SurfaceTop)
	}
	gaia := actor{x: 180, y: 180, vy: 100}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/ground-long", X: 100, Y: 200, Scale: 1},
	}}

	for i := 0; i < 30 && !gaia.onGround; i++ {
		players.updateVertical(&gaia, currentLevel, frame, 1.0/60, nil, true)
	}
	want := 200 + sprite.SurfaceTop
	if !gaia.onGround || gaia.y != want || gaia.vy != 0 {
		t.Fatalf("actor after landing: y=%v (want %v) vy=%v onGround=%v", gaia.y, want, gaia.vy, gaia.onGround)
	}
}

func TestWalkingOffPlatformStartsFalling(t *testing.T) {
	players := &Players{catalog: loadCatalog(t)}
	gaia := actor{x: 400, y: 207, onGround: true}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/grass-platform", X: 100, Y: 200, Scale: 1},
	}}

	players.updateVertical(&gaia, currentLevel, frame, 1.0/60, nil, true)
	if gaia.onGround {
		t.Fatal("actor should begin falling after walking off the platform")
	}
}

func TestTrampolineLaunchesHigherThanAJump(t *testing.T) {
	players := &Players{catalog: loadCatalog(t)}
	gaia := actor{x: 170, y: 100, vy: 300}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/trampoline", X: 100, Y: 200, Scale: 1},
	}}
	var events Events
	for i := 0; i < 30 && len(events.Bounces) == 0; i++ {
		players.updateVertical(&gaia, currentLevel, frame, 1.0/60, &events, true)
	}
	if len(events.Bounces) != 1 || gaia.vy != BounceVelocity || gaia.onGround {
		t.Fatalf("after landing on trampoline: bounces=%d vy=%v onGround=%v", len(events.Bounces), gaia.vy, gaia.onGround)
	}
	if BounceApex() < 2*JumpApex() {
		t.Fatalf("bounce apex %v should be at least twice the jump apex %v", BounceApex(), JumpApex())
	}
}

func TestClimbsALadderToItsTop(t *testing.T) {
	catalog := loadCatalog(t)
	p, err := New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	ladder, _ := catalog.Sprite("circus/rope-ladder")
	height := float64(ladder.Image.Bounds().Dy()) * 2
	floor := level.DefaultHeight - GroundInset
	currentLevel := &level.Level{Width: 2000, Height: level.DefaultHeight}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/rope-ladder", X: 180, Y: floor - height, Scale: 2},
	}}
	p.gaia.x = 180 + float64(ladder.Image.Bounds().Dx())
	for i := 0; i < 240; i++ {
		p.Update(1.0/60, Input{Up: true}, currentLevel, frame)
	}
	if ladder.SurfaceTop < 10 {
		t.Fatalf("rope-ladder top = %v, want the top rung, below the post caps", ladder.SurfaceTop)
	}
	top := floor - height + ladder.SurfaceTop*2
	if !p.gaia.onGround || p.gaia.y != top {
		t.Fatalf("after climbing: y=%v (want ladder top %v) onGround=%v climbing=%v", p.gaia.y, top, p.gaia.onGround, p.gaia.climbing)
	}
}

func TestParallaxSolidSpritesAreNotPlatforms(t *testing.T) {
	players := &Players{catalog: loadCatalog(t)}
	gaia := actor{x: 180, y: 180, vy: 100}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/grass-platform", X: 100, Y: 200, Scale: 1, Parallax: 0.3},
	}}

	players.updateVertical(&gaia, currentLevel, frame, 0.1, nil, true)
	if gaia.onGround {
		t.Fatalf("background layer must not catch Gaia: y=%v", gaia.y)
	}
}

func TestAnimationClockResetsWhenActionChanges(t *testing.T) {
	gaia := actor{animation: "idle", animSeconds: 2.4}

	gaia.setAnimation("run")
	if gaia.animation != "run" || gaia.animSeconds != 0 {
		t.Fatalf("actor after animation change: animation=%q animSeconds=%v", gaia.animation, gaia.animSeconds)
	}

	gaia.animSeconds = 0.3
	gaia.setAnimation("run")
	if gaia.animSeconds != 0.3 {
		t.Fatalf("animation clock reset without an action change: animSeconds=%v", gaia.animSeconds)
	}
}

func TestRunLoopsAndJumpPoseFollowsVerticalSpeed(t *testing.T) {
	run := assets.Animation{Frames: make([]*ebiten.Image, 25), FrameRate: 30}
	jump := assets.Animation{Frames: make([]*ebiten.Image, 25), FrameRate: 30}

	if got := animationFrameIndex(actor{animation: "run", animSeconds: 26.0 / 30}, run); got != 1 {
		t.Errorf("run frame after one full cycle = %d, want 1", got)
	}
	// Never the crouch (0-3) or the standing frames at the end while airborne.
	if got := animationFrameIndex(actor{animation: "jump", vy: JumpVelocity}, jump); got != 5 {
		t.Errorf("jump frame at take-off = %d, want 5", got)
	}
	if got := animationFrameIndex(actor{animation: "jump", vy: -JumpVelocity}, jump); got != 11 {
		t.Errorf("jump frame while falling = %d, want 11", got)
	}
}

func TestFeetAreMeasuredForEveryFrame(t *testing.T) {
	catalog := loadCatalog(t)
	for _, name := range [][2]string{{"gaia", "idle"}, {"gaia", "run"}, {"alon", "follow"}, {"alon", "idle"}} {
		animation, _ := catalog.Animation(name[0], name[1])
		if len(animation.Bottoms) != len(animation.Frames) {
			t.Fatalf("%v: %d feet baselines for %d frames", name, len(animation.Bottoms), len(animation.Frames))
		}
		for i, bottom := range animation.Bottoms {
			if bottom < 150 || bottom > 256 {
				t.Errorf("%v frame %d: feet at row %v, expected near the bottom of the cell", name, i, bottom)
			}
		}
	}
}

func TestAlonLeapsUpToGaiaOnAPlatform(t *testing.T) {
	catalog := loadCatalog(t)
	p, err := New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	currentLevel := &level.Level{Width: 3000, Height: level.DefaultHeight}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/stripe-platform", X: 300, Y: 470, Scale: 1.5},
	}}
	p.gaia = actor{x: 400, y: 470, onGround: true, animation: "idle"}
	for i := 0; i < 240; i++ {
		p.Update(1.0/60, Input{}, currentLevel, frame)
	}
	if !p.alon.onGround || p.alon.y != 470 {
		t.Fatalf("Alon should have joined Gaia on the platform: y=%v onGround=%v", p.alon.y, p.alon.onGround)
	}
}

func TestAlonJoinsGaiaAtThePlatformsBackEdge(t *testing.T) {
	catalog := loadCatalog(t)
	p, err := New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	currentLevel := &level.Level{Width: 3000, Height: level.DefaultHeight}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/stripe-platform", X: 600, Y: 470, Scale: 1.5},
	}}
	platform, ok := p.standingOn(&actor{x: 700, y: 470}, frame)
	if !ok {
		t.Fatal("test platform not found")
	}
	// Facing right at the very back edge: "30px behind her" is off the platform.
	p.gaia = actor{x: platform.left - footHalfWidth + 4, y: 470, onGround: true, animation: "idle"}
	p.alon.x = 300
	leaps := 0
	for i := 0; i < 360; i++ {
		wasLeaping := p.alon.leaping
		p.Update(1.0/60, Input{}, currentLevel, frame)
		if p.alon.leaping && !wasLeaping {
			leaps++
		}
	}
	if !p.alon.onGround || p.alon.y != 470 || leaps != 1 {
		t.Fatalf("Alon should leap once onto Gaia's platform: y=%v onGround=%v leaps=%d", p.alon.y, p.alon.onGround, leaps)
	}
}

func TestNobodyStandsBesideATrampolinesRim(t *testing.T) {
	catalog := loadCatalog(t)
	players := &Players{catalog: catalog}
	sprite, _ := catalog.Sprite("circus/trampoline")
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{{AssetID: "circus/trampoline", X: 100, Y: 200, Scale: 1}}}
	// Just past the visible rim (but inside the sprite's box) Gaia falls by.
	gaia := actor{x: 100 + sprite.SurfaceLeft - footHalfWidth - 1, y: 180, vy: 300}
	var events Events
	for i := 0; i < 10; i++ {
		players.updateVertical(&gaia, currentLevel, frame, 1.0/60, &events, true)
	}
	if len(events.Bounces) != 0 {
		t.Fatalf("bounced on the empty margin beside the trampoline at x=%v", gaia.x)
	}
}

// Gaia climbs a ladder facing it, and a climbing wall side-on.
func TestClimbAnimationFacesLaddersAndWalls(t *testing.T) {
	catalog := loadCatalog(t)
	for _, c := range []struct{ id, want string }{
		{"circus/rope-ladder", ladderClimb},
		{"circus/climb-wall-rope", "climb"},
	} {
		p, err := New(catalog)
		if err != nil {
			t.Fatal(err)
		}
		sprite, _ := catalog.Sprite(c.id)
		height := float64(sprite.Image.Bounds().Dy()) * 2
		floor := level.DefaultHeight - GroundInset
		currentLevel := &level.Level{Width: 2000, Height: level.DefaultHeight}
		frame := level.Frame{Placements: []level.Placement{{AssetID: c.id, X: 180, Y: floor - height, Scale: 2}}}
		p.gaia.x = 180 + float64(sprite.Image.Bounds().Dx())
		for i := 0; i < 30; i++ {
			p.Update(1.0/60, Input{Up: true}, currentLevel, frame)
		}
		if !p.gaia.climbing || p.gaia.animation != c.want {
			t.Errorf("%s: climbing=%v animation=%q, want %q", c.id, p.gaia.climbing, p.gaia.animation, c.want)
		}
	}
}

func TestDoubleJumpOncePerFlight(t *testing.T) {
	p, err := New(loadCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	currentLevel := &level.Level{Width: 4000, Height: level.DefaultHeight}
	frame := level.Frame{}
	step := func(in Input) Events { return p.Update(1.0/60, in, currentLevel, frame) }
	if e := step(Input{Jump: true}); !e.Jumped {
		t.Fatal("first press should jump from the ground")
	}
	for i := 0; i < 10; i++ {
		step(Input{})
	}
	e := step(Input{Jump: true})
	if !e.DoubleJumped || p.gaia.vy > DoubleJumpVelocity+Gravity/60+1 || p.gaia.spin < 0 {
		t.Fatalf("second press in the air: doubleJumped=%v vy=%v spin=%v", e.DoubleJumped, p.gaia.vy, p.gaia.spin)
	}
	step(Input{})
	if e := step(Input{Jump: true}); e.DoubleJumped || e.Jumped {
		t.Fatal("a third press in the same flight must not jump again")
	}
	for i := 0; i < 240 && !p.gaia.onGround; i++ {
		step(Input{})
	}
	if !p.gaia.onGround || p.gaia.doubleUsed {
		t.Fatalf("after landing: onGround=%v doubleUsed=%v", p.gaia.onGround, p.gaia.doubleUsed)
	}
}

func TestRunPicksUpSpeedAndStops(t *testing.T) {
	p, err := New(loadCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	currentLevel := &level.Level{Width: 4000, Height: level.DefaultHeight}
	p.Update(1.0/60, Input{Right: true}, currentLevel, level.Frame{})
	if p.gaia.vx <= 0 || p.gaia.vx >= gaiaMoveSpeed {
		t.Fatalf("after one frame of running vx=%v, want between 0 and full speed", p.gaia.vx)
	}
	for i := 0; i < 20; i++ {
		p.Update(1.0/60, Input{Right: true}, currentLevel, level.Frame{})
	}
	if p.gaia.vx != gaiaMoveSpeed {
		t.Fatalf("vx=%v, want full speed %v", p.gaia.vx, gaiaMoveSpeed)
	}
	for i := 0; i < 20; i++ {
		p.Update(1.0/60, Input{}, currentLevel, level.Frame{})
	}
	if p.gaia.vx != 0 {
		t.Fatalf("vx=%v after letting go, want 0", p.gaia.vx)
	}
}

func TestGlidingPlatformCarriesItsRider(t *testing.T) {
	catalog := loadCatalog(t)
	p := &Players{catalog: catalog}
	sprite, _ := catalog.Sprite("circus/cloud-platform")
	currentLevel := &level.Level{Width: 4000, Height: level.DefaultHeight}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/cloud-platform", X: 100, Y: 300, Scale: 1, MoveX: 200, MoveY: -60, MoveSeconds: 4},
	}}
	p.gaia = actor{x: 180, y: 250, vy: 100, spin: -1}
	for i := 0; i < 60 && !p.gaia.onGround; i++ {
		p.tick(1.0/60, frame)
		p.updateVertical(&p.gaia, currentLevel, frame, 1.0/60, nil, true)
	}
	if !p.gaia.onGround || p.gaia.ride != 1 {
		t.Fatalf("should land on the gliding cloud: onGround=%v ride=%v y=%v", p.gaia.onGround, p.gaia.ride, p.gaia.y)
	}
	startX := p.gaia.x
	startOffset, _ := frame.Placements[0].Offset(p.clock)
	for i := 0; i < 60; i++ {
		p.tick(1.0/60, frame)
		p.updateVertical(&p.gaia, currentLevel, frame, 1.0/60, nil, true)
	}
	if !p.gaia.onGround {
		t.Fatal("rider fell off the gliding cloud")
	}
	endOffset, endY := frame.Placements[0].Offset(p.clock)
	if got, want := p.gaia.x-startX, endOffset-startOffset; math.Abs(got-want) > 0.5 {
		t.Fatalf("rider moved %v, platform moved %v", got, want)
	}
	if want := 300 + endY + sprite.SurfaceTop; math.Abs(p.gaia.y-want) > 1.01 {
		t.Fatalf("rider y=%v, want on the cloud's top %v", p.gaia.y, want)
	}
}

func TestSurfaceCacheReusesStorageAndTracksMovingPlatforms(t *testing.T) {
	catalog := loadCatalog(t)
	p := &Players{catalog: catalog}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/cloud-platform", X: 100, Y: 300, Scale: 1, MoveY: -60, MoveSeconds: 4},
	}}

	initial := p.surfaces(frame)
	if len(initial) != 1 {
		t.Fatalf("got %d cached surfaces, want 1", len(initial))
	}
	initialTop := initial[0].top
	initialStorage := &initial[0]

	p.tick(1, frame)
	moved := p.surfaces(frame)
	if &moved[0] != initialStorage {
		t.Fatal("surface cache allocated new storage for the same level frame")
	}
	if moved[0].top != initialTop-30 {
		t.Fatalf("cached platform top = %v, want %v", moved[0].top, initialTop-30)
	}
}
