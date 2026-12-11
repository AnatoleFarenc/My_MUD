package cli

import (
	"tap/src/protocol"

	"github.com/charmbracelet/lipgloss"
)

type menuLevel struct {
	items  []protocol.Command
	cursor int
	path   []string
}

type argumentForm struct {
	command []string
	args    []protocol.Arg
	values  []string
	current int
	cursor  int
	input   string
	err     string
}

type model struct {
	levels  []menuLevel
	form    *argumentForm
	message string
	width   int
	height  int
}


var (
	bright   = lipgloss.Color("#d4d4d4")
	grey     = lipgloss.Color("#6b6b6b")
	ash      = lipgloss.Color("#3a3a3a")
	selected = lipgloss.NewStyle().Background(bright).Foreground(lipgloss.Color("#000000")).Bold(true)
	dim      = lipgloss.NewStyle().Foreground(grey)
)

func box(title, body string, w, h int, active bool) string {
	border := ash
	if active {
		border = bright
	}
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(w).Height(h).
		MaxWidth(w + 2).MaxHeight(h + 2).
		Render(title + "\n" + body)
}

func (m model) viewMenu() []string {
	activeForm := false
	activeCommand := false
	if m.form != nil {
		activeForm = true
	}
	panels := []string(nil)

	for idx, level := range m.levels {
		if idx == len(m.levels)-1 && !activeForm {
			activeCommand = true
		}
		panels = append(panels, renderMenu(level, activeCommand))
	}
	if m.form != nil {
		panels = append(panels, renderForm(m.form, activeForm))
	}
	startVisible := max(0, len(panels)-maxVisibleMenu) 
	return panels[startVisible:]
}
