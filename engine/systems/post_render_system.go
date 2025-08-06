package systems

import (
	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type PostRenderSystem struct {
}

func (s *PostRenderSystem) Name() string { return "PostRenderSystem" }

func (s *PostRenderSystem) Initialize(e *engine.Engine) {}

func (s *PostRenderSystem) Update(e *engine.Engine) {
	rl.EndDrawing()
}

func (s *PostRenderSystem) Finalize(e *engine.Engine) {}
