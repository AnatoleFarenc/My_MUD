package cli

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

const (
	statusW    = 26
	channelW   = 10
	chatInputH = 3
	minChatW   = 30
)

func (m model) previewLayout() string {
	topH := m.height - panelH
	chatW := max(minChatW, m.width/4)
	viewW := m.width - chatW
	textW := m.width - maxVisibleMenu*panelW - statusW

	var viewBox string
	if m.world.scene != nil && m.world.state != nil {
		viewBox = box("", m.viewFrame(viewW, topH), viewW, topH, false)
	} else {
		viewBox = box("VIEW", "", viewW, topH, false)
	}
	history := box(fmt.Sprintf("CHAT %dx%d", chatW, topH-chatInputH), "", chatW, topH-chatInputH, false)
	channel := box("", "GLOBAL", channelW, chatInputH, false)
	input := box("", "> ", chatW-channelW, chatInputH, false)

	chatCol := lipgloss.JoinVertical(lipgloss.Left,
		history,
		lipgloss.JoinHorizontal(lipgloss.Top, channel, input))
	top := lipgloss.JoinHorizontal(lipgloss.Top, viewBox, chatCol)

	menuPanels := m.viewMenu()
	menuZone := lipgloss.NewStyle().
		Width(maxVisibleMenu * panelW).
		Height(panelH).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, menuPanels...))
	text := box("", m.message, textW, panelH, false)
	status := box("STATUS", "", statusW, panelH, false)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top, menuZone, text, status)

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom)
}
