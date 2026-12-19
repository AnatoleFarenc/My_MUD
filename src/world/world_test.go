package world
 
import (
	"reflect"
	"testing"
)
 
type allow bool
 
func (a allow) Walkable(x, y float64) bool { return bool(a) }
 
func TestMoveFree(t *testing.T) {
	s := NewState(allow(true))
	got := s.Do(Move{North})
 
	want := []Request{{Name: "WALK", Args: []string{"north"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
	if s.Self.Y != -step {
		t.Errorf("Self.Y = %v, want %v", s.Self.Y, -step)
	}
	if s.Facing != North {
		t.Errorf("Facing = %v, want north", s.Facing)
	}
	if s.Version == 0 {
		t.Error("Version was not bumped")
	}
}
 
func TestMoveBlocked(t *testing.T) {
	s := NewState(allow(false))
	got := s.Do(Move{East})
 
	if got != nil {
		t.Errorf("requests = %v, want none", got)
	}
	if s.Self != (Position{}) {
		t.Errorf("Self moved to %v against a wall", s.Self)
	}
	if s.Facing != East {
		t.Errorf("Facing = %v, want east: the player still turns", s.Facing)
	}
}
 
func TestMoveUnknownDirection(t *testing.T) {
	s := NewState(nil)
	if got := s.Do(Move{"up"}); got != nil || s.Version != 0 {
		t.Errorf("unknown direction changed something: %v, version %d", got, s.Version)
	}
}
 
func TestMoveAgainstWallTwice(t *testing.T) {
	s := NewState(allow(false))
	s.Do(Move{East})
	v := s.Version
	s.Do(Move{East}) // already facing east and blocked: nothing changes
	if s.Version != v {
		t.Errorf("Version bumped without a change: %d -> %d", v, s.Version)
	}
}
 
func TestApplyVersion(t *testing.T) {
	s := NewState(nil)
 
	s.Apply(EntityMoved{ID: "a", X: 1, Y: 2})
	if s.Others["a"] != (Position{1, 2}) || s.Version != 1 {
		t.Fatalf("new entity: %v, version %d", s.Others, s.Version)
	}
	s.Apply(EntityMoved{ID: "a", X: 1, Y: 2}) // same position
	if s.Version != 1 {
		t.Errorf("same position bumped the version: %d", s.Version)
	}
	s.Apply(EntityMoved{ID: "a", X: 3, Y: 2})
	if s.Version != 2 {
		t.Errorf("a move did not bump the version: %d", s.Version)
	}
	s.Apply(EntityLeft{ID: "unknown"}) // must not panic nor bump
	if s.Version != 2 {
		t.Errorf("unknown leave bumped the version: %d", s.Version)
	}
	s.Apply(EntityLeft{ID: "a"})
	if _, there := s.Others["a"]; there || s.Version != 3 {
		t.Errorf("leave: %v, version %d", s.Others, s.Version)
	}
}
 
func TestApplySelfMoved(t *testing.T) {
	s := NewState(nil)
	s.Apply(SelfMoved{X: 4, Y: 5, Facing: West})
	if s.Self != (Position{4, 5}) || s.Facing != West || s.Version != 1 {
		t.Fatalf("self = %v facing %v version %d", s.Self, s.Facing, s.Version)
	}
	s.Apply(SelfMoved{X: 4, Y: 5}) // empty facing keeps west
	if s.Facing != West || s.Version != 1 {
		t.Errorf("empty facing: %v, version %d", s.Facing, s.Version)
	}
}

func TestInteractTakesNearest(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5, Facing: South})
	st.Apply(ItemSpawned{ID: "far", Kind: "key", X: 2.5, Y: 3.4})
	st.Apply(ItemSpawned{ID: "near", Kind: "key", X: 2.5, Y: 2.9})

	reqs := st.Do(Interact{})
	if len(reqs) != 1 || reqs[0].Name != "TAKE" || reqs[0].Args[0] != "near" {
		t.Fatalf("got %+v, want TAKE near", reqs)
	}
}

func TestInteractOutOfReach(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5, Facing: South})
	st.Apply(ItemSpawned{ID: "k", Kind: "key", X: 5.5, Y: 2.5})
	if reqs := st.Do(Interact{}); len(reqs) != 0 {
		t.Fatalf("got %+v, want nothing", reqs)
	}
}

func TestItemGone(t *testing.T) {
	st := NewState(nil)
	st.Apply(ItemSpawned{ID: "k", Kind: "key", X: 1.5, Y: 1.5})
	v := st.Version
	st.Apply(ItemGone{ID: "k"})
	if _, ok := st.Items["k"]; ok || st.Version == v {
		t.Fatal("the item must be removed and Version bumped")
	}
	v = st.Version
	st.Apply(ItemGone{ID: "k"}) // second time: nothing changes
	if st.Version != v {
		t.Fatal("a second ItemGone must not bump Version")
	}
}

func TestDoorSpawned(t *testing.T) {
	s := NewState(nil)
	ev := DoorSpawned{ID: "door_ne", Exit: "northeast", X: 14.5, Y: 2.5}

	s.Apply(ev)
	d, ok := s.Doors["door_ne"]
	if !ok || d.Exit != "northeast" || d.Pos != (Position{14.5, 2.5}) {
		t.Fatalf("door not stored: %v", s.Doors)
	}
	if s.Version != 1 {
		t.Fatalf("version = %d, want 1", s.Version)
	}

	s.Apply(ev) // same event again
	if s.Version != 1 {
		t.Fatalf("an unchanged door must not bump the version, got %d", s.Version)
	}
}

func TestNearestTargetDoor(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5, Facing: South})
	st.Apply(DoorSpawned{ID: "door_ne", Exit: "northeast", X: 2.5, Y: 3.1})

	got, ok := st.NearestTarget()
	if !ok || got.Kind != TargetDoor || got.Exit != "northeast" {
		t.Fatalf("got %+v, want the northeast door", got)
	}
	// A door never produces a request by itself: the player must confirm.
	if reqs := st.Do(Interact{}); len(reqs) != 0 {
		t.Fatalf("got %+v, want nothing for a door", reqs)
	}
}

func TestNearestTargetPicksClosest(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5, Facing: South})
	st.Apply(DoorSpawned{ID: "door", Exit: "north", X: 2.5, Y: 3.4})
	st.Apply(ItemSpawned{ID: "key", Kind: "key", X: 2.5, Y: 2.8})

	got, _ := st.NearestTarget()
	if got.Kind != TargetItem || got.ID != "key" {
		t.Fatalf("got %+v, want the key", got)
	}
}
 