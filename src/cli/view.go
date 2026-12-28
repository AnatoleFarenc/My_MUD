package cli

import (
	"fmt"
	"strings"

	"tap/src/world"

	"github.com/charmbracelet/lipgloss"
)

const (
	statusW       = 46
	channelW      = 10
	chatInputH    = 3
	minChatW      = 30
	journalChrome = 4
	chatChrome    = 2
	chatPad       = 2
	hpBarWidth    = 10
	dialogueRows = panelH - margePanelH - 2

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
	channel := box("", m.channelLabel(), channelW, chatInputH, m.focus == focusChat)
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
	status := box("INFO", m.statusView(panelH-4, statusW-2), statusW, panelH, false)
	bottom := lipgloss.JoinHorizontal(lipgloss.Top, menuZone, text, status)

	return lipgloss.JoinVertical(lipgloss.Left, top, bottom, m.helpLine())
}

func healthBar(hp, maxHP, width int) string {
	if width <= 0 {
		return ""
	}
	if maxHP <= 0 {
		return strings.Repeat("░", width)
	}
	hp = min(max(hp, 0), maxHP)
	filled := hp * width / maxHP
	if hp > 0 && filled == 0 {
		filled = 1
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func hpColor(hp, maxHP int) lipgloss.Color {
	switch pct := hp * 100 / maxHP; {
	case pct > 50:
		return lipgloss.Color("2")
	case pct > 25:
		return lipgloss.Color("3")
	}
	return lipgloss.Color("9")
}

func vitalsLines(st *world.State) []string {
	var out []string
	if st.MaxHP > 0 {
		bar := lipgloss.NewStyle().
			Foreground(hpColor(st.HP, st.MaxHP)).
			Render(healthBar(st.HP, st.MaxHP, hpBarWidth))
		line := fmt.Sprintf("HP %s %d/%d", bar, st.HP, st.MaxHP)
		if st.Condition != "" {
			line += " | " + st.Condition
		}
		out = append(out, line)
	}
	if st.Online > 0 {
		out = append(out, fmt.Sprintf("%d online", st.Online))
	}
	return out
}

func wrapRows(raw []string, width int) []string {
	wrap := lipgloss.NewStyle().Width(width)
	var out []string
	for _, l := range raw {
		for _, row := range strings.Split(wrap.Render(l), "\n") {
			out = append(out, strings.TrimRight(row, " "))
		}
	}
	return out
}
