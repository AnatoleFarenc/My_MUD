package cli

import (
	"sort"
	"strings"

	"tap/src/world"

	"github.com/charmbracelet/lipgloss"
)

func shortID(id string) string {
	if i := strings.LastIndex(id, "."); i >= 0 {
		return id[i+1:]
	}
	return id
}

func shortIDs(ids []string) string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = shortID(id)
	}
	return strings.Join(out, ", ")
}

func roomLines(r world.Room, width int) []string {
	exits := make([]string, 0, len(r.Exits))
	for dir := range r.Exits {
		exits = append(exits, dir)
	}
	sort.Strings(exits)

	field := func(label, values string) string {
		if values == "" {
			values = "-"
		}
		return label + ": " + values
	}
	raw := []string{
		r.Name,
		field("Exits", strings.Join(exits, ", ")),
		field("Players", strings.Join(r.Players, ", ")),
		field("Items", shortIDs(r.Items)),
		field("NPCs", shortIDs(r.NPCs)),
		"",
		r.Description,
	}
	wrap := lipgloss.NewStyle().Width(width)
	var out []string
	for _, l := range raw {
		for _, row := range strings.Split(wrap.Render(l), "\n") {
			out = append(out, strings.TrimRight(row, " "))
		}
	}
	return out
}

func (m model) statusView(rows, width int) string {
	if rows <= 0 {
		return ""
	}
	st := m.world.state
	if st == nil || st.Room.ID == "" {
		return "No room info yet"
	}
	lines := roomLines(st.Room, width)
	if len(lines) > rows {
		lines = lines[:rows]
	}
	return strings.Join(lines, "\n")
}
