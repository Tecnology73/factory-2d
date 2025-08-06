package systems

import (
	"factory-2d/engine"
	"factory-2d/engine/input"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const scrollMultiplier = .2
const minZoom = .5
const maxZoom = 5.0
const baseMoveSpeed float32 = 500.0

type CameraMovementSystem struct {
	position rl.Vector2
	zoom     float32
	camera   *rl.Camera2D
}

func (s *CameraMovementSystem) Name() string { return "CameraMovementSystem" }

func (s *CameraMovementSystem) Initialize(e *engine.Engine) {
	s.zoom = e.Camera.Zoom
	s.camera = &e.Camera
}

func (s *CameraMovementSystem) Update(e *engine.Engine) {
	s.zoom = min(maxZoom, max(minZoom, s.zoom+(rl.GetMouseWheelMove()*scrollMultiplier)))

	moveSpeed := baseMoveSpeed
	if input.IsTriggered(input.ActionSprint) {
		moveSpeed *= 2
	}

	// Move faster when zoomed out.
	moveSpeed -= s.zoom / 2

	if input.IsTriggered(input.ActionMoveLeft) {
		s.position.X -= moveSpeed * e.DeltaTime()
	}
	if input.IsTriggered(input.ActionMoveRight) {
		s.position.X += moveSpeed * e.DeltaTime()
	}

	if input.IsTriggered(input.ActionMoveForward) {
		s.position.Y -= moveSpeed * e.DeltaTime()
	}
	if input.IsTriggered(input.ActionMoveBackward) {
		s.position.Y += moveSpeed * e.DeltaTime()
	}

	e.Camera.Target = s.position
	e.Camera.Zoom = s.zoom
}

func (s *CameraMovementSystem) Finalize(e *engine.Engine) {}
