package cli

import (
	"fmt"
	"strings"
)

func renderMenu(level menuLevel, active bool) string {
	var rows []string

	for row := 0; row < len(level.items); row += cols {
		var cells []string

		for col := 0; col < cols && row+col < len(level.items); col++ {
			index := row + col
			label := fmt.Sprintf("%-10s", level.items[index].Name)

			if index == level.cursor && active {
				cells = append(cells, selected.Render("> "+label))
			} else if index == level.cursor {
				cells = append(cells, dim.Render("> "+label))
			} else {
				cells = append(cells, "  "+label)
			}
		}

		rows = append(rows, strings.Join(cells, " "))
	}

	title := titleMenu
	if len(level.path) > 0 {
		title = strings.Join(level.path, " ")
	}

	return box(title, strings.Join(rows, "\n"), panelW, panelH, active)
}

func renderForm(form *argumentForm, active bool) string {
	if form == nil || form.current >= len(form.args) {
		return ""
	}

	arg := form.args[form.current]
	lines := []string{}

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

	return box(arg.Name, strings.Join(lines, "\n"), panelW, panelH, active)
}

func renderConfirm(c *confirmModel) string {
	rows := make([]string, 0, len(confirmChoices))
	for i, label := range confirmChoices {
		if i == c.cursor {
			rows = append(rows, selected.Render("> "+label))
		} else {
			rows = append(rows, "  "+label)
		}
	}
	return box(c.title, strings.Join(rows, "\n"), panelW, panelH, true)
}

func renderDialogue(d *dialogueModel) string {
	rows := d.current()
	for len(rows) < dialogueRows {
		rows = append(rows, "")
	}
	footer := "[any key] close"
	if n := d.pages(); n > 1 {
		action := "next"
		if d.page == n-1 {
			action = "close"
		}
		footer = fmt.Sprintf("%d/%d  [enter] %s", d.page+1, n, action)
	}
	return box(d.npc, strings.Join(append(rows, footer), "\n"), panelW, panelH, true)
}
