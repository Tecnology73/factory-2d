package debug

import (
	"fmt"

	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugBeltItemsSystem struct {
	belts *ecs.Filter1[game.Belt]
	items *ecs.Map1[game.BeltItem]
}

func (s *DebugBeltItemsSystem) Name() string { return "DebugBeltItemsSystem" }

func (s *DebugBeltItemsSystem) Initialize(e *engine.Engine) {
	s.belts = ecs.NewFilter1[game.Belt](&e.World)
	s.items = ecs.NewMap1[game.BeltItem](&e.World)
}

func (s *DebugBeltItemsSystem) Update(e *engine.Engine) {
	q := s.belts.Query()
	for q.Next() {
		belt := q.Get()

		fwd := rl.Vector2Normalize(rl.Vector2Subtract(belt.End, belt.Start))
		//up := rl.Vector2Normalize(rl.Vector2CrossProduct(fwd, rl.Vector2{0, 1, 0}))

		var progress float32 = 1.0
		ent := belt.FirstItem
		for progress > 0 && !ent.IsZero() {
			item := s.items.Get(ent)
			if item == nil {
				break
			}

			progress -= item.SpaceInFront
			if progress < 0 {
				break
			}

			worldPos := rl.Vector2Add(
				belt.Start,
				rl.Vector2Scale(
					rl.Vector2Scale(
						fwd,
						belt.Length,
					),
					progress,
				),
			)
			/*worldPos = rl.Vector2Add(
				worldPos,
				rl.Vector2Scale(up, 1),
			)*/
			screenPos := rl.GetWorldToScreen2D(worldPos, e.Camera)

			rl.DrawText(
				fmt.Sprintf("%d", ent.ID()),
				int32(screenPos.X),
				int32(screenPos.Y),
				18,
				rl.White,
			)

			ent = item.ItemBehind
		}
	}
}

func (s *DebugBeltItemsSystem) Finalize(e *engine.Engine) {}
