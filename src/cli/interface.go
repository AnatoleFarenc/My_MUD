package cli

import (
	"strings"
	"tap/src/protocol"
	"tap/src/view"
	"tap/src/world"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Link interface {
	Send(world.Request)
	Events() <-chan world.Event
	Close() error
}

type worldEventMsg struct{ ev world.Event }

type dialogueModel struct {
	npc   string
	lines []string
	page  int
}

func waitEvent(ch <-chan world.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return worldEventMsg{ev}
	}
}

type confirmModel struct {
	title  string
	prompt string
	req    world.Request
	cursor int
}

var confirmChoices = [...]string{"Yes", "No"}

type menuLevel struct {
	items  []protocol.Command
	cursor int
	path   []string
}

type argumentForm struct {
	command []string
	args    []protocol.Arg
	values  []string
	lists   [][]string
	current int
	cursor  int
	input   string
	err     string
}

type worldModel struct {
	state    *world.State
	scene    *view.Scene
	pending  world.Action
	turnWait int
}

type menuModel struct {
	levels []menuLevel
	form   *argumentForm
}

type chatModel struct {
	messages []world.Chat
	input    []rune
	channel  int
}

type model struct {
	message      string
	menu         menuModel
	world        worldModel
	chat         chatModel
	focus        focus
	journal      []logLine
	confirm      *confirmModel
	link         Link
	width        int
	height       int
	quitDeadline time.Time
	dialogue     *dialogueModel
	fullscreen   bool 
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
	content := body
	if title != "" {
		content = title + "\n" + body
	}
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(w - margePanelW).Height(h - margePanelH).
		MaxWidth(w).MaxHeight(h).
		Render(content)
}

func (m model) viewMenu() []string {
	focused := m.focus == focusMenu
	formOpen := m.menu.form != nil

	var panels []string
	for idx, level := range m.menu.levels {
		isLast := idx == len(m.menu.levels)-1 && !formOpen
		panels = append(panels, renderMenu(level, isLast && focused))
	}
	if formOpen {
		panels = append(panels, renderForm(m.menu.form, focused))
	}
	if m.confirm != nil {
		panels = append(panels, renderConfirm(m.confirm))
	}
	if m.dialogue != nil {
		panels = append(panels, renderDialogue(m.dialogue))
	}
	startVisible := max(0, len(panels)-maxVisibleMenu)
	return panels[startVisible:]
}

func newDialogue(npc, text string) *dialogueModel {
	wrapped := lipgloss.NewStyle().Width(panelW - margePanelW - 2).Render(text)
	var lines []string
	for _, l := range strings.Split(wrapped, "\n") {
		lines = append(lines, strings.TrimRight(l, " "))
	}
	return &dialogueModel{npc: npc, lines: lines}
}

func (d *dialogueModel) pages() int {
	return (len(d.lines) + dialogueRows - 1) / dialogueRows
}

func (d *dialogueModel) current() []string {
	start := d.page * dialogueRows
	return d.lines[start:min(start+dialogueRows, len(d.lines))]
}
