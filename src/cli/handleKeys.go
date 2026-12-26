package cli

import (
	"strings"
	"time"

	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

var moveKeys = map[string]world.Action{
	"w": world.Walk{Quarter: 0}, "up": world.Walk{Quarter: 0},
	"d": world.Walk{Quarter: 1}, "right": world.Walk{Quarter: 1},
	"s": world.Walk{Quarter: 2}, "down": world.Walk{Quarter: 2},
	"a": world.Walk{Quarter: 3}, "left": world.Walk{Quarter: 3},
	"q": world.Turn{Clockwise: false},
	"e": world.Turn{Clockwise: true},
	"f": world.Interact{},
}

const turnCooldown = 1

func (m model) handleMenuKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter":
		m.selectCurrent()
	case "esc":
		if len(m.menu.levels) > 1 {
			m.menu.levels = m.menu.levels[:len(m.menu.levels)-1]
		}
	default:
		m.moveMenu(key.String())
	}
	return m, nil
}

func (m model) playerMove(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if act, ok := moveKeys[key.String()]; ok {
		m.world.pending = act
	}
	return m, nil
}

func (m model) onMoveTick() (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{tick()}

	if m.world.state == nil {
		return m, tea.Batch(cmds...)
	}
	if m.world.turnWait > 0 {
		m.world.turnWait--
	}
	if a := m.world.pending; a != nil {
		if _, isInteract := a.(world.Interact); isInteract {
			if t, ok := m.world.state.NearestTarget(); ok && t.Kind == world.TargetDoor {
				m.confirm = &confirmModel{
					prompt: "Go through the " + t.Exit + " door? (y/n)",
					req:    world.Request{Name: "MOVE", Args: []string{t.Exit}},
				}
				m.message = m.confirm.prompt
				m.world.pending = nil
				return m, tea.Batch(cmds...)
			}
		}
		_, isTurn := a.(world.Turn)
		if !isTurn || m.world.turnWait == 0 {
			for _, req := range m.world.state.Do(a) {
				cmds = append(cmds, m.send(req))
			}
			if isTurn {
				m.world.turnWait = turnCooldown
			}
		}
		m.world.pending = nil
	}
	return m, tea.Batch(cmds...)
}
func (m *model) send(r world.Request) tea.Cmd {
	if r.Name == "QUIT" {
		m.quitDeadline = time.Now().Add(quitGrace)
	}
	m.message = "-> " + r.Name + " " + strings.Join(r.Args, " ")
	if m.link != nil {
		m.link.Send(r)
	}
	return nil
}

func (m model) viewFrame(viewW, topH int) string {
	return m.world.scene.Frame(viewW-4, topH-2, m.world.state)
}

func (m model) handleKeys(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if m.confirm != nil {
		return m.handleConfirm(key)
	}

	prev := m.focus
	m.focus = m.nextFocus(key)
	if prev == focusWorld && m.focus == focusChat {
		m.world.pending = nil
		return m, nil
	}
	if prev == focusChat && m.focus != focusChat {
		m.chat.input = nil
	}

	if m.menu.form != nil {
		m.updateForm(key)
		return m, nil
	}

	switch m.focus {
	case focusWorld:
		return m.playerMove(key)
	case focusMenu:
		m.message = "Menu"
		return m.handleMenuKey(key)
	case focusChat:
		return m.handleChatKey(key)
	}

	return m, nil

}

func (m model) handleConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "y", "enter":
		req := m.confirm.req
		m.confirm = nil
		return m, m.send(req)
	case "n", "esc":
		m.confirm = nil
		m.message = "cancelled"
	}
	return m, nil
}
