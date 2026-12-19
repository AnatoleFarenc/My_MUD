package netlink

import (
	"bufio"
	"io"
	"net"
	"time"
)

const dialTimeout = 5 * time.Second

type NetLink struct {	
	conn net.Conn
	scanner *bufio.Scanner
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