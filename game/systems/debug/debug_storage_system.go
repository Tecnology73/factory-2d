package debug

import (
	"fmt"

	"factory-2d/engine"
	"factory-2d/game"
	"factory-2d/game/item_registry"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugStorageSystem struct {
	storage *ecs.Filter2[game.Transform, game.Storage]
	slots   *ecs.Filter1[game.StorageSlot]
}

func (s *DebugStorageSystem) Name() string { return "DebugStorageSystem" }

func (s *DebugStorageSystem) Initialize(e *engine.Engine) {
	s.storage = ecs.NewFilter2[game.Transform, game.Storage](&e.World).Register()
	s.slots = ecs.NewFilter1[game.StorageSlot](&e.World).Register()
}

func (s *DebugStorageSystem) Update(e *engine.Engine) {
	storages := s.storage.Query()
	for storages.Next() {
		pos, _ := storages.Get()

		screenPos := rl.GetWorldToScreen2D(pos.Position, e.Camera)

		slots := s.slots.Query(ecs.RelIdx(0, storages.Entity()))
		for slots.Next() {
			slot := slots.Get()
			if slot.Item == item_registry.NoItem || slot.Amount == 0 {
				continue
			}

			rl.DrawText(
				fmt.Sprintf("%d. %dx %s", slot.Index+1, slot.Amount, slot.Item.Name),
				int32(screenPos.X),
				int32(screenPos.Y),
				18,
				rl.White,
			)
			screenPos.Y += 20
		}
	}
}

func (s *DebugStorageSystem) Finalize(e *engine.Engine) {}
