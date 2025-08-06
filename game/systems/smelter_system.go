package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"factory-2d/game/recipe_registry"
	"github.com/mlange-42/ark/ecs"
)

type SmelterSystem struct {
	smelters *ecs.Filter1[game.Smelter]
	slots    *ecs.Filter1[game.StorageSlot]
}

func (s *SmelterSystem) Name() string { return "Smelter System" }

func (s *SmelterSystem) Initialize(e *engine.Engine) {
	s.smelters = ecs.NewFilter1[game.Smelter](&e.World).Register()
	s.slots = ecs.NewFilter1[game.StorageSlot](&e.World).Register()
}

func (s *SmelterSystem) Update(e *engine.Engine) {
	q := s.smelters.Query()
	for q.Next() {
		smelter := q.Get()

		// Tick the smelter.
		smelter.NextUpdate -= e.DeltaTime()
		if smelter.NextUpdate > 0 {
			continue
		}

		// Even if we don't produce anything, we'll still reset the timer
		// so we aren't smashing the recipe checks every frame.
		smelter.NextUpdate = smelter.Recipe.BaseProductionSeconds

		if smelter.Recipe.ID == recipe_registry.NoRecipe.ID {
			continue
		}

		// Check if:
		//   1. All input inputs contain the required number of items, and;
		//   2. All output inputs can accept the products.

		canProduce := true
		slots := s.slots.Query(ecs.RelIdx(0, q.Entity()))
		for slots.Next() {
			slot := slots.Get()

			// This is an ingredient slot.
			if slot.Index < uint32(len(smelter.Recipe.Ingredients)) {
				ingredient := smelter.Recipe.Ingredients[slot.Index]
				if slot.Amount < ingredient.Amount {
					// Don't have enough of this ingredient.
					canProduce = false
					break
				}

				continue
			}

			// Make sure the output isn't full.
			productIndex := min(len(smelter.Recipe.Products)-1, int(slot.Index)-len(smelter.Recipe.Ingredients))

			product := smelter.Recipe.Products[productIndex]
			if slot.Amount+product.Amount > product.Item.StackSize {
				// Not enough space in the output.
				canProduce = false
				break
			}
		}

		if !canProduce {
			// If canProduce is false, it means we broke out of the loop early.
			// We need to make sure we clean up the query.
			slots.Close()
			continue
		}

		// Consume the ingredients + Produce the products.
		slots = s.slots.Query(ecs.RelIdx(0, q.Entity()))
		for slots.Next() {
			slot := slots.Get()

			if slot.Index < uint32(len(smelter.Recipe.Ingredients)) {
				// Consume ingredient.
				ingredient := smelter.Recipe.Ingredients[slot.Index]

				slot.Amount -= ingredient.Amount
			} else {
				// Product product.
				productIndex := min(len(smelter.Recipe.Products)-1, int(slot.Index)-len(smelter.Recipe.Ingredients))

				product := smelter.Recipe.Products[productIndex]

				slot.Amount += product.Amount
			}
		}
	}
}

func (s *SmelterSystem) Finalize(e *engine.Engine) {}
