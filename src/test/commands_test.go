package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mud/src/commands"
	"mud/src/constant"
	"mud/src/structure"
)

func newTestWorld() *structure.World {
	startRoom := &structure.Room{
		Name:        "Lake Room",
		Description: "A silent dungeon room centered around a still, pale lake.",
		SafeZone:    true,
		Exits: map[string]string{
			"north": "loc.alley1",
		},
		PosExits: map[string][]float32{
			"north": {2.4, 1.4},
		},
		Spawns: []structure.Spawn{
			{NpcType: "npc.lake_presence", Count: 1},
		},
		Items: make(map[string]structure.RoomDrop),
		Npcs:  structure.ListNpcs{Npcs: make(map[string]structure.Npc)},
	}

	alleyRoom := &structure.Room{
		Name:        "The First Alley",
		Description: "A dark alley lit by flickering grey torches.",
		Exits: map[string]string{
			"south": "loc.start",
		},
		PosExits: map[string][]float32{
			"south": {4.4, 8.4},
		},
		Items: make(map[string]structure.RoomDrop),
		Npcs:  structure.ListNpcs{Npcs: make(map[string]structure.Npc)},
	}

	lakeNpc := structure.Npc{
		Name:    "Presence of the Lake",
		Natural: true,
		Hostile: false,
		Alive:   true,
		Loc:     []string{"loc.start"},
		Pos:     [][]float32{{1.0, 3.0}, {4.0, 4.0}},
		Role:    "quest_giver",
		QuestID: "quests.path_of_grief",
		Stats:   structure.Stats{Hp: 100, Hostile: false, Attack: 0},
		Dialogue: map[string][]string{
			"quest_offer":       {"Offer line 1", "Offer line 2"},
			"quest_in_progress": {"Still waiting."},
			"quest_complete":    {"Thank you."},
		},
	}

	lostNpc := structure.Npc{
		Name:    "The Lost One",
		Natural: true,
		Hostile: true,
		Alive:   true,
		Loc:     []string{"loc.alley1"},
		Pos:     [][]float32{{2.0, 1.0}},
		Role:    "enemy",
		Stats:   structure.Stats{Hp: 40, Hostile: true, Attack: 10},
		Drops:   []string{"item.health_potion"},
		Dialogue: map[string][]string{
			"default": {"Don't look at yourself."},
		},
	}

	startRoom.Npcs.Npcs["npc.lake_presence"] = lakeNpc
	alleyRoom.Npcs.Npcs["npc.the_lost"] = lostNpc

	return &structure.World{
		DataGame: structure.DataGame{
			Items: structure.Items{
				Items: map[string]structure.Item{
					"item.health_potion": {
						Name:        "Health Potion",
						Equipable:   false,
						Description: "Restores 30 HP.",
						Obtainable:  true,
						Target:      "player",
						Effect:      []map[string]int{{"hp": 30}},
					},
					"item.white_chrysanthemums": {
						Name:        "White Chrysanthemums",
						Equipable:   false,
						Description: "A fine sword.",
						Obtainable:  true,
						Target:      "player",
						Effect:      []map[string]int{{"hp": -5}},
						Get:         "item.red_chrysanthemums",
					},
					"item.red_chrysanthemums": {
						Name:        "Red Chrysanthemums",
						Equipable:   true,
						Description: "A bloody blade.",
						Obtainable:  true,
						Target:      "monster",
						Effect:      []map[string]int{{"hp": -30}},
					},
				},
			},
			ListNpcs: structure.ListNpcs{
				Npcs: map[string]structure.Npc{
					"npc.lake_presence": lakeNpc,
					"npc.the_lost":      lostNpc,
				},
			},
			Quests: structure.Quests{
				Quests: map[string]structure.Quest{
					"quests.path_of_grief": {
						Title: "The Path Of Grief",
						Giver: "npc.lake_presence",
						Objectives: []structure.Objective{
							{Type: "deliver_item", ItemID: "item.health_potion", Count: 1, Done: false},
						},
					},
				},
			},
			Rooms: structure.Rooms{
				Rooms: map[string]*structure.Room{
					"loc.start":  startRoom,
					"loc.alley1": alleyRoom,
				},
			},
		},
		ListPlay: make(map[string]structure.Player),
	}
}

func TestLoadWorld(t *testing.T) {
	tmp := t.TempDir()

	itemsYAML := `items:
  item.health_potion:
    name: "Health Potion"
    description: "Restores 30 HP."
    obtainable: true
    target: "player"
    effect:
      - hp: 30
`
	npcsYAML := `npcs:
  npc.lake_presence:
    name: "Presence of the Lake"
    loc:
      - "loc.start"
    pos:
      - [1.0, 3.0]
    role: "quest_giver"
    description: "A reflection."
    quest_id: "quests.path_of_grief"
    stats:
      hp: 100
      hostile: false
    dialogue:
      quest_offer:
        - "Hello"
`
	questsYAML := `quests:
  quests.path_of_grief:
    title: "The Path Of Grief"
    giver: "npc.lake_presence"
    description: "Bring a potion."
    objectives:
      - type: "deliver_item"
        item_id: "item.health_potion"
        count: 1
        done: false
    reward:
      message: "Done."
`
	roomsYAML := `rooms:
  loc.start:
    name: "Lake Room"
    description: "A silent lake."
    safe_zone: true
    exits: {}
    pos_exits: {}
    spawns:
      - npc_type: "npc.lake_presence"
        count: 1
`
	write := func(name, content string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	origItem, origNpcs, origQuests, origRooms := constant.PathItem, constant.PathNpcs, constant.PathQuests, constant.PathRooms
	t.Cleanup(func() {
		constant.PathItem = origItem
		constant.PathNpcs = origNpcs
		constant.PathQuests = origQuests
		constant.PathRooms = origRooms
	})

	constant.PathItem = write("items.yaml", itemsYAML)
	constant.PathNpcs = write("npcs.yaml", npcsYAML)
	constant.PathQuests = write("quests.yaml", questsYAML)
	constant.PathRooms = write("rooms.yaml", roomsYAML)

	world := &structure.World{}
	commands.LoadWorld(world)

	if world.ListPlay == nil {
		t.Fatal("expected ListPlay to be initialized")
	}
	room, ok := world.DataGame.Rooms.Rooms["loc.start"]
	if !ok {
		t.Fatal("expected loc.start room to be loaded")
	}
	if room.Items == nil {
		t.Fatal("expected room.Items to be initialized")
	}
	npc, ok := world.DataGame.ListNpcs.Npcs["npc.lake_presence"]
	if !ok || len(npc.Pos) != 1 {
		t.Fatalf("expected npc.lake_presence with 1 pos, got %+v", npc)
	}
}

func TestAddAndRemovePlayer(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")
	commands.AddPlayer(w, "p2", "Bob")

	p1, ok := w.ListPlay["p1"]
	if !ok {
		t.Fatal("expected player p1 to exist")
	}
	if p1.Username != "Alice" {
		t.Errorf("expected username Alice, got %q", p1.Username)
	}
	if p1.Health != constant.MaxHealthPlayer {
		t.Errorf("expected health %d, got %d", constant.MaxHealthPlayer, p1.Health)
	}
	if p1.CurrentRoom != w.DataGame.Rooms.Rooms[constant.SpawnRoom] {
		t.Error("expected CurrentRoom to point to spawn room")
	}
	if p1.Inventory.Items == nil || p1.Quest.Quests == nil {
		t.Error("expected Inventory.Items and Quest.Quests maps to be initialized")
	}

	// Mutating p1.Pos must not affect p2.Pos or constant.SpawnPos
	p1.Pos[0] = 99.0
	if w.ListPlay["p2"].Pos[0] == 99.0 || constant.SpawnPos[0] == 99.0 {
		t.Error("player Pos slices should not be shared")
	}

	commands.RemovePlayer(w, "p1")
	if _, exists := w.ListPlay["p1"]; exists {
		t.Error("expected player p1 to be removed")
	}
}

func TestLOOK(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")
	commands.AddPlayer(w, "p2", "Bob")

	w.DataGame.Rooms.Rooms["loc.start"].Items["drop1"] = structure.RoomDrop{
		Item:  w.DataGame.Items.Items["item.health_potion"],
		Count: 2,
		Pos:   []float32{1.0, 2.0},
	}

	out := commands.Look(w, "p1")
	if !strings.Contains(out, "still, pale lake") {
		t.Errorf("expected room description in LOOK output, got:\n%s", out)
	}
	if !strings.Contains(out, "npc.lake_presence") {
		t.Errorf("expected npc spawn in LOOK output, got:\n%s", out)
	}
	if !strings.Contains(out, "Health Potion") {
		t.Errorf("expected dropped item in LOOK output, got:\n%s", out)
	}
	if !strings.Contains(out, "Bob") {
		t.Errorf("expected other player Bob in LOOK output, got:\n%s", out)
	}
	if strings.Contains(out, "Alice") {
		t.Errorf("did not expect self (Alice) in other players list, got:\n%s", out)
	}
}

func TestWalk(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	tmp := t.TempDir()
	mapDir := filepath.Join(tmp, "map")
	if err := os.MkdirAll(mapDir, 0o755); err != nil {
		t.Fatalf("mkdir map: %v", err)
	}
	// 4 cols (x: 0..3) x 3 rows (y: 0..2)
	mapContent := "####\n#..D\n####"
	if err := os.WriteFile(filepath.Join(mapDir, "Lake Room.txt"), []byte(mapContent), 0o600); err != nil {
		t.Fatalf("write map: %v", err)
	}
	t.Chdir(tmp)

	// Valid tile (x=2.5 -> col 2, y=1.5 -> row 1 -> '.')
	if err := commands.Walk(w, "p1", []float32{2.5, 1.5}); err != nil {
		t.Fatalf("expected valid walk, got error: %v", err)
	}
	if w.ListPlay["p1"].Pos[0] != 2.5 || w.ListPlay["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos [2.5, 1.5], got %v", w.ListPlay["p1"].Pos)
	}

	// Blocked wall '#' (x=0.5, y=0.5)
	if err := commands.Walk(w, "p1", []float32{0.5, 0.5}); err == nil {
		t.Error("expected error when walking into wall '#'")
	}

	// Blocked door 'D' (x=3.2, y=1.2)
	if err := commands.Walk(w, "p1", []float32{3.2, 1.2}); err == nil {
		t.Error("expected error when walking into blocked char 'D'")
	}

	// Out of bounds (negative and beyond map)
	if err := commands.Walk(w, "p1", []float32{-1.0, 1.0}); err == nil {
		t.Error("expected error for negative x")
	}
	if err := commands.Walk(w, "p1", []float32{1.0, 5.0}); err == nil {
		t.Error("expected error for y out of bounds")
	}

	// Position must remain at last valid position
	if w.ListPlay["p1"].Pos[0] != 2.5 || w.ListPlay["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos unchanged [2.5, 1.5], got %v", w.ListPlay["p1"].Pos)
	}
}

func TestMove(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if got := commands.Move(w, "p1", "invalid_dir"); got != "" {
		t.Errorf("expected empty string for invalid dir, got %q", got)
	}
	if got := commands.Move(w, "p1", "south"); got != "" {
		t.Errorf("expected empty string for missing exit, got %q", got)
	}

	got := commands.Move(w, "p1", "north")
	if got != "loc.alley1" {
		t.Fatalf("expected loc.alley1, got %q", got)
	}
	pl := w.ListPlay["p1"]
	if pl.CurrentRoom != w.DataGame.Rooms.Rooms["loc.alley1"] {
		t.Error("expected player CurrentRoom to point to loc.alley1")
	}
	if pl.Pos[0] != 2.4 || pl.Pos[1] != 1.4 {
		t.Errorf("expected player Pos [2.4, 1.4], got %v", pl.Pos)
	}
}

func TestDropAndTake(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Give Alice 3 Health Potions
	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 3
	pl := w.ListPlay["p1"]
	pl.Inventory.Items["Health Potion"] = potion
	w.ListPlay["p1"] = pl

	// Drop non-existent item
	if msg := commands.Drop(w, "p1", "Ghost Item", 1); msg != "The player not had the Item" {
		t.Errorf("unexpected message: %q", msg)
	}

	// Drop invalid count
	if msg := commands.Drop(w, "p1", "Health Potion", 0); msg != "Invalid item count" {
		t.Errorf("unexpected message for count 0: %q", msg)
	}
	if msg := commands.Drop(w, "p1", "Health Potion", 5); msg != "Invalid item count" {
		t.Errorf("unexpected message for count > owned: %q", msg)
	}

	// Partial drop: 1 out of 3
	if msg := commands.Drop(w, "p1", "Health Potion", 1); msg != "You droped a object" {
		t.Fatalf("expected drop success, got %q", msg)
	}
	if got := w.ListPlay["p1"].Inventory.Items["Health Potion"].Count; got != 2 {
		t.Errorf("expected remaining count 2, got %d", got)
	}
	if len(w.ListPlay["p1"].CurrentRoom.Items) != 1 {
		t.Fatalf("expected 1 drop in room, got %d", len(w.ListPlay["p1"].CurrentRoom.Items))
	}

	// Drop remaining 2 -> item deleted from inventory
	commands.Drop(w, "p1", "Health Potion", 2)
	if _, exists := w.ListPlay["p1"].Inventory.Items["Health Potion"]; exists {
		t.Error("expected Health Potion to be removed from inventory when count reaches 0")
	}

	// Take non-existent item
	if msg := commands.Take(w, "p1", "nope"); msg != "no object in the room" {
		t.Errorf("unexpected message: %q", msg)
	}

	// Take when too far away
	w.ListPlay["p1"].Pos[0] = 10.0
	var firstID string
	for id := range w.ListPlay["p1"].CurrentRoom.Items {
		firstID = id
		break
	}
	if msg := commands.Take(w, "p1", firstID); msg != "The player is too far away to pickup the item" {
		t.Errorf("expected too far error, got %q", msg)
	}

	// Move back close and take both drops -> counts should stack to 3
	w.ListPlay["p1"].Pos[0] = constant.SpawnPos[0]
	ids := make([]string, 0, len(w.ListPlay["p1"].CurrentRoom.Items))
	for id := range w.ListPlay["p1"].CurrentRoom.Items {
		ids = append(ids, id)
	}
	for _, id := range ids {
		commands.Take(w, "p1", id)
	}

	if len(w.ListPlay["p1"].CurrentRoom.Items) != 0 {
		t.Errorf("expected room items to be empty, got %d", len(w.ListPlay["p1"].CurrentRoom.Items))
	}
	if got := w.ListPlay["p1"].Inventory.Items["Health Potion"].Count; got != 3 {
		t.Errorf("expected stacked count 3, got %d", got)
	}
}

func TestInventory(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 2
	w.ListPlay["p1"].Inventory.Items["item.health_potion"] = potion

	inv := commands.Inventory(w, "p1")
	if inv.Items["item.health_potion"].Count != 2 {
		t.Errorf("expected count 2 in Inventory, got %+v", inv.Items)
	}
}

func TestTalk(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Unknown NPC
	if got := commands.Talk(w, "p1", "npc.unknown"); got != "This npc does not exist" {
		t.Errorf("unexpected response for unknown npc: %q", got)
	}

	// NPC in another room
	if got := commands.Talk(w, "p1", "npc.the_lost"); got != "You are not in the right place for doing this action" {
		t.Errorf("unexpected response for npc in other room: %q", got)
	}

	// NPC in same room, but too far
	w.ListPlay["p1"].Pos[0] = 10.0
	w.ListPlay["p1"].Pos[1] = 10.0
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "You are not in the right place for doing this action" {
		t.Errorf("unexpected response when too far: %q", got)
	}

	// Move within 1 tile of second NPC position [4.0, 4.0]
	w.ListPlay["p1"].Pos[0] = 5.2
	w.ListPlay["p1"].Pos[1] = 4.8

	// Quest not started -> quest_offer
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Offer line 1\nOffer line 2" {
		t.Errorf("expected quest_offer dialogue, got %q", got)
	}

	// Quest in progress -> quest_in_progress
	q := w.DataGame.Quests.Quests["quests.path_of_grief"]
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = q
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Still waiting." {
		t.Errorf("expected quest_in_progress dialogue, got %q", got)
	}

	// Quest objectives all done -> quest_complete
	q.Objectives[0].Done = true
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = q
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Thank you." {
		t.Errorf("expected quest_complete dialogue, got %q", got)
	}

	// Non-quest-giver NPC -> default dialogue
	commands.Move(w, "p1", "north") // moves to loc.alley1 at [2.4, 1.4], near npc.the_lost at [2.0, 1.0]
	if got := commands.Talk(w, "p1", "npc.the_lost"); got != "Don't look at yourself." {
		t.Errorf("expected default dialogue, got %q", got)
	}
}

func TestUse(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Non-existent item
	if got := commands.Use(w, "p1", "item.nope"); got != "This item does not exist" {
		t.Errorf("unexpected message: %q", got)
	}

	// Item not in inventory
	if got := commands.Use(w, "p1", "item.health_potion"); got != "You dont have the item in your inventory" {
		t.Errorf("unexpected message: %q", got)
	}

	// Use healing potion (Count: 2 -> 1 -> deleted)
	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 2
	pl := w.ListPlay["p1"]
	pl.Health = 50
	pl.Inventory.Items["item.health_potion"] = potion
	w.ListPlay["p1"] = pl

	commands.Use(w, "p1", "item.health_potion")
	if w.ListPlay["p1"].Health != 80 {
		t.Errorf("expected health 80, got %d", w.ListPlay["p1"].Health)
	}
	if w.ListPlay["p1"].Inventory.Items["item.health_potion"].Count != 1 {
		t.Errorf("expected potion count 1, got %d", w.ListPlay["p1"].Inventory.Items["item.health_potion"].Count)
	}

	commands.Use(w, "p1", "item.health_potion")
	if w.ListPlay["p1"].Health != 110 {
		t.Errorf("expected health 110, got %d", w.ListPlay["p1"].Health)
	}
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.health_potion"]; exists {
		t.Error("expected potion to be deleted when count reaches 0")
	}

	// Use item with Get (white_chrysanthemums -> red_chrysanthemums, stacking Count)
	white := w.DataGame.Items.Items["item.white_chrysanthemums"]
	white.Count = 2
	w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"] = white

	commands.Use(w, "p1", "item.white_chrysanthemums")
	if w.ListPlay["p1"].Health != 105 {
		t.Errorf("expected health 105, got %d", w.ListPlay["p1"].Health)
	}
	if w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"].Count != 1 {
		t.Errorf("expected white sword count 1, got %d", w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"].Count)
	}
	if w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count != 1 {
		t.Errorf("expected red sword count 1, got %d", w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count)
	}

	commands.Use(w, "p1", "item.white_chrysanthemums")
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"]; exists {
		t.Error("expected white sword to be deleted when count reaches 0")
	}
	if w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count != 2 {
		t.Errorf("expected red sword count stacked to 2, got %d", w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count)
	}
}

func TestEquip(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Non-existent item
	if got := commands.Equip(w, "p1", "item.nope"); got != "The iten does not exist" {
		t.Errorf("unexpected message for unknown item: %q", got)
	}

	// Item not in inventory
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "You dont have the item in your inventory" {
		t.Errorf("unexpected message when not in inventory: %q", got)
	}

	// Non-equipable item
	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.health_potion"] = potion
	if got := commands.Equip(w, "p1", "item.health_potion"); got != "The object is not equipable" {
		t.Errorf("unexpected message for non-equipable item: %q", got)
	}

	// Equipable item with Count == 1 -> equipped and removed from inventory
	sword := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "you equiped the item" {
		t.Fatalf("expected equip success, got %q", got)
	}
	if w.ListPlay["p1"].Equip.Name != "Red Chrysanthemums" || w.ListPlay["p1"].Equip.Count != 1 {
		t.Errorf("expected Red Chrysanthemums equipped with count 1, got %+v", w.ListPlay["p1"].Equip)
	}
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"]; exists {
		t.Error("expected equipped item to be removed from inventory when count was 1")
	}

	// Equipable item with Count == 2 -> equipped and remaining count decremented to 1
	sword2 := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword2.Count = 2
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword2
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "you equiped the item" {
		t.Fatalf("expected equip success, got %q", got)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count; got != 1 {
		t.Errorf("expected remaining sword count 1 in inventory, got %d", got)
	}
}

func TestAttack(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Unknown NPC in current room
	if got := commands.Attack(w, "p1", "npc.unknown"); got != "This npc does not exist" {
		t.Errorf("unexpected response for unknown npc: %q", got)
	}

	// Out of range (player at [1.4, 4.4], move far away from npc.lake_presence)
	w.ListPlay["p1"].Pos[0] = 10.0
	w.ListPlay["p1"].Pos[1] = 10.0
	if got := commands.Attack(w, "p1", "npc.lake_presence"); got != "You need to be close to do this action" {
		t.Errorf("unexpected response when out of range: %q", got)
	}

	// Non-hostile NPC in range
	w.ListPlay["p1"].Pos[0] = 1.4
	w.ListPlay["p1"].Pos[1] = 4.4
	if got := commands.Attack(w, "p1", "npc.lake_presence"); got != "This npc is not hostile, please focus." {
		t.Errorf("unexpected response for non-hostile npc: %q", got)
	}

	// Move to loc.alley1 at [2.4, 1.4], right next to hostile npc.the_lost ([2.0, 1.0], HP 40, Attack 10)
	commands.Move(w, "p1", "north")
	pl := w.ListPlay["p1"]
	pl.Damage = 15
	w.ListPlay["p1"] = pl

	// Non-lethal hit: monster takes 15 (40 -> 25), player takes 10 (100 -> 90)
	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "you have attacked the monster" {
		t.Fatalf("expected normal attack response, got %q", got)
	}
	if hp := w.DataGame.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"].Stats.Hp; hp != 25 {
		t.Errorf("expected monster HP 25, got %d", hp)
	}
	if hp := w.ListPlay["p1"].Health; hp != 90 {
		t.Errorf("expected player health 90, got %d", hp)
	}

	// Equip Red Chrysanthemums (+30 dmg -> total 45 >= 25) -> kills monster and spawns drop
	sword := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	commands.Equip(w, "p1", "item.red_chrysanthemums")

	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "you killed the monster" {
		t.Fatalf("expected kill response, got %q", got)
	}
	deadNpc := w.DataGame.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"]
	if deadNpc.Alive || deadNpc.Stats.Hp != 0 {
		t.Errorf("expected dead monster with 0 HP, got alive=%v hp=%d", deadNpc.Alive, deadNpc.Stats.Hp)
	}
	if _, dropped := w.DataGame.Rooms.Rooms["loc.alley1"].Items["item.health_potion"]; !dropped {
		t.Error("expected monster drop item.health_potion in room items")
	}

	// Attacking already-dead monster
	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "This npc is already dead leave him alone" {
		t.Errorf("expected already dead message, got %q", got)
	}

	// Player defeated by monster -> respawns in spawn room with full health
	w2 := newTestWorld()
	commands.AddPlayer(w2, "p2", "Bob")
	commands.Move(w2, "p2", "north")
	p2 := w2.ListPlay["p2"]
	p2.Damage = 5
	p2.Health = 5 // monster attack is 10 -> fatal
	w2.ListPlay["p2"] = p2

	if got := commands.Attack(w2, "p2", "npc.the_lost"); got != "You have been defeated by the monster" {
		t.Fatalf("expected defeated message, got %q", got)
	}
	p2After := w2.ListPlay["p2"]
	if p2After.CurrentRoom != w2.DataGame.Rooms.Rooms[constant.SpawnRoom] {
		t.Error("expected player to respawn in spawn room")
	}
	if p2After.Health != constant.MaxHealthPlayer {
		t.Errorf("expected full health %d after respawn, got %d", constant.MaxHealthPlayer, p2After.Health)
	}
	if p2After.Pos[0] != constant.SpawnPos[0] || p2After.Pos[1] != constant.SpawnPos[1] {
		t.Errorf("expected spawn pos %v, got %v", constant.SpawnPos, p2After.Pos)
	}
	if hp := w2.DataGame.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"].Stats.Hp; hp != 35 {
		t.Errorf("expected monster HP saved as 35 before respawn, got %d", hp)
	}
}

func TestTalkQuestRewards(t *testing.T) {
	w := newTestWorld()
	// Add a non-natural boss NPC to DataGame.ListNpcs (not initially in loc.start)
	w.DataGame.ListNpcs.Npcs["npc.her"] = structure.Npc{
		Name:    "Her",
		Natural: false,
		Hostile: true,
		Maxhp:   120,
		Loc:     []string{"loc.start"},
		Pos:     [][]float32{{4.0, 1.0}},
		Role:    "boss",
		Stats:   structure.Stats{Hp: 120, Hostile: true, Attack: 15},
	}

	commands.AddPlayer(w, "p1", "Alice")
	w.ListPlay["p1"].Pos[0] = 4.2
	w.ListPlay["p1"].Pos[1] = 4.2

	// Assign quest with 2 deliver_item objectives and both SpawnNpc + GiveItems rewards
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = structure.Quest{
		Title: "The Path Of Grief",
		Giver: "npc.lake_presence",
		Objectives: []structure.Objective{
			{Type: "deliver_item", ItemID: "item.health_potion", Count: 2, Done: false},
			{Type: "deliver_item", ItemID: "item.white_chrysanthemums", Count: 1, Done: false},
		},
		Reward: structure.Reward{
			SpawnNpc:  []string{"npc.her"},
			GiveItems: []string{"item.red_chrysanthemums"},
		},
		Finished: false,
	}

	// Give player 3 potions (more than needed: 2) -> partial delivery
	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 3
	w.ListPlay["p1"].Inventory.Items["item.health_potion"] = potion

	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Still waiting." {
		t.Fatalf("expected quest_in_progress after partial delivery, got %q", got)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.health_potion"].Count; got != 1 {
		t.Errorf("expected remaining potion count 1, got %d", got)
	}
	qAfterPartial := w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"]
	if !qAfterPartial.Objectives[0].Done || qAfterPartial.Objectives[1].Done || qAfterPartial.Finished {
		t.Errorf("unexpected quest state after partial delivery: %+v", qAfterPartial)
	}
	if _, spawned := w.DataGame.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]; spawned {
		t.Error("npc.her should not spawn before quest is finished")
	}

	// Give player the remaining required item (exact count 1) -> completes quest & triggers rewards
	white := w.DataGame.Items.Items["item.white_chrysanthemums"]
	white.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"] = white

	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Thank you." {
		t.Fatalf("expected quest_complete after final delivery, got %q", got)
	}
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.white_chrysanthemums"]; exists {
		t.Error("expected delivered item with exact count to be removed from inventory")
	}
	if !w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"].Finished {
		t.Error("expected quest to be marked Finished")
	}
	her, spawned := w.DataGame.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]
	if !spawned || !her.Alive {
		t.Errorf("expected npc.her to be spawned and alive in loc.start, got spawned=%v alive=%v", spawned, her.Alive)
	}
	rewardItem, gotReward := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"]
	if !gotReward || rewardItem.Count != 1 {
		t.Errorf("expected reward item.red_chrysanthemums with count 1, got exists=%v count=%d", gotReward, rewardItem.Count)
	}

	// Talking again after completion must not duplicate rewards
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Thank you." {
		t.Fatalf("expected quest_complete on repeat talk, got %q", got)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count; got != 1 {
		t.Errorf("expected reward item count to stay 1 on repeat talk, got %d", got)
	}
}

func TestQuestsAndQuest(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	// Unknown player
	if got := commands.Quest(w, "unknown", "quests.path_of_grief"); got != "This player does not exist" {
		t.Errorf("expected unknown player message, got %q", got)
	}

	// No quests yet
	if got := commands.Quests(w, "p1"); got != "You have no quests" {
		t.Errorf("expected no quests message, got %q", got)
	}
	if got := commands.Quest(w, "p1", "quests.path_of_grief"); got != "You do not have this quest" {
		t.Errorf("expected missing quest message, got %q", got)
	}

	// Add 2 quests: one in_progress (1/2) and one completed (1/1)
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = structure.Quest{
		Title: "The Path Of Grief",
		Objectives: []structure.Objective{
			{Type: "deliver_item", ItemID: "item.health_potion", Count: 1, Done: true},
			{Type: "deliver_item", ItemID: "item.red_chrysanthemums", Count: 1, Done: false},
		},
		Finished: false,
	}
	w.ListPlay["p1"].Quest.Quests["quests.promise_without_value"] = structure.Quest{
		Title: "Promise Without Value",
		Objectives: []structure.Objective{
			{Type: "deliver_item", ItemID: "item.white_chrysanthemums", Count: 1, Done: true},
		},
		Finished: true,
	}

	listOut := commands.Quests(w, "p1")
	if !strings.Contains(listOut, "- The Path Of Grief (quests.path_of_grief): in_progress [1/2]") {
		t.Errorf("expected in_progress quest in Quests output:\n%s", listOut)
	}
	if !strings.Contains(listOut, "- Promise Without Value (quests.promise_without_value): completed [1/1]") {
		t.Errorf("expected completed quest in Quests output:\n%s", listOut)
	}

	detailOut := commands.Quest(w, "p1", "quests.path_of_grief")
	if !strings.Contains(detailOut, "Completed objectives:\n  - deliver_item: 1 Health Potion") {
		t.Errorf("expected completed objective in Quest output:\n%s", detailOut)
	}
	if !strings.Contains(detailOut, "Remaining objectives:\n  - deliver_item: 1 Red Chrysanthemums") {
		t.Errorf("expected remaining objective in Quest output:\n%s", detailOut)
	}

	completedOut := commands.Quest(w, "p1", "quests.promise_without_value")
	if !strings.Contains(completedOut, "completed") || !strings.Contains(completedOut, "Remaining objectives:\n  - none") {
		t.Errorf("expected completed quest with no remaining objectives:\n%s", completedOut)
	}
}
