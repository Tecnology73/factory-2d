package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"github.com/mlange-42/ark/ecs"
)

type MinerSystem struct {
	miners *ecs.Filter2[game.ModularMiner, game.Storage]
	slots  *ecs.Filter1[game.StorageSlot]
}

func (s *MinerSystem) Name() string { return "MinerSystem" }

func (s *MinerSystem) Initialize(e *engine.Engine) {
	s.miners = ecs.NewFilter2[game.ModularMiner, game.Storage](&e.World).Register()
	s.slots = ecs.NewFilter1[game.StorageSlot](&e.World).Register()
}

func (s *MinerSystem) Update(e *engine.Engine) {
	miners := s.miners.Query()
	for miners.Next() {
		miner, _ := miners.Get()

		// Tick the miner.
		miner.NextUpdate -= e.DeltaTime()
		if miner.NextUpdate > 0 {
			continue
		}

		miner.NextUpdate = 60 / miner.ItemsPerMin

		// Get the output slot attached to the storage.
		slots := s.slots.Query(ecs.RelIdx(0, miners.Entity()))
		for slots.Next() {
			slot := slots.Get()
			if slot.Index != 0 {
				continue
			}

			if slot.Amount < miner.Produces.StackSize {
				slot.Amount += 1
			}

			slots.Close()
			break
		}
	}
}

func (s *MinerSystem) Finalize(e *engine.Engine) {}
