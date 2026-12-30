package commands

import (
	"fmt"
	"log"
	"maps"
	"math"
	"mud/src/constant"
	"mud/src/parsing"
	"mud/src/server"
	"mud/src/structure"
	"os"
	"slices"
	"strings"
	"time"
)

func LoadWorld(conf *structure.World) {
	paths := []string{
		constant.PathItem,
		constant.PathNpcs,
		constant.PathQuests,
		constant.PathRooms,
	}
	data := structure.DataGame{}
	parsing.GetContent(paths, &data)
	if err := parsing.Validate(&data); err != nil {
		log.Fatalf("invalid world data: %v", err)
	}
	fmt.Println("World data loaded and validated successfully!")
	for _, room := range data.Rooms.Rooms {
		if room.Items == nil {
			room.Items = make(map[string]structure.RoomDrop)
		}
	}
	conf.DataGame = data
	if conf.ListPlay == nil {
		conf.ListPlay = make(map[string]structure.Player)
	}
}

func AddPlayer(conf *structure.World, playerID string, username string) (string, *server.ProtoError) {
	for _, pl := range conf.ListPlay {
		if pl.Username == username {
			return "", server.ErrNameInUse
		}
	}
	spawnPos := []float32{constant.SpawnPos[0], constant.SpawnPos[1]}
	player := structure.Player{
		Pos:         spawnPos,
		CurrentRoom: conf.DataGame.Rooms.Rooms[constant.SpawnRoom],
		Equip:       structure.Item{},
		Health:      constant.MaxHealthPlayer,
		Group:       []structure.Player{},
		Quest: structure.Quests{
			Quests: make(map[string]structure.Quest),
		},
		Inventory: structure.Items{
			Items: make(map[string]structure.Item),
		},
		Username: username,
	}
	conf.ListPlay[playerID] = player
	return constant.SpawnRoom, nil
}

func RemovePlayer(conf *structure.World, playerID string) {
	delete(conf.ListPlay, playerID)
}

func Look(conf *structure.World, playerID string) (server.LookData, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return server.LookData{}, server.ErrBadRequest
	}
	room := pl.CurrentRoom
	roomID := roomIDOf(conf, room)

	players := []string{}
	for _, other := range conf.ListPlay {
		if other.CurrentRoom == room {
			players = append(players, other.Username)
		}
	}
	slices.Sort(players)

	items := []string{}
	for dropKey, drop := range room.Items {
		canon := canonicalItemID(conf, drop.Item.Name)
		if _, exists := conf.DataGame.Items.Items[dropKey]; exists {
			canon = dropKey
		}
		items = append(items, canon)
	}
	slices.Sort(items)

	npcs := []string{}
	for id, npc := range room.Npcs.Npcs {
		if npc.Alive {
			npcs = append(npcs, id)
		}
	}
	slices.Sort(npcs)

	data := server.LookData{
		Room: server.RoomInfo{
			ID:          roomID,
			Name:        room.Name,
			Description: room.Description,
			Exits:       maps.Clone(room.Exits),
		},
		Players: players,
		Items:   items,
		NPCs:    npcs,
	}
	data.Normalize()
	return data, nil
}

func Walk(conf *structure.World, playerID string, newPos []float32) (float32, float32, bool) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil || len(newPos) < 2 {
		return 0, 0, false
	}
	curX, curY := pl.Pos[0], pl.Pos[1]
	path := "map/" + pl.CurrentRoom.Name + ".txt"
	contenu, err := os.ReadFile(path)
	if err != nil {
		return curX, curY, false
	}
	carte := [][]rune{}
	for _, line := range strings.Split(string(contenu), "\n") {
		carte = append(carte, []rune(line))
	}
	row := int(math.Floor(float64(newPos[1])))
	col := int(math.Floor(float64(newPos[0])))
	if row < 0 || col < 0 || row >= len(carte) || col >= len(carte[row]) {
		return curX, curY, false
	}
	if strings.ContainsRune(constant.BlockedChar, carte[row][col]) {
		return curX, curY, false
	}
	pl.Pos[0] = newPos[0]
	pl.Pos[1] = newPos[1]
	conf.ListPlay[playerID] = pl
	return newPos[0], newPos[1], true
}

func Move(conf *structure.World, playerID string, dir string) (string, string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return "", "", server.ErrNoExit
	}
	oldRoom := roomIDOf(conf, pl.CurrentRoom)
	dir = strings.ToLower(dir)
	if !slices.Contains(constant.Dir, dir) {
		return oldRoom, "", server.ErrNoExit
	}
	nextRoomID, hasExit := pl.CurrentRoom.Exits[dir]
	nextRoom, exists := conf.DataGame.Rooms.Rooms[nextRoomID]
	if !hasExit || !exists {
		return oldRoom, "", server.ErrNoExit
	}
	if posExit, hasPos := pl.CurrentRoom.PosExits[dir]; hasPos && len(posExit) >= 2 {
		pl.Pos = []float32{posExit[0], posExit[1]}
	}
	pl.CurrentRoom = nextRoom
	conf.ListPlay[playerID] = pl
	return oldRoom, nextRoomID, nil
}

func Drop(conf *structure.World, playerID string, itemQuery string, n int) (string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return "", server.ErrBadRequest
	}
	invKey, canonID, found := findInventoryKey(conf, pl.Inventory.Items, itemQuery)
	if !found {
		return "", server.ErrItemNotInInventory
	}
	invItem := pl.Inventory.Items[invKey]
	if n <= 0 || n > invItem.Count {
		return "", server.ErrBadRequest
	}
	pl.CurrentRoom.NItem++
	idItem := fmt.Sprintf("%s_%s_%d", canonID, pl.CurrentRoom.Name, pl.CurrentRoom.NItem)
	dropItem := invItem
	dropItem.Count = n
	drop := structure.RoomDrop{
		Item:  dropItem,
		Count: n,
		Pos:   []float32{pl.Pos[0], pl.Pos[1]},
	}
	invItem.Count -= n
	if invItem.Count <= 0 {
		delete(pl.Inventory.Items, invKey)
	} else {
		pl.Inventory.Items[invKey] = invItem
	}
	pl.CurrentRoom.Items[idItem] = drop
	conf.ListPlay[playerID] = pl
	return canonID, nil
}

func Take(conf *structure.World, playerID string, itemQuery string) (string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return "", server.ErrBadRequest
	}
	dropKey, canonID, found := findRoomDropKey(conf, pl.CurrentRoom.Items, itemQuery)
	if !found {
		return "", server.ErrItemNotFound
	}
	item := pl.CurrentRoom.Items[dropKey]
	dx := pl.Pos[0] - item.Pos[0]
	dy := pl.Pos[1] - item.Pos[1]
	if math.Abs(float64(dx)) > 1 || math.Abs(float64(dy)) > 1 {
		return "", server.ErrBadRequest
	}
	qty := item.Count
	if qty <= 0 {
		qty = 1
	}
	if invKey, _, exists := findInventoryKey(conf, pl.Inventory.Items, canonID); exists {
		existing := pl.Inventory.Items[invKey]
		existing.Count += qty
		pl.Inventory.Items[invKey] = existing
	} else {
		newItem := item.Item
		newItem.Count = qty
		pl.Inventory.Items[canonID] = newItem
	}
	delete(pl.CurrentRoom.Items, dropKey)
	conf.ListPlay[playerID] = pl
	return canonID, nil
}

func Inventory(conf *structure.World, playerID string) []string {
	pl, ok := conf.ListPlay[playerID]
	if !ok {
		return []string{}
	}
	items := make([]string, 0, len(pl.Inventory.Items))
	for k, it := range pl.Inventory.Items {
		canon := canonicalItemID(conf, k)
		if canon == k && it.Name != "" {
			canon = canonicalItemID(conf, it.Name)
		}
		items = append(items, canon)
	}
	slices.Sort(items)
	return items
}

func Talk(conf *structure.World, playerID string, target string) (string, []string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return "", nil, server.ErrBadRequest
	}
	_, npc, found := findNPCInRoom(pl.CurrentRoom, target)
	if !found || !npc.Alive {
		return "", nil, server.ErrNPCNotFound
	}
	if !InRange(conf, pl, npc) {
		return "", nil, server.ErrBadRequest
	}
	var changes []string
	if npc.Role == "quest_giver" {
		quest, started := pl.Quest.Quests[npc.QuestID]
		if !started {
			return strings.Join(npc.Dialogue["quest_offer"], "\n"), nil, nil
		}
		doneCount := 0
		for j, obj := range quest.Objectives {
			switch obj.Type {
			case "deliver_item":
				invKey, _, hasItem := findInventoryKey(conf, pl.Inventory.Items, obj.ItemID)
				if !hasItem || pl.Inventory.Items[invKey].Count < obj.Count || obj.Done {
					break
				}
				it := pl.Inventory.Items[invKey]
				if it.Count == obj.Count {
					delete(pl.Inventory.Items, invKey)
				} else {
					it.Count -= obj.Count
					pl.Inventory.Items[invKey] = it
				}
				obj.Done = true
				changes = append(changes, "deliver_item:"+obj.ItemID)
			}
			if obj.Done {
				doneCount++
			}
			quest.Objectives[j] = obj
		}
		if doneCount == len(quest.Objectives) && !quest.Finished {
			quest.Finished = true
			changes = append(changes, "quest_complete:"+npc.QuestID)
			if pl.CurrentRoom.Npcs.Npcs == nil {
				pl.CurrentRoom.Npcs.Npcs = make(map[string]structure.Npc)
			}
			for _, npcID := range quest.Reward.SpawnNpc {
				if reward, ok := conf.DataGame.ListNpcs.Npcs[npcID]; ok {
					reward.Alive = true
					pl.CurrentRoom.Npcs.Npcs[npcID] = reward
					changes = append(changes, "spawn_npc:"+npcID)
				}
			}
			for _, itemID := range quest.Reward.GiveItems {
				if existing, ok := pl.Inventory.Items[itemID]; ok {
					existing.Count++
					pl.Inventory.Items[itemID] = existing
				} else if baseItem, ok := conf.DataGame.Items.Items[itemID]; ok {
					baseItem.Count = 1
					pl.Inventory.Items[itemID] = baseItem
				}
				changes = append(changes, "give_item:"+itemID)
			}
		}
		pl.Quest.Quests[npc.QuestID] = quest
		conf.ListPlay[playerID] = pl
		if quest.Finished {
			return strings.Join(npc.Dialogue["quest_complete"], "\n"), changes, nil
		}
		return strings.Join(npc.Dialogue["quest_in_progress"], "\n"), changes, nil
	}
	return strings.Join(npc.Dialogue["default"], "\n"), nil, nil
}

func Use(conf *structure.World, playerID string, itemQuery string) (string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok {
		return "", server.ErrBadRequest
	}
	canonID, item, exists := resolveItem(conf, itemQuery)
	if !exists {
		return "", server.ErrItemNotFound
	}
	invKey, _, hasItem := findInventoryKey(conf, pl.Inventory.Items, canonID)
	if !hasItem {
		return "", server.ErrItemNotInInventory
	}
	if item.Target == "player" {
		for _, eff := range item.Effect {
			for stat, val := range eff {
				switch stat {
				case "hp":
					pl.Health += val
				}
			}
		}
		used := pl.Inventory.Items[invKey]
		used.Count--
		if used.Count <= 0 {
			delete(pl.Inventory.Items, invKey)
		} else {
			pl.Inventory.Items[invKey] = used
		}
		get := item.Get
		if strings.Contains(get, "item") {
			if existing, exists := pl.Inventory.Items[get]; exists {
				existing.Count++
				pl.Inventory.Items[get] = existing
			} else {
				newItem := conf.DataGame.Items.Items[get]
				newItem.Count = 1
				pl.Inventory.Items[get] = newItem
			}
		}
	}
	conf.ListPlay[playerID] = pl
	return canonID, nil
}

func Equip(conf *structure.World, playerID string, itemQuery string) (string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok {
		return "", server.ErrBadRequest
	}
	canonID, _, exists := resolveItem(conf, itemQuery)
	if !exists {
		return "", server.ErrItemNotFound
	}
	invKey, _, hasItem := findInventoryKey(conf, pl.Inventory.Items, canonID)
	if !hasItem {
		return "", server.ErrItemNotInInventory
	}
	item := pl.Inventory.Items[invKey]
	if !item.Equipable {
		return "", server.ErrBadRequest
	}
	pl.Equip = item
	pl.Equip.Count = 1
	if item.Count <= 1 {
		delete(pl.Inventory.Items, invKey)
	} else {
		item.Count--
		pl.Inventory.Items[invKey] = item
	}
	conf.ListPlay[playerID] = pl
	return canonID, nil
}

func Attack(conf *structure.World, playerID string, target string) (server.CombatResult, []string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return server.CombatResult{}, nil, server.ErrBadRequest
	}
	npcID, npc, found := findNPCInRoom(pl.CurrentRoom, target)
	if !found {
		return server.CombatResult{}, nil, server.ErrNPCNotFound
	}
	if !InRange(conf, pl, npc) {
		return server.CombatResult{}, nil, server.ErrBadRequest
	}
	if !npc.Alive {
		return server.CombatResult{}, nil, server.ErrNPCNotFound
	}
	if !npc.Hostile {
		return server.CombatResult{}, nil, server.ErrNPCNotHostile
	}

	damage := pl.Damage
	if pl.Equip.Name != "" {
		for _, eff := range pl.Equip.Effect {
			if val, ok := eff["hp"]; ok {
				damage += int(math.Abs(float64(val)))
			}
		}
	}

	var changes []string
	if damage >= npc.Stats.Hp {
		npc.Alive = false
		npc.Stats.Hp = 0
		npc.Dtime = time.Now().Add(time.Duration(npc.Rtime) * time.Second)
		for _, drop := range npc.Drops {
			pl.CurrentRoom.Items[drop] = structure.RoomDrop{
				Item:  conf.DataGame.Items.Items[drop],
				Count: 1,
				Pos:   []float32{pl.Pos[0], pl.Pos[1]},
			}
			changes = append(changes, "drop:"+drop)
		}
		if !npc.Natural {
			delete(pl.CurrentRoom.Npcs.Npcs, npcID)
		} else {
			pl.CurrentRoom.Npcs.Npcs[npcID] = npc
		}
		changes = append(changes, "npc_killed:"+npcID)
		conf.ListPlay[playerID] = pl
		return server.CombatResult{
			AttackerHP: pl.Health,
			TargetHP:   0,
			Damage:     damage,
			Status:     "victory",
		}, changes, nil
	}

	npc.Stats.Hp -= damage
	pl.Health -= npc.Stats.Attack
	pl.CurrentRoom.Npcs.Npcs[npcID] = npc
	if pl.Health <= 0 {
		pl.CurrentRoom = conf.DataGame.Rooms.Rooms[constant.SpawnRoom]
		pl.Pos = []float32{constant.SpawnPos[0], constant.SpawnPos[1]}
		pl.Health = constant.MaxHealthPlayer
		conf.ListPlay[playerID] = pl
		changes = append(changes, "player_respawn:"+constant.SpawnRoom)
		return server.CombatResult{
			AttackerHP:  0,
			TargetHP:    npc.Stats.Hp,
			Damage:      damage,
			Status:      "defeated",
			RespawnRoom: constant.SpawnRoom,
		}, changes, nil
	}

	conf.ListPlay[playerID] = pl
	return server.CombatResult{
		AttackerHP: pl.Health,
		TargetHP:   npc.Stats.Hp,
		Damage:     damage,
		Status:     "combat",
	}, changes, nil
}

func Status(conf *structure.World, playerID string) server.StatusData {
	pl, ok := conf.ListPlay[playerID]
	if !ok {
		return server.StatusData{
			HP:     0,
			MaxHP:  constant.MaxHealthPlayer,
			Status: "dead",
		}
	}
	status := "healthy"
	if pl.Health <= 0 {
		status = "dead"
	} else if pl.Health < constant.MaxHealthPlayer/2 {
		status = "injured"
	}
	return server.StatusData{
		HP:     pl.Health,
		MaxHP:  constant.MaxHealthPlayer,
		Status: status,
	}
}

func Respawn(conf *structure.World) {
	for _, room := range conf.DataGame.Rooms.Rooms {
		for idNpc, npc := range room.Npcs.Npcs {
			remaining := time.Until(npc.Dtime)
			if !npc.Alive && remaining <= 0 {
				npc.Alive = true
				npc.Stats.Hp = npc.Maxhp
				room.Npcs.Npcs[idNpc] = npc
			}
		}
	}
}

func Quests(conf *structure.World, playerID string) []server.QuestSummary {
	pl, ok := conf.ListPlay[playerID]
	if !ok || len(pl.Quest.Quests) == 0 {
		return []server.QuestSummary{}
	}
	ids := slices.Collect(maps.Keys(pl.Quest.Quests))
	slices.Sort(ids)

	list := make([]server.QuestSummary, 0, len(ids))
	for _, id := range ids {
		q := pl.Quest.Quests[id]
		if q.Finished {
			list = append(list, server.QuestSummary{
				QuestID: id,
				Status:  "completed",
			})
			continue
		}
		doneCount := 0
		for _, obj := range q.Objectives {
			if obj.Done {
				doneCount++
			}
		}
		list = append(list, server.QuestSummary{
			QuestID:  id,
			Status:   "active",
			Progress: fmt.Sprintf("%d/%d", doneCount, len(q.Objectives)),
		})
	}
	return list
}

func Quest(conf *structure.World, playerID string, npcQuery string) (server.QuestData, []string, *server.ProtoError) {
	pl, ok := conf.ListPlay[playerID]
	if !ok || pl.CurrentRoom == nil {
		return server.QuestData{}, nil, server.ErrBadRequest
	}
	_, npc, found := findNPCInRoom(pl.CurrentRoom, npcQuery)
	if !found || !npc.Alive {
		return server.QuestData{}, nil, server.ErrNPCNotFound
	}
	if !InRange(conf, pl, npc) {
		return server.QuestData{}, nil, server.ErrBadRequest
	}
	if npc.Role != "quest_giver" || npc.QuestID == "" {
		return server.QuestData{}, nil, server.ErrNoQuestAvailable
	}
	baseQuest, exists := conf.DataGame.Quests.Quests[npc.QuestID]
	if !exists {
		return server.QuestData{}, nil, server.ErrNoQuestAvailable
	}

	var changes []string
	status := "available"
	if existing, started := pl.Quest.Quests[npc.QuestID]; started {
		if existing.Finished {
			return server.QuestData{}, nil, server.ErrNoQuestAvailable
		}
		status = "active"
	} else {
		qCopy := baseQuest
		qCopy.Objectives = slices.Clone(baseQuest.Objectives)
		pl.Quest.Quests[npc.QuestID] = qCopy
		conf.ListPlay[playerID] = pl
		changes = append(changes, "quest_accepted:"+npc.QuestID)
	}

	rewardParts := []string{}
	rewardParts = append(rewardParts, baseQuest.Reward.GiveItems...)
	rewardParts = append(rewardParts, baseQuest.Reward.SpawnNpc...)
	reward := strings.Join(rewardParts, ", ")
	if reward == "" {
		reward = baseQuest.Reward.Message
	}

	return server.QuestData{
		QuestID:     npc.QuestID,
		Description: baseQuest.Description,
		Reward:      reward,
		Status:      status,
	}, changes, nil
}
