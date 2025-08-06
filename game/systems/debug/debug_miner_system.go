package debug

import (
	"fmt"

	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugMinerSystem struct {
	miners *ecs.Filter2[game.Transform, game.ModularMiner]
}

func (s *DebugMinerSystem) Name() string { return "DebugMinerSystem" }

func (s *DebugMinerSystem) Initialize(e *engine.Engine) {
	s.miners = ecs.NewFilter2[game.Transform, game.ModularMiner](&e.World).Register()
}

func (s *DebugMinerSystem) Update(e *engine.Engine) {
	q := s.miners.Query()
	for q.Next() {
		transform, miner := q.Get()

		screenPos := rl.GetWorldToScreen2D(transform.Position, e.Camera)

		itemsPerSec := 60 / miner.ItemsPerMin
		p := min(100, max(0, int32((itemsPerSec-miner.NextUpdate)*100/itemsPerSec)))

		rl.DrawText(
			fmt.Sprintf("Miner\nRecipe: %v\nProgress: %d%%", miner.Produces.Name, p),
			int32(screenPos.X),
			int32(screenPos.Y-50),
			12,
			rl.White,
		)
	}
}

func (s *DebugMinerSystem) Finalize(e *engine.Engine) {}
