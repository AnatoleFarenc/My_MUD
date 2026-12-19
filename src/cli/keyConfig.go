package cli

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const moveTick = 100 * time.Millisecond

type moveTickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(moveTick, func(t time.Time) tea.Msg { return moveTickMsg(t) })
}
