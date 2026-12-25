package netlink

import (
	"reflect"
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