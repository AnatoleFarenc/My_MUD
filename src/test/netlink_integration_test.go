package server_test

import (
	"testing"
	"time"

	"tap/src/netlink"
	"tap/src/world"
)

func waitEvent[T world.Event](t *testing.T, ch <-chan world.Event, match func(T) bool) T {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case ev, ok := <-ch:
			if !ok {
				t.Fatalf("event channel closed while waiting for %T", *new(T))
			}
			if typed, ok := ev.(T); ok && (match == nil || match(typed)) {
				return typed
			}
		case <-deadline:
			t.Fatalf("timeout waiting for %T", *new(T))
		}
	}
}

// TestNetlinkRealServerIntegration wires Anatole's real netlink client directly to David's real TCP server.
func TestNetlinkRealServerIntegration(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice, err := netlink.Connect(addr, "alice")
	if err != nil {
		t.Fatalf("alice Connect: %v", err)
	}
	defer alice.Close()

	bob, err := netlink.Connect(addr, "bob")
	if err != nil {
		t.Fatalf("bob Connect: %v", err)
	}
	defer bob.Close()

	// 1. LOOK returns RoomLooked + 3D ItemSpawned + NPCSpawned via Anatole's parser.
	alice.Send(world.Request{Name: "LOOK"})
	looked := waitEvent(t, alice.Events(), func(e world.RoomLooked) bool { return e.Room.ID == "loc.lobby" })
	if len(looked.Room.Items) != 1 || len(looked.Room.NPCs) != 1 {
		t.Fatalf("unexpected RoomLooked: %+v", looked.Room)
	}
	itemEv := waitEvent(t, alice.Events(), func(e world.ItemSpawned) bool { return e.ID == "item.chrysanthemum" })
	if itemEv.Kind != "chrysanthemum" || itemEv.X != 2.5 || itemEv.Y != 2.5 {
		t.Fatalf("unexpected ItemSpawned: %+v", itemEv)
	}
	npcEv := waitEvent(t, alice.Events(), func(e world.NPCSpawned) bool { return e.ID == "npc.lake" })
	if npcEv.Kind != "lake" || npcEv.X != 3.5 || npcEv.Y != 2.5 {
		t.Fatalf("unexpected NPCSpawned: %+v", npcEv)
	}

	// 2. WALK coalesces and notifies bob via EntityMoved.
	alice.Send(world.Request{Name: "WALK", Args: []string{"4.50", "5.25"}})
	moved := waitEvent(t, bob.Events(), func(e world.EntityMoved) bool { return e.ID == "alice" })
	if moved.X != 4.5 || moved.Y != 5.25 {
		t.Fatalf("bob EntityMoved = %+v", moved)
	}

	// 3. TAKE broadcasts ItemGone to both alice and bob; DROP respawns at alice's coordinates.
	alice.Send(world.Request{Name: "TAKE", Args: []string{"White Chrysanthemums"}})
	waitEvent(t, alice.Events(), func(e world.ItemGone) bool { return e.ID == "item.chrysanthemum" })
	waitEvent(t, bob.Events(), func(e world.ItemGone) bool { return e.ID == "item.chrysanthemum" })

	alice.Send(world.Request{Name: "DROP", Args: []string{"item.chrysanthemum"}})
	dropEv := waitEvent(t, bob.Events(), func(e world.ItemSpawned) bool { return e.ID == "item.chrysanthemum" })
	if dropEv.X != 4.5 || dropEv.Y != 5.25 {
		t.Fatalf("bob drop ItemSpawned pos = (%v, %v), want (4.5, 5.25)", dropEv.X, dropEv.Y)
	}

	// 4. GROUP CREATE -> INVITE -> JOIN -> CHAT GROUP works end-to-end through netlink.
	alice.Send(world.Request{Name: "GROUP", Args: []string{"CREATE"}})
	joined := waitEvent(t, alice.Events(), func(e world.GroupJoined) bool { return e.ID != "" })

	alice.Send(world.Request{Name: "GROUP", Args: []string{"INVITE", "bob"}})
	waitEvent(t, bob.Events(), func(e world.GroupInvited) bool { return e.Leader == "alice" })

	bob.Send(world.Request{Name: "GROUP", Args: []string{"JOIN", "alice"}})
	bobJoined := waitEvent(t, bob.Events(), func(e world.GroupJoined) bool { return e.ID == joined.ID })
	if bobJoined.ID != joined.ID {
		t.Fatalf("bob joined %q, want %q", bobJoined.ID, joined.ID)
	}
	waitEvent(t, alice.Events(), func(e world.MemberJoined) bool { return e.Name == "bob" })

	alice.Send(world.Request{Name: "CHAT", Args: []string{"GROUP", "ready"}})
	chat := waitEvent(t, bob.Events(), func(e world.Chat) bool { return e.Scope == "GROUP" && e.From == "alice" })
	if chat.Text != "ready" {
		t.Fatalf("group chat text = %q", chat.Text)
	}

	// 5. WHO, STATUS, and QUIT work end-to-end.
	alice.Send(world.Request{Name: "WHO"})
	online := waitEvent(t, alice.Events(), func(e world.OnlineCounted) bool { return e.N == 2 })
	if online.N != 2 {
		t.Fatalf("online = %d", online.N)
	}

	alice.Send(world.Request{Name: "STATUS"})
	vitals := waitEvent(t, alice.Events(), func(e world.VitalsUpdated) bool { return e.MaxHP == 100 })
	if vitals.HP != 100 || vitals.Condition != "healthy" {
		t.Fatalf("vitals = %+v", vitals)
	}

	alice.Send(world.Request{Name: "QUIT"})
	waitEvent(t, alice.Events(), func(e world.SessionEnded) bool { return true })
}
