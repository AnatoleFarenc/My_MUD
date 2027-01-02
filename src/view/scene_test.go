package view

import (
	"math"
	"strings"
	"testing"

	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
	"github.com/charmbracelet/lipgloss"
)

const testConfig = "../../assets/view/config/config_donjon.json"

func newTest(t *testing.T) (*Scene, *world.State) {
	t.Helper()
	s, err := NewScene(testConfig)
	if err != nil {
		t.Fatal(err)
	}
	st := world.NewState(s.Collider())
	for _, ev := range s.Start() {
		st.Apply(ev)
	}
	return s, st
}

func checkSize(t *testing.T, frame string, cols, rows int) {
	t.Helper()
	lines := strings.Split(frame, "\n")
	if len(lines) != rows {
		t.Errorf("lines = %d, want %d", len(lines), rows)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got != cols {
			t.Errorf("line %d: width = %d, want %d", i, got, cols)
			return
		}
	}
}

func TestFrameSize(t *testing.T) {
	for _, z := range []struct{ cols, rows int }{{80, 24}, {110, 30}, {121, 41}} {
		s, st := newTest(t)
		checkSize(t, s.Frame(z.cols, z.rows, st), z.cols, z.rows)
	}
}

func TestFrameZeroSize(t *testing.T) {
	s, st := newTest(t)
	if got := s.Frame(0, 0, st); got != "" {
		t.Errorf("Frame(0, 0) = %q, want empty", got)
	}
}

func TestFrameCacheFollowsVersion(t *testing.T) {
	s, st := newTest(t)
	first := s.Frame(80, 24, st)

	s.cam.Angle += math.Pi // change the engine camera behind the scene's back
	if s.Frame(80, 24, st) != first {
		t.Fatal("same version and size: the cached frame must be reused")
	}

	st.Apply(world.SelfTurned{Angle: -math.Pi / 2}) // turn around
	if s.Frame(80, 24, st) == first {
		t.Fatal("new version: the frame must change")
	}
}

func TestFrameFollowsResize(t *testing.T) {
	s, st := newTest(t)
	s.Frame(80, 24, st)
	checkSize(t, s.Frame(60, 20, st), 60, 20)
}

func TestOthersAppearAndLeave(t *testing.T) {
	s, st := newTest(t)
	base := s.Frame(80, 24, st) // at (4.5, 3.5) facing south: (4.5, 5.5) is straight ahead

	st.Apply(world.EntityMoved{ID: "p1", X: 4.5, Y: 5.5})
	with := s.Frame(80, 24, st)
	if with == base {
		t.Fatal("a player in front of the camera is not drawn")
	}

	st.Apply(world.EntityMoved{ID: "p1", X: 4.5, Y: 7.5}) // moves away
	if s.Frame(80, 24, st) == with {
		t.Fatal("the player moved but the picture did not")
	}

	st.Apply(world.EntityLeft{ID: "p1"})
	if got := s.Frame(80, 24, st); got != base {
		t.Fatal("the picture must come back once the player left")
	}
	if _, ok := s.cfg.Entities["p1"]; ok {
		t.Error("entity left in the engine after EntityLeft")
	}
}

func TestJSONEntityIsNeverTouched(t *testing.T) {
	s, st := newTest(t)

	// Entity that "comes from the JSON": added before the scene manages anything.
	if err := s.cfg.AddEntity("json_table", rendu.Entity{
		Sprite: "../sprites/entities/table.png", X: 6.5, Y: 3.5, Height: 0.5, Radius: 0.3,
	}); err != nil {
		t.Fatal(err)
	}

	// A remote player reuses the same id: appears, moves, leaves.
	st.Apply(world.EntityMoved{ID: "json_table", X: 4.5, Y: 5.5})
	s.Frame(80, 24, st)
	st.Apply(world.EntityMoved{ID: "json_table", X: 4.5, Y: 7.5})
	s.Frame(80, 24, st)
	st.Apply(world.EntityLeft{ID: "json_table"})
	s.Frame(80, 24, st)

	e, ok := s.cfg.Entities["json_table"]
	if !ok || e == nil {
		t.Fatal("the JSON entity was removed by the scene")
	}
	if e.X != 6.5 || e.Y != 3.5 {
		t.Errorf("the JSON entity moved: %v,%v", e.X, e.Y)
	}
}

func TestStart(t *testing.T) {
	s, _ := newTest(t)
	evs := s.Start()
	if len(evs) != 2+len(doorEvents(s.m)) {
		t.Fatalf("Start() gave %d events, want 2 plus the doors of the map", len(evs))
	}
	moved, okM := evs[0].(world.SelfMoved)
	turned, okT := evs[1].(world.SelfTurned)
	if !okM || !okT {
		t.Fatalf("Start() = %#v, want SelfMoved then SelfTurned", evs)
	}
	if moved.X != 4.5 || moved.Y != 3.5 {
		t.Errorf("start position = %v,%v, want 4.5,3.5", moved.X, moved.Y)
	}
	if math.Abs(turned.Angle-math.Pi/2) > 1e-6 {
		t.Errorf("start angle = %v, want pi/2 (south)", turned.Angle)
	}
}

func TestCollider(t *testing.T) {
	s, _ := newTest(t)
	if err := s.cfg.AddEntity("test_table", rendu.Entity{
		Sprite: "../sprites/entities/table.png", X: 2.5, Y: 5.5, Height: 0.5, Radius: 0.3,
	}); err != nil {
		t.Fatal(err)
	}
	c := s.Collider()
	for _, tc := range []struct {
		name string
		x, y float64
		want bool
	}{
		{"open floor", 4.5, 3.5, true},
		{"inside a wall", 0.5, 0.5, false},
		{"corner touches the wall", 1.15, 1.5, false},
		{"just far enough from the wall", 1.25, 1.5, true},
		{"outside the map", -1, 3, false},
		{"on the table entity", 2.5, 5.5, false},
	} {
		if got := c.Walkable(tc.x, tc.y); got != tc.want {
			t.Errorf("%s (%v,%v): got %v, want %v", tc.name, tc.x, tc.y, got, tc.want)
		}
	}
}

func TestItemAppearsAndDisappears(t *testing.T) {
	s, st := newTest(t)
	base := s.Frame(80, 24, st)

	st.Apply(world.ItemSpawned{ID: "k1", Kind: "key", X: 4.5, Y: 5.0})
	if s.Frame(80, 24, st) == base {
		t.Fatal("an item in front of the camera is not drawn")
	}
	st.Apply(world.ItemGone{ID: "k1"})
	if s.Frame(80, 24, st) != base {
		t.Fatal("the picture must come back once the item is gone")
	}
	if _, ok := s.cfg.Entities["item:k1"]; ok {
		t.Error("entity left in the engine after ItemGone")
	}
}

func TestItemDoesNotBlock(t *testing.T) {
	s, st := newTest(t)
	st.Apply(world.ItemSpawned{ID: "k1", Kind: "key", X: 4.5, Y: 4.5})
	s.Frame(80, 24, st) // creates the entity
	if !s.Collider().Walkable(4.5, 4.5) {
		t.Fatal("an item must not block the player")
	}
}

func TestDoorIsDrawnAndIsSolid(t *testing.T) {
	s, st := newTest(t)
	base := s.Frame(80, 24, st)

	st.Apply(world.DoorSpawned{ID: "d1", Exit: "north", X: 4.5, Y: 5.0})
	if s.Frame(80, 24, st) == base {
		t.Fatal("a door in front of the camera is not drawn")
	}
	if _, ok := s.cfg.Entities["door:d1"]; !ok {
		t.Error("door entity missing in the engine")
	}
	// The door fills its wall opening: the player goes through it with
	// INTERACT (MOVE), never by walking.
	if s.Collider().Walkable(4.5, 5.0) {
		t.Fatal("a door is solid: the player must not walk through it")
	}
	// ... but he can still stand next to it, and the door is then in reach.
	near := 5.0 - doorRadius - 0.1
	if !s.Collider().Walkable(4.5, near) {
		t.Fatalf("the player must be able to stand in front of the door (y=%.2f)", near)
	}
	st.Apply(world.SelfMoved{X: 4.5, Y: near})
	if tg, ok := st.NearestTarget(); !ok || tg.Kind != world.TargetDoor {
		t.Fatalf("a door must be in reach from its hitbox edge, got %+v %v", tg, ok)
	}
}

func TestCameraFollowsAngle(t *testing.T) {
	s, st := newTest(t)
	st.Apply(world.SelfTurned{Angle: math.Pi / 3}) // 60 degrees: not a quarter turn
	s.Frame(80, 24, st)
	if math.Abs(s.cam.Angle-math.Pi/3) > 1e-9 {
		t.Fatalf("camera angle = %v, want pi/3", s.cam.Angle)
	}
}
