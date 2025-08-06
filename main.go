package main

import (
	_ "net/http/pprof"

	engine2 "factory-2d/engine"
	"factory-2d/engine/input"
	"factory-2d/engine/sprites"
	systems2 "factory-2d/engine/systems"
	"factory-2d/game"
	"factory-2d/game/buildings"
	"factory-2d/game/item_registry"
	"factory-2d/game/recipe_registry"
	"factory-2d/game/resources"
	"factory-2d/game/systems"
	"factory-2d/game/systems/debug"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

func main() {
	engine := engine2.NewEngine()
	engine.SetTargetFps(0)

	// Systems - Core
	engine.AddSystem(engine2.PhasePreUpdate, &systems2.WindowSystem{})
	engine.AddSystem(engine2.PhasePreUpdate, &input.System{})

	engine.AddSystem(engine2.PhasePreRender, &systems2.PreRenderSystem{})
	engine.AddSystem(engine2.PhaseRender, &systems2.RenderSystem{})
	engine.AddSystem(engine2.PhaseRenderUi, &systems2.RenderUiSystem{})
	engine.AddSystem(engine2.PhasePostRender, &systems2.PostRenderSystem{})

	// Initialization
	initInputs()
	initSprites()
	item_registry.Init()
	recipe_registry.Init()

	ecs.AddResource(&engine.World, resources.NewBuilder())

	// Systems
	engine.AddSystem(engine2.PhasePreUpdate, &systems.CameraMovementSystem{})

	// - Update
	engine.AddSystem(engine2.PhaseUpdate, &systems.MergerSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.BeltItemMovementSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.StorageSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.MinerSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.SmelterSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.AssemblerSystem{})
	engine.AddSystem(engine2.PhaseUpdate, &systems.LoadBalancerSystem{})

	// - Render
	engine.AddSystem(engine2.PhaseRender, &systems.RenderSystem{})
	engine.AddSystem(engine2.PhaseRender, &systems.BeltRenderSystem{})
	engine.AddSystem(engine2.PhaseRender, &systems.BuilderSystem{})

	// - UI
	engine.AddSystem(engine2.PhaseRenderUi, &systems.BuilderUiSystem{})

	// - Debug
	engine.AddSystem(engine2.PhaseRender, &debug.DebugRenderSystem{}, 1)
	engine.AddSystem(engine2.PhaseRender, &debug.DebugBeltsSystem{})
	//engine.AddSystem(engine2.PhaseRender, &debug.DebugIOConnectionSystem{})

	// - Debug Ui
	//engine.AddSystem(engine2.PhaseRenderUi, &debug.DebugBeltItemsSystem{})
	//engine.AddSystem(engine2.PhaseRenderUi, &debug.DebugStorageSystem{})
	//engine.AddSystem(engine2.PhaseRenderUi, &debug.DebugMinerSystem{})
	engine.AddSystem(engine2.PhaseRenderUi, &debug.DebugSmelterSystem{})
	engine.AddSystem(engine2.PhaseRenderUi, &debug.DebugLoadBalancerSystem{})

	//initTestScene(engine)
	//initSpeedTest(engine)
	initWorld(engine)
	//initModularWorld(engine)

	//
	engine.Run()
}

func initInputs() {
	input.Bind(input.ActionMoveLeft, []uint16{rl.KeyA}, input.EventTypeHeld)
	input.Bind(input.ActionMoveRight, []uint16{rl.KeyD}, input.EventTypeHeld)
	input.Bind(input.ActionMoveForward, []uint16{rl.KeyW}, input.EventTypeHeld)
	input.Bind(input.ActionMoveBackward, []uint16{rl.KeyS}, input.EventTypeHeld)
	input.Bind(input.ActionInteract, []uint16{rl.KeyE})
	input.Bind(input.ActionDestroy, []uint16{rl.KeyF})
	input.Bind(input.ActionOpenBuildMenu, []uint16{rl.KeyQ})
	input.Bind(input.ActionPrimary, []uint16{input.MouseButtonLeft})
	input.Bind(input.ActionSecondary, []uint16{input.MouseButtonRight})
	input.Bind(input.ActionSprint, []uint16{rl.KeyLeftShift}, input.EventTypeHeld)
	input.Bind(input.ActionCloseMenu, []uint16{rl.KeyEscape})
	input.Bind(input.ActionHotbar1, []uint16{rl.KeyOne})
	input.Bind(input.ActionHotbar2, []uint16{rl.KeyTwo})
	input.Bind(input.ActionHotbar3, []uint16{rl.KeyThree})
	input.Bind(input.ActionHotbar4, []uint16{rl.KeyFour})
	input.Bind(input.ActionHotbar5, []uint16{rl.KeyFive})
	input.Bind(input.ActionHotbar6, []uint16{rl.KeySix})
	input.Bind(input.ActionHotbar7, []uint16{rl.KeySeven})
	input.Bind(input.ActionHotbar8, []uint16{rl.KeyEight})
	input.Bind(input.ActionHotbar9, []uint16{rl.KeyNine})
	input.Bind(input.ActionRotateBuilding, []uint16{rl.KeyR})
}

func initSprites() {
	//sprites.Add("building.miner", rl.Blue)
	//sprites.Add("building.smelter", rl.Red)
	//sprites.Add("building.storage", rl.Orange)
	//sprites.Add("building.connection", rl.Purple)

	sprites.Add("building.node", "node.png")
	sprites.Add("building.miner", "miner.png")
	sprites.Add("building.smelter", "smelter.png")
	sprites.Add("building.connection", "connection.png")
	sprites.Add("building.belt", "belt.png")
	sprites.Add("building.load_balancer", "load_balancer.png")
	sprites.Add("building.storage", "storage.png")
	sprites.Add("building.iron_ore_node", "iron_ore_node.png")
	sprites.Add("building.copper_ore_node", "copper_ore_node.png")
}

func initSpeedTest(engine *engine2.Engine) {
	const beltSpeed = 480

	for x := -1000; x < 1000; x += 20 {
		// Make an Iron Node
		buildings.MakeResourceNode(engine, rl.Vector2{float32(x), 0}, "iron_ore")

		// Miner
		_, minerVisual := buildings.MakeModularMiner(engine, rl.Vector2{float32(x), 0}, beltSpeed)
		// Miner Output
		buildings.MakeModularIOConnection(engine, minerVisual, game.WorldRotationDown, game.IOTypeOutput)

		// Storage
		_, storageVisual := buildings.MakeModularStorage(engine, rl.Vector2{float32(x), 100}, 32)
		// Storage Input
		buildings.MakeModularIOConnection(engine, storageVisual, game.WorldRotationUp, game.IOTypeInput)

		for y := 10; y < 100; y += 10 {
			buildings.MakeModularBelt(engine, rl.Vector2{float32(x), float32(y)}, game.WorldRotationDown, beltSpeed)
		}
	}
}

func initTestScene(engine *engine2.Engine) {
	//
	// Iron
	//

	// Make an Iron Node
	ironNode := buildings.MakeResourceNode(engine, rl.Vector2{0, 0}, "iron_ore")
	// Put a miner on it
	ironMiner := buildings.MakeMiner(engine, 60, ironNode, game.WorldRotationDown, false)
	// Make a smelter
	ironSmelter := buildings.MakeSmelter(engine, rl.Vector2{0, 100}, game.WorldRotationDown, "iron_ingot", false)

	// Belt from ironMiner -> ironSmelter
	ironMiner_ironSmelter_belt := buildings.MakeBelt(&engine.World, ironMiner, ironSmelter, 60)
	buildings.ConnectBelt(&engine.World, ironMiner_ironSmelter_belt, ironMiner, 0, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, ironMiner_ironSmelter_belt, ironSmelter, 0, game.IOTypeInput)

	// Make a Storage
	/*ironStorage := buildings.MakeStorage(&engine.World, rl.Vector2{0, 200}, game.WorldRotationDown, 32)

	// Make a belt from ironSmelter -> ironStorage
	ironSmelter_ironStorage_belt := buildings.MakeBelt(&engine.World, ironSmelter, ironStorage, 60)
	buildings.ConnectBelt(&engine.World, ironSmelter_ironStorage_belt, ironSmelter, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, ironSmelter_ironStorage_belt, ironStorage, 0, game.IOTypeInput)*/

	//
	// Copper
	//

	// buildings.Make an Iron Node
	copperNode := buildings.MakeResourceNode(engine, rl.Vector2{100, 0}, "copper_ore")
	// Put a miner on it
	copperMiner := buildings.MakeMiner(engine, 60, copperNode, game.WorldRotationDown, false)
	// buildings.Make a smelter
	copperSmelter := buildings.MakeSmelter(engine, rl.Vector2{100, 100}, game.WorldRotationDown, "copper_ingot", false)

	// Belt from copperMiner -> copperSmelter
	copperMiner_copperSmelter_belt := buildings.MakeBelt(&engine.World, copperMiner, copperSmelter, 60)
	buildings.ConnectBelt(&engine.World, copperMiner_copperSmelter_belt, copperMiner, 0, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, copperMiner_copperSmelter_belt, copperSmelter, 0, game.IOTypeInput)

	// Make a Storage
	/*copperStorage := buildings.MakeStorage(&engine.World, rl.Vector2{100, 200}, game.WorldRotationDown, 32)

	// Make a belt from copperSmelter -> copperStorage
	copperSmelter_copperStorage_belt := buildings.MakeBelt(&engine.World, copperSmelter, copperStorage, 60)
	buildings.ConnectBelt(&engine.World, copperSmelter_copperStorage_belt, copperSmelter, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, copperSmelter_copperStorage_belt, copperStorage, 0, game.IOTypeInput)*/

	//
	// Wrong Miner into Smelter
	//

	// Make an Iron Node
	ironNode1 := buildings.MakeResourceNode(engine, rl.Vector2{200, 0}, "iron_ore")
	// Put a miner on it
	ironMiner1 := buildings.MakeMiner(engine, 60, ironNode1, game.WorldRotationDown, false)
	// Make a smelter
	copperSmelter1 := buildings.MakeSmelter(engine, rl.Vector2{200, 100}, game.WorldRotationDown, "copper_ingot", false)

	//
	// Merge to Storage
	//

	// Belt from ironMiner1 -> copperSmelter1
	ironMiner1_copperSmelter1_belt := buildings.MakeBelt(&engine.World, ironMiner1, copperSmelter1, 60)
	buildings.ConnectBelt(&engine.World, ironMiner1_copperSmelter1_belt, ironMiner1, 0, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, ironMiner1_copperSmelter1_belt, copperSmelter1, 0, game.IOTypeInput)

	merger := buildings.MakeMerger(&engine.World, rl.Vector2{100, 150}, game.WorldRotationDown, false)
	storage := buildings.MakeStorage(engine, rl.Vector2{100, 200}, game.WorldRotationDown, 32, false)

	// Belt from IronSmelter -> Merger
	/*ironSmelter_merger_belt := buildings.MakeBelt(&engine.World, ironSmelter, merger, 60)
	buildings.ConnectBelt(&engine.World, ironSmelter_merger_belt, ironSmelter, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, ironSmelter_merger_belt, merger, 1, game.IOTypeInput)*/

	// Belt from IronSmelter -> Merger
	ironSmelter_merger_belt1 := buildings.MakeBelt_(&engine.World, rl.Vector2{0, 100}, rl.Vector2{0, 150}, 60, false)
	ironSmelter_merger_belt2 := buildings.MakeBelt_(&engine.World, rl.Vector2{0, 150}, rl.Vector2{100, 150}, 60, false)

	buildings.ConnectBelt(&engine.World, ironSmelter_merger_belt1, ironSmelter, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, ironSmelter_merger_belt2, merger, 1, game.IOTypeInput)

	buildings.JoinBelts(&engine.World, ironSmelter_merger_belt1, ironSmelter_merger_belt2)

	// Belt from CopperSmelter -> Merger
	copperSmelter_merger_belt := buildings.MakeBelt(&engine.World, copperSmelter, merger, 60)
	buildings.ConnectBelt(&engine.World, copperSmelter_merger_belt, copperSmelter, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, copperSmelter_merger_belt, merger, 2, game.IOTypeInput)

	// Belt from CopperSmelter1 -> Merger
	/*copperSmelter1_merger_belt := buildings.MakeBelt(&engine.World, copperSmelter1, merger, 60)
	buildings.ConnectBelt(&engine.World, copperSmelter1_merger_belt, copperSmelter1, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, copperSmelter1_merger_belt, merger, 3, game.IOTypeInput)*/

	// Belt from CopperSmelter1 -> Merger
	copperSmelter_merger_belt1 := buildings.MakeBelt_(
		&engine.World,
		rl.Vector2{200, 100},
		rl.Vector2{200, 150},
		60,
		false,
	)
	copperSmelter_merger_belt2 := buildings.MakeBelt_(
		&engine.World,
		rl.Vector2{200, 150},
		rl.Vector2{100, 150},
		60,
		false,
	)

	buildings.ConnectBelt(&engine.World, copperSmelter_merger_belt1, copperSmelter1, 1, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, copperSmelter_merger_belt2, merger, 3, game.IOTypeInput)

	buildings.JoinBelts(&engine.World, copperSmelter_merger_belt1, copperSmelter_merger_belt2)

	// Belt from Merger -> Storage
	merger_storage_belt := buildings.MakeBelt(&engine.World, merger, storage, 120)
	buildings.ConnectBelt(&engine.World, merger_storage_belt, merger, 0, game.IOTypeOutput)
	buildings.ConnectBelt(&engine.World, merger_storage_belt, storage, 0, game.IOTypeInput)
}

func initWorld(engine *engine2.Engine) {
	//_ = buildings.MakeResourceNode(engine, rl.Vector2{0, 0}, "iron_ore")
	//_ = buildings.MakeResourceNode(engine, rl.Vector2{100, 100}, "iron_ore")
	//
	//_ = buildings.MakeResourceNode(engine, rl.Vector2{100, 0}, "copper_ore")
	//_ = buildings.MakeResourceNode(engine, rl.Vector2{0, 100}, "copper_ore")

	_ = buildings.MakeResourceNode(engine, rl.Vector2{0, 0}, "iron_ore")
	_ = buildings.MakeResourceNode(engine, rl.Vector2{0, 10}, "iron_ore")
}

func initModularWorld(e *engine2.Engine) {
	entMap := ecs.NewMap2[game.Transform, game.Renderable](&e.World)
	ioMap := ecs.NewMap2[game.Transform, game.IOConnection](&e.World)

	// Miner
	miner := entMap.NewEntity(
		&game.Transform{
			Position: rl.Vector2{0, 0},
			Scale:    rl.Vector2{10, 10},
		},
		&game.Renderable{
			Color: rl.Blue,
		},
	)
	ioMap.NewEntity(
		&game.Transform{
			Position: rl.Vector2{5, 0},
			Scale:    rl.Vector2{10, 10},
			Rotation: game.WorldRotationDown,
		},
		&game.IOConnection{
			Type:   game.IOTypeOutput,
			Index:  0,
			Parent: miner,
		},
		ecs.RelIdx(1, miner),
	)

	// Smelter
	entMap.NewEntity(
		&game.Transform{
			Position: rl.Vector2{0, 20},
			Scale:    rl.Vector2{10, 10},
		},
		&game.Renderable{
			Color: rl.Red,
		},
	)

	// Storage
	entMap.NewEntity(
		&game.Transform{
			Position: rl.Vector2{0, 40},
			Scale:    rl.Vector2{10, 10},
		},
		&game.Renderable{
			Color: rl.Orange,
		},
	)
	entMap.NewEntity(
		&game.Transform{
			Position: rl.Vector2{10, 40},
			Scale:    rl.Vector2{10, 10},
		},
		&game.Renderable{
			Color: rl.Orange,
		},
	)
}

func getEntTransform(world *ecs.World, ent ecs.Entity) game.Transform {
	return *ecs.NewMap[game.Transform](world).GetUnchecked(ent)
}
