package server_test

import "testing"

func TestWhoCountUpdatesOnJoinAndLeave(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	alice.send("WHO\n")
	if got := alice.readLine(); got != "OK players=1\n" {
		t.Fatalf("WHO (1) = %q", got)
	}
	alice.send("WHO extra\n")
	if got := alice.readLine(); got != "ERR 400 BAD_REQUEST\n" {
		t.Fatalf("WHO extra = %q", got)
	}

	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	alice.send("WHO\n")
	if got := alice.readLine(); got != "OK players=2\n" {
		t.Fatalf("WHO (2) = %q", got)
	}

	bob.send("QUIT\n")
	_ = bob.readLine()   // OK bye
	_ = alice.readLine() // LEAVE bob
	_ = alice.readLine() // STATS 1

	alice.send("WHO\n")
	if got := alice.readLine(); got != "OK players=1\n" {
		t.Fatalf("WHO (after quit) = %q", got)
	}
}

func TestChatGlobalRoomScopeAndErrors(t *testing.T) {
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

	// Move charlie to loc.corridor so he is isolated from loc.lobby ROOM chat.
	charlie.send("MOVE north\n")
	_ = charlie.readLine() // OK room=loc.corridor
	_ = alice.readLine()   // LEAVE charlie
	_ = bob.readLine()     // LEAVE charlie

	// GLOBAL chat reaches everyone across rooms (including sender) after OK.
	alice.send("CHAT global Salut tout le monde 👋\n")
	if got := alice.readLine(); got != "OK\n" {
		t.Fatalf("CHAT GLOBAL reply = %q", got)
	}
	wantGlobal := "EVT GLOBAL CHAT alice Salut tout le monde 👋\n"
	if got := alice.readLine(); got != wantGlobal {
		t.Fatalf("alice global evt = %q", got)
	}
	if got := bob.readLine(); got != wantGlobal {
		t.Fatalf("bob global evt = %q", got)
	}
	if got := charlie.readLine(); got != wantGlobal {
		t.Fatalf("charlie global evt = %q", got)
	}

	// ROOM chat reaches alice & bob in loc.lobby, but NOT charlie in loc.corridor.
	alice.send("CHAT ROOM Whisper in lobby\n")
	if got := alice.readLine(); got != "OK\n" {
		t.Fatalf("CHAT ROOM reply = %q", got)
	}
	wantRoom := "EVT ROOM CHAT alice Whisper in lobby\n"
	if got := alice.readLine(); got != wantRoom {
		t.Fatalf("alice room evt = %q", got)
	}
	if got := bob.readLine(); got != wantRoom {
		t.Fatalf("bob room evt = %q", got)
	}
	// Charlie sends WHO: his next line must be OK players=3, proving no room chat leaked.
	charlie.send("WHO\n")
	if got := charlie.readLine(); got != "OK players=3\n" {
		t.Fatalf("charlie received unexpected line instead of WHO: %q", got)
	}

	// GROUP chat without a group -> ERR 401 NOT_IN_GROUP.
	alice.send("CHAT GROUP hello\n")
	if got := alice.readLine(); got != "ERR 401 NOT_IN_GROUP\n" {
		t.Fatalf("CHAT GROUP not in group = %q", got)
	}

	// Malformed CHAT inputs -> ERR 400 BAD_REQUEST.
	for _, bad := range []string{"CHAT\n", "CHAT GLOBAL\n", "CHAT GLOBAL    \n", "CHAT UNKNOWN hi\n"} {
		alice.send(bad)
		if got := alice.readLine(); got != "ERR 400 BAD_REQUEST\n" {
			t.Fatalf("bad %q -> %q", bad, got)
		}
	}
}
