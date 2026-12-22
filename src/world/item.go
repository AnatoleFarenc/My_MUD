package world

type Item struct {
	Kind string
	Pos  Position
}

type ItemSpawned struct {
	ID, Kind string
	X, Y     float64
}

type ItemGone struct{ ID string }

type Interact struct{}

func (ItemSpawned) isEvent() {}
func (ItemGone) isEvent()    {}
func (Interact) isAction()   {}

const reach = 1.0
