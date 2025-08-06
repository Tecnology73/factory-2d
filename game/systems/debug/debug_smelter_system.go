package debug

import (
	"fmt"

	"factory-2d/engine"
	"factory-2d/game"
	"factory-2d/game/recipe_registry"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugSmelterSystem struct {
	smelters *ecs.Filter2[game.Transform, game.Smelter]
}

func (s *DebugSmelterSystem) Name() string { return "DebugSmelterSystem" }

func (s *DebugSmelterSystem) Initialize(e *engine.Engine) {
	s.smelters = ecs.NewFilter2[game.Transform, game.Smelter](&e.World)
}

func (s *DebugSmelterSystem) Update(e *engine.Engine) {
	q := s.smelters.Query()
	for q.Next() {
		pos, smelter := q.Get()

		screenPos := rl.GetWorldToScreen2D(pos.Position, e.Camera)

		var text string

		if smelter.Recipe.ID == recipe_registry.NoRecipe.ID {
			text = fmt.Sprintf("Smelter\nNo Recipe Selected")
		} else {
			itemsPerSec := smelter.Recipe.BaseProductionSeconds
			p := int32((itemsPerSec - smelter.NextUpdate) * 100 / itemsPerSec)

			text = fmt.Sprintf("Smelter (%d%%)\nInputs:\n", p)
			for i, item := range smelter.Recipe.Ingredients {
				text += fmt.Sprintf("%d. %dx %s\n", i+1, item.Amount, item.Item.Name)
			}
			text += "Products:\n"
			for i, item := range smelter.Recipe.Products {
				text += fmt.Sprintf("%d. %dx %s\n", i+1, item.Amount, item.Item.Name)
			}
		}

		rl.DrawText(
			text,
			int32(screenPos.X+30),
			int32(screenPos.Y),
			12,
			rl.White,
		)
	}

	stats := e.World.Stats()

	rl.DrawFPS(10, 10)
	rl.DrawText(fmt.Sprintf("Entities: %d\n", stats.Entities.Total), 10, 30, 18, rl.White)
}

func (s *DebugSmelterSystem) Finalize(e *engine.Engine) {}
