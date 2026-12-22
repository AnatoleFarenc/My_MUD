package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
)

const DefaultAddr = ":4242"

// Server manages TCP connections, RFC 42TAP sessions, broadcasts, and logging.
type Server struct {
	world World
	log   *Logger

	mu      sync.Mutex
	clients map[*client]struct{}
	byName  map[string]*client
	ln      net.Listener
	closed  bool

	wg sync.WaitGroup
}

func NewServer(world World, log *Logger) *Server {
	if log == nil {
		log = NewLogger(nil, nil)
	}
	return &Server{
		world:   world,
		log:     log,
		clients: make(map[*client]struct{}),
		byName:  make(map[string]*client),
	}
}

func (s *Server) ListenAndServe(addr string) error {
	if addr == "" {
		addr = DefaultAddr
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.Serve(ln)
}

func (s *Server) Serve(ln net.Listener) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		_ = ln.Close()
		return net.ErrClosed
	}
	s.ln = ln
	s.mu.Unlock()

	s.log.Info("server_listening", "addr", ln.Addr().String())
	for {
		conn, err := ln.Accept()
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed || errors.Is(err, net.ErrClosed) {
				return nil
			}
			s.log.Error("accept_error", "err", err.Error())
			continue
		}
		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.handleConn(c)
		}(conn)
	}
}

func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	ln := s.ln
	active := make([]*client, 0, len(s.clients))
	for c := range s.clients {
		active = append(active, c)
	}
	s.mu.Unlock()

	var closeErr error
	if ln != nil {
		closeErr = ln.Close()
	}
	for _, c := range active {
		c.close()
	}
	s.wg.Wait()
	return closeErr
}

func (s *Server) handleConn(conn net.Conn) {
	c := newClient(conn)

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		c.close()
		return
	}
	s.clients[c] = struct{}{}
	s.mu.Unlock()

	s.log.Connect(c.ip)
	go c.writeLoop()
	c.enqueue(Greeting)

	reason := "eof"
	defer func() {
		s.disconnectClient(c, reason)
		c.close()
		<-c.writeDone
	}()

	reader := bufio.NewReaderSize(conn, readBufSize)
	for {
		raw, tooLong, err := readLineLimited(reader, MaxLineBytes)
		if err != nil {
			if errors.Is(err, errDrainLimit) {
				s.sendErr(c, "", ErrLineTooLong)
				reason = "line_too_long"
			} else if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				reason = "read_error"
			}
			return
		}
		if tooLong {
			s.sendErr(c, "", ErrLineTooLong)
			continue
		}

		cmd, perr := ParseLine(raw)
		if perr != nil {
			s.sendErr(c, "", perr)
			continue
		}
		if s.dispatch(c, cmd) {
			reason = "quit"
			c.sendAndClose(FormatOK("bye"))
			<-c.writeDone
			return
		}
	}
}

func (s *Server) dispatch(c *client, cmd Command) (quit bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	player := c.username
	// shortcut: WALK skips per-frame INFO logging and flood-limiting until #36 adds aggregated walk metrics.
	if cmd.Name != "WALK" {
		s.log.Command(c.ip, player, cmd.Name, cmd.Args)
	}

	if cmd.Name == "QUIT" {
		s.removeClientLocked(c, "quit")
		s.log.ResponseOK(c.ip, player, "QUIT", "bye")
		return true
	}

	if player == "" {
		if cmd.Name != "CONNECT" {
			s.sendErrLocked(c, cmd.Name, ErrNotAuthenticated)
			return false
		}
		s.handleConnectLocked(c, cmd.Args)
		return false
	}

	switch cmd.Name {
	case "CONNECT":
		s.sendErrLocked(c, cmd.Name, ErrAlreadyAuth)
	case "LOOK", "MOVE", "WALK", "TAKE", "DROP", "INVENTORY", "TALK":
		s.dispatchWorldLocked(c, cmd)
	default:
		s.sendErrLocked(c, cmd.Name, ErrInvalidCommand)
	}
	return false
}

func (s *Server) handleConnectLocked(c *client, username string) {
	if !ValidateUsername(username) {
		s.sendErrLocked(c, "CONNECT", ErrInvalidUsername)
		return
	}
	if _, exists := s.byName[username]; exists {
		s.sendErrLocked(c, "CONNECT", ErrNameInUse)
		return
	}

	var room string
	if s.world != nil {
		room = s.world.AddPlayer(username)
	}
	c.username = username
	c.room = room
	s.byName[username] = c

	s.log.ResponseOK(c.ip, username, "CONNECT", "connected")
	c.enqueue(FormatOK("connected"))
	if room != "" {
		s.broadcastRoomLocked(room, c, FormatEvt("ROOM", "PRESENCE", "ENTER", username))
	}
	s.broadcastStatsLocked()
}

func (s *Server) disconnectClient(c *client, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeClientLocked(c, reason)
}

// removeClientLocked cleans up player state BEFORE broadcasting LEAVE/STATS (RFC 3.3 / subject rule).
func (s *Server) removeClientLocked(c *client, reason string) {
	if c.removed {
		return
	}
	c.removed = true
	delete(s.clients, c)

	username := c.username
	room := c.room
	if username != "" {
		delete(s.byName, username)
		if s.world != nil {
			lastRoom, dropped := s.world.RemovePlayer(username)
			if lastRoom != "" {
				room = lastRoom
			}
			if len(dropped) > 0 {
				s.log.WorldEvent("drop_on_disconnect", username, room, strings.Join(dropped, ","))
			}
		}
		if room != "" {
			s.broadcastRoomLocked(room, c, FormatEvt("ROOM", "PRESENCE", "LEAVE", username))
		}
		s.broadcastStatsLocked()
	}
	s.log.Disconnect(c.ip, username, reason)
}

func (s *Server) sendErr(c *client, cmd string, perr *ProtoError) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sendErrLocked(c, cmd, perr)
}

func (s *Server) sendErrLocked(c *client, cmd string, perr *ProtoError) {
	s.log.ResponseErr(c.ip, c.username, cmd, perr)
	c.enqueue(perr.Line())
}

func (s *Server) broadcastRoomLocked(roomID string, exclude *client, line string) {
	for c := range s.clients {
		if c != exclude && c.username != "" && c.room == roomID {
			c.enqueue(line)
		}
	}
}

func (s *Server) broadcastStatsLocked() {
	line := FormatEvt("STATS", fmt.Sprintf("players=%d", len(s.byName)))
	for c := range s.clients {
		if c.username != "" {
			c.enqueue(line)
		}
	}
}
