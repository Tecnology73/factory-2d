package debug

import (
	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugBeltsSystem struct {
	belts *ecs.Filter1[game.Belt]
}

func (s *DebugBeltsSystem) Name() string { return "DebugBeltsSystem" }

func (s *DebugBeltsSystem) Initialize(e *engine.Engine) {
	s.belts = ecs.NewFilter1[game.Belt](&e.World)
}

func (s *DebugBeltsSystem) Update(e *engine.Engine) {
	q := s.belts.Query()
	for q.Next() {
		belt := q.Get()

		fwd := rl.Vector2Normalize(rl.Vector2Subtract(belt.End, belt.Start))
		right := rl.Vector2{fwd.Y, -fwd.X}

		//rl.DrawLineV(belt.Start, belt.End, rl.Red)
		rl.DrawLineV(
			belt.End,
			rl.Vector2Subtract(
				rl.Vector2Subtract(
					belt.End,
					rl.Vector2Scale(fwd, 5),
				),
				rl.Vector2Scale(right, 5),
			),
			rl.Red,
		)
		rl.DrawLineV(
			belt.End,
			rl.Vector2Add(
				rl.Vector2Subtract(
					belt.End,
					rl.Vector2Scale(fwd, 5),
				),
				rl.Vector2Scale(right, 5),
			),
			rl.Red,
		)
	}
}

func (s *DebugBeltsSystem) Finalize(e *engine.Engine) {}
