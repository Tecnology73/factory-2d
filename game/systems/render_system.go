package systems

import (
	"factory-2d/engine"
	"factory-2d/game"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/mlange-42/ark/ecs"
)

type TextureMatrices struct {
	Index    uint32
	Sprite   rl.Texture2D
	Tint     rl.Color
	Matrices []TextureMatrix
}

type TextureMatrix struct {
	Source   rl.Rectangle
	Dest     rl.Rectangle
	Rotation float32
}

type RenderSystem struct {
	renderables     *ecs.Filter2[game.Transform, game.Renderable]
	textureMatrices []TextureMatrices
}

func (s *RenderSystem) Name() string { return "RenderSystem" }

func (s *RenderSystem) Initialize(e *engine.Engine) {
	s.renderables = ecs.NewFilter2[game.Transform, game.Renderable](&e.World).Register()
	s.textureMatrices = make([]TextureMatrices, 0)
}

func (s *RenderSystem) Update(e *engine.Engine) {
	renderables := s.renderables.Query()
	for renderables.Next() {
		transform, renderable := renderables.Get()
		if renderable.Hidden {
			continue
		}

		origin := game.RotatePointAround(
			transform.Position,
			rl.Vector2Add(transform.Position, rl.Vector2{5, 5}),
			transform.Rotation,
		)

		if uint32(len(s.textureMatrices)) <= renderable.Sprite.ID {
			nToMake := renderable.Sprite.ID - uint32(len(s.textureMatrices)) + 1

			s.textureMatrices = append(s.textureMatrices, make([]TextureMatrices, nToMake)...)
		}

		m := s.textureMatrices[renderable.Sprite.ID]
		if m.Matrices == nil {
			m.Sprite = renderable.Sprite
			m.Tint = renderable.Color

			m.Matrices = make([]TextureMatrix, 0)
		}
		if uint32(len(m.Matrices)) <= m.Index {
			m.Matrices = append(m.Matrices, make([]TextureMatrix, 10)...)
		}

		matrix := m.Matrices[m.Index]
		matrix.Source = rl.Rectangle{0, 0, 64, 64}
		matrix.Dest = rl.Rectangle{origin.X, origin.Y, 10, 10}
		matrix.Rotation = transform.Rotation

		m.Matrices[m.Index] = matrix
		m.Index += 1

		s.textureMatrices[renderable.Sprite.ID] = m
	}

	for id, sprite := range s.textureMatrices {
		for i := range sprite.Index {
			rl.DrawTexturePro(
				sprite.Sprite,
				sprite.Matrices[i].Source,
				sprite.Matrices[i].Dest,
				rl.Vector2{},
				sprite.Matrices[i].Rotation,
				sprite.Tint,
			)
		}

		s.textureMatrices[id].Index = 0
	}
}

func (s *RenderSystem) Finalize(e *engine.Engine) {}
