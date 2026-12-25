package world

import (
	"math"
	"strconv"
)

func (s *State) Do(a Action) []Request {
	switch a := a.(type) {
	case Move:
		h, ok := headings[a.Dir]
		if !ok {
			return nil
		}
		s.setAngle(h)
		return s.walk(h)
	case Walk:
		return s.walk(s.Angle + float64(a.Quarter)*math.Pi/2)
	case Turn:
		d := -turnStep
		if a.Clockwise {
			d = turnStep
		}
		s.setAngle(s.Angle + d)
		return nil
	case Interact:
		t, ok := s.NearestTarget()
		if !ok || t.Kind != TargetItem {
			return nil
		}
		return []Request{{Name: "TAKE", Args: []string{t.ID}}}
	}
	return nil
}

func (s *State) setAngle(a float64) {
	a = wrap(a)
	if a != s.Angle {
		s.Angle = a
		s.touch()
	}
}

func (s *State) walk(heading float64) []Request {
	dx, dy := math.Cos(heading)*step, math.Sin(heading)*step
	if math.Abs(dx) < eps {
		dx = 0
	}
	if math.Abs(dy) < eps {
		dy = 0
	}
	if !s.tryMove(dx, dy) {
		return nil
	}
	s.touch()
	return []Request{{Name: "WALK", Args: []string{coord(s.Self.X), coord(s.Self.Y)}}}
}

func (s *State) tryMove(dx, dy float64) bool {
	for _, c := range [...]Position{
		{X: s.Self.X + dx, Y: s.Self.Y + dy},
		{X: s.Self.X + dx, Y: s.Self.Y},
		{X: s.Self.X, Y: s.Self.Y + dy},
	} {
		if c == s.Self {
			continue // this try does not move us
		}
		if s.walls == nil || s.walls.Walkable(c.X, c.Y) {
			s.Self = c
			return true
		}
	}
	return false
}

func coord(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func (s *State) Apply(e Event) {
	switch e := e.(type) {
	case SelfMoved:
		if pos := (Position{X: e.X, Y: e.Y}); s.Self != pos {
			s.Self = pos
			s.touch()
		}
	case SelfTurned:
		s.setAngle(e.Angle)
	case EntityMoved:
		pos := Position{X: e.X, Y: e.Y}
		if old, known := s.Others[e.ID]; !known || old != pos {
			s.Others[e.ID] = pos
			s.touch()
		}
	case EntityLeft:
		if _, known := s.Others[e.ID]; known {
			delete(s.Others, e.ID)
			s.touch()
		}
	case ItemSpawned:
		it := Item{Kind: e.Kind, Pos: Position{X: e.X, Y: e.Y}}
		if old, ok := s.Items[e.ID]; !ok || old != it {
			s.Items[e.ID] = it
			s.touch()
		}
	case DoorSpawned:
		d := Door{Exit: e.Exit, Pos: Position{X: e.X, Y: e.Y}}
		if old, ok := s.Doors[e.ID]; !ok || old != d {
			s.Doors[e.ID] = d
			s.touch()
		}
	case ItemGone:
		if _, ok := s.Items[e.ID]; ok {
			delete(s.Items, e.ID)
			s.touch()
		}
	case RoomLooked:
		s.Room = e.Room
	}
}
