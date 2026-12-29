package world

import "math"

type Dir string

const (
	North Dir = "north"
	South Dir = "south"
	East  Dir = "east"
	West  Dir = "west"
)

type Action interface{ isAction() }
type Move struct{ Dir Dir }

func (Move) isAction() {}

type Walk struct{ Quarter int }

type Turn struct{ Clockwise bool }

func (Walk) isAction() {}
func (Turn) isAction() {}

type Event interface{ isEvent() }
type SelfMoved struct {
	X, Y float64
}
type SelfTurned struct {
	Angle float64
}
type EntityMoved struct {
	ID   string
	X, Y float64
}
type EntityLeft struct{ ID string }

func (SelfMoved) isEvent()   {}
func (SelfTurned) isEvent()  {}
func (EntityMoved) isEvent() {}
func (EntityLeft) isEvent()  {}

type Request struct {
	Name   string
	Args   []string
	Silent bool
}

type Position struct{ X, Y float64 }

type Collider interface{ Walkable(x, y float64) bool }

type Notice struct {
	Text  string
	Error bool
}

type Chat struct {
	Scope string
	From  string
	Text  string
}

func (Notice) isEvent() {}
func (Chat) isEvent()   {}

type State struct {
	Self      Position
	Angle     float64
	Others    map[string]Position
	Items     map[string]Item
	Doors     map[string]Door
	Version   uint64
	walls     Collider
	Room      Room
	Inventory []string
	HP, MaxHP int
	Condition string
	Online    int
	Group     string
	Members   []string
	Invites   []string
	NoWalk    bool
	NPCs      map[string]NPC
	Entry     string
}

type Dialogue struct {
	NPC  string
	Text string
}

func (Dialogue) isEvent() {}

func NewState(c Collider) *State {
	return &State{
		Others: map[string]Position{},
		Items:  map[string]Item{},
		Doors:  map[string]Door{},
		Angle:  math.Pi / 2, // south
		walls:  c,
		NPCs:   map[string]NPC{},
	}
}

const (
	step     = 0.25
	turnStep = math.Pi / 12
	eps      = 1e-9
)

var headings = map[Dir]float64{
	East:  0,
	South: math.Pi / 2,
	West:  math.Pi,
	North: -math.Pi / 2,
}

func wrap(a float64) float64 {
	a = math.Mod(a, 2*math.Pi)
	if a > math.Pi {
		a -= 2 * math.Pi
	} else if a <= -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func (s *State) touch() { s.Version++ }
