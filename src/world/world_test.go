package world

import (
	"math"
	"reflect"
	"testing"
)

type allow bool

func (a allow) Walkable(x, y float64) bool { return bool(a) }

func TestMoveFree(t *testing.T) {
	s := NewState(allow(true))
	got := s.Do(Move{North})

	want := []Request{{Name: "WALK", Args: []string{"0.00", "-0.25"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
	if s.Self.Y != -step {
		t.Errorf("Self.Y = %v, want %v", s.Self.Y, -step)
	}
	if s.Angle != headings[North] {
		t.Errorf("Angle = %v, want north", s.Angle)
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
	if s.Angle != headings[East] {
		t.Errorf("Angle = %v, want east: the player still turns", s.Angle)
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
	angle := s.Angle
	s.Apply(SelfMoved{X: 4, Y: 5})
	if s.Self != (Position{4, 5}) || s.Version != 1 {
		t.Fatalf("self = %v version %d", s.Self, s.Version)
	}
	if s.Angle != angle {
		t.Error("a server position must never change where we look")
	}
	s.Apply(SelfMoved{X: 4, Y: 5}) // same position
	if s.Version != 1 {
		t.Errorf("same position bumped the version: %d", s.Version)
	}
}

func TestApplySelfTurned(t *testing.T) {
	s := NewState(nil)
	s.Apply(SelfTurned{Angle: math.Pi})
	if s.Angle != math.Pi || s.Version != 1 {
		t.Fatalf("angle %v version %d", s.Angle, s.Version)
	}
	s.Apply(SelfTurned{Angle: math.Pi}) // same angle
	if s.Version != 1 {
		t.Errorf("same angle bumped the version: %d", s.Version)
	}
}

func TestInteractTakesNearest(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5})
	st.Apply(ItemSpawned{ID: "far", Kind: "key", X: 2.5, Y: 3.4})
	st.Apply(ItemSpawned{ID: "near", Kind: "key", X: 2.5, Y: 2.9})

	reqs := st.Do(Interact{})
	if len(reqs) != 1 || reqs[0].Name != "TAKE" || reqs[0].Args[0] != "near" {
		t.Fatalf("got %+v, want TAKE near", reqs)
	}
}

func TestInteractOutOfReach(t *testing.T) {
	st := NewState(nil)
	st.Apply(SelfMoved{X: 2.5, Y: 2.5})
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

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestTurnIsSmooth(t *testing.T) {
	s := NewState(nil)
	start := s.Angle
	s.Do(Turn{Clockwise: true})
	if !near(s.Angle, start+turnStep) {
		t.Fatalf("one turn = %v, want %v", s.Angle-start, turnStep)
	}
	for i := 0; i < 23; i++ { // 24 steps of 15 degrees make a full circle
		s.Do(Turn{Clockwise: true})
	}
	if !near(s.Angle, start) {
		t.Fatalf("after a full circle angle = %v, want %v", s.Angle, start)
	}
	s.Do(Turn{Clockwise: false})
	if !near(s.Angle, start-turnStep) {
		t.Fatalf("counter-clockwise: angle = %v", s.Angle)
	}
}

func TestAngleStaysWrapped(t *testing.T) {
	s := NewState(nil)
	for i := 0; i < 100; i++ {
		s.Do(Turn{Clockwise: true})
		if s.Angle <= -math.Pi || s.Angle > math.Pi {
			t.Fatalf("angle %v out of ]-pi, pi]", s.Angle)
		}
	}
}

func TestWalkDiagonal(t *testing.T) {
	s := NewState(nil)
	s.Apply(SelfTurned{Angle: math.Pi / 4})
	got := s.Do(Walk{Quarter: 0})
	if len(got) != 1 || got[0].Name != "WALK" || len(got[0].Args) != 2 {
		t.Fatalf("requests = %v, want one WALK x y", got)
	}
	want := step * math.Sqrt2 / 2
	if !near(s.Self.X, want) || !near(s.Self.Y, want) {
		t.Fatalf("self = %v, want (%v, %v)", s.Self, want, want)
	}
}

func TestWalkSideways(t *testing.T) {
	s := NewState(nil)
	s.Apply(SelfTurned{Angle: 0}) // facing east
	s.Do(Walk{Quarter: 1})        // right of east is south
	if !near(s.Self.X, 0) || !near(s.Self.Y, step) {
		t.Fatalf("self = %v, want (0, %v)", s.Self, step)
	}
}

// wall blocks everything with y < 0, like a wall along the top.
type wall struct{}

func (wall) Walkable(x, y float64) bool { return y >= 0 }

func TestWallSliding(t *testing.T) {
	s := NewState(wall{})
	s.Apply(SelfMoved{X: 1, Y: 0})
	s.Apply(SelfTurned{Angle: -math.Pi / 4}) // up and to the right
	got := s.Do(Walk{Quarter: 0})
	if len(got) != 1 {
		t.Fatalf("requests = %v, want one WALK: we must slide along the wall", got)
	}
	if !near(s.Self.X, 1+step*math.Sqrt2/2) || s.Self.Y != 0 {
		t.Fatalf("self = %v, want a slide along x", s.Self)
	}
}

func TestWalkIntoCorner(t *testing.T) {
	s := NewState(wall{})
	s.Apply(SelfMoved{X: 1, Y: 0})
	s.Apply(SelfTurned{Angle: -math.Pi / 2}) // straight into the wall
	v := s.Version
	if got := s.Do(Walk{Quarter: 0}); got != nil || s.Version != v {
		t.Fatalf("pushing straight into a wall must do nothing: %v, version %d -> %d", got, v, s.Version)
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
	st.Apply(SelfMoved{X: 2.5, Y: 2.5})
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
	st.Apply(SelfMoved{X: 2.5, Y: 2.5})
	st.Apply(DoorSpawned{ID: "door", Exit: "north", X: 2.5, Y: 3.4})
	st.Apply(ItemSpawned{ID: "key", Kind: "key", X: 2.5, Y: 2.8})

	got, _ := st.NearestTarget()
	if got.Kind != TargetItem || got.ID != "key" {
		t.Fatalf("got %+v, want the key", got)
	}
}

func TestApplyRoomLooked(t *testing.T) {
	s := NewState(nil)
	v := s.Version
	s.Apply(RoomLooked{Room: Room{ID: "loc.lobby", Name: "The Still Lobby"}})
	if s.Room.Name != "The Still Lobby" {
		t.Fatalf("room = %+v", s.Room)
	}
	if s.Version != v {
		t.Fatal("a LOOK is text only: it must not invalidate the frame cache")
	}
}

func TestApplyPlayerEntered(t *testing.T) {
	s := NewState(nil)
	s.Room = Room{ID: "r", Players: []string{"anate"}}
	s.Apply(PlayerEntered{ID: "bob"})
	s.Apply(PlayerEntered{ID: "bob"}) // twice: no duplicate
	if !reflect.DeepEqual(s.Room.Players, []string{"anate", "bob"}) {
		t.Fatalf("players = %v", s.Room.Players)
	}
}

func TestApplyEntityLeftRemovesFromRoom(t *testing.T) {
	s := NewState(nil)
	s.Room = Room{ID: "r", Players: []string{"anate", "bob"}}
	s.Apply(EntityMoved{ID: "bob", X: 1, Y: 1})
	s.Apply(EntityLeft{ID: "bob"})
	if !reflect.DeepEqual(s.Room.Players, []string{"anate"}) {
		t.Fatalf("players = %v", s.Room.Players)
	}
	if _, ok := s.Others["bob"]; ok {
		t.Fatal("bob must also leave the scene")
	}
}

func TestApplyRoomChangedForgetsTheOldRoom(t *testing.T) {
	s := NewState(nil)
	s.Room = Room{ID: "old", Name: "Old"}
	s.Apply(EntityMoved{ID: "bob", X: 1, Y: 1})
	s.Apply(ItemSpawned{ID: "i1", Kind: "key", X: 2, Y: 2})
	s.Apply(DoorSpawned{ID: "d1", Exit: "north", X: 3, Y: 3})
	v := s.Version

	s.Apply(RoomChanged{ID: "new"})

	if s.Room.ID != "" || len(s.Others) != 0 || len(s.Items) != 0 || len(s.Doors) != 0 {
		t.Fatalf("old room must be forgotten: %+v", s)
	}
	if s.Version == v {
		t.Fatal("the scene changed: the frame cache must be invalidated")
	}
}

func TestApplyInventoryEvents(t *testing.T) {
	s := NewState(nil)
	s.Room = Room{Items: []string{"item.herbs", "item.key"}}
	s.Apply(ItemSpawned{ID: "item.herbs", Kind: "herbs", X: 2, Y: 2})
	v := s.Version

	s.Apply(ItemTaken{ID: "item.herbs"})
	s.Apply(ItemTaken{ID: "item.herbs"}) // twice: no duplicate
	if !reflect.DeepEqual(s.Inventory, []string{"item.herbs"}) {
		t.Fatalf("inventory = %v", s.Inventory)
	}
	if !reflect.DeepEqual(s.Room.Items, []string{"item.key"}) {
		t.Fatalf("room items = %v", s.Room.Items)
	}
	if _, ok := s.Items["item.herbs"]; ok || s.Version == v {
		t.Fatal("a taken item must leave the 3D scene and invalidate the cache")
	}

	s.Apply(ItemDropped{ID: "item.herbs"})
	if len(s.Inventory) != 0 || !reflect.DeepEqual(s.Room.Items, []string{"item.key", "item.herbs"}) {
		t.Fatalf("after drop: inventory=%v room=%v", s.Inventory, s.Room.Items)
	}

	s.Apply(InventoryListed{Items: []string{"item.loaf_bread"}})
	if !reflect.DeepEqual(s.Inventory, []string{"item.loaf_bread"}) {
		t.Fatalf("listed inventory = %v", s.Inventory)
	}
}

func TestApplyHPChanged(t *testing.T) {
	s := NewState(nil)
	s.Apply(VitalsUpdated{HP: 80, MaxHP: 100, Condition: "healthy"})

	s.Apply(HPChanged{HP: 55, Condition: "combat"})
	if s.HP != 55 || s.MaxHP != 100 || s.Condition != "combat" {
		t.Fatalf("after a hit: %+v", s)
	}
	s.Apply(HPChanged{HP: 40}) // condition unchanged
	if s.HP != 40 || s.Condition != "combat" {
		t.Fatalf("empty condition must keep the old one: %+v", s)
	}
	s.Apply(HPChanged{HP: -5}) // never below zero
	if s.HP != 0 {
		t.Fatalf("hp = %d", s.HP)
	}
}

func TestApplyGroup(t *testing.T) {
	s := NewState(nil)

	s.Apply(GroupInvited{Leader: "alice"})
	s.Apply(GroupInvited{Leader: "alice"}) // duplicate invitation
	s.Apply(GroupInvited{Leader: "bob"})
	if !reflect.DeepEqual(s.Invites, []string{"alice", "bob"}) {
		t.Fatalf("invites: %v", s.Invites)
	}

	s.Apply(GroupJoined{ID: "g1"})
	if s.Group != "g1" || len(s.Invites) != 0 {
		t.Fatalf("joined: group %q, invites %v", s.Group, s.Invites)
	}

	s.Apply(MemberJoined{Name: "alice"})
	s.Apply(MemberJoined{Name: "alice"}) // same event twice
	s.Apply(MemberJoined{Name: "bob"})
	s.Apply(MemberLeft{Name: "alice"})
	if !reflect.DeepEqual(s.Members, []string{"bob"}) {
		t.Fatalf("members: %v", s.Members)
	}

	s.Apply(GroupLeft{})
	if s.Group != "" || s.Members != nil {
		t.Fatalf("left: group %q, members %v", s.Group, s.Members)
	}
}

func TestNPCSpawnedAndGone(t *testing.T) {
	s := NewState(nil)
	ev := NPCSpawned{ID: "npc.baker", Kind: "baker", X: 6.5, Y: 5.5}

	s.Apply(ev)
	n, ok := s.NPCs["npc.baker"]
	if !ok || n.Kind != "baker" || n.Pos != (Position{6.5, 5.5}) {
		t.Fatalf("npc not stored: %v", s.NPCs)
	}
	if s.Version != 1 {
		t.Fatalf("version = %d, want 1", s.Version)
	}
	s.Apply(ev) // same event again
	if s.Version != 1 {
		t.Fatalf("an unchanged npc must not bump the version, got %d", s.Version)
	}

	s.Apply(NPCGone{ID: "npc.baker"})
	if _, ok := s.NPCs["npc.baker"]; ok || s.Version != 2 {
		t.Fatalf("the npc must be removed and Version bumped, version = %d", s.Version)
	}
	s.Apply(NPCGone{ID: "npc.baker"}) // second time: nothing changes
	if s.Version != 2 {
		t.Fatalf("a second NPCGone must not bump Version, got %d", s.Version)
	}
}

func TestRoomChangedClearsNPCs(t *testing.T) {
	s := NewState(nil)
	s.Apply(NPCSpawned{ID: "npc.baker", Kind: "baker", X: 1.5, Y: 1.5})
	s.Apply(RoomChanged{ID: "loc.square"})
	if len(s.NPCs) != 0 {
		t.Fatalf("npcs of the old room are still there: %v", s.NPCs)
	}
}

// What the server says about the floor also keeps the lists of the room up to
// date: an item taken or dropped by someone else shows in the INFO panel.
func TestEntityEventsKeepTheRoomListsUpToDate(t *testing.T) {
	s := NewState(nil)
	s.Apply(RoomLooked{Room: Room{Items: []string{"item.herbs"}, NPCs: []string{"npc.baker"}}})

	s.Apply(ItemGone{ID: "item.herbs"})
	s.Apply(NPCGone{ID: "npc.baker"})
	if len(s.Room.Items) != 0 || len(s.Room.NPCs) != 0 {
		t.Fatalf("lists = %v %v, want both empty", s.Room.Items, s.Room.NPCs)
	}

	s.Apply(ItemSpawned{ID: "item.coin", Kind: "coin", X: 2.5, Y: 2.5})
	s.Apply(ItemSpawned{ID: "item.coin", Kind: "coin", X: 2.5, Y: 2.5}) // again
	s.Apply(NPCSpawned{ID: "npc.goblin", Kind: "goblin", X: 3.5, Y: 3.5})
	if !reflect.DeepEqual(s.Room.Items, []string{"item.coin"}) || !reflect.DeepEqual(s.Room.NPCs, []string{"npc.goblin"}) {
		t.Fatalf("lists = %v %v", s.Room.Items, s.Room.NPCs)
	}
}

func TestRoomChangedRemembersTheDoorWeCameThrough(t *testing.T) {
	for _, c := range []struct {
		name  string
		exits map[string]string
		to    string
		want  string
	}{
		{"north exit, we arrive by the south door", map[string]string{"north": "loc.b", "south": "loc.a"}, "loc.b", "south"},
		{"diagonal", map[string]string{"northeast": "loc.b"}, "loc.b", "southwest"},
		{"unknown room", map[string]string{"north": "loc.b"}, "loc.zzz", ""},
		{"two exits to the same room: always the same one", map[string]string{"west": "loc.b", "east": "loc.b"}, "loc.b", "west"},
		{"never looked at the room", nil, "loc.b", ""},
	} {
		s := NewState(nil)
		s.Room = Room{ID: "loc.a", Exits: c.exits}
		s.Apply(RoomChanged{ID: c.to})
		if s.Entry != c.want {
			t.Errorf("%s: Entry = %q, want %q", c.name, s.Entry, c.want)
		}
	}
}
