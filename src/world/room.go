package world

var opposites = map[string]string{
	"north": "south", "south": "north", "east": "west", "west": "east",
	"northeast": "southwest", "southwest": "northeast",
	"northwest": "southeast", "southeast": "northwest",
}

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

func Opposites(dir string) string { return opposites[dir] }

func entryDoor(exits map[string]string, to string) string {
	best := ""
	for dir, id := range exits {
		if id == to && (best == "" || dir < best) {
			best = dir
		}
	}
	return Opposites(best)
}

func RoomOf(ev Event) (string, bool) {
	switch e := ev.(type) {
	case RoomChanged:
		return e.ID, e.ID != ""
	case RoomLooked:
		return e.Room.ID, e.Room.ID != ""
	}
	return "", false
}
