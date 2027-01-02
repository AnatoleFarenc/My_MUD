package world

import (
	"slices"
)

type InventoryListed struct{ Items []string }

type ItemTaken struct{ ID string }

type ItemDropped struct{ ID string }

type ItemUsed struct{ ID string }

func (InventoryListed) isEvent() {}
func (ItemTaken) isEvent()       {}
func (ItemDropped) isEvent()     {}
func (ItemUsed) isEvent()        {}

func without(list []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(x string) bool { return x == id })
}

func with(list []string, id string) []string {
	if slices.Contains(list, id) {
		return list
	}
	return append(slices.Clone(list), id)
}
