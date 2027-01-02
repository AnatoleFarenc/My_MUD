package cli

import "github.com/charmbracelet/lipgloss"

const helpH = 1

func (m model) helpLine() string {
	var s string
	switch {
	case m.confirm != nil:
		s = "up/down choose   Enter confirm   Esc cancel"
	case m.focus == focusChat:
		s = "Enter send   Tab / Shift+Tab channel /cmd raw   Esc back to the game"
	case m.focus == focusMenu:
		s = "arrows move   Enter select   Esc back"
	case m.world.state != nil && m.world.state.NoWalk:
		s = "Space menu   Enter chat/cmd   Ctrl+C quit"
	case m.fullscreenOn():
		s = "w a s d / arrows walk   q e turn   f back to the panels   Space menu   Ctrl+C quit   Ctrl+- finer image"
	default:
		s = "w a s d / arrows walk   q e turn   f full screen   Space menu.  Enter chat/cmd   Ctrl+C quit"
	}
	return lipgloss.NewStyle().
		MaxWidth(m.width).
		Foreground(lipgloss.Color("8")).
		Render(s)
}
