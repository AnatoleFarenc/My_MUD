package test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mud/src/commands"
	"mud/src/constant"
	"mud/src/server"
	"mud/src/structure"
)

func newTestWorld() *structure.World {
	w := &structure.World{}
	commands.LoadWorld(w)
	return w
}

func TestLoadWorld(t *testing.T) {
	w := newTestWorld()

	if w.ListPlay == nil {
		t.Fatal("expected ListPlay to be initialized")
	}
	room, ok := w.DataGame.Rooms.Rooms[constant.SpawnRoom]
	if !ok {
		t.Fatalf("expected spawn room %q to be loaded", constant.SpawnRoom)
	}
	if room.Items == nil {
		t.Fatal("expected room.Items to be initialized")
	}
	npc, ok := room.Npcs.Npcs["npc.lake_presence"]
	if !ok || !npc.Alive || len(npc.Pos) == 0 {
		t.Fatalf("expected npc.lake_presence alive in %q, got %+v", constant.SpawnRoom, npc)
	}
	if _, spawned := room.Npcs.Npcs["npc.her"]; spawned {
		t.Error("non-natural boss npc.her should not spawn on LoadWorld")
	}
}

func TestAddAndRemovePlayer(t *testing.T) {
	w := newTestWorld()
	startRoom, perr := commands.AddPlayer(w, "p1", "Alice")
	if perr != nil || startRoom != constant.SpawnRoom {
		t.Fatalf("expected (%q, nil), got (%q, %v)", constant.SpawnRoom, startRoom, perr)
	}
	if _, perr := commands.AddPlayer(w, "p_dup", "Alice"); perr != server.ErrNameInUse {
		t.Fatalf("expected ErrNameInUse for duplicate username, got %v", perr)
	}
	if _, perr := commands.AddPlayer(w, "p2", "Bob"); perr != nil {
		t.Fatalf("unexpected error adding Bob: %v", perr)
	}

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

func TestLook(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")
	commands.AddPlayer(w, "p2", "Bob")

	w.DataGame.Rooms.Rooms["loc.start"].Items["drop1"] = structure.RoomDrop{
		Item:  w.DataGame.Items.Items["item.health_potion"],
		Count: 2,
		Pos:   []float32{1.0, 2.0},
	}

	data, perr := commands.Look(w, "p1")
	if perr != nil {
		t.Fatalf("unexpected Look error: %v", perr)
	}
	if data.Room.ID != "loc.start" || data.Room.Name != "Lake Room" {
		t.Errorf("unexpected room info: %+v", data.Room)
	}
	if !strings.Contains(data.Room.Description, "still, pale lake") {
		t.Errorf("expected room description in LookData, got %q", data.Room.Description)
	}
	if !slices.Contains(data.NPCs, "npc.lake_presence") {
		t.Errorf("expected npc.lake_presence in LookData.NPCs, got %v", data.NPCs)
	}
	if !slices.Contains(data.Items, "item.health_potion") {
		t.Errorf("expected item.health_potion in LookData.Items, got %v", data.Items)
	}
	if !slices.Equal(data.Players, []string{"Alice", "Bob"}) {
		t.Errorf("expected [Alice Bob] in LookData.Players, got %v", data.Players)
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
	if x, y, ok := commands.Walk(w, "p1", []float32{2.5, 1.5}); !ok || x != 2.5 || y != 1.5 {
		t.Fatalf("expected valid walk (2.5, 1.5, true), got (%v, %v, %v)", x, y, ok)
	}
	if w.ListPlay["p1"].Pos[0] != 2.5 || w.ListPlay["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos [2.5, 1.5], got %v", w.ListPlay["p1"].Pos)
	}

	// Blocked wall '#' (x=0.5, y=0.5)
	if x, y, ok := commands.Walk(w, "p1", []float32{0.5, 0.5}); ok || x != 2.5 || y != 1.5 {
		t.Errorf("expected blocked wall to fail and keep (2.5, 1.5), got (%v, %v, %v)", x, y, ok)
	}

	// Blocked door 'D' (x=3.2, y=1.2)
	if _, _, ok := commands.Walk(w, "p1", []float32{3.2, 1.2}); ok {
		t.Error("expected failure when walking into blocked char 'D'")
	}

	// Out of bounds
	if _, _, ok := commands.Walk(w, "p1", []float32{-1.0, 1.0}); ok {
		t.Error("expected failure for negative x")
	}
	if _, _, ok := commands.Walk(w, "p1", []float32{1.0, 5.0}); ok {
		t.Error("expected failure for y out of bounds")
	}

	// Position must remain at last valid position
	if w.ListPlay["p1"].Pos[0] != 2.5 || w.ListPlay["p1"].Pos[1] != 1.5 {
		t.Errorf("expected Pos unchanged [2.5, 1.5], got %v", w.ListPlay["p1"].Pos)
	}
}

func TestMove(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if _, _, perr := commands.Move(w, "p1", "invalid_dir"); perr != server.ErrNoExit {
		t.Errorf("expected ErrNoExit for invalid dir, got %v", perr)
	}
	if _, _, perr := commands.Move(w, "p1", "south"); perr != server.ErrNoExit {
		t.Errorf("expected ErrNoExit for missing exit, got %v", perr)
	}

	oldRoom, newRoom, perr := commands.Move(w, "p1", "northeast")
	if perr != nil || oldRoom != "loc.start" || newRoom != "loc.alley1" {
		t.Fatalf("expected (loc.start, loc.alley1, nil), got (%q, %q, %v)", oldRoom, newRoom, perr)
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

	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 3
	pl := w.ListPlay["p1"]
	pl.Inventory.Items["item.health_potion"] = potion
	w.ListPlay["p1"] = pl

	if _, perr := commands.Drop(w, "p1", "Ghost Item", 1); perr != server.ErrItemNotInInventory {
		t.Errorf("expected ErrItemNotInInventory, got %v", perr)
	}
	if _, perr := commands.Drop(w, "p1", "Health Potion", 0); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest for count 0, got %v", perr)
	}
	if _, perr := commands.Drop(w, "p1", "Health Potion", 5); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest for count > owned, got %v", perr)
	}

	droppedID, perr := commands.Drop(w, "p1", "Health Potion", 1)
	if perr != nil || droppedID != "item.health_potion" {
		t.Fatalf("expected (item.health_potion, nil), got (%q, %v)", droppedID, perr)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.health_potion"].Count; got != 2 {
		t.Errorf("expected remaining count 2, got %d", got)
	}
	if len(w.ListPlay["p1"].CurrentRoom.Items) != 1 {
		t.Fatalf("expected 1 drop in room, got %d", len(w.ListPlay["p1"].CurrentRoom.Items))
	}

	commands.Drop(w, "p1", "item.health_potion", 2)
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.health_potion"]; exists {
		t.Error("expected Health Potion to be removed from inventory when count reaches 0")
	}

	if _, perr := commands.Take(w, "p1", "nope"); perr != server.ErrItemNotFound {
		t.Errorf("expected ErrItemNotFound, got %v", perr)
	}

	w.ListPlay["p1"].Pos[0] = 10.0
	var firstID string
	for id := range w.ListPlay["p1"].CurrentRoom.Items {
		firstID = id
		break
	}
	if _, perr := commands.Take(w, "p1", firstID); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest when too far, got %v", perr)
	}

	w.ListPlay["p1"].Pos[0] = constant.SpawnPos[0]
	ids := make([]string, 0, len(w.ListPlay["p1"].CurrentRoom.Items))
	for id := range w.ListPlay["p1"].CurrentRoom.Items {
		ids = append(ids, id)
	}
	for _, id := range ids {
		takenID, perr := commands.Take(w, "p1", id)
		if perr != nil || takenID != "item.health_potion" {
			t.Fatalf("expected (item.health_potion, nil), got (%q, %v)", takenID, perr)
		}
	}

	if len(w.ListPlay["p1"].CurrentRoom.Items) != 0 {
		t.Errorf("expected room items to be empty, got %d", len(w.ListPlay["p1"].CurrentRoom.Items))
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.health_potion"].Count; got != 3 {
		t.Errorf("expected stacked count 3, got %d", got)
	}
}

func TestInventory(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if inv := commands.Inventory(w, "p1"); len(inv) != 0 {
		t.Errorf("expected empty inventory, got %v", inv)
	}

	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 2
	w.ListPlay["p1"].Inventory.Items["item.health_potion"] = potion

	inv := commands.Inventory(w, "p1")
	if !slices.Equal(inv, []string{"item.health_potion"}) {
		t.Errorf("expected [item.health_potion], got %v", inv)
	}
}

func TestTalk(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if _, _, perr := commands.Talk(w, "p1", "npc.unknown"); perr != server.ErrNPCNotFound {
		t.Errorf("expected ErrNPCNotFound for unknown npc, got %v", perr)
	}
	if _, _, perr := commands.Talk(w, "p1", "npc.the_lost"); perr != server.ErrNPCNotFound {
		t.Errorf("expected ErrNPCNotFound for npc in other room, got %v", perr)
	}

	w.ListPlay["p1"].Pos[0] = 20.0
	w.ListPlay["p1"].Pos[1] = 20.0
	if _, _, perr := commands.Talk(w, "p1", "npc.lake_presence"); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest when too far, got %v", perr)
	}

	// Move within 1 tile of npc.lake_presence ([4.0, 4.0])
	w.ListPlay["p1"].Pos[0] = 4.2
	w.ListPlay["p1"].Pos[1] = 4.2

	expectedOffer := strings.Join(w.DataGame.ListNpcs.Npcs["npc.lake_presence"].Dialogue["quest_offer"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "Presence of the Lake"); perr != nil || got != expectedOffer {
		t.Errorf("expected quest_offer dialogue %q, got (%q, %v)", expectedOffer, got, perr)
	}

	// Quest in progress
	q := w.DataGame.Quests.Quests["quests.path_of_grief"]
	q.Objectives = slices.Clone(q.Objectives)
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = q

	expectedInProgress := strings.Join(w.DataGame.ListNpcs.Npcs["npc.lake_presence"].Dialogue["quest_in_progress"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "npc.lake_presence"); perr != nil || got != expectedInProgress {
		t.Errorf("expected quest_in_progress dialogue %q, got (%q, %v)", expectedInProgress, got, perr)
	}

	// Non-quest-giver NPC -> default dialogue (move to loc.alley1 and near npc.the_lost at [4.0, 2.0])
	commands.Move(w, "p1", "northeast")
	w.ListPlay["p1"].Pos[0] = 4.2
	w.ListPlay["p1"].Pos[1] = 2.2
	expectedDefault := strings.Join(w.DataGame.ListNpcs.Npcs["npc.the_lost"].Dialogue["default"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "npc.the_lost"); perr != nil || got != expectedDefault {
		t.Errorf("expected default dialogue %q, got (%q, %v)", expectedDefault, got, perr)
	}
}

func TestUse(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if _, perr := commands.Use(w, "p1", "item.nope"); perr != server.ErrItemNotFound {
		t.Errorf("expected ErrItemNotFound, got %v", perr)
	}
	if _, perr := commands.Use(w, "p1", "item.health_potion"); perr != server.ErrItemNotInInventory {
		t.Errorf("expected ErrItemNotInInventory, got %v", perr)
	}

	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 2
	pl := w.ListPlay["p1"]
	pl.Health = 50
	pl.Inventory.Items["item.health_potion"] = potion
	w.ListPlay["p1"] = pl

	if id, perr := commands.Use(w, "p1", "item.health_potion"); perr != nil || id != "item.health_potion" {
		t.Fatalf("expected (item.health_potion, nil), got (%q, %v)", id, perr)
	}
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

	if _, perr := commands.Equip(w, "p1", "item.nope"); perr != server.ErrItemNotFound {
		t.Errorf("expected ErrItemNotFound, got %v", perr)
	}
	if _, perr := commands.Equip(w, "p1", "item.red_chrysanthemums"); perr != server.ErrItemNotInInventory {
		t.Errorf("expected ErrItemNotInInventory, got %v", perr)
	}

	potion := w.DataGame.Items.Items["item.health_potion"]
	potion.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.health_potion"] = potion
	if _, perr := commands.Equip(w, "p1", "item.health_potion"); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest for non-equipable item, got %v", perr)
	}

	sword := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	if id, perr := commands.Equip(w, "p1", "item.red_chrysanthemums"); perr != nil || id != "item.red_chrysanthemums" {
		t.Fatalf("expected (item.red_chrysanthemums, nil), got (%q, %v)", id, perr)
	}
	if w.ListPlay["p1"].Equip.Name != "Red Chrysanthemums" || w.ListPlay["p1"].Equip.Count != 1 {
		t.Errorf("expected Red Chrysanthemums equipped with count 1, got %+v", w.ListPlay["p1"].Equip)
	}
	if _, exists := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"]; exists {
		t.Error("expected equipped item to be removed from inventory when count was 1")
	}

	sword2 := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword2.Count = 2
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword2
	if _, perr := commands.Equip(w, "p1", "item.red_chrysanthemums"); perr != nil {
		t.Fatalf("expected equip success, got %v", perr)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"].Count; got != 1 {
		t.Errorf("expected remaining sword count 1 in inventory, got %d", got)
	}
}

func TestAttackAndStatus(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	st := commands.Status(w, "p1")
	if st.HP != constant.MaxHealthPlayer || st.MaxHP != constant.MaxHealthPlayer || st.Status != "healthy" {
		t.Errorf("unexpected initial StatusData: %+v", st)
	}

	if _, _, perr := commands.Attack(w, "p1", "npc.unknown"); perr != server.ErrNPCNotFound {
		t.Errorf("expected ErrNPCNotFound, got %v", perr)
	}

	w.ListPlay["p1"].Pos[0] = 20.0
	w.ListPlay["p1"].Pos[1] = 20.0
	if _, _, perr := commands.Attack(w, "p1", "npc.lake_presence"); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest when out of range, got %v", perr)
	}

	w.ListPlay["p1"].Pos[0] = 1.4
	w.ListPlay["p1"].Pos[1] = 4.4
	if _, _, perr := commands.Attack(w, "p1", "npc.lake_presence"); perr != server.ErrNPCNotHostile {
		t.Errorf("expected ErrNPCNotHostile for non-hostile npc, got %v", perr)
	}

	// Move to loc.wrath_room (via loc.alley1) to fight npc.blind_rage (HP 80, Attack 12, drops item.heads_of_wrath)
	commands.Move(w, "p1", "northeast")
	commands.Move(w, "p1", "southeast")
	pl := w.ListPlay["p1"]
	pl.Pos = []float32{4.2, 5.2} // near npc.blind_rage at [4.0, 5.0]
	pl.Damage = 55
	w.ListPlay["p1"] = pl

	// Non-lethal hit: 80 - 55 = 25 HP left, player takes 12 (100 -> 88)
	res, _, perr := commands.Attack(w, "p1", "npc.blind_rage")
	if perr != nil || res.Status != "combat" || res.Damage != 55 || res.TargetHP != 25 || res.AttackerHP != 88 {
		t.Fatalf("unexpected combat result: %+v, err=%v", res, perr)
	}

	// Equip Red Chrysanthemums (+30 dmg -> 85 >= 25) -> kills monster and drops item.heads_of_wrath
	sword := w.DataGame.Items.Items["item.red_chrysanthemums"]
	sword.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.red_chrysanthemums"] = sword
	commands.Equip(w, "p1", "item.red_chrysanthemums")

	res, _, perr = commands.Attack(w, "p1", "npc.blind_rage")
	if perr != nil || res.Status != "victory" || res.TargetHP != 0 || res.Damage != 85 {
		t.Fatalf("unexpected kill result: %+v, err=%v", res, perr)
	}
	deadNpc := w.DataGame.Rooms.Rooms["loc.wrath_room"].Npcs.Npcs["npc.blind_rage"]
	if deadNpc.Alive || deadNpc.Stats.Hp != 0 {
		t.Errorf("expected dead monster with 0 HP, got alive=%v hp=%d", deadNpc.Alive, deadNpc.Stats.Hp)
	}
	if _, dropped := w.DataGame.Rooms.Rooms["loc.wrath_room"].Items["item.heads_of_wrath"]; !dropped {
		t.Error("expected monster drop item.heads_of_wrath in room items")
	}

	if _, _, perr := commands.Attack(w, "p1", "npc.blind_rage"); perr != server.ErrNPCNotFound {
		t.Errorf("expected ErrNPCNotFound for dead npc, got %v", perr)
	}

	// Player defeated by monster -> respawns in spawn room with full health
	w2 := newTestWorld()
	commands.AddPlayer(w2, "p2", "Bob")
	commands.Move(w2, "p2", "northeast") // loc.alley1, npc.the_lost (HP 25, Attack 5)
	p2 := w2.ListPlay["p2"]
	p2.Pos = []float32{4.2, 2.2}
	p2.Damage = 5
	p2.Health = 5 // monster attack is 5 -> fatal
	w2.ListPlay["p2"] = p2

	res, _, perr = commands.Attack(w2, "p2", "npc.the_lost")
	if perr != nil || res.Status != "defeated" || res.RespawnRoom != constant.SpawnRoom || res.AttackerHP != 0 {
		t.Fatalf("unexpected defeated result: %+v, err=%v", res, perr)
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
	if hp := w2.DataGame.Rooms.Rooms["loc.alley1"].Npcs.Npcs["npc.the_lost"].Stats.Hp; hp != 20 {
		t.Errorf("expected monster HP saved as 20 before respawn, got %d", hp)
	}
}

func TestTalkQuestRewards(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")
	w.ListPlay["p1"].Pos[0] = 4.2
	w.ListPlay["p1"].Pos[1] = 4.2

	// 1) Test SpawnNpc reward via quests.path_of_grief (loaded from YAML)
	qGrief := w.DataGame.Quests.Quests["quests.path_of_grief"]
	qGrief.Objectives = slices.Clone(qGrief.Objectives)
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = qGrief

	// Deliver 1 of 3 items -> partial progress, npc.her not spawned yet
	heads := w.DataGame.Items.Items["item.heads_of_wrath"]
	heads.Count = 2 // extra copy to verify Count decrements from 2 to 1
	w.ListPlay["p1"].Inventory.Items["item.heads_of_wrath"] = heads

	expectedInProgress := strings.Join(w.DataGame.ListNpcs.Npcs["npc.lake_presence"].Dialogue["quest_in_progress"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "npc.lake_presence"); perr != nil || got != expectedInProgress {
		t.Fatalf("expected quest_in_progress after partial delivery, got (%q, %v)", got, perr)
	}
	if got := w.ListPlay["p1"].Inventory.Items["item.heads_of_wrath"].Count; got != 1 {
		t.Errorf("expected remaining heads count 1, got %d", got)
	}
	if _, spawned := w.DataGame.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]; spawned {
		t.Error("npc.her should not spawn before quest is finished")
	}

	// Deliver remaining 2 items -> completes quest & spawns npc.her
	hands := w.DataGame.Items.Items["item.hands_of_bargaining"]
	hands.Count = 1
	heart := w.DataGame.Items.Items["item.heart_of_sorrows"]
	heart.Count = 1
	w.ListPlay["p1"].Inventory.Items["item.hands_of_bargaining"] = hands
	w.ListPlay["p1"].Inventory.Items["item.heart_of_sorrows"] = heart

	expectedComplete := strings.Join(w.DataGame.ListNpcs.Npcs["npc.lake_presence"].Dialogue["quest_complete"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "npc.lake_presence"); perr != nil || got != expectedComplete {
		t.Fatalf("expected quest_complete after final delivery, got (%q, %v)", got, perr)
	}
	if !w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"].Finished {
		t.Error("expected quests.path_of_grief to be Finished")
	}
	her, spawned := w.DataGame.Rooms.Rooms["loc.start"].Npcs.Npcs["npc.her"]
	if !spawned || !her.Alive {
		t.Errorf("expected npc.her to be spawned and alive in loc.start, got spawned=%v alive=%v", spawned, her.Alive)
	}

	// 2) Test GiveItems reward via quests.promise_without_value (npc.bargainer in loc.jail)
	pl := w.ListPlay["p1"]
	pl.CurrentRoom = w.DataGame.Rooms.Rooms["loc.jail"]
	pl.Pos = []float32{5.2, 2.2}
	qPromise := w.DataGame.Quests.Quests["quests.promise_without_value"]
	qPromise.Objectives = slices.Clone(qPromise.Objectives)
	pl.Quest.Quests["quests.promise_without_value"] = qPromise
	promise := w.DataGame.Items.Items["item.promise"]
	promise.Count = 1
	pl.Inventory.Items["item.promise"] = promise
	w.ListPlay["p1"] = pl

	bargainerComplete := strings.Join(w.DataGame.ListNpcs.Npcs["npc.bargainer"].Dialogue["quest_complete"], "\n")
	if got, _, perr := commands.Talk(w, "p1", "npc.bargainer"); perr != nil || got != bargainerComplete {
		t.Fatalf("expected bargainer quest_complete, got (%q, %v)", got, perr)
	}
	rewardItem, gotReward := w.ListPlay["p1"].Inventory.Items["item.hands_of_bargaining"]
	if !gotReward || rewardItem.Count != 1 {
		t.Errorf("expected reward item.hands_of_bargaining with count 1, got exists=%v count=%d", gotReward, rewardItem.Count)
	}

	// Talking again must not duplicate GiveItems reward
	commands.Talk(w, "p1", "npc.bargainer")
	if got := w.ListPlay["p1"].Inventory.Items["item.hands_of_bargaining"].Count; got != 1 {
		t.Errorf("expected reward item count to stay 1 on repeat talk, got %d", got)
	}
}

func TestQuestsAndQuest(t *testing.T) {
	w := newTestWorld()
	commands.AddPlayer(w, "p1", "Alice")

	if _, _, perr := commands.Quest(w, "unknown", "npc.lake_presence"); perr != server.ErrBadRequest {
		t.Errorf("expected ErrBadRequest for unknown player, got %v", perr)
	}
	if list := commands.Quests(w, "p1"); len(list) != 0 {
		t.Errorf("expected empty Quests slice, got %+v", list)
	}
	if _, _, perr := commands.Quest(w, "p1", "npc.unknown"); perr != server.ErrNPCNotFound {
		t.Errorf("expected ErrNPCNotFound for missing npc, got %v", perr)
	}

	// Move close to npc.lake_presence and accept quest via QUEST
	w.ListPlay["p1"].Pos[0] = 4.2
	w.ListPlay["p1"].Pos[1] = 4.2

	qd, changes, perr := commands.Quest(w, "p1", "Presence of the Lake")
	if perr != nil || qd.QuestID != "quests.path_of_grief" || qd.Status != "available" || len(changes) != 1 {
		t.Fatalf("unexpected Quest result: data=%+v changes=%v err=%v", qd, changes, perr)
	}

	// Requesting again while active returns status "active"
	qd2, _, perr := commands.Quest(w, "p1", "npc.lake_presence")
	if perr != nil || qd2.Status != "active" {
		t.Fatalf("expected active status on second Quest call, got (%+v, %v)", qd2, perr)
	}

	// Mark 1 objective done and add a completed quest
	qGrief := w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"]
	qGrief.Objectives[0].Done = true
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = qGrief

	qPromise := w.DataGame.Quests.Quests["quests.promise_without_value"]
	qPromise.Objectives = slices.Clone(qPromise.Objectives)
	qPromise.Objectives[0].Done = true
	qPromise.Finished = true
	w.ListPlay["p1"].Quest.Quests["quests.promise_without_value"] = qPromise

	list := commands.Quests(w, "p1")
	if len(list) != 2 {
		t.Fatalf("expected 2 quests in summary, got %+v", list)
	}
	if list[0].QuestID != "quests.path_of_grief" || list[0].Status != "active" || list[0].Progress != "1/3" {
		t.Errorf("unexpected first quest summary: %+v", list[0])
	}
	if list[1].QuestID != "quests.promise_without_value" || list[1].Status != "completed" || list[1].Progress != "" {
		t.Errorf("unexpected second quest summary: %+v", list[1])
	}

	// Completed quest -> ErrNoQuestAvailable when asking NPC again
	qGrief.Finished = true
	w.ListPlay["p1"].Quest.Quests["quests.path_of_grief"] = qGrief
	if _, _, perr := commands.Quest(w, "p1", "npc.lake_presence"); perr != server.ErrNoQuestAvailable {
		t.Errorf("expected ErrNoQuestAvailable for completed quest, got %v", perr)
	}
}
