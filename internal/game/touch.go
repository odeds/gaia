package game

import (
	"gaia.com/internal/player"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const touchDragThreshold = 32.0

type touchGesture struct {
	startX, startY float64
	moved          bool
	upTriggered    bool
}

func (g *touchGesture) update(x, y float64) player.Input {
	dx, dy := x-g.startX, y-g.startY
	if dx <= -touchDragThreshold || dx >= touchDragThreshold || dy <= -touchDragThreshold || dy >= touchDragThreshold {
		g.moved = true
	}

	in := player.Input{
		Left:  dx <= -touchDragThreshold,
		Right: dx >= touchDragThreshold,
		Up:    dy <= -touchDragThreshold,
		Down:  dy >= touchDragThreshold,
	}
	if in.Up && !g.upTriggered {
		in.UpPressed = true
		g.upTriggered = true
	}
	return in
}

func (g *touchGesture) release() player.Input {
	if !g.moved {
		return player.Input{Jump: true, UpPressed: true}
	}
	return player.Input{}
}

type touchControls struct {
	gestures map[ebiten.TouchID]touchGesture
}

func (c *touchControls) read() player.Input {
	if c.gestures == nil {
		c.gestures = make(map[ebiten.TouchID]touchGesture)
	}

	var in player.Input
	for _, id := range inpututil.AppendJustReleasedTouchIDs(nil) {
		gesture, ok := c.gestures[id]
		if !ok {
			continue
		}
		x, y := inpututil.TouchPositionFInPreviousTick(id)
		in = combineInput(in, gesture.update(x, y))
		in = combineInput(in, gesture.release())
		delete(c.gestures, id)
	}

	for _, id := range ebiten.AppendTouchIDs(nil) {
		x, y := ebiten.TouchPositionF(id)
		gesture, ok := c.gestures[id]
		if !ok {
			gesture = touchGesture{startX: x, startY: y}
		}
		in = combineInput(in, gesture.update(x, y))
		c.gestures[id] = gesture
	}
	return in
}

func combineInput(a, b player.Input) player.Input {
	return player.Input{
		Left:      a.Left || b.Left,
		Right:     a.Right || b.Right,
		Up:        a.Up || b.Up,
		Down:      a.Down || b.Down,
		Jump:      a.Jump || b.Jump,
		UpPressed: a.UpPressed || b.UpPressed,
	}
}
