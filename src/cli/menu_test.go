package cli

import (
	"reflect"
	"testing"
	"time"

	"tap/src/protocol"
	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

// menuModelT builds a model focused on the menu. Without commands it uses
// the real command table.
func menuModelT(link Link, cmds ...protocol.Command) model {
	if len(cmds) == 0 {
		cmds = protocol.Commands
	}
	return model{
		link:  link,
		focus: focusMenu,
		world: worldModel{state: world.NewState(nil)},
		menu:  menuModel{levels: []menuLevel{{items: cmds}}},
	}
}

func TestMenuSendsCommandWithoutArgs(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link, protocol.Command{Name: "LOOK"})
	typeKeys(m, keyEnter)

	want := []world.Request{{Name: "LOOK"}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestMenuSendsCommandWithArgument(t *testing.T) {
	link := &fakeLink{}
	take := protocol.Command{Name: "TAKE", Args: []protocol.Arg{{Name: "item", Kind: protocol.ArgRest}}}
	m := menuModelT(link, take)
	typeKeys(m, keyEnter, runes("old key"), keyEnter)

	want := []world.Request{{Name: "TAKE", Args: []string{"old key"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestMenuSendsSubCommand(t *testing.T) {
	link := &fakeLink{}
	group := protocol.Command{Name: "GROUP", Sub: []protocol.Command{{Name: "CREATE"}}}
	m := menuModelT(link, group)
	typeKeys(m, keyEnter, keyEnter) // open GROUP, then choose CREATE

	want := []world.Request{{Name: "GROUP", Args: []string{"CREATE"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestChoicesForReadsTheRoom(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.world.state.Room = world.Room{
		Exits:   map[string]string{"south": "loc.square", "east": "loc.hall"},
		Players: []string{"alice"},
		Items:   []string{"item.herbs"},
		NPCs:    []string{"npc.baker"},
	}
	m.world.state.Inventory = []string{"item.key"}
	cases := []struct {
		source protocol.Source
		want   []string
		ok     bool
	}{
		{protocol.SourceExits, []string{"east", "south"}, true}, // sorted
		{protocol.SourcePlayers, []string{"alice"}, true},
		{protocol.SourceRoomItems, []string{"item.herbs"}, true},
		{protocol.SourceNPCs, []string{"npc.baker"}, true},
		{protocol.SourceInventory, []string{"item.key"}, true},
		{protocol.SourceInvites, nil, true},
		{"", nil, false},
	}
	for _, c := range cases {
		got, ok := m.choicesFor(protocol.Arg{Source: c.source})
		if ok != c.ok || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v,%v want %v,%v", c.source, got, ok, c.want, c.ok)
		}
	}
}

var takeArgs = []protocol.Arg{{Name: "item", Kind: protocol.ArgRest, Source: protocol.SourceRoomItems}}

func TestFormOffersLiveChoicesAndSends(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link)
	m.world.state.Room = world.Room{Items: []string{"item.herbs", "item.key"}}

	m.openForm([]string{"TAKE"}, takeArgs)
	if m.menu.form == nil || !reflect.DeepEqual(m.menu.form.choices(), []string{"item.herbs", "item.key"}) {
		t.Fatalf("form = %+v", m.menu.form)
	}

	m.updateForm(keyEnter) // first choice
	want := []world.Request{{Name: "TAKE", Args: []string{"item.herbs"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestFormDoesNotOpenWithoutChoice(t *testing.T) {
	m := menuModelT(&fakeLink{}) // no LOOK yet: empty room
	m.openForm([]string{"TAKE"}, takeArgs)
	if m.menu.form != nil {
		t.Fatal("no form must open when there is nothing to choose")
	}
	if m.message == "" {
		t.Fatal("the player must be told why")
	}
}

func TestFormKeepsFreeTextWithoutSource(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.openForm([]string{"CHAT", "ROOM"}, []protocol.Arg{{Name: "message", Kind: protocol.ArgRest}})
	if m.menu.form == nil || m.menu.form.choices() != nil {
		t.Fatalf("an argument without source must stay a free text input: %+v", m.menu.form)
	}
}

func TestDropMenuOffersInventory(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link)
	m.world.state.Inventory = []string{"item.herbs"}

	m.openForm([]string{"DROP"}, []protocol.Arg{{Name: "item", Kind: protocol.ArgRest, Source: protocol.SourceInventory}})
	m.updateForm(keyEnter)

	want := []world.Request{{Name: "DROP", Args: []string{"item.herbs"}}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestSessionEndedQuitsTheProgram(t *testing.T) {
	m := menuModelT(&fakeLink{})
	_, cmd := m.Update(worldEventMsg{ev: world.SessionEnded{}})
	if cmd == nil {
		t.Fatal("a quit command was expected")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("the command must produce tea.QuitMsg")
	}
}

func TestQuitArmsTheDeadline(t *testing.T) {
	link := &fakeLink{}
	m := menuModelT(link)
	m.sendPath([]string{"QUIT"}, nil)

	if m.quitDeadline.IsZero() {
		t.Fatal("QUIT must arm the leave deadline")
	}
	want := []world.Request{{Name: "QUIT"}}
	if !reflect.DeepEqual(link.sent, want) {
		t.Fatalf("sent %v, want %v", link.sent, want)
	}
}

func TestOtherCommandsDoNotArmTheDeadline(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.sendPath([]string{"WHO"}, nil)
	if !m.quitDeadline.IsZero() {
		t.Fatal("only QUIT may arm the deadline")
	}
}

func TestQuitDue(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name     string
		deadline time.Time
		want     bool
	}{
		{"no QUIT requested", time.Time{}, false},
		{"still waiting", now.Add(time.Second), false},
		{"deadline passed", now.Add(-time.Second), true},
	}
	for _, c := range cases {
		m := model{quitDeadline: c.deadline}
		if got := m.quitDue(now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestChoicesForInvites(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.world.state.Invites = []string{"alice", "bob"}

	got, ok := m.choicesFor(protocol.Arg{Source: protocol.SourceInvites})
	if !ok || !reflect.DeepEqual(got, []string{"alice", "bob"}) {
		t.Fatalf("got %v, %v", got, ok)
	}

	m.world.state.Invites = nil
	got, ok = m.choicesFor(protocol.Arg{Source: protocol.SourceInvites})
	if !ok || len(got) != 0 {
		t.Fatalf("no invitation: want an empty known list, got %v, %v", got, ok)
	}
}

func TestFormOffersTheInvitations(t *testing.T) {
	m := menuModelT(&fakeLink{})
	m.world.state.Invites = []string{"alice", "bob"}
	m.openForm([]string{"GROUP", "JOIN"}, []protocol.Arg{{Name: "leader-name", Kind: protocol.ArgWord, Source: protocol.SourceInvites}})
	if m.menu.form == nil {
		t.Fatal("the form should be open")
	}
	if got := m.menu.form.choices(); !reflect.DeepEqual(got, []string{"alice", "bob"}) {
		t.Fatalf("got %v, want the two inviting leaders", got)
	}
}

func TestOpenFormExplainsAnEmptyList(t *testing.T) {
	m := menuModelT(&fakeLink{})
	arg := protocol.Arg{Name: "leader-name", Kind: protocol.ArgWord, Source: protocol.SourceInvites}

	m.openForm([]string{"GROUP", "JOIN"}, []protocol.Arg{arg})
	if m.menu.form != nil {
		t.Fatal("no form can open without anything to choose")
	}
	if want := "GROUP JOIN: no invitation received"; m.message != want {
		t.Fatalf("message %q, want %q", m.message, want)
	}
}
