package netlink

import (
	"encoding/json"

	"tap/src/world"
)

type lookReply struct {
	Room struct {
		ID          string            `json:"id"`
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Exits       map[string]string `json:"exits"`
	} `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

func parseLook(data string) (world.Room, bool) {
	var r lookReply
	if err := json.Unmarshal([]byte(data), &r); err != nil || r.Room.ID == "" {
		return world.Room{}, false
	}
	return world.Room{
		ID:          r.Room.ID,
		Name:        r.Room.Name,
		Description: r.Room.Description,
		Exits:       r.Room.Exits,
		Players:     r.Players,
		Items:       r.Items,
		NPCs:        r.NPCs,
	}, true
}
