package netlink

import (
	"bufio"
	"io"
	"net"
	"sync"
	"time"
	
	"tap/src/world"
)

const dialTimeout = 5 * time.Second
const walkEvery = 200 * time.Millisecond

type NetLink struct {
	conn    net.Conn
	scanner *bufio.Scanner

	outbox    chan string
	events    chan world.Event
	done      chan struct{}
	once      sync.Once
	mu        sync.Mutex
	pending   []string
	walk      string
	walkDirty bool
	self      string
}

func (l *NetLink) readLine() (string, error) {
	if !l.scanner.Scan() {
		if err := l.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return l.scanner.Text(), nil
}
