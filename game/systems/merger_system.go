package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"github.com/mlange-42/ark/ecs"
)

type itemMoveOp struct {
	fromBelt ecs.Entity
	toBelt   ecs.Entity
}

type MergerSystem struct {
	mergers *ecs.Filter1[game.Merger]

	connections *ecs.Map[game.IOConnection]
	belts       *ecs.Map[game.Belt]
	items       *ecs.Map[game.BeltItem]

	itemMoveOps []itemMoveOp
}

func (s *MergerSystem) Name() string { return "MergerSystem" }

func (s *MergerSystem) Initialize(e *engine.Engine) {
	s.mergers = ecs.NewFilter1[game.Merger](&e.World).Register()

	s.connections = ecs.NewMap[game.IOConnection](&e.World)
	s.belts = ecs.NewMap[game.Belt](&e.World)
	s.items = ecs.NewMap[game.BeltItem](&e.World)

	s.itemMoveOps = make([]itemMoveOp, 0)
}

func (s *MergerSystem) Update(e *engine.Engine) {
	mergers := s.mergers.Query()
	for mergers.Next() {
		merger := mergers.Get()

		canOutput, outputBelt := s.checkOutput(merger)
		if !canOutput {
			continue
		}

		canGrab, state, inputBelt := s.tryGrabFromInput(merger)
		if !canGrab {
			continue
		}

		// Queue up moving the Item fromBelt the inputBelt to the outputBelt
		s.itemMoveOps = append(
			s.itemMoveOps,
			itemMoveOp{
				fromBelt: inputBelt,
				toBelt:   outputBelt,
			},
		)

		// If we're going to move the Item we can increment the State.
		merger.State = (state + 1) % uint32(len(merger.Inputs))
	}

	if moveItems(s.itemMoveOps, s.belts, s.items) {
		s.itemMoveOps = s.itemMoveOps[:0]
	}
}

func (s *MergerSystem) Finalize(e *engine.Engine) {}

func (s *MergerSystem) checkOutput(merger *game.Merger) (bool, ecs.Entity) {
	output := s.connections.Get(merger.Output)
	if output == nil {
		panic("Output is nil")
	}

	if output.Entity.IsZero() {
		// Can't move anything because the output isn't connected.
		return false, ecs.Entity{}
	}

	// Output *has* to be a Belt
	belt := s.belts.Get(output.Entity)
	if belt == nil {
		panic("Output is not a belt")
	}

	// If there is something on the Belt, we need to make sure we have enough room to push an Item onto it.
	if !belt.LastItem.IsZero() {
		item := s.items.Get(belt.LastItem)
		if item == nil {
			panic("Last item is nil")
		}

		if item.SpaceBehind < game.ItemWidth {
			// Not enough space to push a new Item onto the Belt.
			return false, ecs.Entity{}
		}
	}

	return true, output.Entity
}

func (s *MergerSystem) tryGrabFromInput(merger *game.Merger) (bool, uint32, ecs.Entity) {
	for i := range len(merger.Inputs) {
		n := (merger.State + uint32(i)) % uint32(len(merger.Inputs))

		io := s.connections.GetUnchecked(merger.Inputs[n])
		if io == nil {
			panic("Input is nil")
		}

		if io.Entity.IsZero() {
			// Nothing connected
			continue
		}

		belt := s.belts.Get(io.Entity)
		if belt == nil {
			panic("Input is nil")
		}

		if belt.FirstItem.IsZero() {
			// Nothing on the Belt.
			continue
		}

		item := s.items.Get(belt.FirstItem)
		if item == nil {
			panic("First item is nil")
		}

		if item.SpaceInFront > game.ItemWidth/2 {
			// Item is not close enough to the end of the Belt.
			continue
		}

		return true, n, io.Entity
	}

	return false, 0, ecs.Entity{}
}

func moveItems(
	ops []itemMoveOp,
	belts *ecs.Map[game.Belt],
	items *ecs.Map[game.BeltItem],
) bool {
	if len(ops) == 0 {
		return false
	}

	for _, op := range ops {
		fromBelt := belts.GetUnchecked(op.fromBelt)
		toBelt := belts.GetUnchecked(op.toBelt)

		itemEnt := fromBelt.FirstItem
		item := items.GetUnchecked(fromBelt.FirstItem)

		// If there is an Item behind this Item on fromBelt, update it.
		if !item.ItemBehind.IsZero() {
			itemBehind := items.GetUnchecked(item.ItemBehind)

			itemBehind.SpaceInFront += item.SpaceInFront // To account for if this Item jumps forward a little when we grab it.
			itemBehind.ItemInFront = ecs.Entity{}
		}

		// If there is an Item in front of this Item on toBelt, update it.
		if !toBelt.LastItem.IsZero() {
			itemInFront := items.GetUnchecked(toBelt.LastItem)

			itemInFront.ItemBehind = itemEnt

			item.SpaceInFront = itemInFront.SpaceBehind
			item.ItemInFront = toBelt.LastItem
		} else {
			// There is nothing in front of this Item on toBelt.
			item.SpaceInFront = 1
			item.ItemInFront = ecs.Entity{}

			toBelt.FirstItem = itemEnt
		}

		// Update the Belts.
		toBelt.LastItem = fromBelt.FirstItem
		fromBelt.FirstItem = item.ItemBehind

		// There will be no Item behind this one on the toBelt.
		item.ItemBehind = ecs.Entity{}
		item.SpaceBehind = 0
		item.Belt = op.toBelt

		// Change the Items relation to toBelt.
		items.SetRelation(itemEnt, op.toBelt)
	}

	return true
}
