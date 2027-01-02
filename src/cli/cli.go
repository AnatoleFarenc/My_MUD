package cli

import (
	"fmt"
	"time"

	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

const defaultConfig string = "assets/view/config/config_donjon.json"

const (
	statusEvery     = 2 * time.Second
	combatCondition = "combat"
)

type statusTickMsg struct{}

func statusTick() tea.Cmd {
	return tea.Tick(statusEvery, func(time.Time) tea.Msg { return statusTickMsg{} })
}

func (m model) inCombat() bool {
	return m.world.state != nil && m.world.state.Condition == combatCondition
}

func (m model) statusRefresh() tea.Cmd {
	if m.link == nil || !m.inCombat() {
		return nil
	}
	link := m.link
	return askQuiet(link, "STATUS")
}

func requestCmd(link Link, r world.Request) tea.Cmd {
	return func() tea.Msg {
		link.Send(r)
		return nil
	}
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{tick(), statusTick()}
	if m.link != nil {
		cmds = append(cmds,
			waitEvent(m.link.Events()),
			lookCmd(m.link),
			askCmd(m.link, "INVENTORY"),
			askCmd(m.link, "STATUS"),
			askCmd(m.link, "WHO"),
		)
		if m.world.scene != nil && m.world.state != nil {
			cmds = append(cmds, requestCmd(m.link, m.world.state.WalkHere()))
		}
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKeys(msg)
	case moveTickMsg:
		if m.quitDue(time.Now()) {
			return m, tea.Quit
		}
		return m.onMoveTick()
	case worldEventMsg:
		return m.updateWorldEvent(msg.ev)
	case statusTickMsg:
		return m, tea.Batch(statusTick(), m.statusRefresh())
	}
	return m, nil
}

func (m model) updateWorldEvent(ev world.Event) (tea.Model, tea.Cmd) {
	switch event := ev.(type) {
	case world.Notice:
		m.message = event.Text
		m.addLog(event.Text, event.Error)
	case world.Chat:
		m.addChat(event)
	case world.WalkUnsupported:
		m.focus = focusMenu
		m.message = "Menu"
	case world.Dialogue:
		m.dialogue = newDialogue(event.NPC, event.Text)
	case world.SessionEnded:
		return m, tea.Quit
	}

	if m.world.state != nil {
		m.world.state.Apply(ev)
	}
	moved := false
	if id, ok := world.RoomOf(ev); ok && m.world.state != nil && m.world.scene != nil {
		evs := m.world.scene.EnterRoom(id, m.world.state.Entry)
		for _, ev := range evs {
			m.world.state.Apply(ev)
		}
		moved = len(evs) > 0
	}
	if m.link == nil {
		return m, nil
	}
	cmds := []tea.Cmd{waitEvent(m.link.Events())}
	if _, ok := ev.(world.RoomChanged); ok {
		cmds = append(cmds, lookCmd(m.link))
	}
	if moved {
		cmds = append(cmds, requestCmd(m.link, m.world.state.WalkHere()))
	}
	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	} else if m.width < windowMinW || m.height < windowMinH {
		return fmt.Sprintf("terminal too small (%dx%d min), now %dx%d", windowMinW, windowMinH, m.width, m.height)
	}
	return m.viewLayout()
}

func askCmd(link Link, name string) tea.Cmd {
	return func() tea.Msg {
		link.Send(world.Request{Name: name})
		return nil
	}
}

func askQuiet(link Link, name string) tea.Cmd {
	return func() tea.Msg {
		link.Send(world.Request{Name: name, Silent: true})
		return nil
	}
}

func lookCmd(link Link) tea.Cmd { return askCmd(link, "LOOK") }

func (m model) quitDue(now time.Time) bool {
	return !m.quitDeadline.IsZero() && now.After(m.quitDeadline)
}
