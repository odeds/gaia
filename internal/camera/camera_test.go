package camera

import "testing"

func TestFollowTracksFocusAndClampsToLevel(t *testing.T) {
	var view Camera
	view.Follow(900, 600, 400, 300, 1200, 900)
	if view.X != 700 || view.Y != 450 {
		t.Fatalf("camera offset is (%v, %v), want (700, 450)", view.X, view.Y)
	}

	view.Follow(20, 20, 400, 300, 1200, 900)
	if view.X != 0 || view.Y != 0 {
		t.Fatalf("camera offset near level origin is (%v, %v), want (0, 0)", view.X, view.Y)
	}
}
