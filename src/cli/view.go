package cli

import (
	"github.com/charmbracelet/lipgloss"
)

const (
	statusW       = 26
	channelW      = 10
	chatInputH    = 3
	minChatW      = 30
	journalChrome = 4
	chatChrome    = 2
	chatPad       = 2
)

func (m model) viewLayout() string {
	topH := m.height - panelH - helpH
	chatW := max(minChatW, m.width/4)
	viewW := m.width - chatW
	textW := m.width - maxVisibleMenu*panelW - statusW

	var viewBox string
	if m.world.scene != nil && m.world.state != nil {
		viewBox = box("", m.viewFrame(viewW, topH), viewW, topH, false)
	} else {
		viewBox = box("VIEW", "", viewW, topH, false)
	}
	history := box("CHAT", m.chatView(topH-chatInputH-chatChrome, chatW-chatPad), chatW, topH-chatInputH, false)
	channel := box("", m.chatScope(), channelW, chatInputH, m.focus == focusChat)
	input := box("", m.chatInputView(chatW-channelW-chatPad), chatW-channelW, chatInputH, m.focus == focusChat)

	chatCol := lipgloss.JoinVertical(lipgloss.Left,
		history,
		lipgloss.JoinHorizontal(lipgloss.Top, channel, input))
	top := lipgloss.JoinHorizontal(lipgloss.Top, viewBox, chatCol)

	menuPanels := m.viewMenu()
	menuZone := lipgloss.NewStyle().
		Width(maxVisibleMenu * panelW).
		Height(panelH).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, menuPanels...))
	text := box("LOG", m.journalView(panelH-journalChrome, textW-4), textW, panelH, false)
	status := box("STATUS", m.statusView(panelH-7, statusW-2), statusW, panelH, false)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top, menuZone, text, status)

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom, m.helpLine())
}
