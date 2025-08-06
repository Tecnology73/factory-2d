package systems

import (
	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type PreRenderSystem struct {
}

func (s *PreRenderSystem) Name() string { return "PreRenderSystem" }

func (s *PreRenderSystem) Initialize(e *engine.Engine) {}

func (s *PreRenderSystem) Update(e *engine.Engine) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
}

func (s *PreRenderSystem) Finalize(e *engine.Engine) {}
