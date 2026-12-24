package netlink

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"tap/src/protocol"
	"tap/src/world"
)

func Connect(addr, name string) (*NetLink, error) {
	if name == "" || strings.ContainsAny(name, " \t\r\n") {
		return nil, fmt.Errorf("invalid username: %q", name)
	}

	conn, err := net.DialTimeout("tcp", addr, dialTimeout)
	if err != nil {
		return nil, err
	}
	l := &NetLink{
		conn:    conn,
		scanner: bufio.NewScanner(conn),
		outbox:  make(chan string, 64),
		events:  make(chan world.Event, 64),
		done:    make(chan struct{}),
		self:    name,
	}
	l.scanner.Buffer(make([]byte, 0, 4096), 1<<20)

	conn.SetDeadline(time.Now().Add(dialTimeout))
	if err := l.handshake(name); err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})

	go l.readLoop()
	go l.writeLoop()
	return l, nil
}

func (l *NetLink) handshake(name string) error {
	//server -> hello proto=1
	line, err := l.readLine()
	if err != nil {
		return fmt.Errorf("reading greeting: %w", err)
	}
	msg, err := protocol.Parse(line)
	if err != nil {
		return fmt.Errorf("bad greeting %q: %w", line, err)
	}
	if ok, isOk := msg.(protocol.OKMsg); !isOk || !strings.HasPrefix(ok.Data, "hello") {
		return fmt.Errorf("unexpected greeting %q", line)
	}

	//client -> CONNECT name
	if _, err := fmt.Fprintf(l.conn, "CONNECT %s\n", name); err != nil {
		return err
	}

	//server -> OK connected  or ERR 201 NAME_IN_USE
	line, err = l.readLine()
	if err != nil {
		return fmt.Errorf("reading CONNECT reply: %w", err)
	}
	msg, err = protocol.Parse(line)
	if err != nil {
		return fmt.Errorf("bad reply %q: %w", line, err)
	}
	switch m := msg.(type) {
	case protocol.OKMsg:
		return nil
	case protocol.ErrMsg:
		return fmt.Errorf("server refused: %d %s", m.Code, m.Text)
	}
	return fmt.Errorf("unexpected reply %q", line)
}
