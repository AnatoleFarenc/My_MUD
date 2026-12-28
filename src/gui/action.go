package gui

import (
	"encoding/json"
	"net/http"

	"tap/src/world"
)

type actionBody struct {
	Type      string `json:"type"`
	Quarter   int    `json:"quarter"`
	Clockwise bool   `json:"clockwise"`
}

func (a actionBody) action() (world.Action, bool) {
	switch a.Type {
	case "walk":
		if a.Quarter < 0 || a.Quarter > 3 {
			return nil, false
		}
		return world.Walk{Quarter: a.Quarter}, true
	case "turn":
		return world.Turn{Clockwise: a.Clockwise}, true
	}
	return nil, false
}

func (b *Bridge) act(a world.Action) {
	b.mu.Lock()
	reqs := b.state.Do(a)
	b.mu.Unlock()

	for _, r := range reqs {
		b.link.Send(r)
	}
	b.publish("view", struct{}{})
}

func (b *Bridge) handleAction(w http.ResponseWriter, r *http.Request) {
	if !checkPost(w, r){
		return
	}
	var body actionBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(&body); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	a, ok := body.action()
	if !ok {
		http.Error(w, "bad action", http.StatusBadRequest)
		return
	}
	b.act(a)
	w.WriteHeader(http.StatusNoContent)
}