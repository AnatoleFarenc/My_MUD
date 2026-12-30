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

func (m model) chatScope() string { return chatScopes[m.chat.channel] }

const (
	chatMax      = 200
	chatInputMax = 200
)

func (m *model) addChat(c world.Chat) {
	m.chat.messages = append(m.chat.messages, c)
	if len(m.chat.messages) > chatMax {
		m.chat.messages = m.chat.messages[len(m.chat.messages)-chatMax:]
	}
}

func (m model) chatView(rows, width int) string {
	if rows <= 0 {
		return ""
	}
	wrap := lipgloss.NewStyle().Width(width)
	var all []string
	for _, c := range m.chat.messages {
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
		text := strings.TrimSpace(string(m.chat.input))
		m.chat.input = nil
		if text == "" {
			return m, nil
		}
		if raw, ok := rawRequest(text); ok {
			return m, m.send(raw)
		}
		return m, m.send(world.Request{Name: "CHAT", Args: []string{m.chatScope(), text}})
	case tea.KeyBackspace:
		if n := len(m.chat.input); n > 0 {
			m.chat.input = m.chat.input[:n-1]
		}
	case tea.KeySpace:
		m.appendInput([]rune{' '})
	case tea.KeyTab:
		m.chat.channel = (m.chat.channel + 1) % len(chatScopes)
	case tea.KeyShiftTab:
		m.chat.channel = (m.chat.channel + len(chatScopes) - 1) % len(chatScopes)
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
		if len(m.chat.input) >= chatInputMax {
			return
		}
		m.chat.input = append(m.chat.input, c)
	}
}

func (m model) chatInputView(width int) string {
	s := "> " + string(m.chat.input)
	if m.focus == focusChat {
		s += "| "
	}
	r := []rune(s)
	if len(r) > width {
		r = r[len(r)-width:]
	}
	return string(r)
}

func (m model) channelLabel() string {
	if strings.HasPrefix(string(m.chat.input), "/") {
		return "RAW"
	}
	return m.chatScope()
}
