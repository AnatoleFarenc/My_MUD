package main

import (
	"fmt"
	"strconv"
	"strings"
)

// othersIn lists the connected players in a room, except one.
func (s *server) othersIn(room string, except *client) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var names []string
	for c := range s.clients {
		if c != except && c.name != "" && c.room == room {
			names = append(names, c.name)
		}
	}
	return names
}

// tellRoom sends a line to the players of a room, except one.
func (s *server) tellRoom(room string, except *client, line string) {
	s.mu.Lock()
	var to []*client
	for c := range s.clients {
		if c != except && c.name != "" && c.room == room {
			to = append(to, c)
		}
	}
	s.mu.Unlock()
	for _, c := range to {
		c.send(line)
	}
}

// parsePair reads "x,y" and gives (0, 0) when it is not valid.
func parsePair(s string) [2]float64 {
	xs, ys, _ := strings.Cut(s, ",")
	x, errX := strconv.ParseFloat(strings.TrimSpace(xs), 64)
	y, errY := strconv.ParseFloat(strings.TrimSpace(ys), 64)
	if errX != nil || errY != nil {
		return [2]float64{}
	}
	return [2]float64{x, y}
}

// walk records our position and tells the others of the room. A WALK that
// does not hold two numbers is dropped without a word, like a real server
// does when it has nothing to say.
func (c *client) walk(args string) {
	f := strings.Fields(args)
	if len(f) != 2 {
		return
	}
	x, errX := strconv.ParseFloat(f[0], 64)
	y, errY := strconv.ParseFloat(f[1], 64)
	if errX != nil || errY != nil {
		return
	}
	c.srv.mu.Lock()
	c.x, c.y, c.placed = x, y, true
	room := c.room
	c.srv.mu.Unlock()
	c.srv.tellRoom(room, c, fmt.Sprintf("EVT ROOM POS %s %.2f %.2f", c.name, x, y))
}

// sendPositions tells us where the other players of our room stand: the
// ones who already walked, and the ghost.
func (c *client) sendPositions() {
	s := c.srv
	s.mu.Lock()
	var lines []string
	for o := range s.clients {
		if o != c && o.name != "" && o.room == c.room && o.placed {
			lines = append(lines, fmt.Sprintf("EVT ROOM POS %s %.2f %.2f", o.name, o.x, o.y))
		}
	}
	if s.ghost != "" && c.room == "loc.bakery" {
		lines = append(lines, fmt.Sprintf("EVT ROOM POS %s %.2f %.2f", s.ghost, s.ghostAt[0], s.ghostAt[1]))
	}
	s.mu.Unlock()
	for _, l := range lines {
		c.send(l)
	}
}
