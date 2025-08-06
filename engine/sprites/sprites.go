package sprites

import (
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var sprites = make(map[string]rl.Texture2D)

func Add(name string, assetPath string) {
	sprites[name] = rl.LoadTexture(filepath.Join("assets", assetPath))
}

func Get(name string) (rl.Texture2D, bool) {
	sprite, ok := sprites[name]
	return sprite, ok
}
