package cli

import (
	"fmt"
	"strings"
	"unicode"

	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var chatScopes = []string{"GLOBAL", "ROOM", "GROUP"}

func (m model) chatScope() string { return chatScopes[m.chatChannel] }

const (
	chatMax      = 200
	chatInputMax = 200
)

func (m *model) addChat(c world.Chat) {
	m.chat = append(m.chat, c)
	if len(m.chat) > chatMax {
		m.chat = m.chat[len(m.chat)-chatMax:]
	}
}

func (m model) chatView(rows, width int) string {
	if rows <= 0 {
		return ""
	}
	wrap := lipgloss.NewStyle().Width(width)
	var all []string
	for _, c := range m.chat {
		line := fmt.Sprintf("[%s] %s: %s", strings.ToLower(c.Scope), c.From, c.Text)
		for _, r := range strings.Split(wrap.Render(line), "\n") {
			all = append(all, strings.TrimRight(r, " "))
		}
	}
	if len(all) > rows {
		all = all[len(all)-rows:]
	}
	pad := make([]string, rows-len(all))
	return strings.Join(append(pad, all...), "\n")
}

func (m model) handleChatKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyEnter:
		text := strings.TrimSpace(string(m.chatInput))
		m.chatInput = nil
		if text == "" {
			return m, nil
		}
		return m, m.send(world.Request{Name: "CHAT", Args: []string{m.chatScope(), text}})
	case tea.KeyBackspace:
		if n := len(m.chatInput); n > 0 {
			m.chatInput = m.chatInput[:n-1]
		}
	case tea.KeySpace:
		m.appendInput([]rune{' '})
	case tea.KeyTab:
		m.chatChannel = (m.chatChannel + 1) % len(chatScopes)
	case tea.KeyShiftTab:
		m.chatChannel = (m.chatChannel + len(chatScopes) - 1) % len(chatScopes)
	case tea.KeyRunes:
		m.appendInput(key.Runes)
	}
	return m, nil
}

func (m *model) appendInput(r []rune) {
	for _, c := range r {
		if unicode.IsControl(c) {
			continue
		}
		if len(m.chatInput) >= chatInputMax {
			return
		}
		m.chatInput = append(m.chatInput, c)
	}
}

func (m model) chatInputView(width int) string {
	s := "> " + string(m.chatInput)
	if m.focus == focusChat {
		s += "| "
	}
	r := []rune(s)
	if len(r) > width {
		r = r[len(r)-width:]
	}
	return string(r)
}
