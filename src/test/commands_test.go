package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mud/src/commands"
	Constant "mud/src/constant"
	Structure "mud/src/structure"
)

func newTestWorld() *Structure.World {
	startRoom := &Structure.Room{
		Name:        "Lake Room",
		Description: "A silent dungeon room centered around a still, pale lake.",
		SafeZone:    true,
		Exits: map[string]string{
			"north": "loc.alley1",
		},
		PosExits: map[string][]float32{
			"north": {2.4, 1.4},
		},
		Spawns: []Structure.Spawn{
			{NpcType: "npc.lake_presence", Count: 1},
		},
		Items: make(map[string]Structure.RoomDrop),
		Npcs:  Structure.ListNpcs{Npcs: make(map[string]Structure.Npc)},
	}

	alleyRoom := &Structure.Room{
		Name:        "The First Alley",
		Description: "A dark alley lit by flickering grey torches.",
		Exits: map[string]string{
			"south": "loc.start",
		},
		PosExits: map[string][]float32{
			"south": {4.4, 8.4},
		},
		Items: make(map[string]Structure.RoomDrop),
		Npcs:  Structure.ListNpcs{Npcs: make(map[string]Structure.Npc)},
	}

	lakeNpc := Structure.Npc{
		Name:    "Presence of the Lake",
		Natural: true,
		Hostile: false,
		Alive:   true,
		Loc:     []string{"loc.start"},
		Pos:     [][]float32{{1.0, 3.0}, {4.0, 4.0}},
		Role:    "quest_giver",
		QuestID: "quests.path_of_grief",
		Stats:   Structure.Stats{Hp: 100, Hostile: false, Attack: 0},
		Dialogue: map[string][]string{
			"quest_offer":       {"Offer line 1", "Offer line 2"},
			"quest_in_progress": {"Still waiting."},
			"quest_complete":    {"Thank you."},
		},
	}

	lostNpc := Structure.Npc{
		Name:    "The Lost One",
		Natural: true,
		Hostile: true,
		Alive:   true,
		Loc:     []string{"loc.alley1"},
		Pos:     [][]float32{{2.0, 1.0}},
		Role:    "enemy",
		Stats:   Structure.Stats{Hp: 40, Hostile: true, Attack: 10},
		Drops:   []string{"item.health_potion"},
		Dialogue: map[string][]string{
			"default": {"Don't look at yourself."},
		},
	}

	startRoom.Npcs.Npcs["npc.lake_presence"] = lakeNpc
	alleyRoom.Npcs.Npcs["npc.the_lost"] = lostNpc

	return &Structure.World{
		Data_game: Structure.DataGame{
			Items: Structure.Items{
				Items: map[string]Structure.Item{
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
			ListNpcs: Structure.ListNpcs{
				Npcs: map[string]Structure.Npc{
					"npc.lake_presence": lakeNpc,
					"npc.the_lost":      lostNpc,
				},
			},
			Quests: Structure.Quests{
				Quests: map[string]Structure.Quest{
					"quests.path_of_grief": {
						Title: "The Path Of Grief",
						Giver: "npc.lake_presence",
						Objectives: []Structure.Objective{
							{Type: "deliver_item", ItemID: "item.health_potion", Count: 1, Done: false},
						},
					},
				},
			},
			Rooms: Structure.Rooms{
				Rooms: map[string]*Structure.Room{
					"loc.start":  startRoom,
					"loc.alley1": alleyRoom,
				},
			},
		},
		List_play: make(map[string]Structure.Player),
	}
}

func TestLoad_world(t *testing.T) {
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

	origItem, origNpcs, origQuests, origRooms := Constant.Path_item, Constant.Path_npcs, Constant.Path_quests, Constant.Path_rooms
	t.Cleanup(func() {
		Constant.Path_item = origItem
		Constant.Path_npcs = origNpcs
		Constant.Path_quests = origQuests
		Constant.Path_rooms = origRooms
	})

	Constant.Path_item = write("items.yaml", itemsYAML)
	Constant.Path_npcs = write("npcs.yaml", npcsYAML)
	Constant.Path_quests = write("quests.yaml", questsYAML)
	Constant.Path_rooms = write("rooms.yaml", roomsYAML)

	world := &Structure.World{}
	commands.Load_world(world)

	if world.List_play == nil {
		t.Fatal("expected List_play to be initialized")
	}
	room, ok := world.Data_game.Rooms.Rooms["loc.start"]
	if !ok {
		t.Fatal("expected loc.start room to be loaded")
	}
	if room.Items == nil {
		t.Fatal("expected room.Items to be initialized")
	}
	npc, ok := world.Data_game.ListNpcs.Npcs["npc.lake_presence"]
	if !ok || len(npc.Pos) != 1 {
		t.Fatalf("expected npc.lake_presence with 1 pos, got %+v", npc)
	}
}

func TestAddAndRemove_player(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")
	commands.Add_player(w, "p2", "Bob")

	p1, ok := w.List_play["p1"]
	if !ok {
		t.Fatal("expected player p1 to exist")
	}
	if p1.Username != "Alice" {
		t.Errorf("expected username Alice, got %q", p1.Username)
	}
	if p1.Health != Constant.Max_health_player {
		t.Errorf("expected health %d, got %d", Constant.Max_health_player, p1.Health)
	}
	if p1.C_room != w.Data_game.Rooms.Rooms[Constant.Spawn_room] {
		t.Error("expected C_room to point to spawn room")
	}
	if p1.Inventory.Items == nil || p1.Quest.Quests == nil {
		t.Error("expected Inventory.Items and Quest.Quests maps to be initialized")
	}

	// Mutating p1.Pos must not affect p2.Pos or Constant.Spawn_pos
	p1.Pos[0] = 99.0
	if w.List_play["p2"].Pos[0] == 99.0 || Constant.Spawn_pos[0] == 99.0 {
		t.Error("player Pos slices should not be shared")
	}

	commands.Remove_player(w, "p1")
	if _, exists := w.List_play["p1"]; exists {
		t.Error("expected player p1 to be removed")
	}
}

func TestLOOK(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")
	commands.Add_player(w, "p2", "Bob")

	w.Data_game.Rooms.Rooms["loc.start"].Items["drop1"] = Structure.RoomDrop{
		Item:  w.Data_game.Items.Items["item.health_potion"],
		Count: 2,
		Pos:   []float32{1.0, 2.0},
	}

	out := commands.LOOK(w, "p1")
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
	commands.Add_player(w, "p1", "Alice")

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
	if w.List_play["p1"].Pos[0] != 2.5 || w.List_play["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos [2.5, 1.5], got %v", w.List_play["p1"].Pos)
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
	if w.List_play["p1"].Pos[0] != 2.5 || w.List_play["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos unchanged [2.5, 1.5], got %v", w.List_play["p1"].Pos)
	}
}

func TestMove(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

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
	pl := w.List_play["p1"]
	if pl.C_room != w.Data_game.Rooms.Rooms["loc.alley1"] {
		t.Error("expected player C_room to point to loc.alley1")
	}
	if pl.Pos[0] != 2.4 || pl.Pos[1] != 1.4 {
		t.Errorf("expected player Pos [2.4, 1.4], got %v", pl.Pos)
	}
}

func TestDropAndTake(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

	// Give Alice 3 Health Potions
	potion := w.Data_game.Items.Items["item.health_potion"]
	potion.Count = 3
	pl := w.List_play["p1"]
	pl.Inventory.Items["Health Potion"] = potion
	w.List_play["p1"] = pl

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
	if got := w.List_play["p1"].Inventory.Items["Health Potion"].Count; got != 2 {
		t.Errorf("expected remaining count 2, got %d", got)
	}
	if len(w.List_play["p1"].C_room.Items) != 1 {
		t.Fatalf("expected 1 drop in room, got %d", len(w.List_play["p1"].C_room.Items))
	}

	// Drop remaining 2 -> item deleted from inventory
	commands.Drop(w, "p1", "Health Potion", 2)
	if _, exists := w.List_play["p1"].Inventory.Items["Health Potion"]; exists {
		t.Error("expected Health Potion to be removed from inventory when count reaches 0")
	}

	// Take non-existent item
	if msg := commands.Take(w, "p1", "nope"); msg != "no object in the room" {
		t.Errorf("unexpected message: %q", msg)
	}

	// Take when too far away
	w.List_play["p1"].Pos[0] = 10.0
	var firstID string
	for id := range w.List_play["p1"].C_room.Items {
		firstID = id
		break
	}
	if msg := commands.Take(w, "p1", firstID); msg != "The player is too far away to pickup the item" {
		t.Errorf("expected too far error, got %q", msg)
	}

	// Move back close and take both drops -> counts should stack to 3
	w.List_play["p1"].Pos[0] = Constant.Spawn_pos[0]
	ids := make([]string, 0, len(w.List_play["p1"].C_room.Items))
	for id := range w.List_play["p1"].C_room.Items {
		ids = append(ids, id)
	}
	for _, id := range ids {
		commands.Take(w, "p1", id)
	}

	if len(w.List_play["p1"].C_room.Items) != 0 {
		t.Errorf("expected room items to be empty, got %d", len(w.List_play["p1"].C_room.Items))
	}
	if got := w.List_play["p1"].Inventory.Items["Health Potion"].Count; got != 3 {
		t.Errorf("expected stacked count 3, got %d", got)
	}
}

func TestInventory(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

	potion := w.Data_game.Items.Items["item.health_potion"]
	potion.Count = 2
	w.List_play["p1"].Inventory.Items["item.health_potion"] = potion

	inv := commands.Inventory(w, "p1")
	if inv.Items["item.health_potion"].Count != 2 {
		t.Errorf("expected count 2 in Inventory, got %+v", inv.Items)
	}
}

func TestTalk(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

	// Unknown NPC
	if got := commands.Talk(w, "p1", "npc.unknown"); got != "This npc does not exist" {
		t.Errorf("unexpected response for unknown npc: %q", got)
	}

	// NPC in another room
	if got := commands.Talk(w, "p1", "npc.the_lost"); got != "You are not in the right place for doing this action" {
		t.Errorf("unexpected response for npc in other room: %q", got)
	}

	// NPC in same room, but too far
	w.List_play["p1"].Pos[0] = 10.0
	w.List_play["p1"].Pos[1] = 10.0
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "You are not in the right place for doing this action" {
		t.Errorf("unexpected response when too far: %q", got)
	}

	// Move within 1 tile of second NPC position [4.0, 4.0]
	w.List_play["p1"].Pos[0] = 5.2
	w.List_play["p1"].Pos[1] = 4.8

	// Quest not started -> quest_offer
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Offer line 1\nOffer line 2" {
		t.Errorf("expected quest_offer dialogue, got %q", got)
	}

	// Quest in progress -> quest_in_progress
	q := w.Data_game.Quests.Quests["quests.path_of_grief"]
	w.List_play["p1"].Quest.Quests["quests.path_of_grief"] = q
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Still waiting." {
		t.Errorf("expected quest_in_progress dialogue, got %q", got)
	}

	// Quest objectives all done -> quest_complete
	q.Objectives[0].Done = true
	w.List_play["p1"].Quest.Quests["quests.path_of_grief"] = q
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
	commands.Add_player(w, "p1", "Alice")

	// Non-existent item
	if got := commands.Use(w, "p1", "item.nope"); got != "This item does not exist" {
		t.Errorf("unexpected message: %q", got)
	}

	// Item not in inventory
	if got := commands.Use(w, "p1", "item.health_potion"); got != "You dont have the item in your inventory" {
		t.Errorf("unexpected message: %q", got)
	}

	// Use healing potion (Count: 2 -> 1 -> deleted)
	potion := w.Data_game.Items.Items["item.health_potion"]
	potion.Count = 2
	pl := w.List_play["p1"]
	pl.Health = 50
	pl.Inventory.Items["item.health_potion"] = potion
	w.List_play["p1"] = pl

	commands.Use(w, "p1", "item.health_potion")
	if w.List_play["p1"].Health != 80 {
		t.Errorf("expected health 80, got %d", w.List_play["p1"].Health)
	}
	if w.List_play["p1"].Inventory.Items["item.health_potion"].Count != 1 {
		t.Errorf("expected potion count 1, got %d", w.List_play["p1"].Inventory.Items["item.health_potion"].Count)
	}

	commands.Use(w, "p1", "item.health_potion")
	if w.List_play["p1"].Health != 110 {
		t.Errorf("expected health 110, got %d", w.List_play["p1"].Health)
	}
	if _, exists := w.List_play["p1"].Inventory.Items["item.health_potion"]; exists {
		t.Error("expected potion to be deleted when count reaches 0")
	}

	// Use item with Get (white_chrysanthemums -> red_chrysanthemums, stacking Count)
	white := w.Data_game.Items.Items["item.white_chrysanthemums"]
	white.Count = 2
	w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"] = white

	commands.Use(w, "p1", "item.white_chrysanthemums")
	if w.List_play["p1"].Health != 105 {
		t.Errorf("expected health 105, got %d", w.List_play["p1"].Health)
	}
	if w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"].Count != 1 {
		t.Errorf("expected white sword count 1, got %d", w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"].Count)
	}
	if w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count != 1 {
		t.Errorf("expected red sword count 1, got %d", w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count)
	}

	commands.Use(w, "p1", "item.white_chrysanthemums")
	if _, exists := w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"]; exists {
		t.Error("expected white sword to be deleted when count reaches 0")
	}
	if w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count != 2 {
		t.Errorf("expected red sword count stacked to 2, got %d", w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count)
	}
}

func TestEquip(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

	// Non-existent item
	if got := commands.Equip(w, "p1", "item.nope"); got != "The iten does not exist" {
		t.Errorf("unexpected message for unknown item: %q", got)
	}

	// Item not in inventory
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "You dont have the item in your inventory" {
		t.Errorf("unexpected message when not in inventory: %q", got)
	}

	// Non-equipable item
	potion := w.Data_game.Items.Items["item.health_potion"]
	potion.Count = 1
	w.List_play["p1"].Inventory.Items["item.health_potion"] = potion
	if got := commands.Equip(w, "p1", "item.health_potion"); got != "The object is not equipable" {
		t.Errorf("unexpected message for non-equipable item: %q", got)
	}

	// Equipable item with Count == 1 -> equipped and removed from inventory
	sword := w.Data_game.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "you equiped the item" {
		t.Fatalf("expected equip success, got %q", got)
	}
	if w.List_play["p1"].Equip.Name != "Red Chrysanthemums" || w.List_play["p1"].Equip.Count != 1 {
		t.Errorf("expected Red Chrysanthemums equipped with count 1, got %+v", w.List_play["p1"].Equip)
	}
	if _, exists := w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"]; exists {
		t.Error("expected equipped item to be removed from inventory when count was 1")
	}

	// Equipable item with Count == 2 -> equipped and remaining count decremented to 1
	sword2 := w.Data_game.Items.Items["item.red_chrysanthemums"]
	sword2.Count = 2
	w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"] = sword2
	if got := commands.Equip(w, "p1", "item.red_chrysanthemums"); got != "you equiped the item" {
		t.Fatalf("expected equip success, got %q", got)
	}
	if got := w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count; got != 1 {
		t.Errorf("expected remaining sword count 1 in inventory, got %d", got)
	}
}

func TestAttack(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

	// Unknown NPC in current room
	if got := commands.Attack(w, "p1", "npc.unknown"); got != "This npc does not exist" {
		t.Errorf("unexpected response for unknown npc: %q", got)
	}

	// Out of range (player at [1.4, 4.4], move far away from npc.lake_presence)
	w.List_play["p1"].Pos[0] = 10.0
	w.List_play["p1"].Pos[1] = 10.0
	if got := commands.Attack(w, "p1", "npc.lake_presence"); got != "You need to be close to do this action" {
		t.Errorf("unexpected response when out of range: %q", got)
	}

	// Non-hostile NPC in range
	w.List_play["p1"].Pos[0] = 1.4
	w.List_play["p1"].Pos[1] = 4.4
	if got := commands.Attack(w, "p1", "npc.lake_presence"); got != "This npc is not hostile, please focus." {
		t.Errorf("unexpected response for non-hostile npc: %q", got)
	}

	// Move to loc.alley1 at [2.4, 1.4], right next to hostile npc.the_lost ([2.0, 1.0], HP 40, Attack 10)
	commands.Move(w, "p1", "north")
	pl := w.List_play["p1"]
	pl.Damage = 15
	w.List_play["p1"] = pl

	// Non-lethal hit: monster takes 15 (40 -> 25), player takes 10 (100 -> 90)
	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "you have attacked the monster" {
		t.Fatalf("expected normal attack response, got %q", got)
	}
	if hp := w.Data_game.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"].Stats.Hp; hp != 25 {
		t.Errorf("expected monster HP 25, got %d", hp)
	}
	if hp := w.List_play["p1"].Health; hp != 90 {
		t.Errorf("expected player health 90, got %d", hp)
	}

	// Equip Red Chrysanthemums (+30 dmg -> total 45 >= 25) -> kills monster and spawns drop
	sword := w.Data_game.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	commands.Equip(w, "p1", "item.red_chrysanthemums")

	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "you killed the monster" {
		t.Fatalf("expected kill response, got %q", got)
	}
	deadNpc := w.Data_game.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"]
	if deadNpc.Alive || deadNpc.Stats.Hp != 0 {
		t.Errorf("expected dead monster with 0 HP, got alive=%v hp=%d", deadNpc.Alive, deadNpc.Stats.Hp)
	}
	if _, dropped := w.Data_game.Rooms.Rooms["loc.alley1"].Items["item.health_potion"]; !dropped {
		t.Error("expected monster drop item.health_potion in room items")
	}

	// Attacking already-dead monster
	if got := commands.Attack(w, "p1", "npc.the_lost"); got != "This npc is already dead leave him alone" {
		t.Errorf("expected already dead message, got %q", got)
	}

	// Player defeated by monster -> respawns in spawn room with full health
	w2 := newTestWorld()
	commands.Add_player(w2, "p2", "Bob")
	commands.Move(w2, "p2", "north")
	p2 := w2.List_play["p2"]
	p2.Damage = 5
	p2.Health = 5 // monster attack is 10 -> fatal
	w2.List_play["p2"] = p2

	if got := commands.Attack(w2, "p2", "npc.the_lost"); got != "You have been defeated by the monster" {
		t.Fatalf("expected defeated message, got %q", got)
	}
	p2After := w2.List_play["p2"]
	if p2After.C_room != w2.Data_game.Rooms.Rooms[Constant.Spawn_room] {
		t.Error("expected player to respawn in spawn room")
	}
	if p2After.Health != Constant.Max_health_player {
		t.Errorf("expected full health %d after respawn, got %d", Constant.Max_health_player, p2After.Health)
	}
	if p2After.Pos[0] != Constant.Spawn_pos[0] || p2After.Pos[1] != Constant.Spawn_pos[1] {
		t.Errorf("expected spawn pos %v, got %v", Constant.Spawn_pos, p2After.Pos)
	}
	if hp := w2.Data_game.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"].Stats.Hp; hp != 35 {
		t.Errorf("expected monster HP saved as 35 before respawn, got %d", hp)
	}
}

func TestTalkQuestRewards(t *testing.T) {
	w := newTestWorld()
	// Add a non-natural boss NPC to Data_game.ListNpcs (not initially in loc.start)
	w.Data_game.ListNpcs.Npcs["npc.her"] = Structure.Npc{
		Name:    "Her",
		Natural: false,
		Hostile: true,
		Maxhp:   120,
		Loc:     []string{"loc.start"},
		Pos:     [][]float32{{4.0, 1.0}},
		Role:    "boss",
		Stats:   Structure.Stats{Hp: 120, Hostile: true, Attack: 15},
	}

	commands.Add_player(w, "p1", "Alice")
	w.List_play["p1"].Pos[0] = 4.2
	w.List_play["p1"].Pos[1] = 4.2

	// Assign quest with 2 deliver_item objectives and both SpawnNpc + GiveItems rewards
	w.List_play["p1"].Quest.Quests["quests.path_of_grief"] = Structure.Quest{
		Title: "The Path Of Grief",
		Giver: "npc.lake_presence",
		Objectives: []Structure.Objective{
			{Type: "deliver_item", ItemID: "item.health_potion", Count: 2, Done: false},
			{Type: "deliver_item", ItemID: "item.white_chrysanthemums", Count: 1, Done: false},
		},
		Reward: Structure.Reward{
			SpawnNpc:  []string{"npc.her"},
			GiveItems: []string{"item.red_chrysanthemums"},
		},
		Finished: false,
	}

	// Give player 3 potions (more than needed: 2) -> partial delivery
	potion := w.Data_game.Items.Items["item.health_potion"]
	potion.Count = 3
	w.List_play["p1"].Inventory.Items["item.health_potion"] = potion

	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Still waiting." {
		t.Fatalf("expected quest_in_progress after partial delivery, got %q", got)
	}
	if got := w.List_play["p1"].Inventory.Items["item.health_potion"].Count; got != 1 {
		t.Errorf("expected remaining potion count 1, got %d", got)
	}
	qAfterPartial := w.List_play["p1"].Quest.Quests["quests.path_of_grief"]
	if !qAfterPartial.Objectives[0].Done || qAfterPartial.Objectives[1].Done || qAfterPartial.Finished {
		t.Errorf("unexpected quest state after partial delivery: %+v", qAfterPartial)
	}
	if _, spawned := w.Data_game.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]; spawned {
		t.Error("npc.her should not spawn before quest is finished")
	}

	// Give player the remaining required item (exact count 1) -> completes quest & triggers rewards
	white := w.Data_game.Items.Items["item.white_chrysanthemums"]
	white.Count = 1
	w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"] = white

	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Thank you." {
		t.Fatalf("expected quest_complete after final delivery, got %q", got)
	}
	if _, exists := w.List_play["p1"].Inventory.Items["item.white_chrysanthemums"]; exists {
		t.Error("expected delivered item with exact count to be removed from inventory")
	}
	if !w.List_play["p1"].Quest.Quests["quests.path_of_grief"].Finished {
		t.Error("expected quest to be marked Finished")
	}
	her, spawned := w.Data_game.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]
	if !spawned || !her.Alive {
		t.Errorf("expected npc.her to be spawned and alive in loc.start, got spawned=%v alive=%v", spawned, her.Alive)
	}
	rewardItem, gotReward := w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"]
	if !gotReward || rewardItem.Count != 1 {
		t.Errorf("expected reward item.red_chrysanthemums with count 1, got exists=%v count=%d", gotReward, rewardItem.Count)
	}

	// Talking again after completion must not duplicate rewards
	if got := commands.Talk(w, "p1", "npc.lake_presence"); got != "Thank you." {
		t.Fatalf("expected quest_complete on repeat talk, got %q", got)
	}
	if got := w.List_play["p1"].Inventory.Items["item.red_chrysanthemums"].Count; got != 1 {
		t.Errorf("expected reward item count to stay 1 on repeat talk, got %d", got)
	}
}

func TestQuestsAndQuest(t *testing.T) {
	w := newTestWorld()
	commands.Add_player(w, "p1", "Alice")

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
	w.List_play["p1"].Quest.Quests["quests.path_of_grief"] = Structure.Quest{
		Title: "The Path Of Grief",
		Objectives: []Structure.Objective{
			{Type: "deliver_item", ItemID: "item.health_potion", Count: 1, Done: true},
			{Type: "deliver_item", ItemID: "item.red_chrysanthemums", Count: 1, Done: false},
		},
		Finished: false,
	}
	w.List_play["p1"].Quest.Quests["quests.promise_without_value"] = Structure.Quest{
		Title: "Promise Without Value",
		Objectives: []Structure.Objective{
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
