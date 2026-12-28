package main

import "fmt"

// chat delivers a ROOM or GLOBAL message: ROOM goes to the players in the
// sender's room, GLOBAL to everybody. The sender gets its own message back
// only when the server runs with -echo. GROUP has its own function.
func (s *server) chat(from *client, scope, text string) {
	line := fmt.Sprintf("EVT %s CHAT %s %s", scope, from.name, text)
	s.mu.Lock()
	var to []*client
	for c := range s.clients {
		if c == from && !s.echo {
			continue
		}
		if scope == "ROOM" && c.room != from.room {
			continue
		}
		to = append(to, c)
	}
	s.mu.Unlock()
	for _, c := range to {
		c.send(line)
	}
}
