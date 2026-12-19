package world

type Dir string

const (
	North Dir = "north"
	South Dir = "south"
	East Dir = "east"
	West Dir = "west"
)

type Action interface{isAction()}
type Move struct{ Dir Dir}

func (Move) isAction() {}

type Walk struct{ Quarter int }

type Turn struct{ Clockwise bool }

func (Walk) isAction() {}
func (Turn) isAction() {}

type Event interface {isEvent()}
type SelfMoved struct {
	X, Y float64
	Facing Dir
}
type EntityMoved struct {
	ID string
	X, Y float64
}
type EntityLeft struct {ID string}

func (SelfMoved) isEvent()   {}
func (EntityMoved) isEvent() {}
func (EntityLeft) isEvent()  {}

type Request struct {
	Name string
	Args []string
}

type Position struct { X, Y float64}

type Collider interface {Walkable(x, y float64) bool}

type Notice struct {Text string}

func (Notice) isEvent() {}


type State struct {
	Self Position
	Facing Dir
	Others map[string]Position
	Items map[string]Item
	Doors map[string]Door
	Version uint64
	walls Collider
}

func NewState(c Collider) *State {
	return &State{
		Others: map[string]Position{},
		Items: map[string]Item{},
		Doors: map[string]Door{},
		Facing: South,
		walls: c,
	}
}

const step = 0.25

var vectors = map[Dir]Position{
	North: {X: 0, Y: -1},
	South: {X: 0, Y: 1},
	East: {X: 1, Y: 0},
	West: {X: -1, Y: 0},
}

var clockwise = []Dir{North, East, South, West}

func indexOf(d Dir) int {
	for i, v := range clockwise {
		if v == d {
			return i
		}
	}
	return 0
}

func rotated(d Dir, quarters int) Dir {
	return clockwise[(indexOf(d)+quarters)%4]
}

func (s *State) touch() {s.Version++}
