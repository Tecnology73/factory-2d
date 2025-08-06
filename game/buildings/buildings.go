package buildings

import (
	engine2 "factory-2d/engine"
	"factory-2d/engine/sprites"
	"factory-2d/game"
	"factory-2d/game/item_registry"
	"factory-2d/game/recipe_registry"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

func MakeResourceNode(engine *engine2.Engine, pos rl.Vector2, produces string) ecs.Entity {
	renderable := game.Renderable{
		Color: rl.White,
	}
	switch produces {
	case "iron_ore":
		renderable.Sprite, _ = sprites.Get("building.iron_ore_node")
	case "copper_ore":
		renderable.Sprite, _ = sprites.Get("building.copper_ore_node")
	}

	nodeMapper := ecs.NewMap3[game.Transform, game.Renderable, game.ResourceNode](&engine.World)
	ironNode := nodeMapper.NewEntity(
		&game.Transform{
			Position: pos,
			Scale:    rl.Vector2{10, 10},
		},
		&renderable,
		&game.ResourceNode{item_registry.Get(produces), false},
	)

	engine.Grid.AddNode(pos, ironNode)
	return ironNode
}

func MakePlaceholder(e *engine2.Engine, building string, position rl.Vector2, rotation float32) ecs.Entity {
	if building == "building.assembler" {
		building = "building.smelter"
	}
	sprite, ok := sprites.Get(building)
	if !ok {
		panic("could not find sprite for building: " + building)
	}

	tint := rl.White
	if building == "building.connection" {
		tint = rl.Green
	}

	return ecs.NewMap3[game.Transform, game.Renderable, game.Placeholder](&e.World).NewEntity(
		&game.Transform{
			Position: position,
			Rotation: rotation,
		},
		&game.Renderable{Sprite: sprite, Color: tint},
		&game.Placeholder{},
	)
}

func MakeMiner(
	e *engine2.Engine,
	itemsPerMin float32,
	node ecs.Entity,
	rotation float32,
	isPlaceholder bool,
) ecs.Entity {
	// Miner
	var miner ecs.Entity
	//var slot *game.StorageSlot
	if isPlaceholder {
		minerMapper := ecs.NewMap3[game.Transform, game.Renderable, game.Placeholder](&e.World)
		miner = minerMapper.NewEntity(
			&game.Transform{
				Position: rl.Vector2{},
				Scale:    rl.Vector2{10, 10},
				Rotation: rotation,
			},
			&game.Renderable{Color: rl.ColorAlpha(rl.Blue, .2)},
			&game.Placeholder{},
		)
	} else {
		nodeTransform, resourceNode := ecs.NewMap2[game.Transform, game.ResourceNode](&e.World).Get(node)
		if e.Grid.Has(nodeTransform.Position) {
			// Something is already built here.
			return ecs.Entity{}
		}

		minerMapper := ecs.NewMap5[game.Transform, game.Renderable, game.Miner, game.Storage, game.BuildingStorage](&e.World)
		miner = minerMapper.NewEntity(
			&game.Transform{
				Position: nodeTransform.Position,
				Scale:    rl.Vector2{10, 10},
				Rotation: rotation,
			},
			&game.Renderable{Color: rl.Blue},
			&game.Miner{
				Produces:    item_registry.Get(resourceNode.Produces.ID),
				ItemsPerMin: itemsPerMin,
				NextUpdate:  60.0 / itemsPerMin,
				Parent:      node,
			},
			&game.Storage{
				NumSlots: 1,
			},
			&game.BuildingStorage{},
		)

		// Add Miner to the Grid.
		//e.Grid.Add(*nodeTransform, miner)

		// Miner has 1 storage slot.
		MakeStorageSlot(&e.World, resourceNode.Produces.ID, true, 0, 0, miner, 0)
	}

	// Miner has 1 output connection.
	/*MakeIOConnection(
		&e.World,
		game.IOTypeOutput,
		0,
		slot,
		game.Transform{
			// Offset from center (origin) of Miner.
			Position: rl.Vector2{10, 0},
		},
		miner,
		ecs.Entity{},
		isPlaceholder,
	)*/

	return miner
}

func MakeStorage(e *engine2.Engine, pos rl.Vector2, rotation float32, numSlots uint32, isPlaceholder bool) ecs.Entity {
	transform := game.Transform{
		Position: pos,
		Scale:    rl.Vector2{10, 10},
		Rotation: rotation,
	}

	var storage ecs.Entity
	if isPlaceholder {
		storageMap := ecs.NewMap3[game.Transform, game.Renderable, game.Placeholder](&e.World)
		storage = storageMap.NewEntity(
			&transform,
			&game.Renderable{Color: rl.ColorAlpha(rl.Orange, .2)},
			&game.Placeholder{},
		)
	} else {
		if e.Grid.Has(transform.Position) {
			return ecs.Entity{}
		}

		storageMap := ecs.NewMap3[game.Transform, game.Renderable, game.Storage](&e.World)
		storage = storageMap.NewEntity(
			&transform,
			&game.Renderable{Color: rl.Orange},
			&game.Storage{
				NumSlots: numSlots,
			},
		)

		//e.Grid.Add(transform, storage)

		for i := range numSlots {
			MakeStorageSlot(&e.World, "", false, i, 0, storage, 0)
		}
	}

	// 1x Input
	MakeIOConnection(
		&e.World,
		game.IOTypeInput,
		0,
		nil,
		game.Transform{
			Position: rl.Vector2{-10, 0},
		},
		storage,
		ecs.Entity{},
		isPlaceholder,
	)

	// 1x Output
	MakeIOConnection(
		&e.World,
		game.IOTypeOutput,
		0,
		nil,
		game.Transform{
			Position: rl.Vector2{10, 0},
		},
		storage,
		ecs.Entity{},
		isPlaceholder,
	)

	return storage
}

func MakeStorageSlot(
	world *ecs.World,
	itemId string,
	restrictItem bool,
	index, initialAmount uint32,
	parent ecs.Entity,
	ioType game.IOType,
) (ecs.Entity, *game.StorageSlot) {
	storageSlot := &game.StorageSlot{
		Index:        index,
		RestrictItem: restrictItem,
		Amount:       initialAmount,
		Parent:       parent,
		IOType:       ioType,
	}
	if itemId != "" {
		storageSlot.Item = item_registry.Get(itemId)
	}

	slotMapper := ecs.NewMap1[game.StorageSlot](world)
	slot := slotMapper.NewEntity(storageSlot, ecs.Rel[game.StorageSlot](parent))

	return slot, storageSlot
}

func MakeIOConnection(
	world *ecs.World,
	ioType game.IOType,
	index int32,
	slot *game.StorageSlot,
	offset game.Transform,
	parent ecs.Entity,
	entity ecs.Entity,
	isPlaceholder bool,
) ecs.Entity {
	io := game.IOConnection{
		Type:   ioType,
		Index:  index,
		Parent: parent,
		Entity: entity,
	}

	if slot != nil {
		slots := ecs.NewFilter1[game.StorageSlot](world).Query(ecs.RelIdx(0, parent))
		for slots.Next() {
			s := slots.Get()
			if s.Index == slot.Index {
				io.StorageSlot = slots.Entity()
				slots.Close()
				break
			}
		}

		if io.StorageSlot.IsZero() {
			panic("could not find slot with provided index")
		}
	}

	if isPlaceholder {
		mapper := ecs.NewMap3[game.Transform, game.IOConnection, game.Placeholder](world)
		return mapper.NewEntity(&offset, &io, &game.Placeholder{}, ecs.RelIdx(1, parent))
	}

	mapper := ecs.NewMap2[game.Transform, game.IOConnection](world)
	return mapper.NewEntity(&offset, &io, ecs.RelIdx(1, parent))
}

func MakeSmelter(e *engine2.Engine, pos rl.Vector2, rotation float32, itemId string, isPlaceholder bool) ecs.Entity {
	recipe := recipe_registry.Get(itemId)

	transform := game.Transform{
		Position: pos,
		Scale:    rl.Vector2{10, 10},
		Rotation: rotation,
	}

	var smelter ecs.Entity
	slots := make([]*game.StorageSlot, 2)
	if isPlaceholder {
		smelterMapper := ecs.NewMap3[game.Transform, game.Renderable, game.Placeholder](&e.World)
		smelter = smelterMapper.NewEntity(
			&transform,
			&game.Renderable{Color: rl.ColorAlpha(rl.Red, .2)},
			&game.Placeholder{},
		)
	} else {
		if e.Grid.Has(transform.Position) {
			return ecs.Entity{}
		}

		smelterMapper := ecs.NewMap5[game.Transform, game.Renderable, game.Smelter, game.Storage, game.BuildingStorage](&e.World)
		smelter = smelterMapper.NewEntity(
			&transform,
			&game.Renderable{Color: rl.Red},
			&game.Smelter{
				Recipe:     recipe,
				NextUpdate: recipe.BaseProductionSeconds,
			},
			&game.Storage{
				NumSlots: 2,
			},
			&game.BuildingStorage{},
		)

		//e.Grid.Add(transform, smelter)

		// Input slot
		_, slots[0] = MakeStorageSlot(&e.World, recipe.Ingredients[0].Item.ID, true, 0, 0, smelter, 0)

		// Output slot
		_, slots[1] = MakeStorageSlot(&e.World, recipe.Products[0].Item.ID, true, 1, 0, smelter, 0)
	}

	// Make the input slot.
	MakeIOConnection(
		&e.World,
		game.IOTypeInput,
		0,
		slots[0],
		game.Transform{
			Position: rl.Vector2{-10, 0},
		},
		smelter,
		ecs.Entity{},
		isPlaceholder,
	)

	// Make the output slot.
	MakeIOConnection(
		&e.World,
		game.IOTypeOutput,
		1,
		slots[0],
		game.Transform{
			Position: rl.Vector2{10, 0},
		},
		smelter,
		ecs.Entity{},
		isPlaceholder,
	)

	return smelter
}

func MakeBelt(
	world *ecs.World,
	from, to ecs.Entity,
	itemsPerMin float32,
) ecs.Entity {
	transformFilter := ecs.NewMap[game.Transform](world)
	start, end := transformFilter.Get(from), transformFilter.Get(to)

	return MakeBelt_(world, start.Position, end.Position, itemsPerMin, false)
}

func MakeBelt_(world *ecs.World, start, end rl.Vector2, itemsPerMin float32, isPlaceholder bool) ecs.Entity {
	if isPlaceholder {
		beltMap := ecs.NewMap3[game.Transform, game.Belt, game.Placeholder](world)
		return beltMap.NewEntity(
			&game.Transform{
				Position: start,
				Scale:    rl.Vector2{1, 1},
			},
			&game.Belt{
				Start:       start,
				End:         end,
				Length:      rl.Vector2Distance(start, end),
				ItemsPerMin: itemsPerMin,
			},
			&game.Placeholder{},
		)
	}

	beltMap := ecs.NewMap2[game.Transform, game.Belt](world)
	return beltMap.NewEntity(
		&game.Transform{
			Position: start,
			Scale:    rl.Vector2{1, 1},
		},
		&game.Belt{
			Start:       start,
			End:         end,
			Length:      rl.Vector2Distance(start, end),
			ItemsPerMin: itemsPerMin,
		},
	)
}

func ConnectBelt(
	world *ecs.World,
	beltEnt ecs.Entity,
	connectTo ecs.Entity,
	connectionIndex int32,
	ioType game.IOType,
) bool {
	connections := ecs.NewFilter1[game.IOConnection](world).Query(ecs.RelIdx(0, connectTo))
	for connections.Next() {
		connection := connections.Get()
		if connection.Index != connectionIndex {
			continue
		}

		if connection.Type != ioType {
			panic("found connection but has incorrect IOType")
		}

		if !connection.Entity.IsZero() {
			panic("connection already has something connected to it")
		}

		// Update the data on the Belt.
		belt := ecs.NewMap1[game.Belt](world).GetUnchecked(beltEnt)
		if belt == nil {
			panic("could not find belt entity to connect to")
		}

		connectionPos := calculateConnectionWorldPosition(world, connections.Entity())

		if ioType == game.IOTypeInput {
			belt.End = connectionPos
		} else if ioType == game.IOTypeOutput {
			belt.Start = connectionPos
		}

		belt.Length = rl.Vector2Distance(belt.Start, belt.End)

		// Register the connection.
		connection.Entity = beltEnt
		connections.Close()
		return true
	}

	return false
}

func JoinBelts(
	world *ecs.World,
	fromBeltEnt, toBeltEnt ecs.Entity,
) {
	belts := ecs.NewMap1[game.Belt](world)

	fromBelt := belts.Get(fromBeltEnt)
	toBelt := belts.Get(toBeltEnt)

	fromBelt.NextBelt = toBeltEnt
	toBelt.PrevBelt = fromBeltEnt
}

func MakeMerger(world *ecs.World, pos rl.Vector2, rotation float32, isPlaceholder bool) ecs.Entity {
	mergerMap := ecs.NewMap3[game.Transform, game.Renderable, game.Merger](world)
	ent := mergerMap.NewEntity(
		&game.Transform{
			Position: pos,
			Scale:    rl.Vector2{10, 10},
			Rotation: rotation,
		},
		&game.Renderable{Color: rl.Blue},
		&game.Merger{
			Forward: rl.Vector2{Y: 1},
		},
	)

	// 1x Output
	output := MakeIOConnection(
		world,
		game.IOTypeOutput,
		0,
		nil,
		game.Transform{Position: rl.Vector2{5, 0}},
		ent,
		ecs.Entity{},
		isPlaceholder,
	)

	// 3x Input
	inputs := []ecs.Entity{
		MakeIOConnection(
			world,
			game.IOTypeInput,
			1,
			nil,
			game.Transform{Position: rl.Vector2{0, 5}},
			ent,
			ecs.Entity{},
			isPlaceholder,
		),
		MakeIOConnection(
			world,
			game.IOTypeInput,
			2,
			nil,
			game.Transform{Position: rl.Vector2{-5, 0}},
			ent,
			ecs.Entity{},
			isPlaceholder,
		),
		MakeIOConnection(
			world,
			game.IOTypeInput,
			3,
			nil,
			game.Transform{Position: rl.Vector2{0, -5}},
			ent,
			ecs.Entity{},
			isPlaceholder,
		),
	}

	_, _, merger := mergerMap.Get(ent)
	merger.Output = output
	merger.Inputs = inputs

	return ent
}

func MakeSplitter(world *ecs.World, pos rl.Vector2) ecs.Entity {
	splitterMap := ecs.NewMap3[game.Transform, game.Renderable, game.Splitter](world)
	ent := splitterMap.NewEntity(
		&game.Transform{
			Position: pos,
			Scale:    rl.Vector2{1, 1},
			//Fwd:      rl.Vector3{Z: 1},
		},
		&game.Renderable{Color: rl.Blue},
		&game.Splitter{
			Forward: rl.Vector2{Y: 1},
		},
	)

	// 1x Input
	/*input := MakeIOConnection(world, game.IOTypeInput, 0, -1, ent, ecs.Entity{})

	// 3x Output
	outputs := []ecs.Entity{
		MakeIOConnection(world, game.IOTypeOutput, 1, -1, ent, ecs.Entity{}),
		MakeIOConnection(world, game.IOTypeOutput, 2, -1, ent, ecs.Entity{}),
		MakeIOConnection(world, game.IOTypeOutput, 3, -1, ent, ecs.Entity{}),
	}

	_, _, splitter := splitterMap.Get(ent)
	splitter.Input = input
	splitter.Outputs = outputs*/

	return ent
}

func calculateConnectionWorldPosition(world *ecs.World, connectionEnt ecs.Entity) rl.Vector2 {
	transform, connection := ecs.NewMap2[game.Transform, game.IOConnection](world).GetUnchecked(connectionEnt)
	if transform == nil || connection == nil {
		panic("could not find transform or connection for entity")
	}

	parentTransform := ecs.NewMap1[game.Transform](world).GetUnchecked(connection.Parent)
	if parentTransform == nil {
		panic("could not find parent transform for IOConnection")
	}

	return game.RotatePointAround(
		rl.Vector2Add(parentTransform.Position, transform.Position),
		parentTransform.Position,
		parentTransform.Rotation,
	)
}
