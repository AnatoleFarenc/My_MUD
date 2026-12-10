package cli

import (
	"fmt"
	"os"
	"strings"
	"tap/src/protocol"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuLevel struct {
	items	[]protocol.Command
	cursor	int
	path	[]string
}

type argumentForm struct {
	command	[]string
	args	[]protocol.Arg
	values	[]string
	current	int
	cursor	int
	input	string
	err		string
}

type model struct {
	levels	[]menuLevel
	form	*argumentForm
	message	string
}

const cols = 2

func (m *model) selectCurrent() {
	level := &m.levels[len(m.levels)-1]
	command := level.items[level.cursor]

	path := append(append([]string(nil), level.path...), command.Name)

	switch {
	case len(command.Sub) > 0:
		m.levels = append(m.levels, menuLevel{
			items:	command.Sub,
			path: 	path,
		})
	case len(command.Args) > 0:
		m.form = &argumentForm{
			command: 	path,
			args:		command.Args,
		}
	default:
		m.message = "-> " + strings.Join(path, " ")
	}
}

func (f *argumentForm) choices() []string {
	arg := f.args[f.current]
	if arg.Kind == protocol.ArgEnum {
		return arg.Values
	}
	return nil
}

func (m *model) updateForm(key tea.KeyMsg) {
	f := m.form
	arg := f.args[f.current]
	choices := f.choices()

	switch key.String() {
	case "esc":
		m.form = nil
		return
	case "up":
		if len(choices) > 0 && f.cursor > 0 {
			f.cursor--
		}
	case "down":
		if len(choices) > 0 && f.cursor + 1 < len(choices){
			f.cursor++
		}
	case "enter":
		if len(choices) > 0 {
			m.addArgument(choices[f.cursor])
			return
		}
		
		value := strings.TrimSpace(f.input)
		if value == "" {
			f.err = "value not valid"
			return
		}
		if arg.Kind == protocol.ArgWord &&
			strings.ContainsAny(value, " \t\r\n") {
				f.err = "This argumet must be containe only one word"
				return
			}
		
		m.addArgument(value)
		
	case "backspace":
			runes := []rune(f.input)
			if len(choices) == 0 && len(runes) > 0{
				f.input = string(runes[:len(runes)-1])
				f.err = ""
			}

		case " ":
			if len(choices) == 0 {
				f.input += " "
				f.err = ""
			}
	

	default:
		if len(choices) == 0 && key.Type == tea.KeyRunes {
			f.input += string(key.Runes)
			f.err = ""
		}
	}
}

func (m *model) addArgument(value string) {
	f := m.form
	f.values = append(f.values, value)
	f.current++
	f.cursor = 0
	f.input = ""
	f.err = ""

	if f.current == len(f.args){
		parts := append(append([]string(nil), f.command...), f.values...)
		m.message = "-> " + strings.Join(parts, " ")
		m.form = nil
	}
}

func (m *model) moveMenu(key string) {
    if len(m.levels) == 0 {
        return
    }

    level := &m.levels[len(m.levels)-1]
    if len(level.items) == 0 {
        return
    }

    switch key {
    case "up", "k":
        if level.cursor-cols >= 0 {
            level.cursor -= cols
        } else {
            col := level.cursor % cols
            last := len(level.items) - 1
            level.cursor = last - (last-col)%cols
        }
    case "down", "j":
        if level.cursor+cols < len(level.items) {
            level.cursor += cols
        } else {
            level.cursor %= cols
        }
    case "left", "h":
        if level.cursor%cols > 0 {
            level.cursor--
        }
    case "right", "l":
        if level.cursor%cols < cols-1 && level.cursor+1 < len(level.items) {
            level.cursor++
        }
    }
}

func renderMenu(level menuLevel) string {
    var rows []string

    for row := 0; row < len(level.items); row += cols {
        var cells []string

        for col := 0; col < cols && row+col < len(level.items); col++ {
            index := row + col
            label := fmt.Sprintf("%-12s", level.items[index].Name)

            if index == level.cursor {
                cells = append(cells, selected.Render("> "+label))
            } else {
                cells = append(cells, "  "+label)
            }
        }

        rows = append(rows, strings.Join(cells, " "))
    }

    title := "Commands"
    if len(level.path) > 0 {
        title = strings.Join(level.path, " ")
    }

    return window().Render(title + "\n" + strings.Join(rows, "\n"))
}

func renderForm(form *argumentForm) string {
    if form == nil || form.current >= len(form.args) {
        return ""
    }

    arg := form.args[form.current]
    lines := []string{arg.Name}

    choices := form.choices()
    if len(choices) > 0 {
        for i, choice := range choices {
            if i == form.cursor {
                lines = append(lines, selected.Render("> "+choice))
            } else {
                lines = append(lines, "  "+choice)
            }
        }
    } else {
        if arg.Source != "" {
            lines = append(lines, fmt.Sprintf("Source: %s", arg.Source))
        }
        lines = append(lines, "> "+form.input)
    }

    if form.err != "" {
        lines = append(lines, form.err)
    }

    return window().Render(strings.Join(lines, "\n"))
}


func (m model) Init() tea.Cmd { return  nil}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if key.String() == "ctrl+c" {
		return m, tea.Quit 
	}
	if m.form != nil {
		m.updateForm(key)
		return m, nil
	}

	switch key.String() {
	case "q":
		return m, tea.Quit
	case "enter":
		m.selectCurrent()
	case "esc":
		if len(m.levels) > 1 {
			m.levels = m.levels[:len(m.levels)-1]
		}
	default:
		m.moveMenu(key.String())
	}
	return m, nil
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

func (m model) View() string {
    var panels []string

    for _, level := range m.levels {
        panels = append(panels, renderMenu(level))
    }
    if m.form != nil {
        panels = append(panels, renderForm(m.form))
    }

    help := dim.Render("flèches: déplacer   enter: choisir   esc: retour   q: quitter")
    return m.message + "\n" +
        lipgloss.JoinHorizontal(lipgloss.Top, panels...) +
        "\n" + help
}

func Start() {
	initial := model {
		levels : []menuLevel{{items: protocol.Commands}},
	}
	if _, err := tea.NewProgram(initial, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
