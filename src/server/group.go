package server

import (
	"fmt"
	"slices"
	"strings"
)

type group struct {
	id      string
	leader  string
	members []*client
	invites map[string]struct{}
}

func (s *Server) handleGroupLocked(c *client, args string) {
	sub, rest, _ := strings.Cut(args, " ")
	rest = strings.TrimSpace(rest)

	switch strings.ToUpper(sub) {
	case "CREATE":
		if rest != "" {
			s.sendErrLocked(c, "GROUP", ErrBadRequest)
			return
		}
		s.handleGroupCreateLocked(c)
	case "INVITE":
		if rest == "" || strings.ContainsAny(rest, " \t") {
			s.sendErrLocked(c, "GROUP", ErrBadRequest)
			return
		}
		s.handleGroupInviteLocked(c, rest)
	case "JOIN":
		if rest == "" || strings.ContainsAny(rest, " \t") {
			s.sendErrLocked(c, "GROUP", ErrBadRequest)
			return
		}
		s.handleGroupJoinLocked(c, rest)
	case "LEAVE":
		if rest != "" {
			s.sendErrLocked(c, "GROUP", ErrBadRequest)
			return
		}
		s.handleGroupLeaveLocked(c)
	default:
		s.sendErrLocked(c, "GROUP", ErrBadRequest)
	}
}

func (s *Server) handleGroupCreateLocked(c *client) {
	if c.group != nil {
		s.sendErrLocked(c, "GROUP", ErrAlreadyInGroup)
		return
	}
	s.nextGroupID++
	g := &group{
		id:      fmt.Sprintf("group.%d", s.nextGroupID),
		leader:  c.username,
		members: []*client{c},
		invites: make(map[string]struct{}),
	}
	s.groups[g.id] = g
	c.group = g

	s.log.WorldEvent("group_create", c.username, c.room, g.id)
	s.log.ResponseOK(c.ip, c.username, "GROUP", "group="+g.id)
	c.enqueue(FormatOK("group=" + g.id))
}

func (s *Server) handleGroupInviteLocked(c *client, targetName string) {
	if c.group == nil {
		s.sendErrLocked(c, "GROUP", ErrNotInGroup)
		return
	}
	target := s.byName[targetName]
	if target == nil || target == c {
		s.sendErrLocked(c, "GROUP", ErrPlayerNotFound)
		return
	}
	if target.group != nil {
		s.sendErrLocked(c, "GROUP", ErrAlreadyInGroup)
		return
	}

	c.group.invites[target.username] = struct{}{}
	s.log.WorldEvent("group_invite", c.username, c.room, c.group.id+"->"+target.username)
	s.log.ResponseOK(c.ip, c.username, "GROUP", "invite="+target.username)
	c.enqueue(FormatOK(""))
	target.enqueue(FormatEvt("GROUP", "INVITE", c.group.leader))
}

func (s *Server) handleGroupJoinLocked(c *client, leaderName string) {
	if c.group != nil {
		s.sendErrLocked(c, "GROUP", ErrAlreadyInGroup)
		return
	}
	g := s.findGroupByLeaderLocked(leaderName)
	if g == nil {
		s.sendErrLocked(c, "GROUP", ErrGroupNotFound)
		return
	}
	if _, invited := g.invites[c.username]; !invited {
		s.sendErrLocked(c, "GROUP", ErrNotInvited)
		return
	}
	delete(g.invites, c.username)

	s.log.WorldEvent("group_join", c.username, c.room, g.id)
	s.log.ResponseOK(c.ip, c.username, "GROUP", "group="+g.id)
	c.enqueue(FormatOK("group=" + g.id))

	// Send one JOIN per existing member so the newcomer can populate its roster, then one for itself.
	joinSelf := FormatEvt("GROUP", "JOIN", c.username)
	for _, m := range g.members {
		c.enqueue(FormatEvt("GROUP", "JOIN", m.username))
		m.enqueue(joinSelf)
	}
	g.members = append(g.members, c)
	c.group = g
	c.enqueue(joinSelf)
}

func (s *Server) handleGroupLeaveLocked(c *client) {
	if c.group == nil {
		s.sendErrLocked(c, "GROUP", ErrNotInGroup)
		return
	}
	gid := c.group.id
	s.leaveGroupLocked(c)
	s.log.WorldEvent("group_leave", c.username, c.room, gid)
	s.log.ResponseOK(c.ip, c.username, "GROUP", "left="+gid)
	c.enqueue(FormatOK(""))
}

func (s *Server) leaveGroupLocked(c *client) {
	g := c.group
	if g == nil {
		return
	}
	c.group = nil
	g.members = slices.DeleteFunc(g.members, func(m *client) bool { return m == c })
	if len(g.members) == 0 {
		delete(s.groups, g.id)
		return
	}
	if g.leader == c.username {
		g.leader = g.members[0].username
		// Old invites carry the previous leader's name; clear them so stale invites cannot linger.
		clear(g.invites)
	}
	s.broadcastGroupLocked(g, FormatEvt("GROUP", "LEAVE", c.username))
}

// cleanupPlayerGroupsLocked removes the player from any group and purges pending invites for that username.
func (s *Server) cleanupPlayerGroupsLocked(c *client, username string) {
	s.leaveGroupLocked(c)
	for _, g := range s.groups {
		delete(g.invites, username)
	}
}

func (s *Server) findGroupByLeaderLocked(leader string) *group {
	for _, g := range s.groups {
		if g.leader == leader {
			return g
		}
	}
	return nil
}

func (s *Server) broadcastGroupLocked(g *group, line string) {
	for _, m := range g.members {
		m.enqueue(line)
	}
}
