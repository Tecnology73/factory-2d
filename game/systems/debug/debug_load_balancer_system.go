package debug

import (
	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type DebugLoadBalancerSystem struct {
	loadBalancers *ecs.Filter2[game.Transform, game.ModularLoadBalancer]
}

func (s *DebugLoadBalancerSystem) Name() string { return "DebugLoadBalancerSystem" }

func (s *DebugLoadBalancerSystem) Initialize(e *engine.Engine) {
	s.loadBalancers = ecs.NewFilter2[game.Transform, game.ModularLoadBalancer](&e.World).Register()
}

func (s *DebugLoadBalancerSystem) Update(e *engine.Engine) {
	q := s.loadBalancers.Query()
	for q.Next() {
		transform, _ := q.Get()

		screenPos := rl.GetWorldToScreen2D(transform.Position, e.Camera)

		rl.DrawText("Load Balancer Here", int32(screenPos.X), int32(screenPos.Y), 18, rl.White)
	}
}

func (s *DebugLoadBalancerSystem) Finalize(e *engine.Engine) {}
