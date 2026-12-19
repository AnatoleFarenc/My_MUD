// Package sim is a fake server: it plays the events a real server would send,
// so the client can be tested without a network. Each process has its own
// instance: two clients do NOT see each other through it.
package sim

import (
	"math"
	"time"

	"tap/src/world"
)

const (
	botStep = 0.25                   // cells per tick, like a real player
	botTick = 100 * time.Millisecond // same rate as the client tick
)

type Config struct {
	Bot      []world.Position // waypoints of the fake player (must be walkable cells)
	ItemID   string
	ItemKind string
	ItemAt   world.Position
	Respawn  time.Duration // the item comes back after this delay
	DoorID   string
	DoorExit string 
	DoorAt	 world.Position
}

func Default() Config {
	return Config{
		// Adjust to free cells of your map.
		Bot:      []world.Position{{X: 4.5, Y: 5.5}, {X: 4.5, Y: 6.5}},
		ItemID:   "k1",
		ItemKind: "key",
		ItemAt:   world.Position{X: 4.5, Y: 4.5}, // 1 cell from the start position
		Respawn:  5 * time.Second,
		DoorID:   "door_e",
		DoorExit: "east",
		DoorAt:   world.Position{X: 5.5, Y: 5.5},
	}
}

type Server struct {
	cfg  Config
	in   chan world.Request
	out  chan world.Event
	done chan struct{}
}

func New(cfg Config) *Server {
	s := &Server{
		cfg:  cfg,
		in:   make(chan world.Request, 16),
		out:  make(chan world.Event, 64),
		done: make(chan struct{}),
	}
	go s.run()
	return s
}

// Send never blocks the UI: if the queue is full the request is dropped.
func (s *Server) Send(r world.Request) {
	select {
	case s.in <- r:
	default:
	}
}

func (s *Server) Events() <-chan world.Event { return s.out }

// Close stops the server. Call it once.
func (s *Server) Close() { close(s.done) }

func (s *Server) emit(ev world.Event) {
	select {
	case s.out <- ev:
	case <-s.done:
	}
}

func (s *Server) spawn() {
	s.emit(world.ItemSpawned{ID: s.cfg.ItemID, Kind: s.cfg.ItemKind, X: s.cfg.ItemAt.X, Y: s.cfg.ItemAt.Y})
}

// patrol turns waypoints into a path of botStep-sized steps, going there and back.
func patrol(way []world.Position) []world.Position {
	if len(way) == 0 {
		return nil
	}
	var fwd []world.Position
	for i := 0; i+1 < len(way); i++ {
		a, b := way[i], way[i+1]
		dist := math.Max(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y))
		n := int(math.Ceil(dist / botStep))
		if n < 1 {
			n = 1
		}
		for k := 0; k < n; k++ {
			f := float64(k) / float64(n)
			fwd = append(fwd, world.Position{X: a.X + (b.X-a.X)*f, Y: a.Y + (b.Y-a.Y)*f})
		}
	}
	fwd = append(fwd, way[len(way)-1])

	path := append([]world.Position(nil), fwd...)
	for i := len(fwd) - 2; i > 0; i-- { // back, without repeating both ends
		path = append(path, fwd[i])
	}
	return path
}

// run owns all the fake world state: no mutex needed, everything goes through channels.
func (s *Server) run() {
	itemHere := true
	s.spawn()

	s.emit(world.DoorSpawned{ID: s.cfg.DoorID, Exit: s.cfg.DoorExit, X: s.cfg.DoorAt.X, Y: s.cfg.DoorAt.Y})

	path := patrol(s.cfg.Bot)
	step := 0
	if len(path) > 0 {
		s.emit(world.EntityMoved{ID: "bot", X: path[0].X, Y: path[0].Y})
	}

	var botC <-chan time.Time // nil channel = never fires
	if len(path) > 1 {
		t := time.NewTicker(botTick)
		defer t.Stop()
		botC = t.C
	}
	var respawn <-chan time.Time

	for {
		select {
		case <-s.done:
			return
		case <-botC:
			step++
			p := path[step%len(path)]
			s.emit(world.EntityMoved{ID: "bot", X: p.X, Y: p.Y})
		case r := <-s.in:
			if r.Name == "MOVE" && len(r.Args) == 1 && r.Args[0] == s.cfg.DoorExit {
				// A real server would change the room: here we only prove the request arrived.
				s.emit(world.Notice{Text: "(sim) you went through the " + s.cfg.DoorExit + " door"})
			}
			if r.Name == "TAKE" && len(r.Args) == 1 && r.Args[0] == s.cfg.ItemID && itemHere {
				itemHere = false
				s.emit(world.ItemGone{ID: s.cfg.ItemID})
				respawn = time.After(s.cfg.Respawn)
			}
		case <-respawn:
			itemHere, respawn = true, nil
			s.spawn()
		}
	}
}