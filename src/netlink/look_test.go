package netlink

import (
	"reflect"
	"strings"
	"testing"

	"tap/src/protocol"
	"tap/src/world"
)

const lookJSON = `{"room":{"id":"loc.lobby","name":"The Still Lobby","description":"A grey hall.","exits":{"north":"loc.corridor"}},"players":["anate","bob"],"items":["item.chrysanthemum"],"npcs":["npc.lake"]}`

func TestTranslateLook(t *testing.T) {
	got := translate(protocol.OKMsg{Data: lookJSON}, "LOOK")
	want := []world.Event{world.RoomLooked{Room: world.Room{
		ID: "loc.lobby", Name: "The Still Lobby", Description: "A grey hall.",
		Exits:   map[string]string{"north": "loc.corridor"},
		Players: []string{"anate", "bob"},
		Items:   []string{"item.chrysanthemum"},
		NPCs:    []string{"npc.lake"},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestTranslateLookBrokenJSON(t *testing.T) {
	for _, data := range []string{"", "not json", `{"room":{}}`} {
		got := translate(protocol.OKMsg{Data: data}, "LOOK")
		n, ok := got[0].(world.Notice)
		if len(got) != 1 || !ok || !n.Error {
			t.Fatalf("data %q: want one error notice, got %#v", data, got)
		}
	}
}

func TestTranslateRoomEvents(t *testing.T) {
	cases := []struct {
		name string
		msg  protocol.Message
		cmd  string
		want []world.Event
	}{
		{"move confirmed", protocol.OKMsg{Data: "room=loc.corridor"}, "MOVE",
			[]world.Event{world.Notice{Text: "MOVE: room=loc.corridor"}, world.RoomChanged{ID: "loc.corridor"}}},
		{"move reply without a room", protocol.OKMsg{Data: "x"}, "MOVE",
			[]world.Event{world.Notice{Text: "MOVE: x"}}},
		{"player enters", protocol.EvtMsg{Type: protocol.EventRoom, Name: "PRESENCE", Args: "ENTER bob"}, "",
			[]world.Event{world.Notice{Text: "[room] PRESENCE ENTER bob"}, world.PlayerEntered{ID: "bob"}}},
		{"player leaves", protocol.EvtMsg{Type: protocol.EventRoom, Name: "PRESENCE", Args: "LEAVE bob"}, "",
			[]world.Event{world.Notice{Text: "[room] PRESENCE LEAVE bob"}, world.EntityLeft{ID: "bob"}}},
	}
	for _, c := range cases {
		if got := translate(c.msg, c.cmd); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

func TestTranslateInventoryEvents(t *testing.T) {
	cases := []struct {
		name string
		msg  protocol.Message
		cmd  string
		want []world.Event
	}{
		{"inventory", protocol.OKMsg{Data: `["item.herbs", "item.loaf_bread"]`}, "INVENTORY",
			[]world.Event{world.Notice{Text: "INVENTORY: item.herbs, item.loaf_bread"}, world.InventoryListed{Items: []string{"item.herbs", "item.loaf_bread"}}}},
		{"empty inventory", protocol.OKMsg{Data: `[]`}, "INVENTORY",
			[]world.Event{world.Notice{Text: "INVENTORY: empty"}, world.InventoryListed{Items: []string{}}}},
		{"unreadable inventory", protocol.OKMsg{Data: `nope`}, "INVENTORY",
			[]world.Event{world.Notice{Text: "INVENTORY: unreadable reply", Error: true}}},
		{"taken", protocol.OKMsg{Data: "taken=item.herbs"}, "TAKE",
			[]world.Event{world.Notice{Text: "TAKE: taken=item.herbs"}, world.ItemTaken{ID: "item.herbs"}}},
		{"dropped", protocol.OKMsg{Data: "dropped=item.herbs"}, "DROP",
			[]world.Event{world.Notice{Text: "DROP: dropped=item.herbs"}, world.ItemDropped{ID: "item.herbs"}}},
	}
	for _, c := range cases {
		if got := translate(c.msg, c.cmd); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

func TestTranslateQuit(t *testing.T) {
	got := translate(protocol.OKMsg{Data: "bye"}, "QUIT")
	want := []world.Event{world.Notice{Text: "QUIT: bye"}, world.SessionEnded{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestPrintable(t *testing.T) {
	long := strings.Repeat("a", maxShown+50)
	cases := []struct{ name, in, want string }{
		{"plain", "WHAT IS THIS", "WHAT IS THIS"},
		{"control characters are removed", "EVT \x1b[2J ROOM \x07x\r", "EVT [2J ROOM x"},
		{"blank line", "  \r", ""},
		{"long line is capped", long, strings.Repeat("a", maxShown) + "..."},
	}
	for _, c := range cases {
		if got := printable(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestUnparsedServerLineIsShown(t *testing.T) {
	l, err := Connect(fakeServer(t, "OK connected\nWHAT IS THIS\n\nEVT NOPE x\n"), "anate")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, want := range []string{"? WHAT IS THIS", "? EVT NOPE x"} { // the blank line shows nothing
		if got := nextNotice(t, l); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
