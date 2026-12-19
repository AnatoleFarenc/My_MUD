package world


func (s *State) Do(a Action) []Request {
	switch a := a.(type) {
	case Move:
		return s.stepToward(a.Dir, a.Dir)
	case Walk:
		return s.stepToward(rotated(s.Facing, a.Quarter%4), s.Facing)
	case Turn:
		q := 3
		if a.Clockwise {
			q = 1
		}
		if f := rotated(s.Facing, q); f != s.Facing {
			s.Facing = f
			s.touch()
		}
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

func (s *State) stepToward(dir, face Dir) []Request {
	v, ok := vectors[dir]
	if !ok {
		return nil
	}
	x, y := s.Self.X+v.X*step, s.Self.Y+v.Y*step
	free := s.walls == nil || s.walls.Walkable(x, y)

	changed := s.Facing != face
	s.Facing = face
	if free {
		s.Self = Position{X: x, Y: y}
		changed = true
	}
	if changed {
		s.touch()
	}
	if !free {
		return nil
	}
	return []Request{{Name: "WALK", Args: []string{string(dir)}}}
}


func (s *State) Apply(e Event) {
	switch e := e.(type) {
	case SelfMoved:
		pos := Position{X: e.X, Y:e.Y}
		facing := s.Facing
		if e.Facing != "" {
			facing = e.Facing
		}
		if s.Self != pos || s.Facing != facing {
			s.Self, s.Facing = pos, facing
			s.touch()
		}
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
	case ItemGone:
		if _, ok := s.Items[e.ID]; ok {
			delete(s.Items, e.ID)
			s.touch()
		}
	case DoorSpawned:
		d := Door{Exit: e.Exit, Pos: Position{X: e.X, Y: e.Y}}
		if old, ok := s.Doors[e.ID]; !ok || old != d {
			s.Doors[e.ID] = d
			s.touch()
		}
	}
} 