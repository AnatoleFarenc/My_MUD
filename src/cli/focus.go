package cli

import (
	tea "github.com/charmbracelet/bubbletea"
)

type focus int

const (
	focusWorld focus = iota + 1
	focusMenu
	focusChat
)

var currentFocus = focusWorld

func (m model) getFocus(k tea.KeyMsg) focus {
	switch k.String() {
	case " ":
		if currentFocus == focusWorld {
			currentFocus = focusMenu
		}
	case "enter":
		if currentFocus == focusWorld {
			currentFocus = focusChat
		}
	case "esc":
		if currentFocus == focusMenu && len(m.menu.levels) > 1 {
			return focusMenu
		}
		currentFocus = focusWorld
	}
	return currentFocus
}
