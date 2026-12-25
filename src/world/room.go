package world

type Room struct {
	ID          string
	Name        string
	Description string
	Exits       map[string]string
	Players     []string
	Items       []string
	NPCs        []string
}

type RoomLooked struct{ Room Room }

type PlayerEntered struct{ ID string }
type RoomChanged struct{ ID string }

func (RoomLooked) isEvent()    {}
func (PlayerEntered) isEvent() {}
func (RoomChanged) isEvent()   {}
