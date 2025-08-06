package systems

import (
	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type RenderUiSystem struct {
}

func (s *RenderUiSystem) Name() string                { return "RenderUiSystem" }
func (s *RenderUiSystem) Initialize(e *engine.Engine) {}

func (s *RenderUiSystem) Update(e *engine.Engine) {
	rl.EndMode2D()
}

func (s *RenderUiSystem) Finalize(e *engine.Engine) {}
