package input

import (
	"factory-2d/engine"
)

type System struct {
}

func (s *System) Name() string { return "InputSystem" }

func (s *System) Initialize(e *engine.Engine) {}

func (s *System) Update(e *engine.Engine) {
	for _, bind := range bindings {
		bind.isTriggered = false

		for i, key := range bind.keys {
			// Keys [0...n-1] need to be held down
			if i < len(bind.keys)-1 {
				if !IsDown(key) {
					break
				}

				continue
			}

			// The last key is the "trigger key".
			switch bind.eventType {
			case EventTypePressed:
				bind.isTriggered = IsPressed(key)
			case EventTypeReleased:
				bind.isTriggered = IsReleased(key)
			case EventTypeHeld:
				bind.isTriggered = IsDown(key)
			}
		}
	}
}

func (s *System) Finalize(e *engine.Engine) {}
