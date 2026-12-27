package gui

import (
	"reflect"
	"testing"

	"tap/src/world"
)

func TestSlowBrowserIsDropped(t *testing.T) {
	b := New(nil)
	ch, unsubscribe := b.subscribe()
	defer unsubscribe()

	for range subscriberQueue + 1 {
		b.publish("log", "x")
	}
	n := 0
	for range ch { // publish closed the channel when it was full
		n++
	}
	if n != subscriberQueue {
		t.Fatalf("got %d queued messages, want %d", n, subscriberQueue)
	}
}

func TestSnapshotCopiesTheState(t *testing.T) {
	b := New(nil)
	b.state.Apply(world.RoomLooked{Room: world.Room{
		ID: "loc.bakery", Name: "Bakery",
		Exits: map[string]string{"south": "loc.square"},
		NPCs:  []string{"npc.baker"},
	}})

	v := b.snapshot()
	if v.Room.Name != "Bakery" || v.Room.Exits["south"] != "loc.square" {
		t.Errorf("room: %+v", v.Room)
	}
	if !reflect.DeepEqual(v.Room.NPCs, []string{"npc.baker"}) {
		t.Errorf("npcs: %v", v.Room.NPCs)
	}
	if v.Room.Players == nil || v.Inventory == nil || v.Members == nil {
		t.Error("empty lists must be [] and not nil")
	}
}
