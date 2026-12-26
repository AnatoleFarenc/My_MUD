package cli

import (
	"tap/src/protocol"
	"tap/src/world"
)

const interactCommand = "INTERACT"

var localCommands = []protocol.Command{
	{Name: interactCommand, Help: "Use the nearest door or pick up the nearest item"},
}

func (m *model) interact() {
	if m.world.state == nil {
		return
	}
	t, ok := m.world.state.NearestTarget()
	if !ok {
		text := "INTERACT: nothing within reach"
		m.message = text
		m.addLog(text, true)
		return
	}
	if t.Kind == world.TargetDoor {
		m.confirm = &confirmModel{
			title:  "Go " + t.Exit + "?",
			prompt: "Go through the " + t.Exit + " door?",
			req:    world.Request{Name: "MOVE", Args: []string{t.Exit}},
		}
		m.message = m.confirm.prompt
		return
	}
	for _, req := range m.world.state.Do(world.Interact{}) {
		m.send(req)
	}
}
