package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"factory-2d/game/recipe_registry"
	"github.com/mlange-42/ark/ecs"
)

type AssemblerSystem struct {
	assemblers *ecs.Filter1[game.Assembler]
	slots      *ecs.Filter1[game.StorageSlot]
}

func (s *AssemblerSystem) Name() string { return "AssemblerSystem" }

func (s *AssemblerSystem) Initialize(e *engine.Engine) {
	s.assemblers = ecs.NewFilter1[game.Assembler](&e.World).Register()
	s.slots = ecs.NewFilter1[game.StorageSlot](&e.World).Register()
}

func (s *AssemblerSystem) Update(e *engine.Engine) {
	q := s.assemblers.Query()
	for q.Next() {
		assembler := q.Get()

		// Tick the assembler.
		assembler.NextUpdate -= e.DeltaTime()
		if assembler.NextUpdate > 0 {
			continue
		}

		// Even if we don't produce anything, we'll still reset the timer
		// so we aren't smashing the recipe checks every frame.
		assembler.NextUpdate = assembler.Recipe.BaseProductionSeconds

		if assembler.Recipe.ID == recipe_registry.NoRecipe.ID {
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
			if slot.Index < uint32(len(assembler.Recipe.Ingredients)) {
				ingredient := assembler.Recipe.Ingredients[slot.Index]
				if slot.Amount < ingredient.Amount {
					// Don't have enough of this ingredient.
					canProduce = false
					break
				}

				continue
			}

			// Make sure the output isn't full.
			productIndex := min(len(assembler.Recipe.Products)-1, int(slot.Index)-len(assembler.Recipe.Ingredients))

			product := assembler.Recipe.Products[productIndex]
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

		ingredients := assembler.Recipe.Ingredients
		products := assembler.Recipe.Products

		// Consume the ingredients + Produce the products.
		slots = s.slots.Query(ecs.RelIdx(0, q.Entity()))
		for slots.Next() {
			slot := slots.Get()

			if slot.Index < uint32(len(ingredients)) {
				// Consume ingredient.
				slotStackFree := slot.Item.StackSize - slot.Amount
				amountToConsume := min(slotStackFree, ingredients[slot.Index].Amount)

				slot.Amount -= amountToConsume
				ingredients[slot.Index].Amount -= amountToConsume
			} else {
				// Product product.
				productIndex := min(len(products)-1, int(slot.Index)-len(ingredients))

				slotStackFree := slot.Item.StackSize - slot.Amount
				amountToProduce := min(slotStackFree, products[productIndex].Amount)

				slot.Amount += amountToProduce
				products[productIndex].Amount -= amountToProduce
			}
		}
	}
}

func (s *AssemblerSystem) Finalize(e *engine.Engine) {}
