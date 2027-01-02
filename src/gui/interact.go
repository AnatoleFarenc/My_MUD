package gui

import (
	"net/http"

	"tap/src/world"
)

type confirmBody struct {
	Title string `json:"title"`
	Exit  string `json:"exit"`
}

func (b *Bridge) interact() {
	b.mu.Lock()
	t, ok := b.state.NearestTarget()
	b.mu.Unlock()

	switch {
	case !ok:
		b.publish("log", logLine{Text: "INTERACT: nothing within reach", Error: true})
	case t.Kind == world.TargetDoor:
		b.publish("confirm", confirmBody{Title: "Go " + t.Exit + "?", Exit: t.Exit})
	default:
		b.act(world.Interact{})
	}
}

func (b *Bridge) handleInteract(w http.ResponseWriter, r *http.Request) {
	if !checkPost(w, r) {
		return
	}
	b.interact()
	w.WriteHeader(http.StatusNoContent)
}
