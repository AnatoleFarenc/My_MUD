package server

import (
	"maps"
	"slices"
	"strings"
)

// World is the contract between David's TCP server and Shawn's game logic.
// All methods are called while the server holds its single sync.Mutex (no mutex needed inside World).
// WHO is handled directly by Server from its active session map.
type World interface {
	AddPlayer(username string) (startRoom string)
	RemovePlayer(username string) (lastRoom string, droppedItems []string)

	Look(roomID string, players []string) (LookData, *ProtoError)
	Move(username, direction string) (oldRoom, newRoom string, err *ProtoError)
	Walk(username string, x, y float64) (curX, curY float64, ok bool)
	Take(username, itemQuery string) (itemID string, err *ProtoError)
	Drop(username, itemQuery string) (itemID string, err *ProtoError)
	Inventory(username string) []string
	Talk(username, npcQuery string) (dialogue string, changes []string, err *ProtoError)

	Attack(username, npcQuery string) (CombatResult, []string, *ProtoError)
	Status(username string) StatusData
	Quest(username, npcQuery string) (QuestData, []string, *ProtoError)
	Quests(username string) []QuestSummary
}

var _ World = (*TestWorld)(nil)

type testItem struct {
	id   string
	name string
}

type testNPC struct {
	id       string
	name     string
	dialogue string
}

type testRoom struct {
	info  RoomInfo
	items []string
	npcs  []string
}

// TestWorld is a minimal 2-room in-memory World for Milestone 1.
// shortcut: in-memory 2-room test world without YAML/combat/quests, replace with Shawn's src/world once merged.
type TestWorld struct {
	startRoom  string
	rooms      map[string]*testRoom
	items      map[string]testItem
	npcs       map[string]testNPC
	playerRoom map[string]string
	playerPos  map[string][2]float64
	inventory  map[string][]string
}

func NewTestWorld() *TestWorld {
	return &TestWorld{
		startRoom: "loc.lobby",
		rooms: map[string]*testRoom{
			"loc.lobby": {
				info: RoomInfo{
					ID:          "loc.lobby",
					Name:        "The Still Lobby",
					Description: "A grey hall centered around a motionless puddle reflecting the ceiling.",
					Exits:       map[string]string{"north": "loc.corridor"},
				},
				items: []string{"item.chrysanthemum"},
				npcs:  []string{"npc.lake"},
			},
			"loc.corridor": {
				info: RoomInfo{
					ID:          "loc.corridor",
					Name:        "Ash Corridor",
					Description: "A dim concrete passage smelling of rain and rust.",
					Exits:       map[string]string{"south": "loc.lobby"},
				},
				items: []string{},
				npcs:  []string{},
			},
		},
		items: map[string]testItem{
			"item.chrysanthemum": {id: "item.chrysanthemum", name: "White Chrysanthemums"},
		},
		npcs: map[string]testNPC{
			"npc.lake": {
				id:       "npc.lake",
				name:     "Presence of the Lake",
				dialogue: "The water stays grey. Bring me what remains.",
			},
		},
		playerRoom: map[string]string{},
		playerPos:  map[string][2]float64{},
		inventory:  map[string][]string{},
	}
}

func (w *TestWorld) AddPlayer(username string) string {
	w.playerRoom[username] = w.startRoom
	w.playerPos[username] = [2]float64{1.5, 1.5}
	w.inventory[username] = []string{}
	return w.startRoom
}

func (w *TestWorld) RemovePlayer(username string) (string, []string) {
	roomID := w.playerRoom[username]
	held := w.inventory[username]
	if room, ok := w.rooms[roomID]; ok && len(held) > 0 {
		// Return unique items to the room so disconnecting cannot erase world items.
		room.items = append(room.items, held...)
	}
	delete(w.playerRoom, username)
	delete(w.playerPos, username)
	delete(w.inventory, username)
	return roomID, held
}

func (w *TestWorld) Look(roomID string, players []string) (LookData, *ProtoError) {
	room, ok := w.rooms[roomID]
	if !ok {
		return LookData{}, ErrBadRequest
	}
	data := LookData{
		Room: RoomInfo{
			ID:          room.info.ID,
			Name:        room.info.Name,
			Description: room.info.Description,
			Exits:       maps.Clone(room.info.Exits),
		},
		Players: slices.Clone(players),
		Items:   slices.Clone(room.items),
		NPCs:    slices.Clone(room.npcs),
	}
	data.Normalize()
	return data, nil
}

func (w *TestWorld) Move(username, direction string) (string, string, *ProtoError) {
	oldRoom := w.playerRoom[username]
	room := w.rooms[oldRoom]
	if room == nil {
		return "", "", ErrNoExit
	}
	nextRoom, ok := room.info.Exits[strings.ToLower(direction)]
	if !ok {
		return oldRoom, "", ErrNoExit
	}
	w.playerRoom[username] = nextRoom
	w.playerPos[username] = [2]float64{1.5, 1.5}
	return oldRoom, nextRoom, nil
}

// Walk validates in-room coordinates (x=col, y=row); rejects out-of-bounds [0,10]x[0,10] in TestWorld.
func (w *TestWorld) Walk(username string, x, y float64) (float64, float64, bool) {
	cur := w.playerPos[username]
	if x < 0 || y < 0 || x > 10 || y > 10 {
		return cur[0], cur[1], false
	}
	w.playerPos[username] = [2]float64{x, y}
	return x, y, true
}

func (w *TestWorld) Take(username, itemQuery string) (string, *ProtoError) {
	room := w.rooms[w.playerRoom[username]]
	if room == nil || itemQuery == "" {
		return "", ErrItemNotFound
	}
	idx := w.findItemIndex(room.items, itemQuery)
	if idx < 0 {
		return "", ErrItemNotFound
	}
	itemID := room.items[idx]
	room.items = slices.Delete(room.items, idx, idx+1)
	w.inventory[username] = append(w.inventory[username], itemID)
	return itemID, nil
}

func (w *TestWorld) Drop(username, itemQuery string) (string, *ProtoError) {
	room := w.rooms[w.playerRoom[username]]
	inv := w.inventory[username]
	if room == nil || itemQuery == "" {
		return "", ErrItemNotInInventory
	}
	idx := w.findItemIndex(inv, itemQuery)
	if idx < 0 {
		return "", ErrItemNotInInventory
	}
	itemID := inv[idx]
	w.inventory[username] = slices.Delete(inv, idx, idx+1)
	room.items = append(room.items, itemID)
	return itemID, nil
}

func (w *TestWorld) Inventory(username string) []string {
	inv := slices.Clone(w.inventory[username])
	if inv == nil {
		return []string{}
	}
	return inv
}

func (w *TestWorld) Talk(username, npcQuery string) (string, []string, *ProtoError) {
	room := w.rooms[w.playerRoom[username]]
	if room == nil || npcQuery == "" {
		return "", nil, ErrNPCNotFound
	}
	for _, id := range room.npcs {
		npc := w.npcs[id]
		if strings.EqualFold(npc.id, npcQuery) || strings.EqualFold(npc.name, npcQuery) {
			return npc.dialogue, nil, nil
		}
	}
	return "", nil, ErrNPCNotFound
}

func (w *TestWorld) findItemIndex(list []string, query string) int {
	for i, id := range list {
		item := w.items[id]
		if strings.EqualFold(item.id, query) || strings.EqualFold(item.name, query) {
			return i
		}
	}
	return -1
}

// shortcut: Milestone 2 methods return minimal defaults until Shawn's src/world is plugged in.
func (w *TestWorld) Attack(username, npcQuery string) (CombatResult, []string, *ProtoError) {
	if _, _, perr := w.Talk(username, npcQuery); perr != nil {
		return CombatResult{}, nil, perr
	}
	return CombatResult{}, nil, ErrNPCNotHostile
}

func (w *TestWorld) Status(username string) StatusData {
	return StatusData{HP: 100, MaxHP: 100, Status: "healthy"}
}

func (w *TestWorld) Quest(username, npcQuery string) (QuestData, []string, *ProtoError) {
	if _, _, perr := w.Talk(username, npcQuery); perr != nil {
		return QuestData{}, nil, perr
	}
	return QuestData{}, nil, ErrNoQuestAvailable
}

func (w *TestWorld) Quests(username string) []QuestSummary {
	return []QuestSummary{}
}
