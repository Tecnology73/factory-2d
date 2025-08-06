package debug

import (
	engine2 "factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type DebugRenderSystem struct{}

func (s *DebugRenderSystem) Name() string { return "DebugRenderSystem" }

func (s *DebugRenderSystem) Initialize(e *engine2.Engine) {
}

func (s *DebugRenderSystem) Update(e *engine2.Engine) {
	engine2.DrawGrid(rl.Vector2{}, 100, 10, rl.Color{50, 50, 50, 255})
	engine2.DrawGrid(rl.Vector2{}, 10, 100, rl.Color{100, 100, 100, 255})

	//engine2.DrawGrid(rl.Vector2{-5, -5}, 100, 10, rl.Color{50, 50, 50, 255})
	//engine2.DrawGrid(rl.Vector2{-5, -5}, 10, 100, rl.Color{100, 100, 100, 255})

	//rl.DrawLineV(pos, rl.Vector2Add(pos, rl.Vector2{X: 100}), rl.Red)
	//rl.DrawLineV(pos, rl.Vector2Add(pos, rl.Vector2{Y: 100}), rl.Green)
}

func (s *DebugRenderSystem) Finalize(e *engine2.Engine) {
}
