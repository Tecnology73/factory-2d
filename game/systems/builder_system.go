package systems

import (
	"fmt"

	"factory-2d/engine"
	"factory-2d/engine/input"
	"factory-2d/game"
	buildings2 "factory-2d/game/buildings"
	"factory-2d/game/resources"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type BuilderSystem struct {
	builder ecs.Resource[resources.BuilderResource]
}

func (s *BuilderSystem) Name() string { return "BuilderSystem" }

func (s *BuilderSystem) Initialize(e *engine.Engine) {
	s.builder = ecs.NewResource[resources.BuilderResource](&e.World)
}

func (s *BuilderSystem) Update(e *engine.Engine) {
	builder := s.builder.Get()
	builder.Update(e)

	if !builder.IsMenuOpen {
		return
	}

	if builder.TempBuilding.IsZero() {
		builder.TempBuilding = buildings2.MakePlaceholder(
			e,
			fmt.Sprintf("building.%s", builder.SelectedBuilding),
			rl.Vector2{},
			0,
		)
	}

	worldPos := e.Grid.Snap(rl.GetScreenToWorld2D(rl.GetMousePosition(), e.Camera))

	transform, _ := ecs.NewMap2[game.Transform, game.Placeholder](&e.World).GetUnchecked(builder.TempBuilding)
	transform.Position = worldPos

	if input.IsTriggered(input.ActionRotateBuilding) {
		transform.Rotation += 90
		if transform.Rotation >= 360 {
			transform.Rotation -= 360
		}
	} else if builder.SelectedBuilding == "connection" && input.IsTriggered(input.ActionInteract) {
		renderable := ecs.NewMap[game.Renderable](&e.World).GetUnchecked(builder.TempBuilding)

		if renderable.Color == rl.Green {
			renderable.Color = rl.Orange
		} else {
			renderable.Color = rl.Green
		}
	}
}

func (s *BuilderSystem) Finalize(e *engine.Engine) {}
