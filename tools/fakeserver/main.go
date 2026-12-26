// Command fakeserver is a tiny scripted TAP server for hand testing a client.
//
// It answers the commands the client sends at startup (LOOK, INVENTORY,
// STATUS, WHO) and the usual game commands, so nothing has to be typed in a
// terminal. Every line typed on its standard input is sent as is to all the
// connected clients: use it to push events, for example
//
//	EVT ROOM PRESENCE ENTER bob
//	EVT ROOM POS bob 3.5 2.0
//	EVT STATS players=5
//
// Usage: go run ./tools/fakeserver [-addr :4242] [-echo=false]
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

type room struct {
	ID, Name, Description string
	Exits                 map[string]string
	Players, Items, NPCs  []string
}

// newRooms builds a fresh copy of the little world, one per client, so that
// TAKE and DROP never leak from one session to another.
func newRooms() map[string]*room {
	return map[string]*room{
		"loc.bakery": {
			ID: "loc.bakery", Name: "Village Bakery",
			Description: "A warm bakery filled with the scent of fresh bread.",
			Exits:       map[string]string{"south": "loc.square"},
			Players:     []string{"alice"},
			Items:       []string{"item.herbs", "item.loaf_bread"},
			NPCs:        []string{"npc.baker"},
		},
		"loc.square": {
			ID: "loc.square", Name: "Village Square",
			Description: "A sunny square with a fountain in the middle.",
			Exits:       map[string]string{"north": "loc.bakery"},
			Items:       []string{"item.coin"},
		},
	}
}

type lookRoom struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

type lookReply struct {
	Room    lookRoom `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

// client is one connection and the state of its game session.
type client struct {
	srv       *server
	conn      net.Conn
	wmu       sync.Mutex
	name      string
	room      string
	rooms     map[string]*room
	inventory []string
}

type server struct {
	mu      sync.Mutex
	clients map[*client]bool
	echo    bool
}

func (c *client) send(line string) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	log.Printf("%-8s -> %s", c.label(), line)
	fmt.Fprintf(c.conn, "%s\n", line)
}

func (c *client) label() string {
	if c.name == "" {
		return "(new)"
	}
	return c.name
}

func (s *server) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.clients)
}

func (s *server) broadcast(line string) {
	s.mu.Lock()
	var all []*client
	for c := range s.clients {
		all = append(all, c)
	}
	s.mu.Unlock()
	for _, c := range all {
		c.send(line)
	}
}

// find matches a query with an id ("item.herbs") or its short name ("herbs"),
// ignoring the case.
func find(list []string, query string) (string, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	for _, id := range list {
		short := id[strings.LastIndex(id, ".")+1:]
		if strings.ToLower(id) == q || strings.ToLower(short) == q {
			return id, true
		}
	}
	return "", false
}

func without(list []string, id string) []string {
	var out []string
	for _, x := range list {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

func jsonLine(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "ERR 901 SEND_FAILED"
	}
	return "OK " + string(b)
}

// handle answers one command line. It returns true when the client left.
func (c *client) handle(line string) (quit bool) {
	cmd, args, _ := strings.Cut(strings.TrimSpace(line), " ")
	cmd = strings.ToUpper(cmd)
	r := c.rooms[c.room]

	switch cmd {
	case "CONNECT":
		if c.name != "" {
			c.send("ERR 400 ALREADY_AUTHENTICATED")
			return false
		}
		c.name = strings.TrimSpace(args)
		c.send("OK connected")
		c.srv.broadcast(fmt.Sprintf("EVT STATS players=%d", c.srv.count()))
	case "LOOK":
		c.send(jsonLine(lookReply{
			Room:    lookRoom{r.ID, r.Name, r.Description, r.Exits},
			Players: nonNil(r.Players), Items: nonNil(r.Items), NPCs: nonNil(r.NPCs),
		}))
	case "MOVE":
		next, ok := r.Exits[strings.ToLower(strings.TrimSpace(args))]
		if !ok {
			c.send("ERR 301 NO_EXIT")
			return false
		}
		c.room = next
		c.send("OK room=" + next)
	case "TAKE":
		id, ok := find(r.Items, args)
		if !ok {
			c.send("ERR 404 ITEM_NOT_FOUND")
			return false
		}
		r.Items = without(r.Items, id)
		c.inventory = append(c.inventory, id)
		c.send("OK taken=" + id)
	case "DROP":
		id, ok := find(c.inventory, args)
		if !ok {
			c.send("ERR 404 ITEM_NOT_IN_INVENTORY")
			return false
		}
		c.inventory = without(c.inventory, id)
		r.Items = append(r.Items, id)
		c.send("OK dropped=" + id)
	case "INVENTORY":
		c.send(jsonLine(nonNil(c.inventory)))
	case "WHO":
		c.send(fmt.Sprintf("OK players=%d", c.srv.count()))
	case "STATUS":
		c.send(`OK {"hp": 80, "max_hp": 100, "status": "healthy"}`)
	case "TALK":
		if _, ok := find(r.NPCs, args); !ok {
			c.send("ERR 404 NPC_NOT_FOUND")
			return false
		}
		c.send("OK Welcome to my bakery!")
	case "CHAT":
		scope, text, _ := strings.Cut(args, " ")
		scope = strings.ToUpper(scope)
		if text == "" || (scope != "GLOBAL" && scope != "ROOM" && scope != "GROUP") {
			c.send("ERR 400 BAD_REQUEST")
			return false
		}
		c.send("OK")
		if c.srv.echo {
			c.send(fmt.Sprintf("EVT %s CHAT %s %s", scope, c.name, text))
		}
	case "WALK":
		// No reply: the position corrections, if any, are events.
	case "QUIT":
		c.send("OK bye")
		return true
	default:
		c.send("ERR 400 INVALID_COMMAND")
	}
	return false
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func (s *server) serve(conn net.Conn) {
	c := &client{srv: s, conn: conn, room: "loc.bakery", rooms: newRooms()}
	s.mu.Lock()
	s.clients[c] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, c)
		s.mu.Unlock()
		conn.Close()
		log.Printf("%-8s disconnected", c.label())
	}()

	c.send("OK hello proto=1")
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 64*1024)
	for sc.Scan() {
		line := sc.Text()
		log.Printf("%-8s <- %s", c.label(), line)
		if c.handle(line) {
			return
		}
	}
}

func main() {
	addr := flag.String("addr", ":4242", "listen address")
	echo := flag.Bool("echo", true, "send our own CHAT messages back to their sender as events")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	s := &server{clients: map[*client]bool{}, echo: *echo}
	log.Printf("fake TAP server on %s (type EVT lines here to push them to the clients)", ln.Addr())

	go func() {
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			if line := strings.TrimSpace(in.Text()); line != "" {
				s.broadcast(line)
			}
		}
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go s.serve(conn)
	}
}