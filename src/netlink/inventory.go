package netlink

import (
	"encoding/json"
)

func parseInventory(data string) ([]string, bool) {
	var items []string
	if err := json.Unmarshal([]byte(data), &items); err != nil {
		return nil, false
	}
	return items, true
}
