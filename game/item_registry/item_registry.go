package item_registry

type Definition struct {
	ID          string
	Name        string
	Description string
	StackSize   uint32
}

var definitions = make(map[string]Definition)
var NoItem = Definition{}

func Init() {
	register("iron_ore", "Iron Ore", "", 100)
	register("iron_ingot", "Iron Ingot", "", 100)
	register("copper_ore", "Copper Ore", "", 100)
	register("copper_ingot", "Copper Ingot", "", 100)

	register("iron_plate", "Iron plate", "", 100)
	register("iron_screws", "Iron Screws", "", 500)
	register("reinforced_iron_plate", "Reinforced Iron Plate", "", 100)
}

func Get(id string) Definition {
	return definitions[id]
}

func register(id, name, description string, stackSize uint32) {
	definitions[id] = Definition{ID: id, Name: name, Description: description, StackSize: stackSize}
}
