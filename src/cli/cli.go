package cli

import (
	"fmt"
	"os"

	"tap/src/protocol"
	"tap/src/view"
	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	defaultConfig string = "assets/view/config/config_donjon.json"
)


func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKeys(msg)
	case moveTickMsg:
		return m.onMoveTick()
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	} else if m.width < windowMinW || m.height < windowMinH {
		return fmt.Sprintf("terminal too small (%dx%d min), now %dx%d", windowMinW, windowMinH, m.width, m.height)
	}
	return m.previewLayout()
}

func Start() {
	scene, err := view.NewScene(defaultConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "view:", err)
		os.Exit(1)
	}
	state := world.NewState(scene.Collider())
	state.Apply(scene.Start())
	commandMenu := comnandInMenu(protocol.Commands)
	initial := model{
		world: worldModel{scene: scene, state: state},
		menu: menuModel{
			levels: []menuLevel{{items: commandMenu}},
		},
	}
	if _, err := tea.NewProgram(initial, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
