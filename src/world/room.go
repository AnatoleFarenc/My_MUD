package world

type Room struct {
	ID string
	Name string
	Description string
	Exits map[string]string
	Players []string
	Items []string
	NPCs []string
}

type RoomLooked struct {Room Room}

func (RoomLooked) isEvent() {}