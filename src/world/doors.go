package world

type Door struct {
	Exit string
	Pos  Position
}

type DoorSpawned struct {
	ID, Exit string
	X, Y     float64
}

func (DoorSpawned) isEvent() {}

type DoorsCleared struct{}

func (DoorsCleared) isEvent() {}

type TargetKind int

const (
	TargetItem TargetKind = iota + 1
	TargetDoor
)

type Target struct {
	Kind TargetKind
	ID   string
	Exit string
}

func (s *State) NearestTarget() (Target, bool) {
	var best Target
	bestD, found := 0.0, false
	consider := func(t Target, p Position) {
		dx, dy := p.X-s.Self.X, p.Y-s.Self.Y
		d := dx*dx + dy*dy
		if d > reach*reach {
			return
		}
		if !found || d < bestD || (d == bestD && t.ID < best.ID) {
			best, bestD, found = t, d, true
		}
	}
	for id, it := range s.Items {
		consider(Target{Kind: TargetItem, ID: id}, it.Pos)
	}
	for id, d := range s.Doors {
		consider(Target{Kind: TargetDoor, ID: id, Exit: d.Exit}, d.Pos)
	}
	return best, found
}
