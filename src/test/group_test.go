package server_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestGroupLifecycleChatAndLeaderTransfer(t *testing.T) {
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

	// Errors before being in a group.
	alice.send("GROUP LEAVE\n")
	if got := alice.readLine(); got != "ERR 401 NOT_IN_GROUP\n" {
		t.Fatalf("leave without group = %q", got)
	}
	alice.send("GROUP INVITE bob\n")
	if got := alice.readLine(); got != "ERR 401 NOT_IN_GROUP\n" {
		t.Fatalf("invite without group = %q", got)
	}

	// Alice creates group -> OK group=group.1; second CREATE -> ERR 402.
	alice.send("GROUP CREATE\n")
	createReply := alice.readLine()
	if !strings.HasPrefix(createReply, "OK group=") {
		t.Fatalf("GROUP CREATE = %q", createReply)
	}
	alice.send("GROUP CREATE\n")
	if got := alice.readLine(); got != "ERR 402 ALREADY_IN_GROUP\n" {
		t.Fatalf("double CREATE = %q", got)
	}

	// Uninvited bob cannot join -> ERR 403 NOT_INVITED.
	bob.send("GROUP JOIN alice\n")
	if got := bob.readLine(); got != "ERR 403 NOT_INVITED\n" {
		t.Fatalf("uninvited JOIN = %q", got)
	}

	// Invite unknown player / self -> ERR 404 PLAYER_NOT_FOUND.
	alice.send("GROUP INVITE ghost\n")
	if got := alice.readLine(); got != "ERR 404 PLAYER_NOT_FOUND\n" {
		t.Fatalf("invite ghost = %q", got)
	}
	alice.send("GROUP INVITE alice\n")
	if got := alice.readLine(); got != "ERR 404 PLAYER_NOT_FOUND\n" {
		t.Fatalf("invite self = %q", got)
	}

	// Alice invites bob -> bob receives EVT GROUP INVITE alice, then joins.
	alice.send("GROUP INVITE bob\n")
	if got := alice.readLine(); got != "OK\n" {
		t.Fatalf("INVITE bob reply = %q", got)
	}
	if got := bob.readLine(); got != "EVT GROUP INVITE alice\n" {
		t.Fatalf("bob invite evt = %q", got)
	}

	bob.send("GROUP JOIN alice\n")
	if got := bob.readLine(); got != createReply {
		t.Fatalf("bob JOIN reply = %q, want %q", got, createReply)
	}
	if got := bob.readLine(); got != "EVT GROUP JOIN alice\n" {
		t.Fatalf("bob existing member evt = %q", got)
	}
	if got := bob.readLine(); got != "EVT GROUP JOIN bob\n" {
		t.Fatalf("bob self join evt = %q", got)
	}
	if got := alice.readLine(); got != "EVT GROUP JOIN bob\n" {
		t.Fatalf("alice member join evt = %q", got)
	}

	// GROUP CHAT reaches alice and bob ONLY, not charlie.
	alice.send("CHAT GROUP Secret plan\n")
	if got := alice.readLine(); got != "OK\n" {
		t.Fatalf("CHAT GROUP reply = %q", got)
	}
	wantChat := "EVT GROUP CHAT alice Secret plan\n"
	if got := alice.readLine(); got != wantChat {
		t.Fatalf("alice group chat = %q", got)
	}
	if got := bob.readLine(); got != wantChat {
		t.Fatalf("bob group chat = %q", got)
	}
	charlie.send("WHO\n")
	if got := charlie.readLine(); got != "OK players=3\n" {
		t.Fatalf("charlie leaked group chat: %q", got)
	}

	// Leader (alice) leaves -> bob becomes new leader and receives EVT GROUP LEAVE alice.
	alice.send("GROUP LEAVE\n")
	if got := alice.readLine(); got != "OK\n" {
		t.Fatalf("alice LEAVE = %q", got)
	}
	if got := bob.readLine(); got != "EVT GROUP LEAVE alice\n" {
		t.Fatalf("bob saw alice leave = %q", got)
	}

	// Bob (now leader) invites charlie; charlie joins using leader name "bob".
	bob.send("GROUP INVITE charlie\n")
	if got := bob.readLine(); got != "OK\n" {
		t.Fatalf("bob INVITE charlie = %q", got)
	}
	if got := charlie.readLine(); got != "EVT GROUP INVITE bob\n" {
		t.Fatalf("charlie invite evt (new leader bob) = %q", got)
	}
	charlie.send("GROUP JOIN bob\n")
	if got := charlie.readLine(); got != createReply {
		t.Fatalf("charlie JOIN bob = %q", got)
	}
	_ = charlie.readLine() // JOIN bob
	_ = charlie.readLine() // JOIN charlie
	if got := bob.readLine(); got != "EVT GROUP JOIN charlie\n" {
		t.Fatalf("bob saw charlie join = %q", got)
	}

	// Abrupt disconnect of bob removes him cleanly and notifies charlie (group+room+stats) and alice (room+stats).
	_ = bob.Close()
	got1 := charlie.readLine()
	got2 := charlie.readLine()
	got3 := charlie.readLine()
	all := got1 + got2 + got3
	if !strings.Contains(all, "EVT GROUP LEAVE bob\n") {
		t.Fatalf("charlie missing GROUP LEAVE bob on abrupt disconnect: %q", all)
	}
	_ = alice.readLine() // ROOM PRESENCE LEAVE bob
	_ = alice.readLine() // STATS 2

	// Last member (charlie) leaves -> group disbanded; joining charlie now returns 404 GROUP_NOT_FOUND.
	charlie.send("GROUP LEAVE\n")
	if got := charlie.readLine(); got != "OK\n" {
		t.Fatalf("charlie LEAVE = %q", got)
	}
	alice.send("GROUP JOIN charlie\n")
	if got := alice.readLine(); got != "ERR 404 GROUP_NOT_FOUND\n" {
		t.Fatalf("join disbanded group = %q", got)
	}
}

func TestGroupConcurrentCreateJoinLeaveDisband(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	const n = 8
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			name := fmt.Sprintf("p%d", id)
			peer := fmt.Sprintf("p%d", (id+1)%n)
			c := dialTestClient(t, addr)
			_ = c.readLine() // greeting
			c.send("CONNECT " + name + "\n")
			for j := 0; j < 15; j++ {
				c.send("GROUP CREATE\n")
				c.send("GROUP INVITE " + peer + "\n")
				c.send("GROUP JOIN " + peer + "\n")
				c.send("CHAT GROUP ping\n")
				c.send("GROUP LEAVE\n")
			}
			c.send("QUIT\n")
			for {
				line, err := c.r.ReadString('\n')
				if err != nil || line == "OK bye\n" {
					return
				}
			}
		}(i)
	}
	wg.Wait()

	// Server must stay healthy and consistent after concurrent group churn.
	probe := connectClient(t, addr, "probe")
	probe.send("GROUP CREATE\n")
	if got := probe.readLine(); !strings.HasPrefix(got, "OK group=") {
		t.Fatalf("probe GROUP CREATE after churn = %q", got)
	}
}
