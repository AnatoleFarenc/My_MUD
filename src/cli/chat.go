package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tap/src/world"
)

const chatMax = 200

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