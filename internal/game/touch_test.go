package game

import "testing"

func TestTouchDragMovesAndClimbs(t *testing.T) {
	gesture := touchGesture{startX: 100, startY: 100}

	in := gesture.update(132, 68)
	if !in.Right || !in.Up || !in.UpPressed {
		t.Fatalf("first drag input = %+v, want right, up, and a one-time up press", in)
	}

	in = gesture.update(140, 60)
	if !in.Right || !in.Up || in.UpPressed {
		t.Fatalf("continued drag input = %+v, want right and up without another up press", in)
	}
}

func TestTouchTapJumpsButDragDoesNot(t *testing.T) {
	tap := touchGesture{startX: 100, startY: 100}
	if in := tap.update(100, 100); in.Jump {
		t.Fatal("touch start should not jump before it is released")
	}
	if in := tap.release(); !in.Jump || !in.UpPressed {
		t.Fatalf("tap release input = %+v, want jump", in)
	}

	drag := touchGesture{startX: 100, startY: 100}
	drag.update(132, 100)
	if in := drag.release(); in.Jump {
		t.Fatalf("drag release input = %+v, want no jump", in)
	}
}
