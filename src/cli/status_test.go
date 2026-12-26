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

func TestHealthBar(t *testing.T) {
	cases := []struct {
		hp, maxHP, width int
		want             string
	}{
		{100, 100, 10, "██████████"},
		{50, 100, 10, "█████░░░░░"},
		{0, 100, 10, "░░░░░░░░░░"},
		{1, 100, 10, "█░░░░░░░░░"},   // alive: at least one cell
		{150, 100, 10, "██████████"}, // clamped
		{-5, 100, 10, "░░░░░░░░░░"},
		{10, 0, 4, "░░░░"}, // unknown max
	}
	for _, c := range cases {
		if got := healthBar(c.hp, c.maxHP, c.width); got != c.want {
			t.Errorf("healthBar(%d,%d,%d) = %q, want %q", c.hp, c.maxHP, c.width, got, c.want)
		}
	}
}

func TestStatusViewShowsVitalsAndOnline(t *testing.T) {
	m := menuModelT(&fakeLink{})
	st := m.world.state
	st.HP, st.MaxHP, st.Condition, st.Online = 80, 100, "healthy", 3

	got := m.statusView(10, 40)
	for _, want := range []string{"80/100", "healthy", "3 online", "No room info yet"} {
		if !strings.Contains(got, want) {
			t.Errorf("view lacks %q:\n%s", want, got)
		}
	}
}

func TestStatusViewHidesUnknownVitals(t *testing.T) {
	m := menuModelT(&fakeLink{})
	if got := m.statusView(10, 40); got != "No room info yet" {
		t.Fatalf("view = %q", got)
	}
}

func TestStatusViewShowsGroup(t *testing.T) {
	m := menuModelT(&fakeLink{})
	st := m.world.state

	if view := m.statusView(10, 40); strings.Contains(view, "Group") || strings.Contains(view, "Invited") {
		t.Fatalf("nothing to say, got %q", view)
	}

	st.Invites = []string{"alice"}
	if view := m.statusView(10, 40); !strings.Contains(view, "Invited by: alice") {
		t.Fatalf("invitation missing in %q", view)
	}

	st.Apply(world.GroupJoined{ID: "g1"})
	if view := m.statusView(10, 40); !strings.Contains(view, "Group: just you") || strings.Contains(view, "Invited") {
		t.Fatalf("group alone: %q", view)
	}

	st.Apply(world.MemberJoined{Name: "bob"})
	if view := m.statusView(10, 40); !strings.Contains(view, "Group: you, bob") {
		t.Fatalf("members missing in %q", view)
	}
}
