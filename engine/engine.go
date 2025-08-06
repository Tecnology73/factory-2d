package engine

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type Phase uint8

const (
	// PhaseStart is special in that Update is *not* called.
	PhaseStart Phase = iota

	PhasePreUpdate
	PhaseUpdate
	PhasePostUpdate

	PhasePreRender
	PhaseRender
	PhaseRenderUi
	PhasePostRender
)

type ChildOf struct {
	ecs.RelationMarker
}

type Engine struct {
	World  ecs.World
	Camera rl.Camera2D
	Grid   *Grid

	phases  []Phase
	systems map[Phase][]System
	quit    bool

	deltaTime float32
	targetFps int32
}

func NewEngine() *Engine {
	engine := &Engine{
		World: ecs.NewWorld(),
		Camera: rl.Camera2D{
			Offset:   rl.Vector2{1920 / 2, 1080 / 2},
			Target:   rl.Vector2{},
			Rotation: 0,
			Zoom:     1,
		},
		Grid: NewGrid(),

		phases: []Phase{
			PhaseStart,

			PhasePreUpdate,
			PhaseUpdate,
			PhasePostUpdate,

			PhasePreRender,
			PhaseRender,
			PhaseRenderUi,
			PhasePostRender,
		},
		systems: make(map[Phase][]System),

		deltaTime: 0,
		targetFps: 60,
	}

	ecs.AddResource(&engine.World, engine.Grid)

	return engine
}

func (e *Engine) AddPhase(phase Phase) {
	e.phases = append(e.phases, phase)
	e.systems[phase] = make([]System, 0)
}

func (e *Engine) AddSystem(phase Phase, system System, index ...int) {
	if len(index) > 0 {
		idx := min(len(e.systems[phase])+1, max(0, index[0]))

		e.systems[phase] = slices.Insert(e.systems[phase], idx, system)
	} else {
		e.systems[phase] = append(e.systems[phase], system)
	}

	system.Initialize(e)
}

func (e *Engine) Run() {
	//for _, phase := range e.phases {
	//	for _, system := range e.systems[phase] {
	//		system.Initialize(e)
	//	}
	//}

	for !e.quit {
		e.deltaTime = rl.GetFrameTime()

		for _, phase := range e.phases {
			if phase == PhaseStart {
				continue
			}

			for _, system := range e.systems[phase] {
				system.Update(e)
			}
		}
	}

	for _, phase := range e.phases {
		for _, system := range e.systems[phase] {
			system.Finalize(e)
		}
	}
}

func (e *Engine) Quit() {
	e.quit = true
}

func (e *Engine) Phases() []Phase {
	return e.phases
}

func (e *Engine) TargetFps() int32 {
	return e.targetFps
}

func (e *Engine) SetTargetFps(fps int32) {
	e.targetFps = fps
}

func (e *Engine) DeltaTime() float32 {
	return e.deltaTime
}
