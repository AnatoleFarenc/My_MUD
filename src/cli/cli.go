	package cli

	import (
		"fmt"
		"os"
		"tap/src/protocol"

		tea "github.com/charmbracelet/bubbletea"
		// "github.com/charmbracelet/lipgloss"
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
			if m.world.moveDir != "" {
			m.message = "MOVE " + m.world.moveDir
				m.world.moveDir = ""
			}
			return m, tick()
		}
		return m, nil
	}

	func (m model) View() string {
		if m.width == 0 {
			return ""
		} else if m.width < windowMinW || m.height < windowMinH {
			return fmt.Sprintf("terminal too small (%dx%d min), now %dx%d", windowMinW, windowMinH, m.width, m.height)
		}
		// var panels = m.viewMenu()

		// help := dim.Render("flèches: déplacer   enter: choisir   esc: retour   q: quitter")
		// return m.message + "\n" +
		// 	lipgloss.JoinHorizontal(lipgloss.Top, panels...) +
		// 	"\n" + help

		return m.previewLayout()
	}

	func Start() {
		initial := model{
			menu: menuModel{
				levels: []menuLevel{{items: protocol.Commands}},
			},
		}
		if _, err := tea.NewProgram(initial, tea.WithAltScreen()).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}
