package view

import (
	"reflect"
	"testing"

	"tap/src/world"
)

func TestDoorEvents(t *testing.T) {
	m := []string{
		"#####",
		"#...5",
		"#.T.#",
		"##3##",
	}
	got := doorEvents(m)
	want := []world.Event{
		world.DoorSpawned{ID: "door_south", Exit: "south", X: 4.5, Y: 1.5},
		world.DoorSpawned{ID: "door_east", Exit: "east", X: 2.5, Y: 3.5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if evs := doorEvents([]string{"#.#", "###"}); len(evs) != 0 {
		t.Fatalf("no door expected, got %#v", evs)
	}
}
