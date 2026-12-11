package assets

import "testing"

func TestLoadIncludesPlayerFramesAndPlaceableAtlasSprites(t *testing.T) {
	catalog, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		character string
		action    string
		frames    int
		frameRate int
	}{
		{character: "gaia", action: "idle", frames: 8, frameRate: 10},
		{character: "gaia", action: "run", frames: 25, frameRate: 30},
		{character: "gaia", action: "jump", frames: 25, frameRate: 30},
		{character: "alon", action: "idle", frames: 8, frameRate: 10},
		{character: "alon", action: "follow", frames: 16, frameRate: 30},
	} {
		animation, ok := catalog.Animation(test.character, test.action)
		if !ok {
			t.Fatalf("missing animation %s/%s", test.character, test.action)
		}
		if len(animation.Frames) != test.frames {
			t.Errorf("animation %s/%s has %d frames, want %d", test.character, test.action, len(animation.Frames), test.frames)
		}
		if animation.FrameRate != test.frameRate {
			t.Errorf("animation %s/%s has frame rate %d, want %d", test.character, test.action, animation.FrameRate, test.frameRate)
		}
	}
	if run, _ := catalog.Animation("gaia", "run"); run.Frames[0] != catalog.images["animations/gaia/jump/frames/gaia_jump_00"] {
		t.Error("Gaia run animation should use the running cycle frames")
	}
	if jump, _ := catalog.Animation("gaia", "jump"); jump.Frames[0] != catalog.images["animations/gaia/run/frames/gaia_run_00"] {
		t.Error("Gaia jump animation should use the jump sequence")
	}

	for _, id := range []string{
		"circus/grass-platform",
		"circus/carnival-skyline",
		"doughnut/chocolate-block",
		"doughnut/candy-kingdom-panorama",
	} {
		if !catalog.HasSprite(id) {
			t.Errorf("missing sprite %q", id)
		}
	}
	if sprite, _ := catalog.Sprite("circus/grass-platform"); !sprite.Solid {
		t.Error("circus platform region should be solid")
	}
	// The trampoline's rim is rounded: its walkable top is narrower than the
	// sprite, so nobody bounces on the empty air beside it.
	if sprite, _ := catalog.Sprite("circus/trampoline"); sprite.SurfaceLeft < 8 || sprite.SurfaceRight > float64(sprite.Image.Bounds().Dx())-8 {
		t.Errorf("trampoline surface spans %v-%v of %d px, want the visible mat only", sprite.SurfaceLeft, sprite.SurfaceRight, sprite.Image.Bounds().Dx())
	}
	if sprite, _ := catalog.Sprite("circus/carnival-skyline"); !sprite.Background {
		t.Error("circus skyline region should be marked as a background")
	}
}
