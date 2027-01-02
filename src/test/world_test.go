package server_test

import (
	"slices"
	"tap/src/server"
	"testing"
)

func TestWorldLifecycleAndItems(t *testing.T) {
	w := server.NewTestWorld()
	if room := w.AddPlayer("alice"); room != "loc.lobby" {
		t.Fatalf("start room = %q, want loc.lobby", room)
	}
	w.AddPlayer("bob")

	// Take by multi-word display name (case-insensitive) removes item from room.
	id, perr := w.Take("alice", "white chrysanthemums")
	if perr != nil || id != "item.chrysanthemum" {
		t.Fatalf("Take = (%q, %v), want (item.chrysanthemum, nil)", id, perr)
	}
	// Second player cannot duplicate the same item.
	if _, perr := w.Take("bob", "item.chrysanthemum"); perr != server.ErrItemNotFound {
		t.Fatalf("duplicate Take err = %v, want ErrItemNotFound", perr)
	}
	if inv := w.Inventory("alice"); !slices.Equal(inv, []string{"item.chrysanthemum"}) {
		t.Fatalf("Inventory = %v", inv)
	}

	// Move alice north, drop item there, verify it appears in loc.corridor.
	oldRoom, newRoom, perr := w.Move("alice", "NORTH")
	if perr != nil || oldRoom != "loc.lobby" || newRoom != "loc.corridor" {
		t.Fatalf("Move = (%q, %q, %v)", oldRoom, newRoom, perr)
	}
	if _, _, perr := w.Move("alice", "east"); perr != server.ErrNoExit {
		t.Fatalf("invalid Move err = %v, want ErrNoExit", perr)
	}
	if id, perr := w.Drop("alice", "item.chrysanthemum"); perr != nil || id != "item.chrysanthemum" {
		t.Fatalf("Drop = (%q, %v)", id, perr)
	}
	if _, perr := w.Drop("alice", "item.chrysanthemum"); perr != server.ErrItemNotInInventory {
		t.Fatalf("second Drop err = %v, want ErrItemNotInInventory", perr)
	}
	look, perr := w.Look("loc.corridor", []string{"alice"})
	if perr != nil || !slices.Equal(look.Items, []string{"item.chrysanthemum"}) {
		t.Fatalf("Look corridor items = %v (err=%v)", look.Items, perr)
	}

	// Taking again then disconnecting returns the unique item to the room.
	if _, perr := w.Take("alice", "item.chrysanthemum"); perr != nil {
		t.Fatalf("re-Take err = %v", perr)
	}
	lastRoom, dropped := w.RemovePlayer("alice")
	if lastRoom != "loc.corridor" || !slices.Equal(dropped, []string{"item.chrysanthemum"}) {
		t.Fatalf("RemovePlayer = (%q, %v)", lastRoom, dropped)
	}
	look, _ = w.Look("loc.corridor", nil)
	if !slices.Equal(look.Items, []string{"item.chrysanthemum"}) {
		t.Fatalf("item should return to corridor on disconnect, got %v", look.Items)
	}
}

func TestWorldTalk(t *testing.T) {
	w := server.NewTestWorld()
	w.AddPlayer("alice")

	// Talk by display name and by canonical ID.
	if dlg, _, perr := w.Talk("alice", "Presence of the Lake"); perr != nil || dlg == "" {
		t.Fatalf("Talk by name = (%q, %v)", dlg, perr)
	}
	if dlg, _, perr := w.Talk("alice", "npc.lake"); perr != nil || dlg == "" {
		t.Fatalf("Talk by ID = (%q, %v)", dlg, perr)
	}
	if _, _, perr := w.Talk("alice", "ghost"); perr != server.ErrNPCNotFound {
		t.Fatalf("Talk missing = %v, want ErrNPCNotFound", perr)
	}
}

func TestWorldRoomEntitiesPositions(t *testing.T) {
	w := server.NewTestWorld()
	w.AddPlayer("alice")

	wantInitial := []server.EntityPos{
		{Kind: "ITEM", ID: "item.chrysanthemum", X: 2.5, Y: 2.5},
		{Kind: "NPC", ID: "npc.lake", X: 3.5, Y: 2.5},
	}
	if got := w.RoomEntities("loc.lobby"); !slices.Equal(got, wantInitial) {
		t.Fatalf("initial RoomEntities = %+v, want %+v", got, wantInitial)
	}

	// Take, walk, and drop updates item position to player's coordinates.
	if _, perr := w.Take("alice", "item.chrysanthemum"); perr != nil {
		t.Fatalf("Take err = %v", perr)
	}
	w.Walk("alice", 4.5, 6.25)
	if _, perr := w.Drop("alice", "item.chrysanthemum"); perr != nil {
		t.Fatalf("Drop err = %v", perr)
	}
	wantDropped := []server.EntityPos{
		{Kind: "ITEM", ID: "item.chrysanthemum", X: 4.5, Y: 6.25},
		{Kind: "NPC", ID: "npc.lake", X: 3.5, Y: 2.5},
	}
	if got := w.RoomEntities("loc.lobby"); !slices.Equal(got, wantDropped) {
		t.Fatalf("dropped RoomEntities = %+v, want %+v", got, wantDropped)
	}

	// Take, walk, and disconnect places returned item at player's last position.
	if _, perr := w.Take("alice", "item.chrysanthemum"); perr != nil {
		t.Fatalf("re-Take err = %v", perr)
	}
	w.Walk("alice", 7.25, 8.5)
	w.RemovePlayer("alice")
	wantDisconnected := []server.EntityPos{
		{Kind: "ITEM", ID: "item.chrysanthemum", X: 7.25, Y: 8.5},
		{Kind: "NPC", ID: "npc.lake", X: 3.5, Y: 2.5},
	}
	if got := w.RoomEntities("loc.lobby"); !slices.Equal(got, wantDisconnected) {
		t.Fatalf("disconnected RoomEntities = %+v, want %+v", got, wantDisconnected)
	}
}
