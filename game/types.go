package game

import (
	"factory-2d/game/item_registry"
	"factory-2d/game/recipe_registry"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type Position struct {
	rl.Vector2
}

type Transform struct {
	Position rl.Vector2
	Scale    rl.Vector2
	Rotation float32
}

type Renderable struct {
	Color  rl.Color
	Sprite rl.Texture2D
	Hidden bool
}

type Placeholder struct{}

type Item struct {
	Item   item_registry.Definition
	Amount uint32
}

type BeltItem struct {
	ecs.RelationMarker
	SpaceBehind  float32
	SpaceInFront float32
	Item         item_registry.Definition
	Belt         ecs.Entity
	ItemInFront  ecs.Entity
	ItemBehind   ecs.Entity
}

type Belt struct {
	Start, End  rl.Vector2
	Length      float32
	ItemsPerMin float32
	FirstItem   ecs.Entity
	LastItem    ecs.Entity
	PrevBelt    ecs.Entity
	NextBelt    ecs.Entity
}

type StorageSlot struct {
	ecs.RelationMarker // This can relate to something else
	Item               item_registry.Definition
	RestrictItem       bool // If RestrictItem is true, the Item will not be cleared when this slots Amount reaches zero.
	Index              uint32
	Amount             uint32
	Parent             ecs.Entity
	IOType             IOType
}

type IOType uint8

const (
	IOTypeNone IOType = iota
	IOTypeInput
	IOTypeOutput
)

type IOConnection struct {
	ecs.RelationMarker
	Type        IOType
	Index       int32 // The Index of this connection on the Parent
	Parent      ecs.Entity
	Entity      ecs.Entity // The Belt/Pipe that is connected to this.
	StorageSlot ecs.Entity // If StorageSlot is assigned, this connection will only push/pull items to/from this particular StorageSlot.
}

// BuildingStorage is attached to Storage entities that are internal to a Building and, as such, shouldn't be rendered.
type BuildingStorage struct{}

type Storage struct {
	NumSlots uint32
}

type ResourceNode struct {
	Produces item_registry.Definition
	HasMiner bool
}

type Miner struct {
	Produces    item_registry.Definition // Takes a copy of the ResourceNode it's on
	ItemsPerMin float32
	NextUpdate  float32
	Parent      ecs.Entity // The node this Miner is attached to
}

type Building struct {
	ecs.RelationMarker
	Owner ecs.Entity
}

type ModularMiner struct {
	Produces        item_registry.Definition
	BaseItemsPerMin float32
	ItemsPerMin     float32
	NextUpdate      float32
	ResourceNode    ecs.Entity
}

type Smelter struct {
	Recipe          recipe_registry.Recipe
	ProductionSpeed float32
	NextUpdate      float32
}

type Assembler struct {
	Recipe          recipe_registry.Recipe
	ProductionSpeed float32
	NextUpdate      float32
}

type Constructor struct {
	Recipe     recipe_registry.Recipe
	NextUpdate float32
}

type Merger struct {
	Forward rl.Vector2
	State   uint32 // State represents the current Input we're pulling from (round-robin)
	Inputs  []ecs.Entity
	Output  ecs.Entity
}

type Splitter struct {
	Forward rl.Vector2
	State   uint32 // State represents the current Output we're pushing to (round-robin)
	Input   ecs.Entity
	Outputs []ecs.Entity
}

type ModularLoadBalancer struct {
	InputState  uint32 // InputState represents the current Input we're pulling from (round-robin)
	OutputState uint32 // OutputState represents the current Output we're pushing to (round-robin)
	Inputs      []ecs.Entity
	Outputs     []ecs.Entity
}
