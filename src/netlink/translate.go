package netlink

import (
	"fmt"
	"strconv"
	"strings"

	"tap/src/protocol"
	"tap/src/world"
)

func translate(msg protocol.Message, cmd string) []world.Event {
	switch m := msg.(type) {
	case protocol.OKMsg:
		if cmd == "" {
			return nil
		}
		if cmd == "CHAT" && m.Data == "" {
			return nil
		}
		if cmd == "STATUS" {
			v, ok := parseStatus(m.Data)
			if !ok {
				return noticeErr("STATUS: unreadable reply")
			}
			return append(notice(fmt.Sprintf("STATUS: %d/%d %s", v.HP, v.MaxHP, v.Condition)), v)
		}
		if n, ok := parseOnline(m.Data); ok && cmd == "WHO" {
			return append(notice("WHO: "+m.Data), world.OnlineCounted{N: n})
		}
		if npc, ok := strings.CutPrefix(cmd, "TALK "); ok && m.Data != "" {
			return append(notice("TALK: "+m.Data), world.Dialogue{NPC: npc, Text: m.Data})
		}
		switch cmd {
		case "ATTACK":
			if evs, ok := translateCombat(m.Data); ok {
				return evs
			}
		case "QUEST":
			if evs, ok := translateQuest(m.Data); ok {
				return evs
			}
		case "QUESTS":
			if evs, ok := translateQuests(m.Data); ok {
				return evs

			}
		}
		if strings.HasPrefix(cmd, "GROUP") {
			if evs, ok := translateGroupReply(cmd, m.Data); ok {
				return evs
			}
		}
		if cmd == "QUIT" {
			return append(notice("QUIT: "+m.Data), world.SessionEnded{})
		}
		if cmd == "INVENTORY" {
			items, ok := parseInventory(m.Data)
			if !ok {
				return noticeErr("INVENTORY: unreadable reply")
			}
			return append(notice("INVENTORY: "+inventoryText(items)), world.InventoryListed{Items: items})
		}
		if id, ok := strings.CutPrefix(m.Data, "taken="); ok && cmd == "TAKE" && id != "" {
			return append(notice("TAKE: "+m.Data), world.ItemTaken{ID: id})
		}
		if id, ok := strings.CutPrefix(m.Data, "dropped="); ok && cmd == "DROP" && id != "" {
			return append(notice("DROP: "+m.Data), world.ItemDropped{ID: id})
		}
		if id, ok := strings.CutPrefix(m.Data, "used="); ok && cmd == "USE" && id != "" {
			return append(notice("USE: "+m.Data), world.ItemUsed{ID: id})
		}
		if cmd == "MOVE" {
			if id, ok := strings.CutPrefix(m.Data, "room="); ok && id != "" {
				return append(notice("MOVE: "+m.Data), world.RoomChanged{ID: id})
			}
		}
		if cmd == "LOOK" {
			if room, ok := parseLook(m.Data); ok {
				return []world.Event{world.RoomLooked{Room: room}}
			}
			return noticeErr("LOOK: unreadable reply")
		}
		if m.Data == "" {
			return notice(cmd + ": ok")
		}
		return notice(cmd + ": " + m.Data)
	case protocol.ErrMsg:
		text := fmt.Sprintf("error %d %s", m.Code, m.Text)
		if cmd != "" {
			text = cmd + ": " + text
		}
		return []world.Event{world.Notice{Text: text, Error: true}}
	case protocol.EvtMsg:
		if m.Type == protocol.EventStats {
			if n, ok := parseOnline(m.Args); ok {
				return []world.Event{world.OnlineCounted{N: n}}
			}
			return nil
		}
		label := strings.ToLower(string(m.Type))
		if m.Name == "CHAT" {
			from, text, _ := strings.Cut(m.Args, " ")
			return []world.Event{world.Chat{Scope: scopeOf(m.Type), From: from, Text: text}}
		}
		if m.Name == "POS" {
			return translatePos(m.Args)
		}
		if m.Name == "ITEM" || m.Name == "NPC" {
			return translateEntity(m.Name, m.Args)
		}
		evs := notice(fmt.Sprintf("[%s] %s %s", label, m.Name, m.Args))
		if m.Type == protocol.EventGroup {
			evs = append(evs, translateGroupEvent(m.Name, m.Args)...)
		}
		if m.Name == "PRESENCE" {
			action, who, _ := strings.Cut(m.Args, " ")
			switch action {
			case "ENTER":
				evs = append(evs, world.PlayerEntered{ID: who})
			case "LEAVE":
				evs = append(evs, world.EntityLeft{ID: who})
			}
		}
		return evs
	}
	return nil
}

func scopeOf(t protocol.EventType) string {
	switch t {
	case protocol.EventRoom:
		return "ROOM"
	case protocol.EventGlobal:
		return "GLOBAL"
	case protocol.EventGroup:
		return "GROUP"
	}
	return ""
}

func notice(text string) []world.Event {
	return []world.Event{world.Notice{Text: text, Error: false}}
}

func noticeErr(text string) []world.Event {
	return []world.Event{world.Notice{Text: text, Error: true}}
}

func translatePos(args string) []world.Event {
	f := strings.Fields(args)
	if len(f) != 3 {
		return nil
	}
	x, errX := strconv.ParseFloat(f[1], 64)
	y, errY := strconv.ParseFloat(f[2], 64)
	if errX != nil || errY != nil {
		return nil
	}
	return []world.Event{world.EntityMoved{ID: f[0], X: x, Y: y}}
}

func inventoryText(items []string) string {
	if len(items) == 0 {
		return "empty"
	}
	return strings.Join(items, ", ")
}

func translateEntity(kind, args string) []world.Event {
	f := strings.Fields(args)
	switch {
	case len(f) == 2 && f[0] == "GONE":
		if kind == "ITEM" {
			return []world.Event{world.ItemGone{ID: f[1]}}
		}
		return []world.Event{world.NPCGone{ID: f[1]}}
	case len(f) == 5 && f[0] == "SPAWN":
		x, errX := strconv.ParseFloat(f[3], 64)
		y, errY := strconv.ParseFloat(f[4], 64)
		if errX != nil || errY != nil {
			return nil
		}
		if kind == "ITEM" {
			return []world.Event{world.ItemSpawned{ID: f[1], Kind: f[2], X: x, Y: y}}
		}
		return []world.Event{world.NPCSpawned{ID: f[1], Kind: f[2], X: x, Y: y}}
	}
	return nil
}
