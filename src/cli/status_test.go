package cli

import (
	"reflect"
	"strings"
	"testing"

	"tap/src/world"

	"github.com/charmbracelet/lipgloss"
)

func TestRoomLines(t *testing.T) {
	r := world.Room{
		Name:        "Lobby",
		Exits:       map[string]string{"south": "b", "north": "a"},
		Players:     []string{"anate", "bob"},
		Items:       []string{"item.chrysanthemum"},
		Description: "A grey hall.",
	}
	got := roomLines(r, 40)
	want := []string{"Lobby", "Exits: north, south", "Players: anate, bob",
		"Items: chrysanthemum", "NPCs: -", "", "A grey hall."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestRoomLinesWrapsDescription(t *testing.T) {
	r := world.Room{Name: "L", Description: "one two three four five six"}
	for _, row := range roomLines(r, 10) {
		if lipgloss.Width(row) > 10 {
			t.Fatalf("row %q is wider than 10", row)
		}
	}
}

func TestStatusViewWaitsForLook(t *testing.T) {
	m := model{}
	if got := m.statusView(5, 30); got != "No room info yet" {
		t.Fatalf("no state: %q", got)
	}
	m.world.state = world.NewState(nil)
	if got := m.statusView(5, 30); got != "No room info yet" {
		t.Fatalf("no LOOK yet: %q", got)
	}
}

func TestStatusViewKeepsTheTop(t *testing.T) {
	m := model{}
	m.world.state = world.NewState(nil)
	m.world.state.Room = world.Room{ID: "x", Name: "Lobby", Exits: map[string]string{"north": "a"}, Description: "Long text"}
	got := strings.Split(m.statusView(2, 30), "\n")
	if len(got) != 2 || got[0] != "Lobby" || got[1] != "Exits: north" {
		t.Fatalf("a small box must keep name and exits first, got %q", got)
	}
}
