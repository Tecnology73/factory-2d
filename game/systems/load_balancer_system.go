package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	"github.com/mlange-42/ark/ecs"
)

type LoadBalancerSystem struct {
	loadBalancers *ecs.Filter1[game.ModularLoadBalancer]
	ioConnections *ecs.Map[game.IOConnection]
	belts         *ecs.Map[game.Belt]
	items         *ecs.Map[game.BeltItem]
}

func (s *LoadBalancerSystem) Name() string { return "LoadBalancerSystem" }

func (s *LoadBalancerSystem) Initialize(e *engine.Engine) {
	s.loadBalancers = ecs.NewFilter1[game.ModularLoadBalancer](&e.World).Register()
	s.ioConnections = ecs.NewMap[game.IOConnection](&e.World)
	s.belts = ecs.NewMap[game.Belt](&e.World)
	s.items = ecs.NewMap[game.BeltItem](&e.World)
}

func (s *LoadBalancerSystem) Update(e *engine.Engine) {
	q := s.loadBalancers.Query()
	for q.Next() {
		loadBalancer := q.Get()
		if len(loadBalancer.Inputs) == 0 || len(loadBalancer.Outputs) == 0 {
			continue
		}

		for i := range len(loadBalancer.Inputs) {
			idx := (int(loadBalancer.OutputState) + i) % len(loadBalancer.Inputs)

			// Get the IOConnection
			input := s.ioConnections.GetUnchecked(loadBalancer.Inputs[idx])
			if input.Entity.IsZero() {
				// Nothing connected.
				continue
			}

			// Get the Belt attached.
			belt := s.belts.GetUnchecked(input.Entity)
			if belt.FirstItem.IsZero() {
				continue
			}

			// Get the first Item on the Belt.
			item := s.items.GetUnchecked(belt.FirstItem)
			if item.SpaceInFront > game.ItemWidth/2 {
				// Not near the end of the Belt.
				continue
			}

			// We've found an Item to consume. Try to find an output for it.
			canPush, outputIndex, outputBelt, outputBeltItem := s.tryFindOutputToPushTo(loadBalancer)
			if !canPush {
				continue
			}

			s.pushItemToOutput(
				belt, belt.FirstItem, item,
				outputBelt, outputBelt.LastItem, outputBeltItem,
			)

			// If we pushed the Item, update the next desired output for round-robin.
			loadBalancer.OutputState = uint32((outputIndex + 1) % len(loadBalancer.Outputs))
			loadBalancer.InputState = uint32((idx + 1) % len(loadBalancer.Inputs))
		}
	}
}

func (s *LoadBalancerSystem) Finalize(e *engine.Engine) {}

func (s *LoadBalancerSystem) tryFindOutputToPushTo(loadBalancer *game.ModularLoadBalancer) (
	bool,
	int,
	*game.Belt,
	*game.BeltItem,
) {
	for i := range len(loadBalancer.Outputs) {
		idx := (int(loadBalancer.OutputState) + i) & len(loadBalancer.Outputs)

		// Get the IOConnection
		output := s.ioConnections.GetUnchecked(loadBalancer.Outputs[idx])
		if output.Entity.IsZero() {
			// Nothing connected.
			continue
		}

		// Get the Belt attached.
		belt := s.belts.GetUnchecked(output.Entity)
		if belt.LastItem.IsZero() {
			continue
		}

		// Get the first Item on the Belt.
		lastItem := s.items.GetUnchecked(belt.LastItem)
		if lastItem.SpaceBehind < game.ItemWidth/2 {
			// Too close to the start of the Belt.
			continue
		}

		return true, idx, belt, lastItem
	}

	return false, -1, nil, nil
}

func (s *LoadBalancerSystem) pushItemToOutput(
	inputBelt *game.Belt,
	inputItemEnt ecs.Entity,
	inputItem *game.BeltItem,
	outputBelt *game.Belt,
	outputBeltItemEnt ecs.Entity,
	outputBeltItem *game.BeltItem,
) {
	inputBelt.FirstItem = inputItem.ItemBehind
	if !inputItem.ItemBehind.IsZero() {
		itemBehind := s.items.GetUnchecked(inputItem.ItemBehind)
		itemBehind.ItemInFront = ecs.Entity{}
	}

	inputItem.SpaceBehind = 0
	inputItem.SpaceInFront = outputBeltItem.SpaceBehind
	inputItem.ItemInFront = outputBeltItemEnt

	if !outputBeltItemEnt.IsZero() {
		outputBeltItem.ItemBehind = inputItemEnt
	}

	outputBelt.LastItem = inputItemEnt
}
