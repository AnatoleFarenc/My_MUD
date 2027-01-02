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
// It also sends the positions of the items and NPCs (see entities.go).
//
// Lines starting with "!" are commands for the fake server itself: "!hurt 30"
// takes 30 hit points from every client, "!heal 30" gives them back. Nothing is
// sent to the clients, they see it with STATUS.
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
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type room struct {
	ID, Name, Description string
	Exits                 map[string]string
	Players, Items, NPCs  []string
	Spot                  map[string][2]float64 // where each item and NPC stands (entities.go)
}

// newRooms builds a fresh copy of the little world, one per client, so that
// TAKE and DROP never leak from one session to another.
func newRooms(ghost string) map[string]*room {
	rooms := map[string]*room{
		"loc.bakery": {
			ID: "loc.bakery", Name: "Village Bakery",
			Description: "A warm bakery filled with the scent of fresh bread.",
			Exits:       map[string]string{"south": "loc.square"},
			Items:       []string{"item.herbs", "item.loaf_bread", "item.health_potion"},
			NPCs:        []string{"npc.baker"},
		},
		"loc.square": {
			ID: "loc.square", Name: "Village Square",
			Description: "A sunny square with a fountain in the middle.",
			Exits:       map[string]string{"north": "loc.bakery"},
			Items:       []string{"item.coin"},
			NPCs:        []string{"npc.goblin"},
		},
	}
	if ghost != "" { // a fake player who is always in the bakery
		rooms["loc.bakery"].Players = []string{ghost}
	}
	for _, r := range rooms {
		r.fillSpots()
	}
	return rooms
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
	hp        atomic.Int32   // our health, 80 at the start (also changed by !hurt)
	fightEnds atomic.Int64   // unix nanoseconds: "combat" lasts until then
	targetHP  map[string]int // health of the hostile NPCs we fought
	quests    []string       // ids of the quests we asked for
	group     *group         // our group, nil when alone (guarded by server.mu)
	invites   []string       // leaders who invited us (guarded by server.mu)
	x, y      float64        // where we stand, known once we sent a WALK (guarded by server.mu)
	placed    bool           // whether x and y are known (guarded by server.mu)
}

type server struct {
	mu      sync.Mutex
	clients map[*client]bool
	groups  map[string]*group
	echo    bool
	ghost   string     // name of a fake player standing in the bakery, "" for none
	ghostAt [2]float64 // where the ghost stands, in the bakery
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
		c.srv.tellRoom(c.room, c, "EVT ROOM PRESENCE ENTER "+c.name)
		c.srv.broadcast(fmt.Sprintf("EVT STATS players=%d", c.srv.count()))
	case "LOOK":
		c.send(jsonLine(lookReply{
			Room:    lookRoom{r.ID, r.Name, r.Description, r.Exits},
			Players: nonNil(append(slices.Clone(r.Players), c.srv.othersIn(c.room, c)...)), Items: nonNil(r.Items), NPCs: nonNil(r.NPCs),
		}))
		c.sendPositions()
		c.sendEntities()
	case "MOVE":
		next, ok := r.Exits[strings.ToLower(strings.TrimSpace(args))]
		if !ok {
			c.send("ERR 301 NO_EXIT")
			return false
		}
		c.srv.tellRoom(c.room, c, "EVT ROOM PRESENCE LEAVE "+c.name)
		c.srv.mu.Lock() // other connections read our room
		c.room = next
		c.placed = false // we are somewhere else now
		c.srv.mu.Unlock()
		c.send("OK room=" + next)
		c.srv.tellRoom(next, c, "EVT ROOM PRESENCE ENTER "+c.name)
	case "TAKE":
		id, ok := find(r.Items, args)
		if !ok {
			c.send("ERR 404 ITEM_NOT_FOUND")
			return false
		}
		r.Items = without(r.Items, id)
		c.inventory = append(c.inventory, id)
		c.send("OK taken=" + id)
		c.send("EVT ROOM ITEM GONE " + id)
	case "DROP":
		id, ok := find(c.inventory, args)
		if !ok {
			c.send("ERR 404 ITEM_NOT_IN_INVENTORY")
			return false
		}
		c.inventory = without(c.inventory, id)
		r.Items = append(r.Items, id)
		at := c.dropSpot()
		r.Spot[id] = at
		c.send("OK dropped=" + id)
		c.send(spawnLine("ITEM", id, at))
	case "INVENTORY":
		c.send(jsonLine(nonNil(c.inventory)))
	case "USE":
		c.use(args)
	case "WHO":
		c.send(fmt.Sprintf("OK players=%d", c.srv.count()))
	case "STATUS":
		c.send(fmt.Sprintf(`OK {"hp": %d, "max_hp": 100, "status": %q}`, c.hp.Load(), c.condition()))
	case "GROUP":
		c.groupCommand(args)
	case "ATTACK":
		c.attack(r, args)
	case "QUEST":
		c.quest(r, args)
	case "QUESTS":
		c.send(jsonLine(c.questList()))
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
		if scope == "GROUP" {
			c.groupChat(text)
			return false
		}
		c.send("OK")
		c.srv.chat(c, scope, text)
	case "WALK":
		// No reply: the position corrections, if any, are events. The others
		// in the room are told where we are.
		c.walk(args)
	case "QUIT":
		c.send("OK bye")
		return true
	default:
		c.send("ERR 400 INVALID_COMMAND")
	}
	return false
}

const (
	startHP     = 80
	hitDamage   = 10 // what we deal to the goblin
	hitBack     = 5  // what it deals to us
	goblinHP    = 40
	herbsQuest  = "fetch_herbs"
	respawnRoom = "loc.bakery"
)

// combatLasts is how long the status stays "combat" after a blow.
const combatLasts = 6 * time.Second

// startFight keeps the status at "combat" for a few seconds.
func (c *client) startFight() {
	c.fightEnds.Store(time.Now().Add(combatLasts).UnixNano())
}

// condition is the "status" of the STATUS reply: "combat" for a few seconds
// after a blow, "healthy" otherwise.
func (c *client) condition() string {
	if time.Now().UnixNano() < c.fightEnds.Load() {
		return "combat"
	}
	return "healthy"
}

// attack is a tiny fight: only npc.goblin is hostile. Each blow costs it 10 hp
// and us 5; at 0 hp the goblin leaves the room.
func (c *client) attack(r *room, query string) {
	id, ok := find(r.NPCs, query)
	if !ok {
		c.send("ERR 404 NPC_NOT_FOUND")
		return
	}
	if id != "npc.goblin" {
		c.send("ERR 405 NPC_NOT_HOSTILE")
		return
	}
	if _, fought := c.targetHP[id]; !fought {
		c.targetHP[id] = goblinHP
	}
	c.startFight()
	c.targetHP[id] = max(c.targetHP[id]-hitDamage, 0)
	status := "combat"
	if c.targetHP[id] == 0 {
		r.NPCs = without(r.NPCs, id)
		status = "victory"
	} else {
		c.hp.Store(max(c.hp.Load()-hitBack, 0))
	}
	reply := map[string]any{
		"attacker_hp": c.hp.Load(), "target_hp": c.targetHP[id], "damage": hitDamage, "status": status,
	}
	died := status != "victory" && c.hp.Load() == 0
	if died { // like the real server: back to life in the respawn room
		c.hp.Store(startHP)
		reply["attacker_hp"] = startHP
		reply["status"] = "respawned"
		reply["respawn_room"] = respawnRoom
	}
	c.send(jsonLine(reply))
	if status == "victory" {
		c.send("EVT ROOM NPC GONE " + id)
	}
	if died && c.room != respawnRoom {
		c.srv.tellRoom(c.room, c, "EVT ROOM PRESENCE LEAVE "+c.name)
		c.srv.mu.Lock() // other connections read our room
		c.room = respawnRoom
		c.placed = false // we are somewhere else now
		c.srv.mu.Unlock()
		c.srv.tellRoom(respawnRoom, c, "EVT ROOM PRESENCE ENTER "+c.name)
	}
}

// quest: only the baker gives one, once.
func (c *client) quest(r *room, query string) {
	id, ok := find(r.NPCs, query)
	if !ok {
		c.send("ERR 404 NPC_NOT_FOUND")
		return
	}
	if id != "npc.baker" || len(c.quests) > 0 {
		c.send("ERR 406 NO_QUEST_AVAILABLE")
		return
	}
	c.quests = append(c.quests, herbsQuest)
	c.send(jsonLine(map[string]any{
		"quest_id": herbsQuest, "description": "Bring me 3 healing herbs",
		"reward": "gold_coin", "status": "available",
	}))
}

func (c *client) questList() []map[string]string {
	list := []map[string]string{}
	for _, id := range c.quests {
		list = append(list, map[string]string{"quest_id": id, "status": "active", "progress": "0/3"})
	}
	return list
}

// admin runs a "!" line typed on the server terminal. It acts on the game
// state of every connected client and sends nothing: the clients have to ask
// (STATUS) to see the change, as the RFC has no event for damage.
//
//	!hurt <n>   take n hit points from everyone
//	!heal <n>   give n hit points to everyone (up to 100)
func (s *server) admin(line string) {
	cmd, arg, _ := strings.Cut(strings.TrimPrefix(line, "!"), " ")
	n, err := strconv.Atoi(strings.TrimSpace(arg))
	if err != nil || n < 0 || (cmd != "hurt" && cmd != "heal") {
		log.Printf("unknown server command %q (use !hurt <n> or !heal <n>)", line)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.clients {
		hp := c.hp.Load()
		if cmd == "hurt" {
			hp = max(hp-int32(n), 0)
		} else {
			hp = min(hp+int32(n), 100)
		}
		c.hp.Store(hp)
		if cmd == "hurt" {
			c.startFight()
		}
		log.Printf("%-8s hp is now %d", c.label(), hp)
	}
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func (s *server) serve(conn net.Conn) {
	c := &client{srv: s, conn: conn, room: "loc.bakery", rooms: newRooms(s.ghost), targetHP: map[string]int{}}
	c.hp.Store(startHP)
	s.mu.Lock()
	s.clients[c] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, c)
		s.leaveGroup(c)
		s.mu.Unlock()
		if c.name != "" {
			s.tellRoom(c.room, c, "EVT ROOM PRESENCE LEAVE "+c.name)
		}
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
	ghost := flag.String("ghost", "ghost", "name of a fake player standing in the bakery (empty for none)")
	ghostAt := flag.String("ghostat", "4.5,5.5", "x,y of the ghost in the bakery (the default is in the donjon corridor)")
	echo := flag.Bool("echo", true, "send our own CHAT messages back to their sender as events")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	s := &server{clients: map[*client]bool{}, groups: map[string]*group{}, echo: *echo, ghost: *ghost, ghostAt: parsePair(*ghostAt)}
	log.Printf("fake TAP server on %s (type EVT lines here to push them to the clients)", ln.Addr())

	go func() {
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			line := strings.TrimSpace(in.Text())
			switch {
			case strings.HasPrefix(line, "!"):
				s.admin(line)
			case line != "":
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
