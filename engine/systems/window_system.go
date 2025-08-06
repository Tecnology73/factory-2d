package systems

import (
	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const FpsWhenUnfocused = 30

type WindowSystem struct {
	isFocused bool
	targetFps int32
}

func (s *WindowSystem) Name() string { return "WindowSystem" }

func (s *WindowSystem) Initialize(e *engine.Engine) {
	s.targetFps = e.TargetFps()

	rl.InitWindow(1920, 1080, "Factory")
	rl.SetConfigFlags(rl.FlagWindowHighdpi | rl.FlagMsaa4xHint | rl.FlagWindowResizable /* | rl.FlagVsyncHint*/)
	// --- Nvidia Control Panel ---
	// Max Frame Rate - Off
	// Power management mode - Prefer maximum performance
	// Preferred refresh rate - Highest available
	// Vertical sync - Off
	rl.SetTargetFPS(s.targetFps)
}

func (s *WindowSystem) Update(e *engine.Engine) {
	if rl.WindowShouldClose() {
		e.Quit()
		return
	}

	targetFps := e.TargetFps()
	wasFocused := s.isFocused
	s.isFocused = rl.IsWindowFocused()

	if s.isFocused != wasFocused {
		if s.isFocused {
			rl.SetTargetFPS(targetFps)
		} else {
			rl.SetTargetFPS(FpsWhenUnfocused)
		}
	} else if s.targetFps != targetFps {
		rl.SetTargetFPS(targetFps)
	}

	s.targetFps = targetFps
}

func (s *WindowSystem) Finalize(e *engine.Engine) {
	rl.CloseWindow()
}
