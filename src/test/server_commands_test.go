package server_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"tap/src/server"
)

func connectClient(t *testing.T, addr, name string) *testConn {
	t.Helper()
	c := dialTestClient(t, addr)
	if got := c.readLine(); got != server.Greeting {
		t.Fatalf("%s greeting = %q", name, got)
	}
	c.send("CONNECT " + name + "\n")
	if got := c.readLine(); got != "OK connected\n" {
		t.Fatalf("%s connect = %q", name, got)
	}
	if got := c.readLine(); !strings.HasPrefix(got, "EVT STATS players=") {
		t.Fatalf("%s stats = %q", name, got)
	}
	return c
}

func TestLookTakeDropInventoryAndTalk(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// LOOK returns valid RFC 5.1.2 JSON with sorted players and no nulls.
	alice.send("LOOK\n")
	lookLine := alice.readLine()
	if !strings.HasPrefix(lookLine, "OK ") || strings.Contains(lookLine, "null") {
		t.Fatalf("unexpected LOOK = %q", lookLine)
	}
	var look server.LookData
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(lookLine, "OK "))), &look); err != nil {
		t.Fatalf("LOOK JSON decode: %v", err)
	}
	if look.Room.ID != "loc.lobby" || !slices.Equal(look.Players, []string{"alice", "bob"}) {
		t.Fatalf("LOOK data = %+v", look)
	}
	if !slices.Equal(look.Items, []string{"item.chrysanthemum"}) || !slices.Equal(look.NPCs, []string{"npc.lake"}) {
		t.Fatalf("LOOK entities = items:%v npcs:%v", look.Items, look.NPCs)
	}
	if got := alice.readLine(); got != "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 2.50 2.50\n" {
		t.Fatalf("LOOK item spawn = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM NPC SPAWN npc.lake lake 3.50 2.50\n" {
		t.Fatalf("LOOK npc spawn = %q", got)
	}

	// Extra arg on LOOK/INVENTORY -> ERR 400 BAD_REQUEST.
	alice.send("LOOK extra\n")
	if got := alice.readLine(); got != "ERR 400 BAD_REQUEST\n" {
		t.Fatalf("LOOK extra = %q", got)
	}

	// Empty inventory is [].
	alice.send("INVENTORY\n")
	if got := alice.readLine(); got != "OK []\n" {
		t.Fatalf("empty INVENTORY = %q", got)
	}

	// TAKE by multi-word display name; bob cannot duplicate it and both see ITEM GONE.
	alice.send("TAKE White Chrysanthemums\n")
	if got := alice.readLine(); got != "OK taken=item.chrysanthemum\n" {
		t.Fatalf("TAKE = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM ITEM GONE item.chrysanthemum\n" {
		t.Fatalf("alice TAKE evt = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM ITEM GONE item.chrysanthemum\n" {
		t.Fatalf("bob TAKE evt = %q", got)
	}
	bob.send("TAKE item.chrysanthemum\n")
	if got := bob.readLine(); got != "ERR 404 ITEM_NOT_FOUND\n" {
		t.Fatalf("duplicate TAKE = %q", got)
	}
	alice.send("INVENTORY\n")
	if got := alice.readLine(); got != "OK [\"item.chrysanthemum\"]\n" {
		t.Fatalf("INVENTORY = %q", got)
	}

	// DROP by canonical ID broadcasts ITEM SPAWN to both; second DROP fails.
	alice.send("DROP item.chrysanthemum\n")
	if got := alice.readLine(); got != "OK dropped=item.chrysanthemum\n" {
		t.Fatalf("DROP = %q", got)
	}
	wantSpawn := "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 1.50 1.50\n"
	if got := alice.readLine(); got != wantSpawn {
		t.Fatalf("alice DROP evt = %q", got)
	}
	if got := bob.readLine(); got != wantSpawn {
		t.Fatalf("bob DROP evt = %q", got)
	}
	alice.send("DROP item.chrysanthemum\n")
	if got := alice.readLine(); got != "ERR 404 ITEM_NOT_IN_INVENTORY\n" {
		t.Fatalf("second DROP = %q", got)
	}

	// TALK by multi-word name returns plain text (strict RFC 5.4.4, not JSON).
	alice.send("TALK Presence of the Lake\n")
	talkLine := alice.readLine()
	if !strings.HasPrefix(talkLine, "OK ") || strings.HasPrefix(talkLine, "OK {") {
		t.Fatalf("TALK should be plain text RFC 5.4.4, got %q", talkLine)
	}
	alice.send("TALK nobody\n")
	if got := alice.readLine(); got != "ERR 404 NPC_NOT_FOUND\n" {
		t.Fatalf("TALK missing = %q", got)
	}
}

func TestMovePresenceScoping(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	charlie := connectClient(t, addr, "charlie")
	_ = alice.readLine() // ENTER charlie
	_ = alice.readLine() // STATS 3
	_ = bob.readLine()   // ENTER charlie
	_ = bob.readLine()   // STATS 3

	// Invalid direction and bad syntax.
	alice.send("MOVE east\n")
	if got := alice.readLine(); got != "ERR 301 NO_EXIT\n" {
		t.Fatalf("MOVE east = %q", got)
	}
	alice.send("MOVE\n")
	if got := alice.readLine(); got != "ERR 400 BAD_REQUEST\n" {
		t.Fatalf("MOVE empty = %q", got)
	}

	// Move charlie to loc.corridor first.
	charlie.send("MOVE north\n")
	if got := charlie.readLine(); got != "OK room=loc.corridor\n" {
		t.Fatalf("charlie MOVE = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM PRESENCE LEAVE charlie\n" {
		t.Fatalf("alice saw = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM PRESENCE LEAVE charlie\n" {
		t.Fatalf("bob saw = %q", got)
	}

	// Move alice to loc.corridor: bob (lobby) gets LEAVE, charlie (corridor) gets ENTER.
	alice.send("MOVE north\n")
	if got := alice.readLine(); got != "OK room=loc.corridor\n" {
		t.Fatalf("alice MOVE = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM PRESENCE LEAVE alice\n" {
		t.Fatalf("bob should get LEAVE, got %q", got)
	}
	if got := charlie.readLine(); got != "EVT ROOM PRESENCE ENTER alice\n" {
		t.Fatalf("charlie should get ENTER, got %q", got)
	}

	// LOOK in loc.corridor lists alice and charlie (not bob).
	alice.send("LOOK\n")
	lookLine := alice.readLine()
	var look server.LookData
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(lookLine, "OK "))), &look); err != nil {
		t.Fatalf("LOOK decode: %v", err)
	}
	if look.Room.ID != "loc.corridor" || !slices.Equal(look.Players, []string{"alice", "charlie"}) {
		t.Fatalf("corridor LOOK = %+v", look)
	}
}

func TestEntityEventsDropAtPlayerPosAndDisconnectRespawn(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// Alice takes item, walks to (4.75, 6.25), and drops it -> both see ITEM SPAWN at (4.75, 6.25).
	alice.send("TAKE item.chrysanthemum\n")
	if got := alice.readLine(); got != "OK taken=item.chrysanthemum\n" {
		t.Fatalf("TAKE = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM ITEM GONE item.chrysanthemum\n" {
		t.Fatalf("alice ITEM GONE = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM ITEM GONE item.chrysanthemum\n" {
		t.Fatalf("bob ITEM GONE = %q", got)
	}

	alice.send("WALK 4.75 6.25\n")
	if got := bob.readLine(); got != "EVT ROOM POS alice 4.75 6.25\n" {
		t.Fatalf("bob WALK POS = %q", got)
	}

	alice.send("DROP item.chrysanthemum\n")
	if got := alice.readLine(); got != "OK dropped=item.chrysanthemum\n" {
		t.Fatalf("DROP = %q", got)
	}
	wantDrop := "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 4.75 6.25\n"
	if got := alice.readLine(); got != wantDrop {
		t.Fatalf("alice DROP SPAWN = %q", got)
	}
	if got := bob.readLine(); got != wantDrop {
		t.Fatalf("bob DROP SPAWN = %q", got)
	}

	// Alice takes item again, walks to (7.00, 8.50), then disconnects -> bob sees ITEM SPAWN at last pos + LEAVE.
	alice.send("TAKE item.chrysanthemum\n")
	_ = alice.readLine() // OK taken
	_ = alice.readLine() // ITEM GONE
	_ = bob.readLine()   // ITEM GONE

	alice.send("WALK 7.00 8.50\n")
	_ = bob.readLine() // POS

	alice.send("QUIT\n")
	if got := alice.readLine(); got != "OK bye\n" {
		t.Fatalf("QUIT = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 7.00 8.50\n" {
		t.Fatalf("bob disconnect ITEM SPAWN = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM PRESENCE LEAVE alice\n" {
		t.Fatalf("bob disconnect LEAVE = %q", got)
	}
}
