package netlink

import (
	"encoding/json"
	"strconv"
	"strings"

	"tap/src/world"
)

type statusReply struct {
	HP     int    `json:"hp"`
	MaxHP  int    `json:"max_hp"`
	Status string `json:"status"`
}

func parseStatus(data string) (world.VitalsUpdated, bool) {
	var r statusReply
	if err := json.Unmarshal([]byte(data), &r); err != nil || r.MaxHP <= 0 || r.HP < 0 {
		return world.VitalsUpdated{}, false
	}
	return world.VitalsUpdated{HP: r.HP, MaxHP: r.MaxHP, Condition: r.Status}, true
}

func parseOnline(data string) (int, bool) {
	text, ok := strings.CutPrefix(data, "players=")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	return n, err == nil && n >= 0
}
