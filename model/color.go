package model

type Color struct {
	R, G, B int
}

func NewColor(r, g, b int) Color {
	return Color{
		R: r,
		G: g,
		B: b,
	}
}

func (c Color) Get() (int, int, int) {
	return c.R, c.G, c.B
}
