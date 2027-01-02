package netlink

import (
	"bufio"
	"io"
	"net"
	"sync"
	"time"

	"tap/src/world"
)

type walkMode int

const dialTimeout = 5 * time.Second

const walkEvery = 200 * time.Millisecond

const (
	walkUnknown     walkMode = iota // not tried yet
	walkProbing                     // first WALK sent, waiting to see if the server answers it
	walkSupported                   // the server stays silent: it knows WALK
	walkUnsupported                 // the server answered with an error: WALK is dropped
)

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
	walkMode  walkMode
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
