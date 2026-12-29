package structure

type Player struct {
	Pos         []float32
	CurrentRoom *Room
	Equip       Item
	Health      int
	Damage      int
	Group       []Player
	Quest       Quests
	Inventory   Items
	Username    string
}

type World struct {
	DataGame DataGame
	// Map keyed by playerID storing each player's state.
	ListPlay map[string]Player
}
