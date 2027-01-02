package world

type NPC struct {
	Kind string
	Pos  Position
}

type NPCSpawned struct {
	ID, Kind string
	X, Y     float64
}

type NPCGone struct{ ID string }

func (NPCSpawned) isEvent() {}
func (NPCGone) isEvent()    {}
