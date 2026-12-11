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
