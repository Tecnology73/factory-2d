package resources

import (
	"strings"

	engine2 "factory-2d/engine"
	"factory-2d/engine/input"
	"github.com/mlange-42/ark/ecs"
)

var hotbarBinds = []input.Action{
	input.ActionHotbar1,
	input.ActionHotbar2,
	input.ActionHotbar3,
	input.ActionHotbar4,
	input.ActionHotbar5,
	input.ActionHotbar6,
	input.ActionHotbar7,
	input.ActionHotbar8,
	input.ActionHotbar9,
}

var Buildings = []string{
	"Miner",
	"Smelter",
	"Storage",
	"Connection",
	"Belt",
	"Load Balancer",
	"Assembler",
}

type BuilderResource struct {
	IsMenuOpen       bool
	SelectedBuilding string
	TempBuilding     ecs.Entity
}

func NewBuilder() *BuilderResource {
	return &BuilderResource{
		SelectedBuilding: "miner",
	}
}

func (b *BuilderResource) Update(e *engine2.Engine) {
	if input.IsTriggered(input.ActionOpenBuildMenu) {
		b.IsMenuOpen = !b.IsMenuOpen
	}

	if !b.IsMenuOpen && !b.TempBuilding.IsZero() {
		b.removeTempBuilding(e)
	}

	for i, action := range hotbarBinds {
		if i >= len(Buildings) {
			break
		}

		if input.IsTriggered(action) {
			b.SelectedBuilding = strings.ReplaceAll(strings.ToLower(Buildings[i]), " ", "_")
			b.removeTempBuilding(e)
			break
		}
	}
}

func (b *BuilderResource) removeTempBuilding(e *engine2.Engine) {
	if b.TempBuilding.IsZero() {
		return
	}

	// Remove TempBuilding.
	e.World.RemoveEntity(b.TempBuilding)
	b.TempBuilding = ecs.Entity{}
}
