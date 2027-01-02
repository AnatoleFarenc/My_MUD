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

func TestTranslateNPCReplies(t *testing.T) {
	cases := []struct {
		name string
		msg  protocol.Message
		cmd  string
		want []world.Event
	}{
		{"attack", protocol.OKMsg{Data: `{"attacker_hp": 80, "target_hp": 15, "damage": 10, "status": "combat"}`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: damage 10, you 80 hp, target 15 hp, combat"}, world.HPChanged{HP: 80, Condition: "combat"}}},
		{"attack without our hp changes nothing", protocol.OKMsg{Data: `{"damage": 3}`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: damage 3"}}},
		{"attack with zero hp is kept", protocol.OKMsg{Data: `{"attacker_hp": 0}`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: you 0 hp"}, world.HPChanged{HP: 0}}},
		{"attack empty object is shown as it came", protocol.OKMsg{Data: `{}`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: {}"}}},
		{"attack not json is shown as it came", protocol.OKMsg{Data: `You hit the goblin`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: You hit the goblin"}}},
		{"death sends the player to the respawn room", protocol.OKMsg{Data: `{"attacker_hp": 100, "damage": 30, "status": "healthy", "respawn_room": "loc.lobby"}`}, "ATTACK",
			[]world.Event{world.Notice{Text: "ATTACK: damage 30, you 100 hp, healthy"}, world.HPChanged{HP: 100, Condition: "healthy"}, world.RoomChanged{ID: "loc.lobby"}}},
		{"quest", protocol.OKMsg{Data: `{"quest_id": "fetch_herbs", "description": "Bring me 3 healing herbs", "reward": "gold_coin", "status": "available"}`}, "QUEST",
			[]world.Event{world.Notice{Text: "QUEST fetch_herbs [available]: Bring me 3 healing herbs (reward: gold_coin)"}}},
		{"quest with few fields", protocol.OKMsg{Data: `{"quest_id": "q1"}`}, "QUEST",
			[]world.Event{world.Notice{Text: "QUEST q1"}}},
		{"quest not json", protocol.OKMsg{Data: `Go fetch me herbs`}, "QUEST",
			[]world.Event{world.Notice{Text: "QUEST: Go fetch me herbs"}}},
		{"quests", protocol.OKMsg{Data: `[{"quest_id": "fetch_herbs", "status": "active", "progress": "1/3"}, {"quest_id": "defeat_goblin", "status": "completed"}]`}, "QUESTS",
			[]world.Event{world.Notice{Text: "QUESTS fetch_herbs [active] 1/3"}, world.Notice{Text: "QUESTS defeat_goblin [completed]"}}},
		{"no quests", protocol.OKMsg{Data: `[]`}, "QUESTS",
			[]world.Event{world.Notice{Text: "QUESTS: none"}}},
		{"quests not a list", protocol.OKMsg{Data: `none yet`}, "QUESTS",
			[]world.Event{world.Notice{Text: "QUESTS: none yet"}}},
	}
	for _, c := range cases {
		if got := translate(c.msg, c.cmd); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

func TestTranslateGroup(t *testing.T) {
	ok := func(data string) protocol.Message { return protocol.OKMsg{Data: data} }
	evt := func(name, args string) protocol.Message {
		return protocol.EvtMsg{Type: protocol.EventGroup, Name: name, Args: args}
	}
	last := func(evs []world.Event) world.Event {
		if len(evs) == 0 {
			return nil
		}
		return evs[len(evs)-1]
	}
	tests := []struct {
		name string
		msg  protocol.Message
		cmd  string
		want world.Event
	}{
		{"create", ok("group=g1"), "GROUP CREATE", world.GroupJoined{ID: "g1"}},
		{"join", ok("group=g2"), "GROUP JOIN", world.GroupJoined{ID: "g2"}},
		{"leave", ok(""), "GROUP LEAVE", world.GroupLeft{}},
		{"invite reply changes nothing", ok(""), "GROUP INVITE", world.Notice{Text: "GROUP INVITE: ok"}},
		{"create without id", ok(""), "GROUP CREATE", world.Notice{Text: "GROUP CREATE: ok"}},
		{"invitation", evt("INVITE", "alice"), "", world.GroupInvited{Leader: "alice"}},
		{"member joins", evt("JOIN", "bob"), "", world.MemberJoined{Name: "bob"}},
		{"member leaves", evt("LEAVE", "bob"), "", world.MemberLeft{Name: "bob"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := last(translate(tc.msg, tc.cmd)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if evs := translate(evt("JOIN", ""), ""); len(evs) != 1 {
		t.Fatalf("an event without a name keeps only its journal line, got %#v", evs)
	}
}

func TestPendingName(t *testing.T) {
	cases := map[string]world.Request{
		"GROUP LEAVE": {Name: "GROUP", Args: []string{"leave"}},
		"GROUP JOIN":  {Name: "GROUP", Args: []string{"JOIN", "alice"}},
		"GROUP":       {Name: "GROUP"},
		"LOOK":        {Name: "LOOK"},
	}
	for want, r := range cases {
		if got := pendingName(r); got != want {
			t.Errorf("pendingName(%v) = %q, want %q", r, got, want)
		}
	}
}

func TestTranslateUse(t *testing.T) {
	got := translate(protocol.OKMsg{Data: "used=item.health_potion"}, "USE")
	want := []world.Event{world.Notice{Text: "USE: used=item.health_potion"}, world.ItemUsed{ID: "item.health_potion"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	// An unexpected reply falls back to the generic journal line.
	got = translate(protocol.OKMsg{Data: "done"}, "USE")
	if !reflect.DeepEqual(got, []world.Event{world.Notice{Text: "USE: done"}}) {
		t.Fatalf("fallback: %#v", got)
	}
}
