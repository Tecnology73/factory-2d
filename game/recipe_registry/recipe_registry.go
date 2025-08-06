package recipe_registry

import "factory-2d/game/item_registry"

type RecipeIngredient struct {
	Item   item_registry.Definition
	Amount uint32
}

type Recipe struct {
	ID                    string
	Name                  string
	BaseProductionSeconds float32
	Ingredients           []RecipeIngredient
	Products              []RecipeIngredient
}

var NoRecipe = Recipe{}

var recipes = make(map[string]Recipe)

func Init() {
	register(
		"iron_ingot",
		"Iron Ingot",
		1.0,
		[]RecipeIngredient{
			getIngredient("iron_ore", 1),
		},
		[]RecipeIngredient{
			getIngredient("iron_ingot", 1),
		},
	)
	register(
		"copper_ingot",
		"Copper Ingot",
		1.0,
		[]RecipeIngredient{
			getIngredient("copper_ore", 1),
		},
		[]RecipeIngredient{
			getIngredient("copper_ingot", 1),
		},
	)
	register(
		"iron_plate",
		"Iron plate",
		1.0,
		[]RecipeIngredient{
			getIngredient("iron_ingot", 1),
		},
		[]RecipeIngredient{
			getIngredient("iron_plate", 1),
		},
	)
	register(
		"iron_screws",
		"Iron Screws",
		1.0,
		[]RecipeIngredient{
			getIngredient("iron_ingot", 1),
		},
		[]RecipeIngredient{
			getIngredient("iron_screws", 5),
		},
	)
	register(
		"reinforced_iron_plate",
		"Reinforced Iron Plate",
		5.0,
		[]RecipeIngredient{
			getIngredient("iron_plate", 1),
			getIngredient("iron_screws", 10),
		},
		[]RecipeIngredient{
			getIngredient("reinforced_iron_plate", 1),
		},
	)
}

func Get(id string) Recipe {
	return recipes[id]
}

func getIngredient(itemId string, amount uint32) RecipeIngredient {
	return RecipeIngredient{item_registry.Get(itemId), amount}
}

func register(id, name string, productionSeconds float32, ingredients, products []RecipeIngredient) {
	recipes[id] = Recipe{
		ID:                    id,
		Name:                  name,
		BaseProductionSeconds: productionSeconds,
		Ingredients:           ingredients,
		Products:              products,
	}
}
