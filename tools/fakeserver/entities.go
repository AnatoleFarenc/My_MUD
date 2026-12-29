package main

import (
	"fmt"
	"strings"
)

// The RFC gives the items and NPCs of a room as lists of ids and says nothing
// about where they stand, and the 3D view needs it. This file sends the
// events we propose to add to the protocol (see the "Protocol Implementation"
// section of the README):
//
//	EVT ROOM ITEM SPAWN <id> <type> <x> <y>   an item is on the floor, here
//	EVT ROOM ITEM GONE <id>                   it is not on the floor any more
//	EVT ROOM NPC SPAWN <id> <type> <x> <y>    an NPC stands here
//	EVT ROOM NPC GONE <id>                    it left the room or died
//
// Coordinates are the ones of the room map: x is the column, y the row, and
// the centre of a cell is (index + 0.5). The ids and the types are the ones
// of the rest of the protocol ("item.herbs" has the type "herbs").
//
// When they are sent:
//   - after every LOOK reply: one SPAWN per item and per NPC of the room, so
//     a client that arrives (or changes room) learns the whole room at once;
//   - when the room changes: TAKE (GONE), DROP (SPAWN where the player
//     stands) and the death of an NPC (GONE). They go to everybody in the
//     room, the player who caused them included, so a client never has to
//     guess from a reply.
//
// The fake world is private to each client (see newRooms), so here the
// events only reach the player who caused them.

// spots are the positions of the items and NPCs in the 3D scene of the
// repository (assets/view/maps/donjon.txt): all of them are on floor cells of
// the first room, in front of the start camera or close to it.
var spots = map[string][2]float64{
	"item.herbs":         {3.5, 5.5},
	"item.health_potion": {5.5, 4.5},
	"item.loaf_bread":    {6.5, 2.5},
	"npc.baker":          {6.5, 5.5},
	"item.coin":          {3.5, 2.5},
	"npc.goblin":         {7.5, 3.5},
}

// startSpot is where a dropped item lands when we do not know where the
// player stands (no WALK received yet): the start of the 3D scene.
var startSpot = [2]float64{4.5, 3.5}

// typeOf gives the type of an id: "item.herbs" -> "herbs".
func typeOf(id string) string {
	return id[strings.LastIndex(id, ".")+1:]
}

func spawnLine(kind, id string, at [2]float64) string {
	return fmt.Sprintf("EVT ROOM %s SPAWN %s %s %.2f %.2f", kind, id, typeOf(id), at[0], at[1])
}

// fillSpots gives each item and NPC of a room its position.
func (r *room) fillSpots() {
	r.Spot = map[string][2]float64{}
	for _, id := range append(append([]string{}, r.Items...), r.NPCs...) {
		if at, ok := spots[id]; ok {
			r.Spot[id] = at
		}
	}
}

// sendEntities tells us where the items and the NPCs of our room are.
func (c *client) sendEntities() {
	r := c.rooms[c.room]
	for _, id := range r.Items {
		if at, ok := r.Spot[id]; ok {
			c.send(spawnLine("ITEM", id, at))
		}
	}
	for _, id := range r.NPCs {
		if at, ok := r.Spot[id]; ok {
			c.send(spawnLine("NPC", id, at))
		}
	}
}

// dropSpot is where an item dropped by us lands: where we stand.
func (c *client) dropSpot() [2]float64 {
	c.srv.mu.Lock()
	defer c.srv.mu.Unlock()
	if c.placed {
		return [2]float64{c.x, c.y}
	}
	return startSpot
}
