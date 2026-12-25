package cli

import (
	tea "github.com/charmbracelet/bubbletea"
)

type focus int

const (
	focusWorld focus = iota
	focusMenu
	focusChat
)

func (m model) nextFocus(k tea.KeyMsg) focus {
	switch k.String() {
	case " ":
		if m.focus == focusWorld {
			return focusMenu
		}
	case "enter":
		if m.focus == focusWorld {
			return focusChat
		}
	case "esc":
		if m.focus == focusMenu && len(m.menu.levels) > 1 {
			return focusMenu
		}
		return focusWorld
	}
	return m.focus
}
