package cli

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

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

func (m model) handleKeys(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.String() == "ctrl+c"{
		return m, tea.Quit
	}
	focus := m.getFocus(key)
	if key.String() == "q" && focus != focusChat{
		return m, tea.Quit
	} 
	if m.menu.form != nil {
		m.updateForm(key)
		return m, nil
	}


	switch focus {
	case focusWorld:
		fmt.Print("World")
	case focusMenu:
		fmt.Print("Menu")
		return m.handleMenuKey(key)
	case focusChat:
		fmt.Print("chat")
	}
	
	return m, nil

}