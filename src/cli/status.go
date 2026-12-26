package cli

import (
	"slices"
	"sort"
	"strings"

	"tap/src/world"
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
	return wrapRows(raw, width)
}

func (m model) statusView(rows, width int) string {
	if rows <= 0 {
		return ""
	}
	st := m.world.state
	if st == nil {
		return "No room info yet"
	}
	lines := wrapRows(slices.Concat(vitalsLines(st), groupLines(st)), width)
	if st.Room.ID == "" {
		lines = append(lines, "No room info yet")
	} else {
		lines = append(lines, roomLines(st.Room, width)...)
	}
	if len(lines) > rows {
		lines = lines[:rows]
	}
	return strings.Join(lines, "\n")
}

func groupLines(st *world.State) []string {
	var lines []string
	if st.Group != "" {
		members := "just you"
		if len(st.Members) > 0 {
			members = "you, " + strings.Join(st.Members, ", ")
		}
		lines = append(lines, "Group: "+members)
	}
	if len(st.Invites) > 0 {
		lines = append(lines, "Invited by: "+strings.Join(st.Invites, ", "))
	}
	return lines
}
