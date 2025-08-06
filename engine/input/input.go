//go:generate stringer -type=Action -type=EventType
package input

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	MouseButtonLeft uint16 = iota + 500
	MouseButtonRight
	MouseButtonMiddle
	MouseButtonSide
	MouseButtonExtra
	MouseButtonForward
	MouseButtonBack
)

type Action uint8

const (
	ActionMoveForward Action = iota
	ActionMoveBackward
	ActionMoveLeft
	ActionMoveRight
	ActionOpenBuildMenu
	ActionInteract
	ActionDestroy
	ActionPrimary
	ActionSecondary
	ActionSprint
	ActionCloseMenu
	ActionHotbar1
	ActionHotbar2
	ActionHotbar3
	ActionHotbar4
	ActionHotbar5
	ActionHotbar6
	ActionHotbar7
	ActionHotbar8
	ActionHotbar9
	ActionRotateBuilding
)

type EventType uint8

const (
	EventTypePressed EventType = iota
	EventTypeReleased
	EventTypeHeld
)

type binding struct {
	keys        []uint16
	eventType   EventType
	isTriggered bool
}

var bindings = make(map[Action]*binding)

func Bind(action Action, keys []uint16, eventType ...EventType) {
	eType := EventTypePressed
	if len(eventType) > 0 {
		eType = eventType[0]
	}

	bindings[action] = &binding{keys, eType, false}
}

func IsTriggered(action Action) bool {
	if bind, ok := bindings[action]; ok {
		return bind.isTriggered
	}

	return false
}

func IsPressed(key uint16) bool {
	if key < 500 {
		return rl.IsKeyPressed(int32(key))
	}

	return rl.IsMouseButtonPressed(rl.MouseButton(key - 500))
}

func IsReleased(key uint16) bool {
	if key < 500 {
		return rl.IsKeyReleased(int32(key))
	}

	return rl.IsMouseButtonReleased(rl.MouseButton(key - 500))
}

func IsDown(key uint16) bool {
	if key < 500 {
		return rl.IsKeyDown(int32(key))
	}

	return rl.IsMouseButtonDown(rl.MouseButton(key - 500))
}
