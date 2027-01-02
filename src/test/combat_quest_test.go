package server_test

import (
	"bytes"
	"encoding/json"
	"net"
	"strings"
	"testing"

	"tap/src/server"
)

// mockCombatWorld embeds TestWorld to exercise ATTACK (with respawn), STATUS, QUEST, QUESTS, and USE.
type mockCombatWorld struct {
	*server.TestWorld
	hp       map[string]int
	enemyHP  int
	hasQuest bool
}

func newMockCombatWorld() *mockCombatWorld {
	return &mockCombatWorld{
		TestWorld: server.NewTestWorld(),
		hp:        map[string]int{},
		enemyHP:   30,
	}
}

func (w *mockCombatWorld) AddPlayer(username string) string {
	w.hp[username] = 100
	return w.TestWorld.AddPlayer(username)
}

func (w *mockCombatWorld) Attack(username, npcQuery string) (server.CombatResult, []string, *server.ProtoError) {
	if strings.EqualFold(npcQuery, "npc.lake") {
		return server.CombatResult{}, nil, server.ErrNPCNotHostile
	}
	if !strings.EqualFold(npcQuery, "npc.lost") {
		return server.CombatResult{}, nil, server.ErrNPCNotFound
	}
	w.enemyHP -= 10
	w.hp[username] -= 60
	if w.hp[username] <= 0 {
		w.hp[username] = 50
		return server.CombatResult{
			AttackerHP:  50,
			TargetHP:    w.enemyHP,
			Damage:      10,
			Status:      "respawned",
			RespawnRoom: "loc.lobby",
		}, []string{"player_respawn:loc.lobby"}, nil
	}
	return server.CombatResult{
		AttackerHP: w.hp[username],
		TargetHP:   w.enemyHP,
		Damage:     10,
		Status:     "combat",
	}, nil, nil
}

func (w *mockCombatWorld) Status(username string) server.StatusData {
	hp := w.hp[username]
	state := "healthy"
	if hp < 100 {
		state = "combat"
	}
	return server.StatusData{HP: hp, MaxHP: 100, Status: state}
}

func (w *mockCombatWorld) Quest(username, npcQuery string) (server.QuestData, []string, *server.ProtoError) {
	if !strings.EqualFold(npcQuery, "npc.lake") {
		return server.QuestData{}, nil, server.ErrNPCNotFound
	}
	if w.hasQuest {
		return server.QuestData{}, nil, server.ErrNoQuestAvailable
	}
	w.hasQuest = true
	return server.QuestData{
		QuestID:     "quests.path_of_grief",
		Description: "Bring the 3 parts",
		Reward:      "npc.her",
		Status:      "active",
	}, []string{"quest_started:quests.path_of_grief"}, nil
}

func (w *mockCombatWorld) Quests(username string) []server.QuestSummary {
	if !w.hasQuest {
		return []server.QuestSummary{}
	}
	return []server.QuestSummary{{QuestID: "quests.path_of_grief", Status: "active", Progress: "0/3"}}
}

func (w *mockCombatWorld) Use(username, itemQuery string) (string, []string, *server.ProtoError) {
	if strings.EqualFold(itemQuery, "item.health_potion") {
		w.hp[username] = min(100, w.hp[username]+30)
		return "item.health_potion", []string{"heal:+30"}, nil
	}
	return w.TestWorld.Use(username, itemQuery)
}

func startWorldServer(t *testing.T, w server.World) (addr string, outBuf, errBuf *bytes.Buffer, cleanup func()) {
	t.Helper()
	outBuf, errBuf = &bytes.Buffer{}, &bytes.Buffer{}
	srv := server.NewServer(w, server.NewLogger(outBuf, errBuf))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	return ln.Addr().String(), outBuf, errBuf, func() {
		_ = srv.Close()
		<-done
	}
}

func TestCombatStatusQuestUseAndRespawn(t *testing.T) {
	addr, outBuf, _, cleanup := startWorldServer(t, newMockCombatWorld())

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// Move alice and bob to loc.corridor for combat & respawn testing.
	alice.send("MOVE north\n")
	_ = alice.readLine()
	_ = bob.readLine() // LEAVE alice
	bob.send("MOVE north\n")
	_ = bob.readLine()
	_ = alice.readLine() // ENTER bob

	// Initial STATUS = 100/100 healthy.
	alice.send("STATUS\n")
	if got := alice.readLine(); got != "OK {\"hp\":100,\"max_hp\":100,\"status\":\"healthy\"}\n" {
		t.Fatalf("STATUS = %q", got)
	}

	// Non-hostile NPC -> ERR 405 NPC_NOT_HOSTILE.
	alice.send("ATTACK npc.lake\n")
	if got := alice.readLine(); got != "ERR 405 NPC_NOT_HOSTILE\n" {
		t.Fatalf("ATTACK non-hostile = %q", got)
	}

	// First ATTACK deals damage and broadcasts combat summary to bob.
	alice.send("ATTACK npc.lost\n")
	var res server.CombatResult
	line := alice.readLine()
	if !strings.HasPrefix(line, "OK ") || strings.Contains(line, "respawn_room") {
		t.Fatalf("ATTACK reply = %q", line)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "OK "))), &res); err != nil {
		t.Fatalf("ATTACK decode: %v", err)
	}
	if res.AttackerHP != 40 || res.TargetHP != 20 || res.Damage != 10 || res.Status != "combat" {
		t.Fatalf("unexpected CombatResult: %+v", res)
	}
	if got := bob.readLine(); !strings.HasPrefix(got, "EVT ROOM CHAT SERVER alice attacked npc.lost") {
		t.Fatalf("bob combat broadcast = %q", got)
	}

	// USE health potion heals +30 HP (40 -> 70), unknown item -> 404.
	alice.send("USE item.health_potion\n")
	if got := alice.readLine(); got != "OK used=item.health_potion\n" {
		t.Fatalf("USE potion = %q", got)
	}
	alice.send("USE ghost\n")
	if got := alice.readLine(); got != "ERR 404 ITEM_NOT_IN_INVENTORY\n" {
		t.Fatalf("USE missing = %q", got)
	}

	// Two more attacks drop alice to <=0 (and enemy to 0) -> NPC GONE + respawn to loc.lobby; bob sees LEAVE.
	alice.send("ATTACK npc.lost\n")
	_ = alice.readLine()
	_ = bob.readLine() // combat chat
	alice.send("ATTACK npc.lost\n")
	_ = alice.readLine() // OK respawned
	if got := alice.readLine(); got != "EVT ROOM NPC GONE npc.lost\n" {
		t.Fatalf("alice should see NPC GONE when enemy dies, got %q", got)
	}
	_ = bob.readLine() // combat chat
	if got := bob.readLine(); got != "EVT ROOM NPC GONE npc.lost\n" {
		t.Fatalf("bob should see NPC GONE when enemy dies, got %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM PRESENCE LEAVE alice\n" {
		t.Fatalf("bob should see LEAVE when alice respawns, got %q", got)
	}

	// QUEST / QUESTS lifecycle.
	alice.send("QUESTS\n")
	if got := alice.readLine(); got != "OK []\n" {
		t.Fatalf("empty QUESTS = %q", got)
	}
	alice.send("QUEST npc.lake\n")
	if got := alice.readLine(); !strings.Contains(got, `"quest_id":"quests.path_of_grief"`) {
		t.Fatalf("QUEST reply = %q", got)
	}
	alice.send("QUEST npc.lake\n")
	if got := alice.readLine(); got != "ERR 406 NO_QUEST_AVAILABLE\n" {
		t.Fatalf("second QUEST = %q", got)
	}
	alice.send("QUESTS\n")
	if got := alice.readLine(); !strings.Contains(got, `"progress":"0/3"`) {
		t.Fatalf("active QUESTS = %q", got)
	}

	cleanup()
	logs := outBuf.String()
	for _, want := range []string{`"action":"combat"`, `"action":"respawn"`, `"msg":"quest_event"`, `"action":"use"`} {
		if !strings.Contains(logs, want) {
			t.Fatalf("missing %s in server JSON logs", want)
		}
	}
}

func TestRoomPositionsSentOnLookAndMove(t *testing.T) {
	addr, _, _, cleanup := startTestServer(t)
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	// Alice walks in loc.lobby -> bob sees live EVT ROOM POS.
	alice.send("WALK 4.25 6.50\n")
	if got := bob.readLine(); got != "EVT ROOM POS alice 4.25 6.50\n" {
		t.Fatalf("bob live POS = %q", got)
	}

	// Bob runs LOOK -> gets OK JSON followed by EVT ROOM POS for alice and room entity SPAWNs.
	bob.send("LOOK\n")
	if got := bob.readLine(); !strings.HasPrefix(got, "OK ") {
		t.Fatalf("bob LOOK = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM POS alice 4.25 6.50\n" {
		t.Fatalf("bob LOOK room POS = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM ITEM SPAWN item.chrysanthemum chrysanthemum 2.50 2.50\n" {
		t.Fatalf("bob LOOK item spawn = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM NPC SPAWN npc.lake lake 3.50 2.50\n" {
		t.Fatalf("bob LOOK npc spawn = %q", got)
	}

	// Charlie moves to corridor, then moves back to lobby -> receives EVT ROOM POS for alice.
	charlie := connectClient(t, addr, "charlie")
	_ = alice.readLine()
	_ = alice.readLine()
	_ = bob.readLine()
	_ = bob.readLine()

	charlie.send("MOVE north\n")
	_ = charlie.readLine() // OK room=loc.corridor
	_ = alice.readLine()   // LEAVE charlie
	_ = bob.readLine()     // LEAVE charlie

	charlie.send("MOVE south\n")
	if got := charlie.readLine(); got != "OK room=loc.lobby\n" {
		t.Fatalf("charlie MOVE south = %q", got)
	}
	if got := charlie.readLine(); got != "EVT ROOM POS alice 4.25 6.50\n" {
		t.Fatalf("charlie MOVE room POS = %q", got)
	}
}

type mockKillWorld struct {
	*server.TestWorld
}

func (w *mockKillWorld) Attack(username, npcQuery string) (server.CombatResult, []string, *server.ProtoError) {
	return server.CombatResult{
		AttackerHP:    90,
		TargetHP:      0,
		Damage:        25,
		Status:        "victory",
		DefeatedNPCID: "npc.lost",
	}, []string{"npc_defeated:npc.lost"}, nil
}

func TestAttackKillBroadcastsNPCGone(t *testing.T) {
	addr, _, _, cleanup := startWorldServer(t, &mockKillWorld{TestWorld: server.NewTestWorld()})
	defer cleanup()

	alice := connectClient(t, addr, "alice")
	bob := connectClient(t, addr, "bob")
	_ = alice.readLine() // ENTER bob
	_ = alice.readLine() // STATS 2

	alice.send("ATTACK Lost Soul\n")
	okLine := alice.readLine()
	if !strings.HasPrefix(okLine, "OK ") || strings.Contains(okLine, "DefeatedNPCID") {
		t.Fatalf("ATTACK victory reply = %q", okLine)
	}
	if got := alice.readLine(); got != "EVT ROOM NPC GONE npc.lost\n" {
		t.Fatalf("alice NPC GONE = %q", got)
	}
	if got := bob.readLine(); !strings.HasPrefix(got, "EVT ROOM CHAT SERVER alice attacked Lost Soul") {
		t.Fatalf("bob combat chat = %q", got)
	}
	if got := bob.readLine(); got != "EVT ROOM NPC GONE npc.lost\n" {
		t.Fatalf("bob NPC GONE = %q", got)
	}
}
