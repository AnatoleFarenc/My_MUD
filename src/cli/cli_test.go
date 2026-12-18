package cli

import (
	"testing"

	"tap/src/world"
)

func TestModelWithoutLink(t *testing.T) {
	state := world.NewState(nil)
	m := model{world: worldModel{state: state}}

	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init() returned no tick command")
	}

	updated, cmd := m.Update(worldEventMsg{ev: world.EntityMoved{ID: "other", X: 1, Y: 2}})
	if cmd != nil {
		t.Fatal("Update() returned a command without a link")
	}
	if got := updated.(model).world.state.Version; got != 1 {
		t.Fatalf("state version = %d, want 1", got)
	}

	if cmd := m.send(world.Request{Name: "MOVE"}); cmd != nil {
		t.Fatal("send() returned a command without a link")
	}
}
