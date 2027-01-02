package server

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

var singleLineReplacer = strings.NewReplacer("\r", " ", "\n", " ")

func (s *Server) handleWhoLocked(c *client, args string) {
	if args != "" {
		s.sendErrLocked(c, "WHO", ErrBadRequest)
		return
	}
	payload := fmt.Sprintf("players=%d", len(s.byName))
	s.log.ResponseOK(c.ip, c.username, "WHO", payload)
	c.enqueue(FormatOK(payload))
}

func (s *Server) handleChatLocked(c *client, args string) {
	scopeRaw, msg, ok := strings.Cut(args, " ")
	msg = strings.TrimLeft(msg, " ")
	if !ok || msg == "" {
		s.sendErrLocked(c, "CHAT", ErrBadRequest)
		return
	}
	scope := strings.ToUpper(scopeRaw)
	switch scope {
	case "GLOBAL":
		s.log.ResponseOK(c.ip, c.username, "CHAT", "GLOBAL")
		c.enqueue(FormatOK(""))
		s.broadcastAllAuthLocked(FormatEvt("GLOBAL", "CHAT", c.username, msg))
	case "ROOM":
		s.log.ResponseOK(c.ip, c.username, "CHAT", "ROOM")
		c.enqueue(FormatOK(""))
		s.broadcastRoomLocked(c.room, nil, FormatEvt("ROOM", "CHAT", c.username, msg))
	case "GROUP":
		if c.group == nil {
			s.sendErrLocked(c, "CHAT", ErrNotInGroup)
			return
		}
		s.log.ResponseOK(c.ip, c.username, "CHAT", "GROUP")
		c.enqueue(FormatOK(""))
		s.broadcastGroupLocked(c.group, FormatEvt("GROUP", "CHAT", c.username, msg))
	default:
		s.sendErrLocked(c, "CHAT", ErrBadRequest)
	}
}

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
	case "USE":
		s.handleUseLocked(c, cmd.Args)
	case "INVENTORY":
		s.handleInventoryLocked(c, cmd.Args)
	case "TALK":
		s.handleTalkLocked(c, cmd.Args)
	case "ATTACK":
		s.handleAttackLocked(c, cmd.Args)
	case "STATUS":
		s.handleStatusLocked(c, cmd.Args)
	case "QUEST":
		s.handleQuestLocked(c, cmd.Args)
	case "QUESTS":
		s.handleQuestsLocked(c, cmd.Args)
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
	s.sendRoomPositionsLocked(c)
	s.sendRoomEntitiesLocked(c)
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
	c.placed = false
	s.log.WorldEvent("move", c.username, newRoom, oldRoom+"->"+newRoom)
	s.log.ResponseOK(c.ip, c.username, "MOVE", "room="+newRoom)
	c.enqueue(FormatOK("room=" + newRoom))

	if oldRoom != newRoom {
		s.broadcastRoomLocked(oldRoom, c, FormatEvt("ROOM", "PRESENCE", "LEAVE", c.username))
		s.broadcastRoomLocked(newRoom, c, FormatEvt("ROOM", "PRESENCE", "ENTER", c.username))
		s.sendRoomPositionsLocked(c)
	}
}

// sendRoomPositionsLocked informs c of the coordinates of other players in c.room who have walked.
func (s *Server) sendRoomPositionsLocked(c *client) {
	names := make([]string, 0)
	for o := range s.clients {
		if o != c && o.username != "" && o.room == c.room && o.placed {
			names = append(names, o.username)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if x, y, ok := s.world.Position(name); ok {
			c.enqueue(FormatEvt("ROOM", "POS", name, fmt.Sprintf("%.2f", x), fmt.Sprintf("%.2f", y)))
		}
	}
}

func entityType(id string) string {
	if i := strings.LastIndexByte(id, '.'); i >= 0 && i+1 < len(id) {
		return id[i+1:]
	}
	return id
}

func formatEntitySpawn(kind, id string, x, y float64) string {
	return FormatEvt("ROOM", kind, "SPAWN", id, entityType(id), fmt.Sprintf("%.2f", x), fmt.Sprintf("%.2f", y))
}

func (s *Server) sendRoomEntitiesLocked(c *client) {
	for _, e := range s.world.RoomEntities(c.room) {
		c.enqueue(formatEntitySpawn(e.Kind, e.ID, e.X, e.Y))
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
	c.placed = true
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
	s.broadcastRoomLocked(c.room, nil, FormatEvt("ROOM", "ITEM", "GONE", itemID))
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
	x, y, ok := s.world.Position(c.username)
	if !ok {
		x, y = 1.5, 1.5
	}
	s.broadcastRoomLocked(c.room, nil, formatEntitySpawn("ITEM", itemID, x, y))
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

func (s *Server) handleUseLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "USE", ErrBadRequest)
		return
	}
	itemID, changes, perr := s.world.Use(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "USE", perr)
		return
	}
	s.log.WorldEvent("use", c.username, c.room, itemID)
	for _, ch := range changes {
		s.log.WorldEvent("use_effect", c.username, c.room, ch)
	}
	s.log.ResponseOK(c.ip, c.username, "USE", "used="+itemID)
	c.enqueue(FormatOK("used=" + itemID))
}

func (s *Server) handleAttackLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "ATTACK", ErrBadRequest)
		return
	}
	oldRoom := c.room
	res, changes, perr := s.world.Attack(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "ATTACK", perr)
		return
	}
	line, err := FormatOKJSON(res)
	if err != nil {
		s.sendErrLocked(c, "ATTACK", &ProtoError{901, "SEND_FAILED"})
		return
	}
	detail := fmt.Sprintf("target=%s dmg=%d target_hp=%d attacker_hp=%d status=%s",
		args, res.Damage, res.TargetHP, res.AttackerHP, res.Status)
	s.log.WorldEvent("combat", c.username, oldRoom, detail)
	for _, ch := range changes {
		s.log.WorldEvent("combat_effect", c.username, oldRoom, ch)
	}
	s.log.ResponseOK(c.ip, c.username, "ATTACK", detail)
	c.enqueue(line)

	// Broadcast combat summary using RFC-compliant ROOM CHAT so every TAP client can display it.
	summary := fmt.Sprintf("%s attacked %s (damage=%d, target_hp=%d, status=%s)",
		c.username, args, res.Damage, res.TargetHP, res.Status)
	s.broadcastRoomLocked(oldRoom, c, FormatEvt("ROOM", "CHAT", "SERVER", summary))

	if res.TargetHP <= 0 {
		targetID := res.DefeatedNPCID
		if targetID == "" {
			targetID = args
		}
		// Only emit GONE for single-token canonical IDs (netlink requires 2 tokens after NPC).
		if targetID != "" && !strings.ContainsAny(targetID, " \t") {
			s.broadcastRoomLocked(oldRoom, nil, FormatEvt("ROOM", "NPC", "GONE", targetID))
		}
	}

	if res.RespawnRoom != "" && res.RespawnRoom != oldRoom {
		c.room = res.RespawnRoom
		c.placed = false
		s.log.WorldEvent("respawn", c.username, res.RespawnRoom, oldRoom+"->"+res.RespawnRoom)
		s.broadcastRoomLocked(oldRoom, c, FormatEvt("ROOM", "PRESENCE", "LEAVE", c.username))
		s.broadcastRoomLocked(res.RespawnRoom, c, FormatEvt("ROOM", "PRESENCE", "ENTER", c.username))
		s.sendRoomPositionsLocked(c)
	}
}

func (s *Server) handleStatusLocked(c *client, args string) {
	if args != "" {
		s.sendErrLocked(c, "STATUS", ErrBadRequest)
		return
	}
	st := s.world.Status(c.username)
	line, err := FormatOKJSON(st)
	if err != nil {
		s.sendErrLocked(c, "STATUS", &ProtoError{901, "SEND_FAILED"})
		return
	}
	s.log.ResponseOK(c.ip, c.username, "STATUS", fmt.Sprintf("%d/%d %s", st.HP, st.MaxHP, st.Status))
	c.enqueue(line)
}

func (s *Server) handleQuestLocked(c *client, args string) {
	if args == "" {
		s.sendErrLocked(c, "QUEST", ErrBadRequest)
		return
	}
	q, changes, perr := s.world.Quest(c.username, args)
	if perr != nil {
		s.sendErrLocked(c, "QUEST", perr)
		return
	}
	line, err := FormatOKJSON(q)
	if err != nil {
		s.sendErrLocked(c, "QUEST", &ProtoError{901, "SEND_FAILED"})
		return
	}
	s.log.QuestEvent("quest", c.username, q.QuestID, q.Status)
	for _, ch := range changes {
		s.log.QuestEvent("quest_effect", c.username, q.QuestID, ch)
	}
	s.log.ResponseOK(c.ip, c.username, "QUEST", q.QuestID)
	c.enqueue(line)
}

func (s *Server) handleQuestsLocked(c *client, args string) {
	if args != "" {
		s.sendErrLocked(c, "QUESTS", ErrBadRequest)
		return
	}
	qs := s.world.Quests(c.username)
	if qs == nil {
		qs = []QuestSummary{}
	}
	line, err := FormatOKJSON(qs)
	if err != nil {
		s.sendErrLocked(c, "QUESTS", &ProtoError{901, "SEND_FAILED"})
		return
	}
	s.log.ResponseOK(c.ip, c.username, "QUESTS", fmt.Sprintf("count=%d", len(qs)))
	c.enqueue(line)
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
