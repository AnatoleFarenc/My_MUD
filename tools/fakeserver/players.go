package main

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
