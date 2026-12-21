package netlink

import (
	"fmt"
	"strings"

	"tap/src/protocol"
	"tap/src/world"
)

func translate(msg protocol.Message, cmd string) []world.Event {
	switch m := msg.(type){
	case protocol.OKMsg:
		if cmd == "" {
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
		return notice(text)
	case protocol.EvtMsg:
		if m.Type == protocol.EventStats {
			return nil
		}
		label := strings.ToLower(string(m.Type))
		if m.Name == "CHAT" {
			return notice(fmt.Sprintf("[%s] %s", label, m.Args))
		}
		return notice(fmt.Sprintf("[%s] %s %s", label, m.Name, m.Args))
	
	}
	return nil
}

func notice(text string) []world.Event {
	return []world.Event{world.Notice{Text: text}}
}