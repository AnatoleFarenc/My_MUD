package cli

import (
	"testing"
	"reflect"

	"tap/src/protocol"
	"tap/src/world"
)

func menuModelT(link *fakeLink, cmds ...protocol.Command) model {
	m := model{link: link, focus: focusMenu}
	m.menu.levels = []menuLevel{{items: cmds}}
	return m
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