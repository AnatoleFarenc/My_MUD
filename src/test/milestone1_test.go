package server_test

import (
	"encoding/json"
	"io"
	"net"
	"slices"
	"strings"
	"testing"

	"tap/src/server"
)

// TestMilestone1VerticalSlice verifies the full Vertical Slice acceptance scenario end-to-end.
func TestMilestone1VerticalSlice(t *testing.T) {
	addr, outBuf, _, cleanup := startTestServer(t)

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// 1. alice runs LOOK.
	alice.send("LOOK\n")
	if got := alice.readLine(); !strings.HasPrefix(got, "OK ") || !strings.Contains(got, `"loc.lobby"`) {
		t.Fatalf("alice LOOK = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 2.50 2.50\n" {
		t.Fatalf("alice LOOK item spawn = %q", got)
	}
	if got := alice.readLine(); got != "EVT ROOM NPC SPAWN npc.lake lake 3.50 2.50\n" {
		t.Fatalf("alice LOOK npc spawn = %q", got)
	}

	// 2. alice takes item -> disappears from LOOK and shows up in INVENTORY.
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
	alice.send("LOOK\n")
	var look server.LookData
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(alice.readLine(), "OK "))), &look); err != nil {
		t.Fatalf("LOOK decode: %v", err)
	}
	if len(look.Items) != 0 {
		t.Fatalf("expected empty room items after TAKE, got %v", look.Items)
	}
	if got := alice.readLine(); got != "EVT ROOM NPC SPAWN npc.lake lake 3.50 2.50\n" {
		t.Fatalf("alice second LOOK npc spawn = %q", got)
	}
	alice.send("INVENTORY\n")
	if got := alice.readLine(); got != "OK [\"item.chrysanthemum\"]\n" {
		t.Fatalf("INVENTORY = %q", got)
	}

	// 3. alice talks to NPC.
	alice.send("TALK Presence of the Lake\n")
	if got := alice.readLine(); !strings.HasPrefix(got, "OK ") {
		t.Fatalf("TALK = %q", got)
	}

	// 4. alice moves north -> bob receives LEAVE.
	alice.send("MOVE north\n")
	if got := alice.readLine(); got != "OK room=loc.corridor\n" {
		t.Fatalf("MOVE = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM PRESENCE LEAVE alice\n" {
		t.Fatalf("bob LEAVE = %q", got)
	}

	// 5. Abrupt disconnect of bob -> server stays healthy and logs everything.
	_ = bob.Close()
	if got := alice.readLine(); got != "EVT STATS players=1\n" {
		t.Fatalf("alice STATS after bob killed = %q", got)
	}

	cleanup()
	logs := outBuf.String()
	for _, want := range []string{`"client_connect"`, `"command"`, `"world_event"`, `"client_disconnect"`} {
		if !strings.Contains(logs, want) {
			t.Fatalf("expected %s in server JSON logs", want)
		}
	}
}

func TestWalkBroadcastCorrectionAndNoReply(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// Valid WALK sends NO OK/ERR to alice and broadcasts EVT ROOM POS to bob.
	alice.send("WALK 2.50 3.25\n")
	if got := bob.readLine(); got != "EVT ROOM POS alice 2.50 3.25\n" {
		t.Fatalf("bob WALK pos = %q", got)
	}

	// Next command from alice gets its own reply directly (proving WALK sent no OK).
	alice.send("INVENTORY\n")
	if got := alice.readLine(); got != "OK []\n" {
		t.Fatalf("alice reply after WALK = %q", got)
	}

	// Out-of-bounds WALK triggers a correction EVT ROOM POS back to alice (and no ERR).
	alice.send("WALK -5.00 99.00\n")
	if got := alice.readLine(); got != "EVT ROOM POS alice 2.50 3.25\n" {
		t.Fatalf("alice WALK correction = %q", got)
	}
}

func TestStalledClientDoesNotBlockBroadcast(t *testing.T) {
	srv := server.NewServer(server.NewTestWorld(), server.NewLogger(io.Discard, io.Discard))
	// Disable rate limiting here so this test specifically exercises send-queue overflow handling.
	srv.SetRateLimits(server.RateLimits{})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	defer func() {
		_ = srv.Close()
		<-done
	}()
	addr := ln.Addr().String()

	alice := connectClient(t, addr, "alice")
	stalled := connectClient(t, addr, "stalled")
	_ = alice.readLine() // ENTER stalled
	_ = alice.readLine() // STATS 2

	// stalled stops reading; flood > sendQueueSize (64) room events via WALK.
	for i := 0; i < 120; i++ {
		alice.send("WALK 2.00 2.00\n")
	}

	// alice must remain completely responsive even if stalled's queue overflowed.
	alice.send("LOOK\n")
	var got string
	for i := 0; i < 5; i++ {
		line := alice.readLine()
		if strings.HasPrefix(line, "OK ") {
			got = line
			break
		}
	}
	if !strings.HasPrefix(got, "OK ") {
		t.Fatalf("alice LOOK blocked or missing after stalled client flood")
	}
	_ = stalled.Close()

	// Ensure alice's player list stayed valid JSON.
	var look server.LookData
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(got, "OK "))), &look); err != nil {
		t.Fatalf("LOOK JSON decode: %v", err)
	}
	if !slices.Contains(look.Players, "alice") {
		t.Fatalf("alice missing from LOOK players: %v", look.Players)
	}
}
