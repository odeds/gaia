package player

import (
	"testing"

	"gaia.com/assets"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestFallsAndLandsOnSolidSprite(t *testing.T) {
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	players := &Players{catalog: catalog}
	gaia := actor{x: 180, y: 180, velocityY: 100}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/grass-platform", X: 100, Y: 200, Scale: 1},
	}}

	players.updateVertical(&gaia, currentLevel, frame, 0.1)
	if !gaia.onGround || gaia.y != 200 || gaia.velocityY != 0 {
		t.Fatalf("actor after landing: y=%v velocityY=%v onGround=%v", gaia.y, gaia.velocityY, gaia.onGround)
	}
}

func TestWalkingOffPlatformStartsFalling(t *testing.T) {
	catalog, err := assets.Load()
	if err != nil {
		t.Fatal(err)
	}
	players := &Players{catalog: catalog}
	gaia := actor{x: 400, y: 200, onGround: true}
	currentLevel := &level.Level{Height: 720}
	frame := level.Frame{Placements: []level.Placement{
		{AssetID: "circus/grass-platform", X: 100, Y: 200, Scale: 1},
	}}

	players.updateVertical(&gaia, currentLevel, frame, 1.0/60)
	if gaia.onGround {
		t.Fatal("actor should begin falling after walking off the platform")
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

func TestAnimationFrameSequenceLoopsLocomotionAndHoldsJumpEnd(t *testing.T) {
	run := assets.Animation{Frames: make([]*ebiten.Image, 25), FrameRate: 30}
	jump := assets.Animation{Frames: make([]*ebiten.Image, 25), FrameRate: 30}

	if got := animationFrameIndex(actor{animation: "run", animSeconds: 26.0 / 30}, run); got != 1 {
		t.Errorf("run frame after one full cycle = %d, want 1", got)
	}
	if got := animationFrameIndex(actor{animation: "jump", animSeconds: 26.0 / 30}, jump); got != 24 {
		t.Errorf("jump frame after its sequence = %d, want final frame 24", got)
	}
}

func TestFollowerAnimationTracksLeaderInputWithoutDeadZoneFlicker(t *testing.T) {
	if got := followerAnimation(0, true); got != "follow" {
		t.Errorf("follower animation while leader moves nearby = %q, want follow", got)
	}
	if got := followerAnimation(9, false); got != "follow" {
		t.Errorf("follower animation while catching up = %q, want follow", got)
	}
	if got := followerAnimation(0, false); got != "idle" {
		t.Errorf("follower animation when settled = %q, want idle", got)
	}
}
