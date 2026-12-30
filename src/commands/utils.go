package commands

import (
	"math"
	"mud/src/structure"
	"strings"
)

func InRange(conf *structure.World, pl structure.Player, npc structure.Npc) bool {
	inRoom := false
	for _, locID := range npc.Loc {
		if conf.DataGame.Rooms.Rooms[locID] == pl.CurrentRoom {
			inRoom = true
			break
		}
	}
	if !inRoom {
		return false
	}
	inRange := false
	for _, pos := range npc.Pos {
		dx := math.Floor(float64(pl.Pos[0])) - math.Floor(float64(pos[0]))
		dy := math.Floor(float64(pl.Pos[1])) - math.Floor(float64(pos[1]))
		if math.Abs(dx) <= 1 && math.Abs(dy) <= 1 {
			inRange = true
			break
		}
	}
	if !inRange {
		return false
	}
	return true
}

func roomIDOf(conf *structure.World, target *structure.Room) string {
	for id, r := range conf.DataGame.Rooms.Rooms {
		if r == target {
			return id
		}
	}
	return ""
}

func canonicalItemID(conf *structure.World, nameOrID string) string {
	if _, ok := conf.DataGame.Items.Items[nameOrID]; ok {
		return nameOrID
	}
	for id, it := range conf.DataGame.Items.Items {
		if strings.EqualFold(id, nameOrID) || strings.EqualFold(it.Name, nameOrID) {
			return id
		}
	}
	return nameOrID
}

func resolveItem(conf *structure.World, query string) (string, structure.Item, bool) {
	if it, ok := conf.DataGame.Items.Items[query]; ok {
		return query, it, true
	}
	for id, it := range conf.DataGame.Items.Items {
		if strings.EqualFold(id, query) || strings.EqualFold(it.Name, query) {
			return id, it, true
		}
	}
	return "", structure.Item{}, false
}

func findInventoryKey(conf *structure.World, inv map[string]structure.Item, query string) (string, string, bool) {
	if query == "" {
		return "", "", false
	}
	for k, it := range inv {
		canon := canonicalItemID(conf, k)
		if canon == k && it.Name != "" {
			canon = canonicalItemID(conf, it.Name)
		}
		if strings.EqualFold(k, query) || strings.EqualFold(canon, query) || strings.EqualFold(it.Name, query) {
			return k, canon, true
		}
	}
	return "", "", false
}

func findRoomDropKey(conf *structure.World, drops map[string]structure.RoomDrop, query string) (string, string, bool) {
	if query == "" {
		return "", "", false
	}
	if drop, ok := drops[query]; ok {
		canon := canonicalItemID(conf, drop.Item.Name)
		if _, exists := conf.DataGame.Items.Items[query]; exists {
			canon = query
		}
		return query, canon, true
	}
	for k, drop := range drops {
		canon := canonicalItemID(conf, drop.Item.Name)
		if strings.EqualFold(k, query) || strings.EqualFold(canon, query) || strings.EqualFold(drop.Item.Name, query) {
			return k, canon, true
		}
	}
	return "", "", false
}

func findNPCInRoom(room *structure.Room, query string) (string, structure.Npc, bool) {
	if room == nil || query == "" {
		return "", structure.Npc{}, false
	}
	if npc, ok := room.Npcs.Npcs[query]; ok {
		return query, npc, true
	}
	for id, npc := range room.Npcs.Npcs {
		if strings.EqualFold(id, query) || strings.EqualFold(npc.Name, query) {
			return id, npc, true
		}
	}
	return "", structure.Npc{}, false
}
