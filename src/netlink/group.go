package netlink

import (
	"strings"

	"tap/src/world"
)

func pendingName(r world.Request) string {
	if r.Name == "GROUP" && len(r.Args) > 0 {
		return r.Name + " " + strings.ToUpper(r.Args[0])
	}
	if r.Name == "TALK" && len(r.Args) > 0 {
		return r.Name + " " + strings.Join(r.Args, " ")
	}
	return r.Name
}

func translateGroupReply(cmd, data string) ([]world.Event, bool) {
	switch cmd {
	case "GROUP CREATE", "GROUP JOIN":
		if id, ok := strings.CutPrefix(data, "group="); ok && id != "" {
			return append(notice(cmd+": "+data), world.GroupJoined{ID: id}), true
		}
	case "GROUP LEAVE":
		return append(notice("GROUP LEAVE: ok"), world.GroupLeft{}), true
	}
	return nil, false
}

func translateGroupEvent(name, args string) []world.Event {
	who, _, _ := strings.Cut(strings.TrimSpace(args), " ")
	if who == "" {
		return nil
	}
	switch name {
	case "INVITE":
		return []world.Event{world.GroupInvited{Leader: who}}
	case "JOIN":
		return []world.Event{world.MemberJoined{Name: who}}
	case "LEAVE":
		return []world.Event{world.MemberLeft{Name: who}}
	}
	return nil
}
