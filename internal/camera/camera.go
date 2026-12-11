package camera

type Camera struct {
	X float64
	Y float64
}

func (c *Camera) Follow(x, y float64, viewportWidth, viewportHeight, levelWidth, levelHeight int) {
	c.X = clamp(x-float64(viewportWidth)/2, 0, max(0, float64(levelWidth-viewportWidth)))
	c.Y = clamp(y-float64(viewportHeight)/2, 0, max(0, float64(levelHeight-viewportHeight)))
}

func (c Camera) WorldToScreen(x, y float64) (float64, float64) {
	return x - c.X, y - c.Y
}

func (c Camera) ScreenToWorld(x, y float64) (float64, float64) {
	return x + c.X, y + c.Y
}

func clamp(value, lower, upper float64) float64 {
	return min(max(value, lower), upper)
}

// Approach eases the camera toward the Follow position for (x, y); the
// look-ahead shifts the view toward where the player is heading.
func (c *Camera) Approach(x, y, lookAhead float64, viewportWidth, viewportHeight, levelWidth, levelHeight int, delta float64) {
	target := *c
	target.Follow(x+lookAhead, y, viewportWidth, viewportHeight, levelWidth, levelHeight)
	k := min(1, 6*delta)
	c.X += (target.X - c.X) * k
	c.Y += (target.Y - c.Y) * k
}
