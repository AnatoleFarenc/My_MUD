package cli

import (
	"reflect"
	"strings"
	"testing"

	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelWithoutLink(t *testing.T) {
	state := world.NewState(nil)
	m := model{world: worldModel{state: state}}

	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init() returned no tick command")
	}

	updated, cmd := m.Update(worldEventMsg{ev: world.EntityMoved{ID: "other", X: 1, Y: 2}})
	if cmd != nil {
		t.Fatal("Update() returned a command without a link")
	}
	if got := updated.(model).world.state.Version; got != 1 {
		t.Fatalf("state version = %d, want 1", got)
	}

	if cmd := m.send(world.Request{Name: "MOVE"}); cmd != nil {
		t.Fatal("send() returned a command without a link")
	}
}

type fakeLink struct{ sent []world.Request }

func (f *fakeLink) Send(r world.Request)       { f.sent = append(f.sent, r) }
func (f *fakeLink) Events() <-chan world.Event { return nil }

func press(t *testing.T, m model, s string) model {
	t.Helper()
	next, _ := m.handleKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return next.(model)
}
func (f *fakeLink) Close() error { return nil }

func TestDoorAsksConfirmation(t *testing.T) {
	state := world.NewState(nil)
	state.Apply(world.SelfMoved{X: 2.5, Y: 2.5})
	state.Apply(world.DoorSpawned{ID: "d", Exit: "northeast", X: 2.5, Y: 3.1})
	link := &fakeLink{}
	m := model{world: worldModel{state: state}, link: link}

	m = press(t, m, "f")
	next, _ := m.onMoveTick()
	m = next.(model)
	if m.confirm == nil || len(link.sent) != 0 {
		t.Fatal("f near a door must ask first and send nothing")
	}

	m = press(t, m, "n")
	if m.confirm != nil || len(link.sent) != 0 {
		t.Fatal("n must cancel without sending")
	}

	m = press(t, m, "f")
	next, _ = m.onMoveTick()
	m = next.(model)
	m = press(t, m, "y")
	if len(link.sent) != 1 || link.sent[0].Name != "MOVE" || link.sent[0].Args[0] != "northeast" {
		t.Fatalf("sent %+v, want MOVE northeast", link.sent)
	}
}

func TestHelpLineFollowsFocus(t *testing.T) {
	m := model{width: 200}
	if got := m.helpLine(); !strings.Contains(got, "walk") {
		t.Fatalf("game help = %q", got)
	}

	m = typeKeys(m, keyEnter)
	if got := m.helpLine(); !strings.Contains(got, "channel") {
		t.Fatalf("chat help = %q", got)
	}

	m.confirm = &confirmModel{}
	if got := m.helpLine(); !strings.Contains(got, "confirm") {
		t.Fatalf("confirm help = %q", got)
	}
}

func TestLookCmdSendsLook(t *testing.T) {
	link := &fakeLink{}
	lookCmd(link)() // run the command as Bubble Tea would
	want := []world.Request{{Name: "LOOK"}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestStatusRefreshOnlyInCombat(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link)

	if m.statusRefresh() != nil {
		t.Fatal("no refresh outside a fight")
	}

	m.world.state.Condition = "healthy"
	if m.statusRefresh() != nil {
		t.Fatal("no refresh when healthy")
	}

	m.world.state.Condition = combatCondition
	cmd := m.statusRefresh()
	if cmd == nil {
		t.Fatal("a refresh was expected in combat")
	}
	cmd() // run it as Bubble Tea would
	want := []world.Request{{Name: "STATUS", Silent: true}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestStatusRefreshWithoutLink(t *testing.T) {
	m := menuModelT(nil)
	m.world.state.Condition = combatCondition
	if m.statusRefresh() != nil {
		t.Fatal("no link: nothing to refresh")
	}
}
