package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"factory-2d/game/item_registry"
	"github.com/mlange-42/ark/ecs"
)

type StorageSystem struct {
	storages    *ecs.Filter1[game.Storage]
	slots       *ecs.Filter1[game.StorageSlot]
	connections *ecs.Filter1[game.IOConnection]

	slotsMap     *ecs.Map1[game.StorageSlot]
	beltsMap     *ecs.Map1[game.Belt]
	beltItemsMap *ecs.Map1[game.BeltItem]

	itemsToCreate  []game.BeltItem
	itemsToDestroy []ecs.Entity
}

func (s *StorageSystem) Name() string { return "StorageSystem" }

func (s *StorageSystem) Initialize(e *engine.Engine) {
	s.storages = ecs.NewFilter1[game.Storage](&e.World).Register()
	s.slots = ecs.NewFilter1[game.StorageSlot](&e.World).Register()
	s.connections = ecs.NewFilter1[game.IOConnection](&e.World).Register()

	s.slotsMap = ecs.NewMap1[game.StorageSlot](&e.World)
	s.beltsMap = ecs.NewMap1[game.Belt](&e.World)
	s.beltItemsMap = ecs.NewMap1[game.BeltItem](&e.World)

	s.itemsToCreate = make([]game.BeltItem, 0)
	s.itemsToDestroy = make([]ecs.Entity, 0)
}

func (s *StorageSystem) Update(e *engine.Engine) {
	storages := s.storages.Query()
	for storages.Next() {
		connections := s.connections.Query(ecs.RelIdx(0, storages.Entity()))
		for connections.Next() {
			io := connections.Get()

			if io.Entity.IsZero() {
				// Nothing is connected.
				continue
			}

			if io.Type == game.IOTypeInput {
				s.tryPullItem(storages.Entity(), io)
			} else if io.Type == game.IOTypeOutput {
				s.tryPushItem(storages.Entity(), io)
			}
		}
	}

	s.createItems()
	s.destroyItems(e)
}

func (s *StorageSystem) Finalize(e *engine.Engine) {}

// tryPullItem will try to pull an item from the entity that is connected.
func (s *StorageSystem) tryPullItem(storage ecs.Entity, io *game.IOConnection) {
	belt := s.beltsMap.Get(io.Entity)
	if belt == nil {
		panic("Entity was assigned but Belt was not found")
	}

	if belt.FirstItem.IsZero() {
		// No Item on the Belt.
		return
	}

	item := s.beltItemsMap.Get(belt.FirstItem)
	if item == nil {
		panic("FirstItem was assigned but Item was not found")
	}

	if item.SpaceInFront > game.ItemWidth/2 {
		// Item isn't close enough to the end of the Belt.
		return
	}

	// Find a Slot that will accept the Item.
	var targetSlot *game.StorageSlot
	if !io.StorageSlot.IsZero() {
		targetSlot = s.slotsMap.Get(io.StorageSlot)
		if targetSlot == nil {
			panic("StorageSlot was assigned but StorageSlot was not found")
		}
	} else {
		slots := s.slots.Query(ecs.RelIdx(0, storage))
		for slots.Next() {
			slot := slots.Get()
			if slot.IOType != game.IOTypeInput {
				continue
			}

			// We can stack on an existing Item.
			if slot.Item.ID == item.Item.ID && slot.Amount < slot.Item.StackSize {
				targetSlot = slot
				slots.Close()
				break
			}

			// This is an empty slot.
			// Not breaking the loop here in case we find a slot that we can stack with.
			if slot.Item.ID == "" && targetSlot == nil {
				targetSlot = slot
			}
		}
	}

	if targetSlot == nil {
		// We couldn't find a slot that's free.
		return
	}

	if targetSlot.RestrictItem && item.Item.ID != targetSlot.Item.ID {
		// We found a slot, but it is restricted to a specific Item that doesn't match what we're trying to pull.
		return
	}

	if targetSlot.Item.ID == "" {
		targetSlot.Item = item.Item
	}

	if targetSlot.Amount >= targetSlot.Item.StackSize {
		// Slot is full.
		return
	}

	targetSlot.Amount += 1

	// Queue up the entity to be destroyed.
	s.itemsToDestroy = append(s.itemsToDestroy, belt.FirstItem)
}

// tryPushItem will try to push an item to the entity that is connected.
func (s *StorageSystem) tryPushItem(storage ecs.Entity, io *game.IOConnection) {
	var pushFromSlot *game.StorageSlot
	if !io.StorageSlot.IsZero() {
		pushFromSlot = s.slotsMap.Get(io.StorageSlot)
		if pushFromSlot == nil {
			panic("StorageSlot was assigned but StorageSlot was not found")
		}
	} else {
		// Find a slot to take fromBelt
		slots := s.slots.Query(ecs.RelIdx(0, storage))
		for slots.Next() {
			slot := slots.Get()
			if slot.IOType != game.IOTypeOutput || slot.Item.ID == "" || slot.Amount == 0 {
				continue
			}

			pushFromSlot = slot
			slots.Close()
			break
		}
	}

	if pushFromSlot == nil {
		// We likely tried to find a slot with an Item but didn't find one (there's nothing in this Storage).
		return
	}

	if pushFromSlot.Amount == 0 {
		// Slot is empty.
		return
	}

	// The only thing that can be connected to a Storage is a Belt.
	belt := s.beltsMap.Get(io.Entity)
	if belt == nil {
		panic("Entity was assigned but Belt was not found")
	}

	// There is something on the Belt. Make sure there is enough room to push a new Item.
	var lastItem *game.BeltItem
	if !belt.LastItem.IsZero() {
		lastItem = s.beltItemsMap.Get(belt.LastItem)
		if lastItem == nil {
			panic("LastItem is not zero but Item was not found")
		}

		if lastItem.SpaceBehind < game.ItemWidth {
			// Not enough space to add a new Item onto the Belt.
			return
		}
	}

	// There's either:
	// a) nothing on the Belt, or;
	// b) there is enough space to push a new Item.

	pushFromSlot.Amount -= 1

	beltItem := game.BeltItem{
		SpaceBehind:  0,
		SpaceInFront: belt.Length,
		Item:         pushFromSlot.Item,
		Belt:         io.Entity,
		ItemInFront:  belt.LastItem,
	}
	if lastItem != nil {
		beltItem.SpaceInFront = lastItem.SpaceBehind
	}

	// The world is currently locked so we need to queue up the new Item entity creation.
	s.itemsToCreate = append(s.itemsToCreate, beltItem)

	// If the slot isn't locked to a single item (like with Buildings), we'll clear the Item.
	if pushFromSlot.Amount == 0 && !pushFromSlot.RestrictItem {
		pushFromSlot.Item = item_registry.NoItem
	}
}

func (s *StorageSystem) createItems() {
	if len(s.itemsToCreate) == 0 {
		return
	}

	for _, item := range s.itemsToCreate {
		var lastItem *game.BeltItem
		belt := s.beltsMap.Get(item.Belt)
		if belt == nil {
			panic("Belt was assigned but Belt was not found")
		}

		if !belt.LastItem.IsZero() {
			lastItem = s.beltItemsMap.Get(belt.LastItem)
			if lastItem == nil {
				panic("LastItem was assigned but BeltItem was not found")
			}

			item.SpaceInFront = lastItem.SpaceBehind
		}

		ent := s.beltItemsMap.NewEntity(&item, ecs.RelIdx(0, item.Belt))

		// If there's nothing on the belt, this Item is now the first Item.
		if belt.FirstItem.IsZero() {
			belt.FirstItem = ent
		}

		// If there is already an Item on the Belt, we need to have its ItemBehind reference this Item we just made.
		if lastItem != nil {
			lastItem.ItemBehind = ent
		}

		// This Item is not the last Item on the Belt.
		belt.LastItem = ent
	}

	s.itemsToCreate = s.itemsToCreate[:0]
}

func (s *StorageSystem) destroyItems(e *engine.Engine) {
	if len(s.itemsToDestroy) == 0 {
		return
	}

	for _, ent := range s.itemsToDestroy {
		item := s.beltItemsMap.GetUnchecked(ent)
		if item == nil {
			panic("Item was assigned but Item was not found")
		}

		belt := s.beltsMap.GetUnchecked(item.Belt)
		if belt == nil {
			panic("Belt was assigned but Belt was not found")
		}

		if !item.ItemBehind.IsZero() {
			itemBehind := s.beltItemsMap.GetUnchecked(item.ItemBehind)
			if itemBehind == nil {
				panic("ItemBehind was assigned but Item was not found")
			}

			itemBehind.SpaceInFront += item.SpaceInFront
			itemBehind.ItemInFront = ecs.Entity{}

			belt.FirstItem = item.ItemBehind
		} else {
			// There's nothing else on the Belt.
			belt.FirstItem = ecs.Entity{}
			belt.LastItem = ecs.Entity{}
		}

		e.World.RemoveEntity(ent)
	}

	s.itemsToDestroy = s.itemsToDestroy[:0]
}
