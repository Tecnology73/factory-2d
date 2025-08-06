package game

import (
	"math"

	"factory-2d/engine"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const UnitScale = 10
const ItemWidth = 10

var (
	WorldDirRight = rl.Vector2{1, 0}
	WorldDirDown  = rl.Vector2{0, 1}
	WorldDirLeft  = rl.Vector2{-1, 0}
	WorldDirUp    = rl.Vector2{0, -1}

	WorldRotationRight float32 = 0
	WorldRotationDown  float32 = 90
	WorldRotationLeft  float32 = 180
	WorldRotationUp    float32 = 270
)

func WorldRotationToDirection(rotation float32) engine.Direction {
	if rotation >= WorldRotationUp {
		return engine.DirectionUp
	} else if rotation >= WorldRotationLeft {
		return engine.DirectionLeft
	} else if rotation >= WorldRotationDown {
		return engine.DirectionDown
	}

	return engine.DirectionRight
}

func SnapRotation(rotation float32) float32 {
	return rotation - float32(math.Mod(float64(rotation), 90))
}

func RotateRotationBy(rotation, rotateBy float32) float32 {
	rotation, rotateBy = SnapRotation(rotation), SnapRotation(rotateBy)
	rotation = SnapRotation(rotation + 90*(rotateBy/90))

	return float32(math.Mod(float64(rotation), 360))
}

func InverseDirection(dir engine.Direction) engine.Direction {
	switch dir {
	case engine.DirectionRight:
		return engine.DirectionLeft
	case engine.DirectionDown:
		return engine.DirectionUp
	case engine.DirectionLeft:
		return engine.DirectionRight
	case engine.DirectionUp:
		return engine.DirectionDown
	default:
		return dir // No inverse for unknown direction
	}
}

func DirectionToVector(dir engine.Direction) rl.Vector2 {
	switch dir {
	case engine.DirectionRight:
		return WorldDirRight
	case engine.DirectionDown:
		return WorldDirDown
	case engine.DirectionLeft:
		return WorldDirLeft
	case engine.DirectionUp:
		return WorldDirUp
	default:
		return rl.Vector2{}
	}
}

func RotatePointAround(point, origin rl.Vector2, rotation float32) rl.Vector2 {
	angle := float64(rotation) * rl.Deg2rad

	rotationCos := math.Cos(angle)
	rotationSin := math.Sin(angle)

	// Translate the point to the origin
	translatedX := float64(point.X - origin.X)
	translatedY := float64(point.Y - origin.Y)

	// Apply the rotation
	rotatedX := translatedX*rotationCos - translatedY*rotationSin
	rotatedY := translatedX*rotationSin + translatedY*rotationCos

	// Translate the point back to its original position
	return rl.Vector2{
		X: float32(rotatedX) + origin.X,
		Y: float32(rotatedY) + origin.Y,
	}
}
