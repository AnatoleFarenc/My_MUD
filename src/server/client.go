package server

import (
	"bufio"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const (
	sendQueueSize = 64
	readBufSize   = 4096
	maxDrainBytes = 64 * 1024
	writeTimeout  = 5 * time.Second
)

var errDrainLimit = errors.New("line drain limit exceeded")

type client struct {
	conn             net.Conn
	ip               string
	username         string      // guarded by Server.mu
	room             string      // guarded by Server.mu
	placed           bool        // guarded by Server.mu; true once client sent WALK in current room
	group            *group      // guarded by Server.mu
	removed          bool        // guarded by Server.mu
	cmdLimiter       tokenBucket // guarded by Server.mu
	walkLimiter      tokenBucket // guarded by Server.mu
	cmdDropped       int         // guarded by Server.mu
	walkDropped      int         // guarded by Server.mu
	lastCmdAbuseLog  time.Time   // guarded by Server.mu
	lastWalkAbuseLog time.Time   // guarded by Server.mu
	send             chan string
	done             chan struct{}
	writeDone        chan struct{}
	closeOnce        sync.Once
}

func newClient(conn net.Conn, lim RateLimits, now time.Time) *client {
	return &client{
		conn:        conn,
		ip:          conn.RemoteAddr().String(),
		cmdLimiter:  newTokenBucket(lim.CmdPerSec, lim.CmdBurst, now),
		walkLimiter: newTokenBucket(lim.WalkPerSec, lim.WalkBurst, now),
		send:        make(chan string, sendQueueSize),
		done:        make(chan struct{}),
		writeDone:   make(chan struct{}),
	}
}

// enqueue pushes a line without blocking; a stalled client is dropped so broadcasts never stall.
func (c *client) enqueue(line string) {
	select {
	case c.send <- line:
	case <-c.done:
	default:
		c.close()
	}
}

// sendAndClose queues a final reply followed by an empty sentinel to flush before closing.
func (c *client) sendAndClose(line string) {
	select {
	case c.send <- line:
	case <-c.done:
		return
	default:
		c.close()
		return
	}
	select {
	case c.send <- "":
	case <-c.done:
	default:
		c.close()
	}
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

func (c *client) writeLoop() {
	defer close(c.writeDone)
	for {
		select {
		case msg := <-c.send:
			if msg == "" {
				c.close()
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := io.WriteString(c.conn, msg); err != nil {
				c.close()
				return
			}
		case <-c.done:
			return
		}
	}
}

// readLineLimited reads one '\n'-terminated line from r, supporting fragmented and coalesced TCP packets.
// Lines exceeding maxBytes are drained up to '\n' (or maxDrainBytes) without unbounded memory growth.
func readLineLimited(r *bufio.Reader, maxBytes int) (line string, tooLong bool, err error) {
	chunk, err := r.ReadSlice('\n')
	if err == nil {
		n := len(chunk) - 1 // exclude '\n'
		if n > 0 && chunk[n-1] == '\r' {
			n--
		}
		if n > maxBytes {
			return "", true, nil
		}
		return string(chunk), false, nil
	}
	if !errors.Is(err, bufio.ErrBufferFull) {
		return "", false, err
	}

	drained := len(chunk)
	for errors.Is(err, bufio.ErrBufferFull) {
		if drained > maxDrainBytes {
			return "", true, errDrainLimit
		}
		chunk, err = r.ReadSlice('\n')
		drained += len(chunk)
	}
	if err != nil {
		return "", false, err
	}
	return "", true, nil
}
