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
	dialogueRows  = panelH - margePanelH - 2
)

func (m model) menuZone(w, h int) string {
	return lipgloss.NewStyle().
		Width(w).
		Height(h).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, m.viewMenu()...))
}

func (m model) fullscreenOn() bool {
	return m.fullscreen && m.confirm == nil && m.dialogue == nil &&
		m.world.scene != nil && m.world.state != nil && !m.world.state.NoWalk
}	

func (m model) viewLayout() string {
	if m.fullscreenOn() {
		frame := m.world.scene.Frame(m.width, m.height-helpH, m.world.state)
		return lipgloss.JoinVertical(lipgloss.Left, frame, m.helpLine())
	}
	topH := m.height - panelH - helpH
	chatW := max(minChatW, m.width/4)
	viewW := m.width - chatW
	noView := m.world.state != nil && m.world.state.NoWalk

	var left string
	switch {
	case noView:
		left = m.menuZone(viewW, topH)
	case m.world.scene != nil && m.world.state != nil:
		left = box("", m.viewFrame(viewW, topH), viewW, topH, false)
	default:
		left = box("VIEW", "", viewW, topH, false)
	}
	history := box("CHAT", m.chatView(topH-chatInputH-chatChrome, chatW-chatPad), chatW, topH-chatInputH, false)
	channel := box("", m.channelLabel(), channelW, chatInputH, m.focus == focusChat)
	input := box("", m.chatInputView(chatW-channelW-chatPad), chatW-channelW, chatInputH, m.focus == focusChat)

	chatCol := lipgloss.JoinVertical(lipgloss.Left,
		history,
		lipgloss.JoinHorizontal(lipgloss.Top, channel, input))
	top := lipgloss.JoinHorizontal(lipgloss.Top, left, chatCol)

	status := box("INFO", m.statusView(panelH-4, statusW-2), statusW, panelH, false)
	var bottom string
	if noView {
		logW := m.width - statusW
		logBox := box("LOG", m.journalView(panelH-journalChrome, logW-4), logW, panelH, false)
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, logBox, status)
	} else {
		textW := m.width - maxVisibleMenu*panelW - statusW
		logBox := box("LOG", m.journalView(panelH-journalChrome, textW-4), textW, panelH, false)
		bottom = lipgloss.JoinHorizontal(lipgloss.Top, m.menuZone(maxVisibleMenu*panelW, panelH), logBox, status)
	}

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
