package systems

import (
	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type RenderSystem struct {
}

func (s *RenderSystem) Name() string                { return "RenderSystem" }
func (s *RenderSystem) Initialize(e *engine.Engine) {}

func (s *RenderSystem) Update(e *engine.Engine) {
	rl.BeginMode2D(e.Camera)
}

func (s *RenderSystem) Finalize(e *engine.Engine) {}
