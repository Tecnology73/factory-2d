package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type BeltRenderSystem struct {
	belts *ecs.Filter1[game.Belt]
	items *ecs.Map1[game.BeltItem]
}

func (s *BeltRenderSystem) Name() string { return "BeltRenderSystem" }

func (s *BeltRenderSystem) Initialize(e *engine.Engine) {
	s.belts = ecs.NewFilter1[game.Belt](&e.World)
	s.items = ecs.NewMap1[game.BeltItem](&e.World)
}

func (s *BeltRenderSystem) Update(e *engine.Engine) {
	q := s.belts.Query()
	for q.Next() {
		belt := q.Get()

		fwd := rl.Vector2Normalize(rl.Vector2Subtract(belt.End, belt.Start))

		// Draw the Belt.
		// Note: This will force the current OpenGL batch to flush when jumping between DrawLineV and DrawRectanglePro (below) resulting in more draw calls.
		//rl.DrawLineV(belt.Start, belt.End, rl.Yellow)

		// Draw the Items on the Belt.
		var distanceAlongBelt float32 = 0
		ent := belt.FirstItem
		for distanceAlongBelt < belt.Length && !ent.IsZero() {
			item := s.items.Get(ent)
			if item == nil {
				// Item doesn't exist??
				break
			}

			ent = item.ItemBehind // This is the next Item we'll render.
			distanceAlongBelt += item.SpaceInFront
			if distanceAlongBelt > belt.Length {
				break
			}

			// Calculate the World position of the Item on the Belt.
			pos := rl.Vector2Add(belt.Start, rl.Vector2Scale(fwd, belt.Length-distanceAlongBelt))

			color := rl.White
			switch item.Item.ID {
			case "iron_ore":
				color = rl.White
			case "iron_ingot":
				color = rl.Gray
			case "copper_ore":
				color = rl.Orange
			case "copper_ingot":
				color = rl.Brown
			}

			// Draw the Item
			rl.DrawRectanglePro(
				rl.Rectangle{pos.X + 1, pos.Y + 1, 8, 8},
				rl.Vector2{5, 5},
				0,
				color,
			)
		}
	}
}

func (s *BeltRenderSystem) Finalize(e *engine.Engine) {}
