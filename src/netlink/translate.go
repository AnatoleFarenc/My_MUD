package netlink

import (
	"fmt"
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
			return nil
		}
		label := strings.ToLower(string(m.Type))
		if m.Name == "CHAT" {
			from , text, _ := strings.Cut(m.Args, " ")
			return []world.Event{world.Chat{Scope: scopeOf(m.Type), From: from, Text: text}}
		}
		return notice(fmt.Sprintf("[%s] %s %s", label, m.Name, m.Args))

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
