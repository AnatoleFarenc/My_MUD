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

func TestSessionEndedQuitsProgram(t *testing.T) {
	m := model{world: worldModel{state: world.NewState(nil)}}

	_, cmd := m.Update(worldEventMsg{ev: world.SessionEnded{}})
	if cmd == nil {
		t.Fatal("SessionEnded did not return a quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("SessionEnded command did not produce a quit message")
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

func TestInteractAsksBeforeGoingThroughADoor(t *testing.T) {
	state := world.NewState(nil)
	state.Apply(world.SelfMoved{X: 2.5, Y: 2.5})
	state.Apply(world.DoorSpawned{ID: "d", Exit: "northeast", X: 2.5, Y: 3.1})
	link := &fakeLink{}
	m := model{world: worldModel{state: state}, link: link}

	m.interact()
	if m.confirm == nil || len(link.sent) != 0 {
		t.Fatal("interact near a door must ask first and send nothing")
	}

	m = press(t, m, "n")
	if m.confirm != nil || len(link.sent) != 0 {
		t.Fatal("n must cancel without sending")
	}

	m.interact()
	m = press(t, m, "y")
	if len(link.sent) != 1 || link.sent[0].Name != "MOVE" || link.sent[0].Args[0] != "northeast" {
		t.Fatalf("sent %+v, want MOVE northeast", link.sent)
	}
}

func TestInteractTakesTheNearestItem(t *testing.T) {
	state := world.NewState(nil)
	state.Apply(world.SelfMoved{X: 2.5, Y: 2.5})
	state.Apply(world.ItemSpawned{ID: "key1", Kind: "key", X: 2.5, Y: 3.0})
	link := &fakeLink{}
	m := model{world: worldModel{state: state}, link: link}

	m.interact()
	want := []world.Request{{Name: "TAKE", Args: []string{"key1"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %+v, want %+v", link.sent, want)
	}
}

func TestInteractWithNothingNearby(t *testing.T) {
	state := world.NewState(nil)
	link := &fakeLink{}
	m := model{world: worldModel{state: state}, link: link}

	m.interact()
	if m.confirm != nil || len(link.sent) != 0 {
		t.Fatal("nothing near: nothing to ask, nothing to send")
	}
	if !strings.Contains(m.message, "nothing within reach") {
		t.Fatalf("message = %q", m.message)
	}
}

func TestInteractIsNeverSentToTheServer(t *testing.T) {
	link := &fakeLink{}
	m := model{world: worldModel{state: world.NewState(nil)}, link: link}

	m.send(world.Request{Name: interactCommand})
	if len(link.sent) != 0 {
		t.Fatalf("INTERACT reached the server: %+v", link.sent)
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

func TestConfirmMenuKeys(t *testing.T) {
	link := &fakeLink{}
	m := model{world: worldModel{state: world.NewState(nil)}, link: link}
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	open := func() {
		m.confirm = &confirmModel{title: "Go south?", req: world.Request{Name: "MOVE", Args: []string{"south"}}}
	}

	// Down then Enter chooses No: nothing is sent.
	open()
	m = press(t, m, "down")
	next, _ := m.handleKeys(enter)
	m = next.(model)
	if m.confirm != nil || len(link.sent) != 0 {
		t.Fatalf("No must cancel without sending, sent %+v", link.sent)
	}

	// Enter on the default line (Yes) sends the request.
	open()
	next, _ = m.handleKeys(enter)
	m = next.(model)
	want := []world.Request{{Name: "MOVE", Args: []string{"south"}}}
	if m.confirm != nil || !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("Yes must send %+v, sent %+v", want, link.sent)
	}
}

func TestRenderConfirmShowsBothChoices(t *testing.T) {
	out := renderConfirm(&confirmModel{title: "Go south?"})

	for _, want := range []string{"Go south?", "Yes", "No"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q missing in %q", want, out)
		}
	}
}

func TestFKeyTogglesTheFullScreen(t *testing.T) {
	m := model{world: worldModel{state: world.NewState(nil)}}
	m = press(t, m, "f")
	if !m.fullscreen {
		t.Fatal("f must give the whole terminal to the view")
	}
	m = press(t, m, " ")
	if m.fullscreen || m.focus != focusMenu {
		t.Fatalf("opening the menu must bring the panels back: fullscreen=%v focus=%v", m.fullscreen, m.focus)
	}

	m = model{world: worldModel{state: world.NewState(nil)}}
	m = press(t, m, "f")
	m = press(t, m, "f")
	if m.fullscreen {
		t.Fatal("f again must give the panels back")
	}

	nowalk := world.NewState(nil)
	nowalk.Apply(world.WalkUnsupported{})
	m = press(t, model{world: worldModel{state: nowalk}}, "f")
	if m.fullscreen {
		t.Fatal("without WALK there is no view to enlarge")
	}

	m = press(t, model{world: worldModel{state: world.NewState(nil)}, focus: focusChat}, "f")
	if m.fullscreen {
		t.Fatal("f typed in the chat is a letter, not a command")
	}
}
