package systems

import (
	"fmt"
	"strings"

	"factory-2d/engine"
	"factory-2d/engine/input"
	"factory-2d/game"
	buildings2 "factory-2d/game/buildings"
	"factory-2d/game/recipe_registry"
	"factory-2d/game/resources"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type BuilderUiSystem struct {
	builder ecs.Resource[resources.BuilderResource]
}

func (s *BuilderUiSystem) Name() string { return "BuilderUiSystem" }

func (s *BuilderUiSystem) Initialize(e *engine.Engine) {
	s.builder = ecs.NewResource[resources.BuilderResource](&e.World)
}

func (s *BuilderUiSystem) Update(e *engine.Engine) {
	builder := s.builder.Get()

	y := int32(50)
	for i, building := range resources.Buildings {
		color := rl.White
		if builder.IsMenuOpen && strings.ToLower(building) == builder.SelectedBuilding {
			color = rl.Green
		}

		rl.DrawText(fmt.Sprintf("%d. %s", i+1, building), 10, y, 18, color)
		y += 20
	}

	if !builder.IsMenuOpen {
		return
	}

	if input.IsTriggered(input.ActionPrimary) {
		worldPos := e.Grid.Snap(rl.GetScreenToWorld2D(rl.GetMousePosition(), e.Camera))
		/*if e.Grid.Has(worldPos) {
			fmt.Println("There is already a building here!")
			return
		}*/

		transform := ecs.NewMap[game.Transform](&e.World).GetUnchecked(builder.TempBuilding)
		if transform == nil {
			panic("TempBuilding does not have a Transform component!")
		}

		switch builder.SelectedBuilding {
		case "miner":
			if e.Grid.Has(worldPos) {
				fmt.Println("There is already a building here!")
				return
			}

			ent, _ := buildings2.MakeModularMiner(e, worldPos, 60)
			if ent.IsZero() {
				fmt.Println("Cannot build a miner here!")
			}

		case "smelter":
			if e.Grid.Has(worldPos) {
				fmt.Println("There is already a building here!")
				return
			}

			recipe := recipe_registry.Get("iron_ingot")
			if transform.Rotation >= 90 {
				recipe = recipe_registry.Get("iron_plate")
			}
			if transform.Rotation >= 180 {
				recipe = recipe_registry.Get("iron_screws")
			}

			ent, _ := buildings2.MakeModularSmelter(e, worldPos, recipe)
			if ent.IsZero() {
				fmt.Println("Cannot build a smelter here!")
			}

		case "storage":
			//buildings2.MakeStorage(e, worldPos, transform.Rotation, 32, false)
			builder.IsMenuOpen = false

		case "connection":
			ent, ok := e.Grid.Get(transform.Position)
			if !ok {
				fmt.Println("No building to connect to!")
				return
			}

			renderable := ecs.NewMap[game.Renderable](&e.World).GetUnchecked(builder.TempBuilding)
			ioType := game.IOTypeInput
			if renderable.Color == rl.Orange {
				ioType = game.IOTypeOutput
			}

			buildings2.MakeModularIOConnection(e, ent.Visual, transform.Rotation, ioType)

		case "belt":
			if e.Grid.Has(worldPos) {
				fmt.Println("There is already a building here!")
				return
			}

			buildings2.MakeModularBelt(e, worldPos, transform.Rotation, 30)

		case "load_balancer":
			if e.Grid.Has(worldPos) {
				fmt.Println("There is already a building here!")
				return
			}

			buildings2.MakeModularLoadBalancer(e, worldPos, transform.Rotation)

		case "assembler":
			if e.Grid.Has(worldPos) {
				fmt.Println("There is already a building here!")
				return
			}

			buildings2.MakeModularAssembler(e, worldPos, recipe_registry.Get("reinforced_iron_plate"))
		}
	}
}

func (s *BuilderUiSystem) Finalize(e *engine.Engine) {}
