package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"github.com/mlange-42/ark/ecs"
)

type BeltItemMovementSystem struct {
	belts    *ecs.Filter1[game.Belt]
	items    *ecs.Map[game.BeltItem]
	beltsMap *ecs.Map[game.Belt]
}

func (s *BeltItemMovementSystem) Name() string { return "BeltItemMovementSystem" }

func (s *BeltItemMovementSystem) Initialize(e *engine.Engine) {
	s.belts = ecs.NewFilter1[game.Belt](&e.World).Register()
	s.items = ecs.NewMap[game.BeltItem](&e.World)
	s.beltsMap = ecs.NewMap[game.Belt](&e.World)
}

func (s *BeltItemMovementSystem) Update(e *engine.Engine) {
	q := s.belts.Query()
	for q.Next() {
		belt := q.Get()
		if belt.FirstItem.IsZero() {
			// No items on the belt.
			continue
		}

		moveUnits := belt.ItemsPerMin / 60 * e.DeltaTime() * game.UnitScale

		var amountMoved float32 = 0

		ent := belt.FirstItem
		for !ent.IsZero() && moveUnits > 0 {
			item := s.items.Get(ent)

			if item.SpaceInFront <= 0 {
				s.moveToNextBelt(belt, item, ent)
				ent = item.ItemBehind
				continue
			}

			ent = item.ItemBehind

			newFront := max(0, item.SpaceInFront-moveUnits)
			if !item.ItemInFront.IsZero() {
				// Ensure we don't move so far forward that we overlap the item in front.
				newFront = max(newFront, game.ItemWidth)
			} else {
				// If we're the first item on the belt, we don't want to go off the end of the belt.
				newFront = max(newFront, game.ItemWidth/2)
			}

			moveDiff := item.SpaceInFront - newFront

			item.SpaceInFront = newFront
			if !item.ItemInFront.IsZero() {
				if itemInFront := s.items.Get(item.ItemInFront); itemInFront != nil {
					itemInFront.SpaceBehind -= moveDiff
				}
			}

			moveUnits -= moveDiff
			amountMoved += moveDiff
		}

		if last := s.items.Get(belt.LastItem); last != nil {
			last.SpaceBehind += amountMoved
		}
	}
}

func (s *BeltItemMovementSystem) Finalize(e *engine.Engine) {}

func (s *BeltItemMovementSystem) moveToNextBelt(fromBelt *game.Belt, item *game.BeltItem, itemEnt ecs.Entity) {
	if fromBelt.NextBelt.IsZero() {
		return
	}

	if item.SpaceInFront > 0 {
		return
	}

	toBelt := s.beltsMap.Get(fromBelt.NextBelt)
	if toBelt == nil {
		panic("NextBelt not found")
	}

	var lastItem *game.BeltItem
	if !toBelt.LastItem.IsZero() {
		lastItem = s.items.Get(toBelt.LastItem)
		if lastItem == nil {
			panic("LastItem on NextBelt not found")
		}

		if lastItem.SpaceBehind < game.ItemWidth {
			// Not enough space to add a new Item onto the Belt.
			return
		}
	}

	if !item.ItemBehind.IsZero() {
		itemBehind := s.items.Get(item.ItemBehind)
		if itemBehind == nil {
			panic("ItemBehind not found")
		}

		itemBehind.ItemInFront = ecs.Entity{}
		itemBehind.SpaceInFront += item.SpaceInFront
	}

	fromBelt.FirstItem = item.ItemBehind

	item.SpaceBehind = 0.0
	item.ItemBehind = ecs.Entity{}
	item.Belt = fromBelt.NextBelt

	if lastItem != nil {
		item.SpaceInFront = lastItem.SpaceBehind

		item.ItemInFront = toBelt.LastItem
		lastItem.ItemBehind = itemEnt
	} else {
		item.SpaceInFront = toBelt.Length

		item.ItemInFront = ecs.Entity{}
		toBelt.FirstItem = itemEnt
	}

	toBelt.LastItem = itemEnt
}
