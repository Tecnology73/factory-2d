package debug

import (
	engine2 "factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugIOConnectionSystem struct {
	ioConnections    *ecs.Filter2[game.Transform, game.IOConnection]
	parentTransforms *ecs.Map1[game.Transform]
}

func (s *DebugIOConnectionSystem) Name() string { return "DebugIOConnectionSystem" }

func (s *DebugIOConnectionSystem) Initialize(e *engine2.Engine) {
	s.ioConnections = ecs.NewFilter2[game.Transform, game.IOConnection](&e.World).Register()
	s.parentTransforms = ecs.NewMap1[game.Transform](&e.World)
}

func (s *DebugIOConnectionSystem) Update(e *engine2.Engine) {
	q := s.ioConnections.Query()
	for q.Next() {
		transform, connection := q.Get()

		pos := rl.Vector2Add(transform.Position, rl.Vector2{X: 10, Y: 5})
		center := rl.Vector2Add(transform.Position, rl.Vector2{5, 5})

		worldPos := game.RotatePointAround(pos, center, transform.Rotation)

		fwd := game.DirectionToVector(game.WorldRotationToDirection(transform.Rotation))

		color := rl.Pink
		if connection.Type == game.IOTypeInput {
			color = rl.Green
			fwd = rl.Vector2Scale(fwd, -1)
		} else if connection.Type == game.IOTypeOutput {
			color = rl.Orange
		}

		right := rl.Vector2{X: fwd.Y, Y: -fwd.X}

		rl.DrawLineV(
			worldPos,
			rl.Vector2Subtract(
				rl.Vector2Subtract(
					worldPos,
					rl.Vector2Scale(fwd, 5),
				),
				rl.Vector2Scale(right, -5),
			),
			color,
		)
		rl.DrawLineV(
			worldPos,
			rl.Vector2Subtract(
				rl.Vector2Subtract(
					worldPos,
					rl.Vector2Scale(fwd, 5),
				),
				rl.Vector2Scale(right, 5),
			),
			color,
		)
	}
}

func (s *DebugIOConnectionSystem) Finalize(e *engine2.Engine) {}
