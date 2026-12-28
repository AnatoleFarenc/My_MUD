package netlink

import (
	"bufio"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"tap/src/protocol"
	"tap/src/world"
)

// fakeServer greets, reads one line (the CONNECT) and answers with reply.
func fakeServer(t *testing.T, reply string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		fmt.Fprint(c, "OK hello proto=1\n")
		bufio.NewReader(c).ReadString('\n')
		fmt.Fprint(c, reply)
	}()
	return ln.Addr().String()
}

func TestConnectOK(t *testing.T) {
	l, err := Connect(fakeServer(t, "OK connected\n"), "anate")
	if err != nil {
		t.Fatal(err)
	}
	l.conn.Close()
}

func TestConnectNameInUse(t *testing.T) {
	_, err := Connect(fakeServer(t, "ERR 201 NAME_IN_USE\n"), "anate")
	if err == nil || !strings.Contains(err.Error(), "201") {
		t.Fatalf("want a 201 error, got %v", err)
	}
}

func TestConnectBadName(t *testing.T) {
	_, err := Connect("127.0.0.1:1", "two words")
	if err == nil || !strings.Contains(err.Error(), "invalid username") {
		t.Fatalf("want an invalid username error, got %v", err)
	}
}

func TestPendingFollowsReplies(t *testing.T) {
	l := &NetLink{outbox: make(chan string, 8)}
	l.Send(world.Request{Name: "LOOK"})
	l.Send(world.Request{Name: "WALK", Args: []string{"1.00", "2.00"}}) // never answered
	l.Send(world.Request{Name: "TAKE", Args: []string{"k1"}})

	for _, want := range []string{"LOOK", quietMark + "WHO", "TAKE", ""} {
		if got, _ := l.popReply(false); got != want {
			t.Fatalf("popReply() = %q, want %q", got, want)
		}
	}
}

func TestDroppedLineIsNotPending(t *testing.T) {
	l := &NetLink{outbox: make(chan string, 1)}
	l.Send(world.Request{Name: "LOOK"})
	l.Send(world.Request{Name: "WHO"}) // outbox full: dropped
	if got := l.popPending(); got != "LOOK" {
		t.Fatalf("popPending() = %q, want LOOK", got)
	}
	if got := l.popPending(); got != "" {
		t.Fatalf("a dropped line must not wait for a reply, got %q", got)
	}
}

func TestTranslate(t *testing.T) {
	for _, c := range []struct {
		name string
		msg  protocol.Message
		cmd  string
		want []world.Event
	}{
		{"ok with data", protocol.OKMsg{Data: "room=loc.alley1"}, "MOVE",
			append(notice("MOVE: room=loc.alley1"), world.RoomChanged{ID: "loc.alley1"})},
		{"ok without data", protocol.OKMsg{}, "TAKE", notice("TAKE: ok")},
		{"ok nobody asked for", protocol.OKMsg{Data: "x"}, "", nil},
		{"error", protocol.ErrMsg{Code: 301, Text: "NO_EXIT"}, "MOVE", noticeErr("MOVE: error 301 NO_EXIT")},
		{"error without command", protocol.ErrMsg{Code: 400, Text: "INVALID_COMMAND"}, "", noticeErr("error 400 INVALID_COMMAND")},
		{"room chat", protocol.EvtMsg{Type: protocol.EventRoom, Name: "CHAT", Args: "SERVER hi"}, "",
			[]world.Event{world.Chat{Scope: "ROOM", From: "SERVER", Text: "hi"}}},
		{"global chat", protocol.EvtMsg{Type: protocol.EventGlobal, Name: "CHAT", Args: "alice hello all"}, "",
			[]world.Event{world.Chat{Scope: "GLOBAL", From: "alice", Text: "hello all"}}},
		{"presence", protocol.EvtMsg{Type: protocol.EventRoom, Name: "PRESENCE", Args: "alice joined"}, "", notice("[room] PRESENCE alice joined")},
		{"stats update the player count silently", protocol.EvtMsg{Type: protocol.EventStats, Args: "players=3"}, "", []world.Event{world.OnlineCounted{N: 3}}},
		{"ok to chat is silent", protocol.OKMsg{}, "CHAT", nil},
		{"position of a player", protocol.EvtMsg{Type: protocol.EventRoom, Name: "POS", Args: "bob 4.75 1.50"}, "",
			[]world.Event{world.EntityMoved{ID: "bob", X: 4.75, Y: 1.5}}},
		{"broken position is ignored", protocol.EvtMsg{Type: protocol.EventRoom, Name: "POS", Args: "bob x y"}, "", nil},
		{"leave removes the player", protocol.EvtMsg{Type: protocol.EventRoom, Name: "PRESENCE", Args: "LEAVE bob"}, "",
			[]world.Event{world.Notice{Text: "[room] PRESENCE LEAVE bob"}, world.EntityLeft{ID: "bob"}}},
		{"item spawn", protocol.EvtMsg{Type: protocol.EventRoom, Name: "ITEM", Args: "SPAWN item.herbs herbs 3.50 5.50"}, "",
			[]world.Event{world.ItemSpawned{ID: "item.herbs", Kind: "herbs", X: 3.5, Y: 5.5}}},
		{"item gone", protocol.EvtMsg{Type: protocol.EventRoom, Name: "ITEM", Args: "GONE item.herbs"}, "",
			[]world.Event{world.ItemGone{ID: "item.herbs"}}},
		{"npc spawn", protocol.EvtMsg{Type: protocol.EventRoom, Name: "NPC", Args: "SPAWN npc.baker baker 6.50 5.50"}, "",
			[]world.Event{world.NPCSpawned{ID: "npc.baker", Kind: "baker", X: 6.5, Y: 5.5}}},
		{"npc gone", protocol.EvtMsg{Type: protocol.EventRoom, Name: "NPC", Args: "GONE npc.baker"}, "",
			[]world.Event{world.NPCGone{ID: "npc.baker"}}},
		{"broken spawn is ignored", protocol.EvtMsg{Type: protocol.EventRoom, Name: "NPC", Args: "SPAWN npc.baker baker x y"}, "", nil},
		{"unknown verb is ignored", protocol.EvtMsg{Type: protocol.EventRoom, Name: "ITEM", Args: "MOVE item.herbs"}, "", nil},
	} {
		if got := translate(c.msg, c.cmd); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %#v, want %#v", c.name, got, c.want)
		}
	}
}

func TestTranslateMarksErrors(t *testing.T) {
	errMsg, err := protocol.Parse("ERR 301 NO_EXIT")
	if err != nil {
		t.Fatal(err)
	}
	okMsg, err := protocol.Parse("OK")
	if err != nil {
		t.Fatal(err)
	}

	evs := translate(errMsg, "MOVE")
	if len(evs) != 1 {
		t.Fatalf("ERR gave %d events, want 1", len(evs))
	}
	n, ok := evs[0].(world.Notice)
	if !ok || !n.Error {
		t.Fatalf("ERR must give a Notice with Error=true, got %#v", evs[0])
	}

	evs = translate(okMsg, "TAKE")
	if len(evs) != 1 {
		t.Fatalf("OK gave %d events, want 1", len(evs))
	}
	n, ok = evs[0].(world.Notice)
	if !ok || n.Error {
		t.Fatalf("OK must give a Notice with Error=false, got %#v", evs[0])
	}
}

// nextNotice waits for the next event and returns its text.
func nextNotice(t *testing.T, l *NetLink) string {
	t.Helper()
	select {
	case ev := <-l.Events():
		n, ok := ev.(world.Notice)
		if !ok {
			t.Fatalf("event %#v is not a Notice", ev)
		}
		return n.Text
	case <-time.After(time.Second):
		t.Fatal("no event received")
	}
	return ""
}

func TestWalkIsCoalesced(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	lines := make(chan string, 64)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		sc := bufio.NewScanner(c)
		fmt.Fprint(c, "OK hello proto=1\n")
		sc.Scan() // CONNECT
		fmt.Fprint(c, "OK connected\n")
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()

	l, err := Connect(ln.Addr().String(), "anate")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	for i := 0; i < 20; i++ {
		l.Send(world.Request{Name: "WALK", Args: []string{fmt.Sprintf("%d.00", i), "5.00"}})
	}
	time.Sleep(450 * time.Millisecond) // two or three ticks

	var got []string
	for len(lines) > 0 {
		got = append(got, <-lines)
	}
	if len(got) == 0 || len(got) > 3 {
		t.Fatalf("20 WALK in a burst gave %d lines, want 1 to 3: %v", len(got), got)
	}
	if last := got[len(got)-1]; last != "WALK 19.00 5.00" {
		t.Fatalf("last line = %q, the newest position must win", last)
	}
}

func TestWireLineStripsControlCharacters(t *testing.T) {
	cases := []struct {
		req  world.Request
		want string
	}{
		{world.Request{Name: "LOOK"}, "LOOK"},
		{world.Request{Name: "GROUP", Args: []string{"CREATE"}}, "GROUP CREATE"},
		{world.Request{Name: "CHAT", Args: []string{"ROOM", "hello all"}}, "CHAT ROOM hello all"},
		{world.Request{Name: "CHAT", Args: []string{"ROOM", "hi\nQUIT"}}, "CHAT ROOM hiQUIT"},
		{world.Request{Name: "TAKE", Args: []string{"a\r\nb\tc"}}, "TAKE abc"},
	}
	for _, c := range cases {
		if got := wireLine(c.req); got != c.want {
			t.Errorf("wireLine(%v) = %q, want %q", c.req, got, c.want)
		}
	}
}

func TestTranslateStatusAndOnline(t *testing.T) {
	cases := []struct {
		name string
		msg  protocol.Message
		cmd  string
		want []world.Event
	}{
		{"status", protocol.OKMsg{Data: `{"hp": 80, "max_hp": 100, "status": "healthy"}`}, "STATUS",
			[]world.Event{world.Notice{Text: "STATUS: 80/100 healthy"}, world.VitalsUpdated{HP: 80, MaxHP: 100, Condition: "healthy"}}},
		{"status without max_hp", protocol.OKMsg{Data: `{"hp": 80}`}, "STATUS",
			[]world.Event{world.Notice{Text: "STATUS: unreadable reply", Error: true}}},
		{"status not json", protocol.OKMsg{Data: `fine`}, "STATUS",
			[]world.Event{world.Notice{Text: "STATUS: unreadable reply", Error: true}}},
		{"who", protocol.OKMsg{Data: "players=3"}, "WHO",
			[]world.Event{world.Notice{Text: "WHO: players=3"}, world.OnlineCounted{N: 3}}},
		{"who unreadable keeps the plain notice", protocol.OKMsg{Data: "players=many"}, "WHO",
			[]world.Event{world.Notice{Text: "WHO: players=many"}}},
		{"stats event is silent", protocol.EvtMsg{Type: protocol.EventStats, Args: "players=4"}, "",
			[]world.Event{world.OnlineCounted{N: 4}}},
		{"stats event unreadable", protocol.EvtMsg{Type: protocol.EventStats, Args: "players=-1"}, "", nil},
	}
	for _, c := range cases {
		if got := translate(c.msg, c.cmd); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

func TestTalkGivesADialogue(t *testing.T) {
	evs := translate(protocol.OKMsg{Data: "Welcome, traveller."}, "TALK baker")
	var got world.Dialogue
	for _, ev := range evs {
		if d, ok := ev.(world.Dialogue); ok {
			got = d
		}
	}
	if got.NPC != "baker" || got.Text != "Welcome, traveller." {
		t.Fatalf("dialogue = %+v", got)
	}
}

func TestParseEntityEvents(t *testing.T) {
	for _, line := range []string{
		"EVT ROOM ITEM SPAWN item.herbs herbs 3.50 5.50",
		"EVT ROOM ITEM GONE item.herbs",
		"EVT ROOM NPC SPAWN npc.baker baker 6.50 5.50",
		"EVT ROOM NPC GONE npc.baker",
	} {
		m, err := protocol.Parse(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if len(translate(m, "")) != 1 {
			t.Errorf("%q must give exactly one event", line)
		}
	}
}
