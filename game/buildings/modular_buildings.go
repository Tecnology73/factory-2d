package buildings

import (
	"fmt"

	engine2 "factory-2d/engine"
	"factory-2d/engine/sprites"
	"factory-2d/game"
	"factory-2d/game/recipe_registry"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

func MakeModularMiner(e *engine2.Engine, pos rl.Vector2, itemsPerMin float32) (ecs.Entity, ecs.Entity) {
	sprite, ok := sprites.Get("building.miner")
	if !ok {
		panic("could not find miner sprite")
	}

	var minerEnt ecs.Entity
	// Check if we're attaching to an existing Miner.
	if neighbourPos, dir := e.Grid.HasNeighbour(pos); dir != engine2.DirectionNone {
		ent, ok := e.Grid.Get(neighbourPos)
		if !ok {
			panic("could not find neighbour entity for modular miner")
		}

		minerEnt = ent.Building
		transform, miner, storage := ecs.NewMap3[game.Transform, game.ModularMiner, game.Storage](&e.World).GetUnchecked(ent.Building)

		relDir := rl.Vector2Normalize(rl.Vector2Subtract(pos, transform.Position))

		transform.Position.X += 5 * relDir.X
		transform.Position.Y += 5 * relDir.Y

		// Increase our items per min.
		miner.ItemsPerMin += miner.BaseItemsPerMin
		// Don't reset NextUpdate. We'll just let it sort itself out the next time it produces an item.

		// Add another storage slot
		MakeStorageSlot(&e.World, miner.Produces.ID, true, storage.NumSlots, 0, ent.Building, 0)
		storage.NumSlots += 1
	} else {
		// The first Miner *must* be placed on a node.
		nodeEnt, ok := e.Grid.GetNode(pos)
		if !ok {
			return ecs.Entity{}, ecs.Entity{}
		}

		resourceNode, renderable := ecs.NewMap2[game.ResourceNode, game.Renderable](&e.World).GetUnchecked(nodeEnt)
		if resourceNode == nil {
			panic("could not find ResourceNode")
		}

		renderable.Hidden = true

		// Make a new Miner.
		minerEnt = ecs.NewMap3[game.Transform, game.ModularMiner, game.Storage](&e.World).NewEntity(
			&game.Transform{
				// This is the center of the visual buildings. Useful for debugging.
				Position: pos,
			},
			&game.ModularMiner{
				Produces:        resourceNode.Produces,
				BaseItemsPerMin: itemsPerMin,
				ItemsPerMin:     itemsPerMin,
				NextUpdate:      60 / itemsPerMin,
				ResourceNode:    nodeEnt,
			},
			&game.Storage{
				NumSlots: 1,
			},
		)

		// Output slot
		MakeStorageSlot(&e.World, resourceNode.Produces.ID, true, 0, 0, minerEnt, game.IOTypeOutput)
	}

	// Visual
	building := ecs.NewMap3[game.Transform, game.Renderable, game.Building](&e.World).NewEntity(
		&game.Transform{
			Position: pos,
		},
		&game.Renderable{
			Sprite: sprite,
			Color:  rl.White,
		},
		&game.Building{Owner: minerEnt},
		ecs.RelIdx(2, minerEnt),
	)

	// Register the building with the grid.
	e.Grid.Add(pos, minerEnt, building)
	removeNeighbourConnections(e, pos)

	return minerEnt, building
}

func MakeModularSmelter(e *engine2.Engine, pos rl.Vector2, recipe recipe_registry.Recipe) (ecs.Entity, ecs.Entity) {
	sprite, ok := sprites.Get("building.smelter")
	if !ok {
		panic("could not find smelter sprite")
	}

	var smelterEnt ecs.Entity
	// Check if we're attaching to an existing Miner.
	if neighbourPos, dir := e.Grid.HasNeighbour(pos); dir != engine2.DirectionNone {
		ent, ok := e.Grid.Get(neighbourPos)
		if !ok {
			panic("could not find neighbour entity for smelter")
		}

		transform, smelter, storage := ecs.NewMap3[game.Transform, game.Smelter, game.Storage](&e.World).GetUnchecked(ent.Building)

		if smelter.Recipe.ID == recipe.ID {
			smelterEnt = ent.Building

			// Update the center position of the Smelter
			relDir := rl.Vector2Normalize(rl.Vector2Subtract(pos, transform.Position))

			transform.Position.X += 5 * relDir.X
			transform.Position.Y += 5 * relDir.Y

			// Increase our items per min.
			//smelter.ProductionSpeed += smelter.Recipe.BaseProductionSeconds / smelter.NumConnectedBuildings
			// Don't reset NextUpdate. We'll just let it sort itself out the next time it produces an item.

			// Add another storage slot
			nIngredients := len(smelter.Recipe.Ingredients) - 1
			ingredientIndex := min(nIngredients, int(storage.NumSlots)/2)

			nProducts := len(smelter.Recipe.Products) - 1
			productIndex := min(nProducts, int(storage.NumSlots)/2)

			MakeStorageSlot(
				&e.World,
				smelter.Recipe.Ingredients[ingredientIndex].Item.ID,
				true,
				storage.NumSlots,
				0,
				ent.Building,
				game.IOTypeInput,
			) // Input
			MakeStorageSlot(
				&e.World,
				smelter.Recipe.Products[productIndex].Item.ID,
				true,
				storage.NumSlots+1,
				0,
				ent.Building,
				game.IOTypeOutput,
			) // Output

			storage.NumSlots += 2
		}
	}

	if smelterEnt.IsZero() {
		// Make a new Smelter.
		smelterEnt = ecs.NewMap3[game.Transform, game.Smelter, game.Storage](&e.World).NewEntity(
			&game.Transform{
				// This is the center of the visual buildings. Useful for debugging.
				Position: pos,
			},
			&game.Smelter{
				//Recipe:          recipe_registry.NoRecipe,
				Recipe:          recipe,
				ProductionSpeed: 0,
				NextUpdate:      0,
			},
			&game.Storage{
				NumSlots: 2,
			},
		)

		//
		MakeStorageSlot(&e.World, recipe.Ingredients[0].Item.ID, true, 0, 0, smelterEnt, game.IOTypeInput) // Input
		MakeStorageSlot(&e.World, recipe.Products[0].Item.ID, true, 1, 0, smelterEnt, game.IOTypeOutput)   // Output
	}

	// Visual
	building := ecs.NewMap3[game.Transform, game.Renderable, game.Building](&e.World).NewEntity(
		&game.Transform{Position: pos},
		&game.Renderable{Sprite: sprite, Color: rl.White},
		&game.Building{Owner: smelterEnt},
		ecs.RelIdx(2, smelterEnt),
	)

	e.Grid.Add(pos, smelterEnt, building)
	removeNeighbourConnections(e, pos)

	return smelterEnt, building
}

func MakeModularAssembler(e *engine2.Engine, pos rl.Vector2, recipe recipe_registry.Recipe) (ecs.Entity, ecs.Entity) {
	sprite, ok := sprites.Get("building.smelter")
	if !ok {
		panic("could not find assembler sprite")
	}

	nCurrentStorageSlots := uint32(0)
	nStorageSlots := uint32(len(recipe.Ingredients) + len(recipe.Products))

	var building ecs.Entity
	if neighbourPos, dir := e.Grid.HasNeighbour(pos); dir != engine2.DirectionNone {
		ent, ok := e.Grid.Get(neighbourPos)
		if !ok {
			panic("could not find neighbour entity for assembler")
		}

		transform, assembler, storage := ecs.NewMap3[game.Transform, game.Assembler, game.Storage](&e.World).GetUnchecked(ent.Building)

		if assembler.Recipe.ID == recipe.ID {
			building = ent.Building

			nCurrentStorageSlots = storage.NumSlots
			storage.NumSlots += nStorageSlots

			relDir := rl.Vector2Normalize(rl.Vector2Subtract(pos, transform.Position))
			transform.Position.X += 5 * relDir.X
			transform.Position.Y += 5 * relDir.Y
		}
	}

	if building.IsZero() {
		building = ecs.NewMap3[game.Transform, game.Assembler, game.Storage](&e.World).NewEntity(
			&game.Transform{
				Position: pos,
			},
			&game.Assembler{
				Recipe:          recipe_registry.Get("reinforced_iron_plate"),
				ProductionSpeed: 0,
				NextUpdate:      0,
			},
			&game.Storage{NumSlots: nStorageSlots},
		)
	}

	// Add input slots
	for i, ingredient := range recipe.Ingredients {
		MakeStorageSlot(
			&e.World,
			ingredient.Item.ID,
			true,
			nCurrentStorageSlots+uint32(i),
			0,
			building,
			game.IOTypeInput,
		)
	}

	// Add output slots
	for i, product := range recipe.Products {
		MakeStorageSlot(
			&e.World,
			product.Item.ID,
			true,
			nCurrentStorageSlots+uint32(len(recipe.Ingredients))+uint32(i),
			0,
			building,
			game.IOTypeOutput,
		)
	}

	visual := ecs.NewMap3[game.Transform, game.Renderable, game.Building](&e.World).NewEntity(
		&game.Transform{Position: pos},
		&game.Renderable{
			Sprite: sprite,
			Color:  rl.White,
		},
		&game.Building{Owner: building},
		ecs.RelIdx(2, building),
	)

	e.Grid.Add(pos, building, visual)

	return building, visual
}

func MakeModularStorage(e *engine2.Engine, pos rl.Vector2, numSlots uint32) (ecs.Entity, ecs.Entity) {
	sprite, ok := sprites.Get("building.storage")
	if !ok {
		panic("could not find assembler sprite")
	}

	nCurrentStorageSlots := uint32(0)

	var building ecs.Entity
	if neighbourPos, dir := e.Grid.HasNeighbour(pos); dir != engine2.DirectionNone {
		ent, ok := e.Grid.Get(neighbourPos)
		if !ok {
			panic("could not find neighbour entity for storage")
		}

		transform, storage := ecs.NewMap2[game.Transform, game.Storage](&e.World).GetUnchecked(ent.Building)

		building = ent.Building

		nCurrentStorageSlots = storage.NumSlots
		storage.NumSlots += numSlots

		relDir := rl.Vector2Normalize(rl.Vector2Subtract(pos, transform.Position))
		transform.Position.X += 5 * relDir.X
		transform.Position.Y += 5 * relDir.Y
	}

	if building.IsZero() {
		building = ecs.NewMap2[game.Transform, game.Storage](&e.World).NewEntity(
			&game.Transform{Position: pos},
			&game.Storage{NumSlots: numSlots},
		)
	}

	for i := range numSlots {
		MakeStorageSlot(
			&e.World,
			"",
			false,
			nCurrentStorageSlots+i,
			0,
			building,
			game.IOTypeInput,
		)
	}

	visual := ecs.NewMap3[game.Transform, game.Renderable, game.Building](&e.World).NewEntity(
		&game.Transform{Position: pos},
		&game.Renderable{
			Sprite: sprite,
			Color:  rl.White,
		},
		&game.Building{Owner: building},
		ecs.RelIdx(2, building),
	)

	e.Grid.Add(pos, building, visual)

	return building, visual
}

func MakeModularIOConnection(
	e *engine2.Engine,
	attachToVisual ecs.Entity,
	rotation float32,
	ioType game.IOType,
) ecs.Entity {
	transform, building := ecs.NewMap2[game.Transform, game.Building](&e.World).GetUnchecked(attachToVisual)
	if transform == nil || building == nil {
		panic("attachToVisual does not have a Transform or Building component!")
	}

	dir := game.WorldRotationToDirection(rotation)

	// Make sure there isn't another building blocking the connection.
	if _, ok := e.Grid.HasNeighbourAt(transform.Position, dir); ok {
		fmt.Println("There is a neighbouring building blocking the connection!")
		return ecs.Entity{}
	}

	// Make sure there isn't already a connection.
	if e.Grid.HasConnection(transform.Position, dir) {
		fmt.Println("Connection already exists at this position!")
		return ecs.Entity{}
	}

	// Make the connection.
	sprite, ok := sprites.Get("building.connection")
	if !ok {
		panic("could not find connection sprite")
	}

	tint := rl.Green
	if ioType == game.IOTypeOutput {
		tint = rl.Orange
	}

	connection := ecs.NewMap3[game.Transform, game.Renderable, game.IOConnection](&e.World).NewEntity(
		&game.Transform{
			Position: transform.Position,
			Rotation: rotation,
		},
		&game.Renderable{
			Sprite: sprite,
			Color:  tint,
		},
		&game.IOConnection{
			Type:   ioType,
			Parent: attachToVisual,
		},
		// We parent this to the Visual that way, if the Visual is destroyed, we can destroy this connection.
		ecs.RelIdx(2, building.Owner),
	)

	// Register the connection to the Grid.
	e.Grid.AddConnection(transform.Position, dir, connection)

	return connection
}

func MakeModularBelt(e *engine2.Engine, pos rl.Vector2, rotation float32, itemsPerMin float32) ecs.Entity {
	sprite, ok := sprites.Get("building.belt")
	if !ok {
		panic("could not find belt sprite")
	}

	center := rl.Vector2Add(pos, rl.Vector2{5, 5})

	var beltEnt ecs.Entity
	// Check if we're attaching to an existing Belt.
	if ent, transform, belt := findNeighbouringBelt(e, center, rotation); belt != nil {
		beltEnt = ent

		relDir := rl.Vector2Normalize(rl.Vector2Subtract(center, transform.Position))
		point := rl.Vector2Add(center, rl.Vector2Scale(relDir, 5))

		transform.Position.X += 5 * relDir.X
		transform.Position.Y += 5 * relDir.Y

		switch rotation {
		case game.WorldRotationRight:
			if center.X > transform.Position.X {
				belt.End = point
			} else {
				belt.Start = point
			}

		case game.WorldRotationDown:
			if center.Y > transform.Position.Y {
				belt.End = point
			} else {
				belt.Start = point
			}

		case game.WorldRotationLeft:
			if center.X < transform.Position.X {
				belt.End = point
			} else {
				belt.Start = point
			}

		case game.WorldRotationUp:
			if center.Y < transform.Position.Y {
				belt.End = point
			} else {
				belt.Start = point
			}
		}

		//oldBeltLength := belt.Length
		belt.Length = rl.Vector2Distance(belt.Start, belt.End)

		// We need to adjust the SpaceInFront for the first Item so it doesn't jump forward.
		updateBeltItemOffsets(e, belt)
	}

	if beltEnt.IsZero() {
		dir := game.WorldRotationToDirection(rotation)
		fwd := game.DirectionToVector(dir)

		start := rl.Vector2Add(center, rl.Vector2Scale(fwd, -5))
		end := rl.Vector2Add(center, rl.Vector2Scale(fwd, 5))

		// Make a new Miner.
		beltEnt = ecs.NewMap2[game.Transform, game.Belt](&e.World).NewEntity(
			&game.Transform{
				// This is the center of the belt. Useful for debugging.
				Position: center,
				Rotation: rotation,
			},
			&game.Belt{
				Start:       start,
				End:         end,
				Length:      rl.Vector2Distance(start, end),
				ItemsPerMin: itemsPerMin,
			},
		)
	}

	beltVisual := ecs.NewMap2[game.Transform, game.Renderable](&e.World).NewEntity(
		&game.Transform{
			Position: pos,
			Rotation: rotation,
		},
		&game.Renderable{
			Sprite: sprite,
			Color:  rl.White,
		},
	)

	e.Grid.Add(pos, beltEnt, beltVisual)
	tryConnectBeltToBuilding(e, beltEnt, pos, rotation)

	return beltEnt
}

func MakeModularLoadBalancer(e *engine2.Engine, pos rl.Vector2, rotation float32) (ecs.Entity, ecs.Entity) {
	sprite, ok := sprites.Get("building.load_balancer")
	if !ok {
		panic("could not find load balancer sprite")
	}

	center := rl.Vector2Add(pos, rl.Vector2{5, 5})

	var building ecs.Entity
	if neighbourPos, dir := e.Grid.HasNeighbour(pos); dir != engine2.DirectionNone {
		neighbour, ok := e.Grid.Get(neighbourPos)
		if !ok {
			panic("could not find neighbour entity for load balancer")
		}

		transform, lb := ecs.NewMap2[game.Transform, game.ModularLoadBalancer](&e.World).GetUnchecked(neighbour.Building)
		if transform == nil || lb == nil {
			panic("neighbour entity does not have a Transform or ModularLoadBalancer component!")
		}

		building = neighbour.Building
		relDir := rl.Vector2Normalize(rl.Vector2Subtract(center, transform.Position))

		transform.Position.X += 5 * relDir.X
		transform.Position.Y += 5 * relDir.Y
	}

	if building.IsZero() {
		building = ecs.NewMap2[game.Transform, game.ModularLoadBalancer](&e.World).NewEntity(
			&game.Transform{Position: center},
			&game.ModularLoadBalancer{
				Inputs:  make([]ecs.Entity, 0),
				Outputs: make([]ecs.Entity, 0),
			},
		)
	}

	visual := ecs.NewMap3[game.Transform, game.Renderable, game.Building](&e.World).NewEntity(
		&game.Transform{
			Position: pos,
			Rotation: rotation,
		},
		&game.Renderable{
			Sprite: sprite,
			Color:  rl.White,
		},
		&game.Building{Owner: building},
		ecs.RelIdx(2, building),
	)

	e.Grid.Add(pos, building, visual)

	return building, visual
}

func removeNeighbourConnections(e *engine2.Engine, pos rl.Vector2) {
	for i := range 4 {
		// We need the connection that's on the opposite face then we're on.
		// Right 0 becomes Left 2
		// Down 1 becomes Up 3
		// Left 2 becomes Right 0
		// Up 3 becomes Down 1
		connectionIdx := (i + 2) % 4

		// Get the connection.
		connection, ok := e.Grid.GetConnection(pos, engine2.Direction(connectionIdx))
		if !ok {
			continue
		}

		// Destroy the connection.
		e.World.RemoveEntity(connection)
		// Remove the connection from the Grid.
		e.Grid.DelConnection(pos, engine2.Direction(connectionIdx))
	}
}

func findNeighbouringBelt(e *engine2.Engine, pos rl.Vector2, rotation float32) (
	ecs.Entity,
	*game.Transform,
	*game.Belt,
) {
	belts := ecs.NewMap2[game.Transform, game.Belt](&e.World)
	neighbourDir := game.WorldRotationToDirection(rotation)

	isValid := func(transform *game.Transform) bool {
		if transform.Rotation != rotation {
			return false
		}

		switch rotation {
		case game.WorldRotationRight:
			fallthrough
		case game.WorldRotationLeft:
			return pos.Y == transform.Position.Y

		case game.WorldRotationDown:
			fallthrough
		case game.WorldRotationUp:
			return pos.X == transform.Position.X
		}

		return false
	}

	if ent, ok := e.Grid.GetNeighbour(pos, neighbourDir); ok {
		transform, belt := belts.GetUnchecked(ent.Building)
		if transform != nil && belt != nil && isValid(transform) {
			return ent.Building, transform, belt
		}
	}

	if ent, ok := e.Grid.GetNeighbour(pos, game.InverseDirection(neighbourDir)); ok {
		transform, belt := belts.GetUnchecked(ent.Building)
		if transform != nil && belt != nil && isValid(transform) {
			return ent.Building, transform, belt
		}
	}

	return ecs.Entity{}, nil, nil
}

func tryConnectBeltToBuilding(e *engine2.Engine, beltEnt ecs.Entity, pos rl.Vector2, rotation float32) {
	connections := ecs.NewMap[game.IOConnection](&e.World)

	fwd := game.WorldRotationToDirection(rotation)
	back := (fwd + 2) % 4
	if back == 0 {
		back = engine2.DirectionUp
	}

	// Try to connect to the IOConnection in front of the Belt.
	if ent, ok := e.Grid.GetNeighbourConnection(pos, fwd); ok {
		if connection := connections.GetUnchecked(ent); connection != nil {
			if connection.Type == game.IOTypeInput {
				connection.Entity = beltEnt
			}
		}
	}

	// Try to connect to the IOConnection behind the Belt.
	if ent, ok := e.Grid.GetNeighbourConnection(pos, back); ok {
		if connection := connections.GetUnchecked(ent); connection != nil {
			if connection.Type == game.IOTypeOutput {
				connection.Entity = beltEnt
			}
		}
	}

	/*buildings := ecs.NewMap2[game.Transform, game.Building](&e.World)
	connections := ecs.NewMap[game.IOConnection](&e.World)

	neighbourEnts := e.Grid.GetAllNeighbours(pos)
	for i, ent := range neighbourEnts {
		if ent.Visual.IsZero() {
			continue
		}

		// Fetching the neighbouring building.
		_, neighbour := buildings.Get(ent.Visual)
		if neighbour == nil {
			continue
		}

		connectionIdx := (i + 2) % 4
		if connectionIdx < 0 || connectionIdx > 4 {
			panic(
				fmt.Sprintf(
					"connectionIdx out of bounds: %d for neighbour with %d connections",
					connectionIdx,
					len(neighbour.Connections),
				),
			)
		}

		if neighbour.Connections[connectionIdx].IsZero() {
			// Neighbour doesn't have a connection.
			continue
		}

		// Fetch the IO Connection
		connection := connections.GetUnchecked(neighbour.Connections[connectionIdx])
		if connection == nil {
			panic("neighbour connection does not have an IOConnection component!")
		}

		if !connection.Entity.IsZero() {
			panic("connection is already connected to something!")
		}

		// Connect the IO Connection to this Belt.
		connection.Entity = beltEnt
	}*/
}

func updateBeltItemOffsets(e *engine2.Engine, belt *game.Belt) {
	if belt.FirstItem.IsZero() {
		return
	}

	firstItem := ecs.NewMap[game.BeltItem](&e.World).GetUnchecked(belt.FirstItem)
	if firstItem == nil {
		panic("Belt.FirstItem is not a valid BeltItem")
	}

	firstItem.SpaceInFront += 10.0
}
