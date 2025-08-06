package engine

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type Direction uint8

const (
	DirectionNone Direction = iota
	DirectionRight
	DirectionDown
	DirectionLeft
	DirectionUp
)

type GridEntity struct {
	// Building is the ecs.Entity that has the buildings logic (Miner, Smelter, etc.)
	Building ecs.Entity
	// Visual is the ecs.Entity for the building (the ecs.Entity that is actually rendered).
	Visual ecs.Entity
}

type Grid struct {
	ResourceNodes map[rl.Vector2]ecs.Entity
	Entities      map[rl.Vector2]GridEntity
	// Array is indexed according to the (Direction - 1) the IOConnection is pointing
	IOConnections map[rl.Vector2][]ecs.Entity
}

func NewGrid() *Grid {
	return &Grid{
		ResourceNodes: make(map[rl.Vector2]ecs.Entity),
		Entities:      make(map[rl.Vector2]GridEntity),
		IOConnections: make(map[rl.Vector2][]ecs.Entity),
	}
}

func (g *Grid) GetCellInDirection(pos rl.Vector2, dir Direction) rl.Vector2 {
	pos = g.Snap(pos)

	switch dir {
	case DirectionRight:
		pos.X += 10
	case DirectionDown:
		pos.Y += 10
	case DirectionLeft:
		pos.X -= 10
	case DirectionUp:
		pos.Y -= 10
	default:
	}

	return pos
}

//
// Resource Nodes
//

func (g *Grid) AddNode(pos rl.Vector2, node ecs.Entity) bool {
	if g.HasNode(pos) {
		return false
	}

	g.ResourceNodes[pos] = node
	return true
}

func (g *Grid) GetNode(pos rl.Vector2) (ecs.Entity, bool) {
	node, ok := g.ResourceNodes[pos]
	return node, ok
}

func (g *Grid) HasNode(pos rl.Vector2) bool {
	_, ok := g.ResourceNodes[pos]
	return ok
}

//
// Entities
//

func (g *Grid) Add(pos rl.Vector2, building, visual ecs.Entity) bool {
	g.Entities[pos] = GridEntity{building, visual}
	return true
}

func (g *Grid) Del(pos rl.Vector2) {
	delete(g.Entities, pos)
}

func (g *Grid) Get(pos rl.Vector2) (GridEntity, bool) {
	ent, ok := g.Entities[pos]
	return ent, ok
}

func (g *Grid) Has(pos rl.Vector2) bool {
	_, ok := g.Entities[pos]
	return ok
}

//
// Neighbour
//

func (g *Grid) HasNeighbour(pos rl.Vector2) (rl.Vector2, Direction) {
	if neighbour, ok := g.HasNeighbourAt(pos, DirectionUp); ok {
		return neighbour, DirectionUp
	}

	if neighbour, ok := g.HasNeighbourAt(pos, DirectionDown); ok {
		return neighbour, DirectionDown
	}

	if neighbour, ok := g.HasNeighbourAt(pos, DirectionLeft); ok {
		return neighbour, DirectionLeft
	}

	if neighbour, ok := g.HasNeighbourAt(pos, DirectionRight); ok {
		return neighbour, DirectionRight
	}

	return rl.Vector2{}, DirectionNone
}

func (g *Grid) HasNeighbourAt(pos rl.Vector2, dir Direction) (rl.Vector2, bool) {
	pos = g.Snap(pos)

	switch dir {
	case DirectionRight:
		neighbour := rl.Vector2{X: pos.X + 10, Y: pos.Y}
		return neighbour, g.Has(neighbour)
	case DirectionDown:
		neighbour := rl.Vector2{X: pos.X, Y: pos.Y + 10}
		return neighbour, g.Has(neighbour)
	case DirectionLeft:
		neighbour := rl.Vector2{X: pos.X - 10, Y: pos.Y}
		return neighbour, g.Has(neighbour)
	case DirectionUp:
		neighbour := rl.Vector2{X: pos.X, Y: pos.Y - 10}
		return neighbour, g.Has(neighbour)
	default:
		return rl.Vector2{}, false
	}
}

func (g *Grid) GetNeighbour(pos rl.Vector2, dir Direction) (GridEntity, bool) {
	switch dir {
	case DirectionRight:
		pos = rl.Vector2{X: pos.X + 10, Y: pos.Y}
	case DirectionDown:
		pos = rl.Vector2{X: pos.X, Y: pos.Y + 10}
	case DirectionLeft:
		pos = rl.Vector2{X: pos.X - 10, Y: pos.Y}
	case DirectionUp:
		pos = rl.Vector2{X: pos.X, Y: pos.Y - 10}
	default:
		return GridEntity{}, false
	}

	return g.Get(g.Snap(pos))
}

func (g *Grid) GetAllNeighbours(pos rl.Vector2) []GridEntity {
	pos = g.Snap(pos)

	right, _ := g.GetNeighbour(pos, DirectionRight)
	down, _ := g.GetNeighbour(pos, DirectionDown)
	left, _ := g.GetNeighbour(pos, DirectionLeft)
	up, _ := g.GetNeighbour(pos, DirectionUp)

	return []GridEntity{right, down, left, up}
}

func (g *Grid) Snap(pos rl.Vector2) rl.Vector2 {
	return rl.Vector2{
		X: float32(math.Floor(float64(pos.X)/10)) * 10,
		Y: float32(math.Floor(float64(pos.Y)/10)) * 10,
	}
}

//
// IOConnections
//

func (g *Grid) AddConnection(pos rl.Vector2, dir Direction, ent ecs.Entity) bool {
	pos = g.Snap(pos)
	if g.HasConnection(pos, dir) {
		return false
	}

	if _, ok := g.IOConnections[pos]; !ok {
		g.IOConnections[pos] = make([]ecs.Entity, 4)
	}

	g.IOConnections[pos][dir-1] = ent

	return true
}

func (g *Grid) DelConnection(pos rl.Vector2, dir Direction) {
	pos = g.Snap(pos)

	cell, ok := g.IOConnections[pos]
	if !ok {
		// Cell isn't registered
		return
	}

	cell[dir-1] = ecs.Entity{}

	// If all the cells are an empty entity, delete the cell.
	doesContainEntity := slices.ContainsFunc(
		cell,
		func(ent ecs.Entity) bool {
			return !ent.IsZero()
		},
	)
	if !doesContainEntity {
		delete(g.IOConnections, pos)
	}
}

func (g *Grid) GetConnection(pos rl.Vector2, dir Direction) (ecs.Entity, bool) {
	pos = g.Snap(pos)

	cell, ok := g.IOConnections[pos]
	if ok {
		if ent := cell[dir-1]; !ent.IsZero() {
			return ent, true
		}
	}

	return ecs.Entity{}, false
}

func (g *Grid) GetNeighbourConnection(pos rl.Vector2, dir Direction) (ecs.Entity, bool) {
	pos = g.GetCellInDirection(pos, dir)

	switch dir {
	case DirectionRight:
		dir = DirectionLeft
	case DirectionDown:
		dir = DirectionUp
	case DirectionLeft:
		dir = DirectionRight
	case DirectionUp:
		dir = DirectionDown
	default:
	}

	return g.GetConnection(pos, dir)
}

func (g *Grid) GetAllConnections(pos rl.Vector2) []ecs.Entity {
	pos = g.Snap(pos)

	if cell, ok := g.IOConnections[pos]; ok {
		return cell
	}

	return nil
}

func (g *Grid) HasConnection(pos rl.Vector2, dir Direction) bool {
	pos = g.Snap(pos)

	cell, ok := g.IOConnections[pos]
	if ok {
		if ent := cell[dir-1]; !ent.IsZero() {
			return true
		}
	}

	return false
}
