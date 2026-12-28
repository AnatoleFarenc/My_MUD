package main

import (
	"fmt"
	"slices"
	"strings"
)

// group is a set of players who chat together. The first member is the leader.
type group struct {
	id      string
	leader  string
	members []*client
}

// byName finds a connected player, ignoring the case. s.mu must be held.
func (s *server) byName(name string) *client {
	for c := range s.clients {
		if c.name != "" && strings.EqualFold(c.name, name) {
			return c
		}
	}
	return nil
}

// groupOf finds the group led by a player. s.mu must be held.
func (s *server) groupOf(leader string) *group {
	for _, g := range s.groups {
		if strings.EqualFold(g.leader, leader) {
			return g
		}
	}
	return nil
}

// groupCommand answers GROUP CREATE | INVITE <user> | JOIN <leader> | LEAVE.
func (c *client) groupCommand(args string) {
	sub, rest, _ := strings.Cut(strings.TrimSpace(args), " ")
	rest = strings.TrimSpace(rest)
	s := c.srv
	s.mu.Lock()
	defer s.mu.Unlock()

	switch strings.ToUpper(sub) {
	case "CREATE":
		if c.group != nil {
			c.send("ERR 402 ALREADY_IN_GROUP")
			return
		}
		g := &group{id: "group." + c.name, leader: c.name, members: []*client{c}}
		s.groups[g.id] = g
		c.group = g
		c.send("OK group=" + g.id)
	case "INVITE":
		if c.group == nil {
			c.send("ERR 401 NOT_IN_GROUP")
			return
		}
		target := s.byName(rest)
		if target == nil || target == c {
			c.send("ERR 404 PLAYER_NOT_FOUND") // extension agreed with the server team
			return
		}
		c.send("OK")
		if !slices.Contains(target.invites, c.group.leader) {
			target.invites = append(target.invites, c.group.leader)
		}
		target.send("EVT GROUP INVITE " + c.group.leader)
	case "JOIN":
		if c.group != nil {
			c.send("ERR 402 ALREADY_IN_GROUP")
			return
		}
		g := s.groupOf(rest)
		if g == nil {
			c.send("ERR 404 GROUP_NOT_FOUND") // extension agreed with the server team
			return
		}
		if !slices.ContainsFunc(c.invites, func(l string) bool { return strings.EqualFold(l, g.leader) }) {
			c.send("ERR 403 NOT_INVITED")
			return
		}
		c.invites = nil // the invitation is consumed
		c.send("OK group=" + g.id)
		// As agreed with the server team: the newcomer receives one JOIN per
		// member already there (none for itself), the others receive one for it.
		for _, m := range g.members {
			c.send("EVT GROUP JOIN " + m.name)
			m.send("EVT GROUP JOIN " + c.name)
		}
		g.members = append(g.members, c)
		c.group = g
	case "LEAVE":
		if c.group == nil {
			c.send("ERR 401 NOT_IN_GROUP")
			return
		}
		c.send("OK")
		s.leaveGroup(c)
	default:
		c.send("ERR 400 BAD_REQUEST")
	}
}

// leaveGroup removes a player from its group and tells the others.
// s.mu must be held.
func (s *server) leaveGroup(c *client) {
	g := c.group
	if g == nil {
		return
	}
	c.group = nil
	var rest []*client
	for _, m := range g.members {
		if m != c {
			rest = append(rest, m)
		}
	}
	g.members = rest
	if len(rest) == 0 {
		delete(s.groups, g.id)
		return
	}
	if strings.EqualFold(g.leader, c.name) {
		g.leader = rest[0].name
	}
	for _, m := range rest {
		m.send("EVT GROUP LEAVE " + c.name)
	}
}

// groupChat answers CHAT GROUP <text>: the message goes to the other members
// (and back to the sender when the server runs with -echo).
func (c *client) groupChat(text string) {
	s := c.srv
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.group == nil {
		c.send("ERR 401 NOT_IN_GROUP")
		return
	}
	c.send("OK")
	line := fmt.Sprintf("EVT GROUP CHAT %s %s", c.name, text)
	for _, m := range c.group.members {
		if m != c || s.echo {
			m.send(line)
		}
	}
}
