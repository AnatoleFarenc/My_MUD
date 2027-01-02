package view

import (
	"tap/src/world"
)

var doorDirs = map[byte]string{
	'1': "north", '2': "northeast", '3': "east", '4': "southeast",
	'5': "south", '6': "southwest", '7': "west", '8': "northwest",
}

type DoorsCleared struct{}

func (DoorsCleared) isEvent() {}

func doorEvents(m []string) []world.Event {
	var evs []world.Event
	for y, line := range m {
		for x := range len(line) {
			exit, ok := doorDirs[line[x]]
			if !ok {
				continue
			}
			evs = append(evs, world.DoorSpawned{ID: "door_" + exit, Exit: exit, X: float64(x) + 0.5, Y: float64(y) + 0.5})
		}
	}
	return evs
}
