package engine

import rl "github.com/gen2brain/raylib-go/raylib"

func DrawGrid(origin rl.Vector2, slices int, spacing float32, color ...rl.Color) {
	c := rl.White
	if len(color) > 0 {
		c = color[0]
	}

	halfSlices := slices / 2

	rl.Begin(rl.Lines)
	for i := -halfSlices; i <= halfSlices; i++ {
		r, g, b := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
		if i == 0 {
			r, g, b = r*0.5, g*0.5, b*0.5
		} else {
			r, g, b = r*0.75, g*0.75, b*0.75
		}

		rl.Color3f(r, g, b)

		rl.Vertex2f(origin.X+float32(i)*spacing, origin.Y+float32(-halfSlices)*spacing)
		rl.Vertex2f(origin.X+float32(i)*spacing, origin.Y+float32(halfSlices)*spacing)

		rl.Vertex2f(origin.X+float32(-halfSlices)*spacing, origin.Y+float32(i)*spacing)
		rl.Vertex2f(origin.X+float32(halfSlices)*spacing, origin.Y+float32(i)*spacing)
	}
	rl.End()
}
