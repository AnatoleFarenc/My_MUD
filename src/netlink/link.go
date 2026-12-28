package netlink

import (
	"strings"
	"unicode"

	"tap/src/world"
)

var noReply = map[string]bool{"WALK": true}

const quietMark = "~"

const probeMark = "?WALK"

func wireLine(r world.Request) string {
	line := strings.Join(append([]string{r.Name}, r.Args...), " ")
	return strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, line)
}

func (l *NetLink) Send(r world.Request) {
	line := wireLine(r)

	if r.Name == "WALK" {
		l.sendWalk(line)
		return
	}
	if r.Name == "MOVE" {
		l.mu.Lock()
		l.walkDirty = false
		l.mu.Unlock()
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	select {
	case l.outbox <- line:
		if !noReply[r.Name] {
			entry := pendingName(r)
			if r.Silent {
				entry = quietMark + entry
			}
			l.pending = append(l.pending, entry)
		}
	default:
	}
}

func (l *NetLink) popPending() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.pending) == 0 {
		return ""
	}
	cmd := l.pending[0]
	l.pending = l.pending[1:]
	return cmd
}

func (l *NetLink) Events() <-chan world.Event { return l.events }

func (l *NetLink) Close() error {
	var err error
	l.once.Do(func() {
		close(l.done)
		err = l.conn.Close()
	})
	return err
}

func (l *NetLink) takeWalke() (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.walkDirty {
		return "", false
	}
	l.walkDirty = false
	return l.walk, true
}

func (l *NetLink) sendWalk(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch l.walkMode {
	case walkUnsupported:
		return
	case walkUnknown:
		if cap(l.outbox)-len(l.outbox) >= 2 {
			l.outbox <- line
			l.outbox <- "WHO"
			l.pending = append(l.pending, probeMark, quietMark+"WHO")
			l.walkMode = walkProbing
			return
		}
	}
	l.walk, l.walkDirty = line, true
}

func (l *NetLink) popReply(isErr bool) (cmd string, swallow bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.pending) > 0 && l.pending[0] == probeMark {
		l.pending = l.pending[1:]
		if isErr {
			l.walkMode, l.walkDirty = walkUnsupported, false
			return "", true
		}
		l.walkMode = walkSupported
	}
	if len(l.pending) == 0 {
		return "", false
	}
	cmd = l.pending[0]
	l.pending = l.pending[1:]
	return cmd, false
}
