package server

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

var singleLineReplacer = strings.NewReplacer("\r", " ", "\n", " ")

func (s *Server) dispatchWorldLocked(c *client, cmd Command) {
	if s.world == nil {
		s.sendErrLocked(c, cmd.Name, ErrBadRequest)
		return
	}
	switch cmd.Name {
	case "LOOK":
		s.handleLookLocked(c, cmd.Args)
	case "MOVE":
		s.handleMoveLocked(c, cmd.Args)
	case "WALK":
		s.handleWalkLocked(c, cmd.Args)
	case "TAKE":
		s.handleTakeLocked(c, cmd.Args)
	case "DROP":
		s.handleDropLocked(c, cmd.Args)
	case "INVENTORY":
		s.handleInventoryLocked(c, cmd.Args)
	case "TALK":
		s.handleTalkLocked(c, cmd.Args)
	}
}

func (s *Server) handleLookLocked(c *client, args string) {
	if args != "" {
		s.sendErrLocked(c, "LOOK", ErrBadRequest)
		return
	}
	data, perr := s.world.Look(c.room, s.playersInRoomLocked(c.room))
	if perr != nil {
		s.sendErrLocked(c, "LOOK", perr)
		return
	}
	data.Normalize()
	line, err := FormatOKJSON(data)
	if err != nil {
		s.sendErrLocked(c, "LOOK", &ProtoError{901, "SEND_FAILED"})
		return
	}
	s.log.ResponseOK(c.ip, c.username, "LOOK", c.room)
	c.enqueue(line)
}

func (s *Server) handleMoveLocked(c *client, args string) {
	if args == "" || strings.ContainsAny(args, " \t") {
		s.sendErrLocked(c, "MOVE", ErrBadRequest)
		return
	}
	oldRoom, newRoom, perr := s.world.Move(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "MOVE", perr)
		return
	}
	c.room = newRoom
	s.log.WorldEvent("move", c.username, newRoom, oldRoom+"->"+newRoom)
	s.log.ResponseOK(c.ip, c.username, "MOVE", "room="+newRoom)
	c.enqueue(FormatOK("room=" + newRoom))

	if oldRoom != newRoom {
		s.broadcastRoomLocked(oldRoom, c, FormatEvt("ROOM", "PRESENCE", "LEAVE", c.username))
		s.broadcastRoomLocked(newRoom, c, FormatEvt("ROOM", "PRESENCE", "ENTER", c.username))
	}
}

// handleWalkLocked processes "WALK <x> <y>" (x=col, y=row) without ever sending OK/ERR,
// matching the client's pending-reply contract (Anatole's netlink).
func (s *Server) handleWalkLocked(c *client, args string) {
	fields := strings.Fields(args)
	if len(fields) != 2 {
		s.log.Warn("invalid_walk", "ip", c.ip, "player", c.username, "args", args)
		return
	}
	x, errX := strconv.ParseFloat(fields[0], 64)
	y, errY := strconv.ParseFloat(fields[1], 64)
	if errX != nil || errY != nil || math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
		s.log.Warn("invalid_walk", "ip", c.ip, "player", c.username, "args", args)
		return
	}

	curX, curY, ok := s.world.Walk(c.username, x, y)
	evt := FormatEvt("ROOM", "POS", c.username, fmt.Sprintf("%.2f", curX), fmt.Sprintf("%.2f", curY))
	if !ok {
		c.enqueue(evt)
		return
	}
	s.broadcastRoomLocked(c.room, c, evt)
}

func (s *Server) handleTakeLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "TAKE", ErrBadRequest)
		return
	}
	itemID, perr := s.world.Take(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "TAKE", perr)
		return
	}
	s.log.WorldEvent("take", c.username, c.room, itemID)
	s.log.ResponseOK(c.ip, c.username, "TAKE", "taken="+itemID)
	c.enqueue(FormatOK("taken=" + itemID))
}

func (s *Server) handleDropLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "DROP", ErrBadRequest)
		return
	}
	itemID, perr := s.world.Drop(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "DROP", perr)
		return
	}
	s.log.WorldEvent("drop", c.username, c.room, itemID)
	s.log.ResponseOK(c.ip, c.username, "DROP", "dropped="+itemID)
	c.enqueue(FormatOK("dropped=" + itemID))
}

func (s *Server) handleInventoryLocked(c *client, args string) {
	if args != "" {
		s.sendErrLocked(c, "INVENTORY", ErrBadRequest)
		return
	}
	items := s.world.Inventory(c.username)
	if items == nil {
		items = []string{}
	}
	line, err := FormatOKJSON(items)
	if err != nil {
		s.sendErrLocked(c, "INVENTORY", &ProtoError{901, "SEND_FAILED"})
		return
	}
	s.log.ResponseOK(c.ip, c.username, "INVENTORY", strings.TrimSpace(line))
	c.enqueue(line)
}

func (s *Server) handleTalkLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "TALK", ErrBadRequest)
		return
	}
	dialogue, changes, perr := s.world.Talk(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "TALK", perr)
		return
	}
	// Prevent embedded newlines in YAML dialogues from splitting into fake protocol frames.
	clean := strings.TrimSpace(singleLineReplacer.Replace(dialogue))
	s.log.WorldEvent("talk", c.username, c.room, args)
	for _, ch := range changes {
		s.log.WorldEvent("talk_effect", c.username, c.room, ch)
	}
	s.log.ResponseOK(c.ip, c.username, "TALK", clean)
	c.enqueue(FormatOK(clean))
}

func (s *Server) playersInRoomLocked(roomID string) []string {
	players := make([]string, 0)
	for c := range s.clients {
		if c.username != "" && c.room == roomID {
			players = append(players, c.username)
		}
	}
	slices.Sort(players)
	return players
}
