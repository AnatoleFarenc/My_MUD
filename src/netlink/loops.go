package netlink

import (
	"fmt"
	"strings"
	"time"

	"tap/src/protocol"
	"tap/src/world"
)

func (l *NetLink) writeLoop() {
	tick := time.NewTicker(walkEvery)
	defer tick.Stop()
	for {
		select {
		case line := <-l.outbox:
			if _, err := fmt.Fprintf(l.conn, "%s\n", line); err != nil {
				l.Close()
				return
			}
		case <-tick.C:
			if line, ok := l.takeWalke(); ok {
				if _, err := fmt.Fprintf(l.conn, "%s\n", line); err != nil {
					l.Close()
					return
				}
			}
		case <-l.done:
			return
		}
	}
}

func (l *NetLink) readLoop() {
	defer close(l.events)
	for {
		line, err := l.readLine()
		if err != nil {
			l.emit(world.Notice{Text: "connection lost", Error: true})
			l.Close()
			return
		}

		msg, err := protocol.Parse(line)
		if err != nil {
			if text := printable(line); text != "" {
				l.emit(world.Notice{Text: "? " + text})
			}
			continue
		}
		cmd := ""
		switch msg.(type) {
		case protocol.OKMsg, protocol.ErrMsg:
			_, isErr := msg.(protocol.ErrMsg)
			var swallow bool
			cmd, swallow = l.popReply(isErr)
			if swallow {
				l.emit(world.Notice{Text: "this server has no WALK: walking stays local, use MOVE to change room", Error: true})
				l.emit(world.WalkUnsupported{})
				continue
			}
		}
		cmd, quiet := strings.CutPrefix(cmd, quietMark)
		evs := translate(msg, cmd)
		if quiet {
			evs = withoutNotices(evs)
		}
		for _, ev := range evs {
			if m, ok := ev.(world.MemberJoined); ok && m.Name == l.self {
				continue
			}
			l.emit(l.asSelf(ev))
		}
	}
}

func (l *NetLink) emit(ev world.Event) {
	select {
	case l.events <- ev:
	case <-l.done:
	}
}

func (l *NetLink) asSelf(ev world.Event) world.Event {
	if m, ok := ev.(world.EntityMoved); ok && m.ID == l.self {
		return world.SelfMoved{X: m.X, Y: m.Y}
	}
	return ev
}

func withoutNotices(evs []world.Event) []world.Event {
	var out []world.Event
	for _, ev := range evs {
		if _, isNotice := ev.(world.Notice); !isNotice {
			out = append(out, ev)
		}
	}
	return out
}
