package cli

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type logLine struct {
	text  string
	isErr bool
}

const journalMax = 50
const lipglossRedColor = "9"

func (m *model) addLog(text string, isErr bool) {
	m.journal = append(m.journal, logLine{text: text, isErr: isErr})
	if len(m.journal) > journalMax {
		m.journal = m.journal[len(m.journal)-journalMax:]
	}
}

func (m model) journalView(rows, width int) string {
	lines := m.journal
	if len(lines) > rows {
		lines = lines[len(lines)-rows:]
	}
	out := make([]string, 0, rows)
	for i := len(lines); i < rows; i++ {
		out = append(out, "")
	}
	cut := lipgloss.NewStyle().MaxWidth(width)
	errStyl := cut.Foreground(lipgloss.Color(lipglossRedColor))
	for _, l := range lines {
		if l.isErr {
			out = append(out, errStyl.Render(l.text))
		} else {
			out = append(out, cut.Render(l.text))
		}
	}
	return strings.Join(out, "\n")
}
