package cli

import (
	"maps"
	"slices"
	"strings"
	"time"

	"tap/src/protocol"
	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

var notInMenu = map[string]bool{"CONNECT": true, "CHAT": true}

const quitGrace = time.Second

func comnandInMenu(commands []protocol.Command) []protocol.Command {
	visible := slices.Clone(localCommands)

	for _, command := range commands {
		if notInMenu[command.Name] {
			continue
		}
		visible = append(visible, command)
	}
	return visible
}

func (m *model) selectCurrent() {
	level := &m.menu.levels[len(m.menu.levels)-1]
	command := level.items[level.cursor]

	path := append(append([]string(nil), level.path...), command.Name)

	switch {
	case len(command.Sub) > 0:
		m.menu.levels = append(m.menu.levels, menuLevel{
			items: command.Sub,
			path:  path,
		})
	case len(command.Args) > 0:
		m.openForm(path, command.Args)
	default:
		m.sendPath(path, nil)
	}
}

func (f *argumentForm) choices() []string {
	if f.current < len(f.lists) && f.lists[f.current] != nil {
		return f.lists[f.current]
	}
	arg := f.args[f.current]
	if arg.Kind == protocol.ArgEnum {
		return arg.Values
	}
	return nil
}

func (m *model) choicesFor(arg protocol.Arg) (list []string, ok bool) {
	if m.world.state == nil {
		return nil, false
	}
	room := m.world.state.Room
	switch arg.Source {
	case protocol.SourceExits:
		return slices.Sorted(maps.Keys(room.Exits)), true
	case protocol.SourceNPCs:
		return slices.Clone(room.NPCs), true
	case protocol.SourcePlayers:
		return slices.Clone(room.Players), true
	case protocol.SourceRoomItems:
		return slices.Clone(room.Items), true
	case protocol.SourceInventory:
		return slices.Clone(m.world.state.Inventory), true
	case protocol.SourceInvites:
		return slices.Clone(m.world.state.Invites), true
	}
	return nil, false
}

func emptyListText(path []string, arg protocol.Arg) string {
	what := "nothing to choose for " + arg.Name
	switch arg.Source {
	case protocol.SourceInvites:
		what = "no invitation received"
	case protocol.SourceInventory:
		what = "your inventory is empty"
	case protocol.SourceRoomItems:
		what = "no item in this room"
	case protocol.SourceNPCs:
		what = "nobody to talk to here"
	case protocol.SourcePlayers:
		what = "no other player in this room"
	case protocol.SourceExits:
		what = "no exit in this room"
	}
	return strings.Join(path, " ") + ": " + what
}

func (m *model) openForm(path []string, args []protocol.Arg) {
	lists := make([][]string, len(args))
	for i, arg := range args {
		list, ok := m.choicesFor(arg)
		if !ok {
			continue
		}
		if len(list) == 0 {
			text := emptyListText(path, arg)
			m.message = text
			m.addLog(text, true)
			return
		}
		lists[i] = list
	}
	m.menu.form = &argumentForm{command: path, args: args, lists: lists}
}

func (m *model) updateForm(key tea.KeyMsg) {
	f := m.menu.form
	arg := f.args[f.current]
	choices := f.choices()

	switch key.String() {
	case "esc":
		m.menu.form = nil
		return
	case "up":
		if len(choices) > 0 && f.cursor > 0 {
			f.cursor--
		}
	case "down":
		if len(choices) > 0 && f.cursor+1 < len(choices) {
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
			f.err = "this argument must be one word"
			return
		}

		m.addArgument(value)

	case "backspace":
		runes := []rune(f.input)
		if len(choices) == 0 && len(runes) > 0 {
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
	f := m.menu.form
	f.values = append(f.values, value)
	f.current++
	f.cursor = 0
	f.input = ""
	f.err = ""

	if f.current == len(f.args) {
		m.sendPath(f.command, f.values)
		m.menu.form = nil
	}
}

func (m *model) moveMenu(key string) {
	if len(m.menu.levels) == 0 {
		return
	}

	level := &m.menu.levels[len(m.menu.levels)-1]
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

func (m *model) sendPath(path, values []string) {
	parts := append(append([]string(nil), path...), values...)
	args := parts[1:]
	if len(args) == 0 {
		args = nil
	}
	m.send(world.Request{Name: parts[0], Args: args})
}
