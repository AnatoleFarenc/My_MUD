package cli

// import (
// 	"bufio"
// 	"fmt"
// 	"os"

// 	"tap/src/client"
// )

// func DisplayMsgs(c *client.Client) <- chan struct{} {
// 	done := make(chan struct{})
// 	go func() {
// 		defer close(done)
// 		for line := range c.Messages() {
// 			fmt.Println("\n[Server]:", line)
// 			fmt.Print("Message > ")
// 		}
// 	}()
// 	return done
// }

// func StartInput(c *client.Client) <- chan error {
// 	errCh := make(chan error, 1)
// 	go func() {
// 		scanner := bufio.NewScanner(os.Stdin)
// 		fmt.Print("Message > ")
// 		for scanner.Scan() {
// 			c.Send(scanner.Text())
// 			fmt.Print("Message > ")
// 		}
// 		errCh <- scanner.Err()
// 	}()
// 	return errCh
// }

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type action struct {
	label	string
	cmd		string
	choices	[]string
}

var actions = []action{
	{"Look", "LOOK", nil},
	{"Move", "MOVE", []string{"north", "east", "south"}},
	{"Talk", "TALK", []string{"Marcel", "Guard"}},
	{"Take", "TAKE", []string{"key", "potion"}},
	{"Drop", "DROP", []string{"map"}},
	{"Inventory", "INVENTORY", nil},
	{"Attack", "ATTACK", []string{"Guard"}},
	{"Status", "STATUS", nil},
}

const cols = 2

type model struct {
	cursor	int
	message	string
}

func (m model) Init() tea.Cmd { return  nil}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	k := key.String()
	if k == "q" || k == "ctrl+c" {
		return m, tea.Quit 
	}
	return m.updateMenu(k), nil
}

func (m model) updateMenu(k string) model{
	switch k {
	case "up", "k":
		if m.cursor-cols >=0 {
			m.cursor -= cols
		}else{
			m.cursor = len(actions)-1+m.cursor%cols
		}
	case "down", "j":
		if m.cursor+cols < len(actions) {
			m.cursor += cols
		}else{
			m.cursor = 0+m.cursor%cols
		}
	case "left", "h":
		if m.cursor%cols > 0 {
			m.cursor--
		}
	case "right", "l":
		if m.cursor%cols < cols-1 && m.cursor+1 < len(actions) {
			m.cursor++
		}
	case "enter":
		a := actions[m.cursor]
		if a.choices == nil {
			m.message = "-> " + a.cmd
		}
	}
	return m
}

var (
	bright   = lipgloss.Color("#d4d4d4")
	grey     = lipgloss.Color("#6b6b6b")
	ash      = lipgloss.Color("#3a3a3a")
	selected = lipgloss.NewStyle().Background(bright).Foreground(lipgloss.Color("#000000")).Bold(true)
	dim      = lipgloss.NewStyle().Foreground(grey)
)

func window() lipgloss.Style {
	border := ash
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Padding(0, 1)
}

func (m model) View() string{
	var rows []string
	for l := 0; l < len(actions); l += cols {
		var cells []string
		for c := 0; c < cols && l+c < len(actions); c++ {
			idx := l + c
			label := fmt.Sprintf("> %-10s", actions[idx].label)
			switch {
			case idx == m.cursor:
				cells = append(cells, selected.Render(label))
			default:
				cells = append(cells, "  "+label[2:])
			}
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	windows := []string{window().Render(strings.Join(rows, "\n"))}

	bot := lipgloss.JoinHorizontal(lipgloss.Bottom, windows...)
	help := dim.Render("arrows: move   enter: select   esc: back   q: quit")
	return m.message + "\n" + bot + "\n" + help
}

func Start() {
	if _, err := tea.NewProgram(model{}, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
