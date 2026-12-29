package commands

import (
	"fmt"
	"log"
	"maps"
	"math"
	"mud/src/constant"
	"mud/src/parsing"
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

func AddPlayer(conf *structure.World, playerID string, username string) {
	spawnPos := []float32{constant.SpawnPos[0], constant.SpawnPos[1]}
	for _, pl := range conf.ListPlay {
		if pl.Username == username {
			log.Fatalf("This username: %v already exist", username)
		}
	}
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
}

func RemovePlayer(conf *structure.World, playerID string) {
	delete(conf.ListPlay, playerID)
}

func Look(conf *structure.World, playerID string) string {
	room := conf.ListPlay[playerID].CurrentRoom
	npcs := []string{}
	for _, sp := range room.Spawns {
		detail := fmt.Sprintf("In your room you see the presence of: %d %s\n", sp.Count, sp.NpcType)
		npcs = append(npcs, detail)
	}
	detailNpc := strings.Join(npcs, "\n")
	detailRoom := fmt.Sprintf("The room is like: %s\n", room.Description)
	drop := []string{}
	for _, it := range room.Items {
		detail := fmt.Sprintf("There is %d %s at %f, %f\n", it.Count, it.Item.Name, it.Pos[0], it.Pos[1])
		drop = append(drop, detail)
	}
	detailDrop := strings.Join(drop, "")
	plInRoom := []string{}
	for _, pl := range conf.ListPlay {
		if pl.CurrentRoom.Name == room.Name && pl.Username != conf.ListPlay[playerID].Username {
			plInRoom = append(plInRoom, pl.Username)
		}
	}
	detailPl := fmt.Sprintf("There is other lost soul like you:\n%s\n", strings.Join(plInRoom, "\n"))
	detail := []string{detailRoom, detailNpc, detailDrop, detailPl}
	return strings.Join(detail, "\n") + "\n"
}

func Walk(conf *structure.World, playerID string, newPos []float32) error {
	path := "map/" + conf.ListPlay[playerID].CurrentRoom.Name + ".txt"
	contenu, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	carte := [][]rune{}
	for _, line := range strings.Split(string(contenu), "\n") {
		carte = append(carte, []rune(line))
	}
	row := int(math.Floor(float64(newPos[1])))
	col := int(math.Floor(float64(newPos[0])))
	if row < 0 || col < 0 || row >= len(carte) || col >= len(carte[row]) {
		return fmt.Errorf("The new position is out of bound")
	}
	if strings.ContainsRune(constant.BlockedChar, carte[row][col]) {
		return fmt.Errorf("The new position is invalid")
	}
	conf.ListPlay[playerID].Pos[0] = newPos[0]
	conf.ListPlay[playerID].Pos[1] = newPos[1]
	return nil
}

func Move(conf *structure.World, playerID string, dir string) string {
	if !slices.Contains(constant.Dir, dir) {
		return ""
	}
	exit := conf.ListPlay[playerID].CurrentRoom
	if !slices.Contains(slices.Collect(maps.Keys(conf.DataGame.Rooms.Rooms)), exit.Exits[dir]) {
		return ""
	}
	pl := conf.ListPlay[playerID]
	pl.Pos = []float32{exit.PosExits[dir][0], exit.PosExits[dir][1]}
	pl.CurrentRoom = conf.DataGame.Rooms.Rooms[exit.Exits[dir]]
	conf.ListPlay[playerID] = pl
	return exit.Exits[dir]
}

func Drop(conf *structure.World, playerID string, itemName string, n int) string {
	pl := conf.ListPlay[playerID]
	invItem, ok := pl.Inventory.Items[itemName]
	if !ok {
		return "The player not had the Item"
	}
	if n <= 0 || n > invItem.Count {
		return "Invalid item count"
	}
	pl.CurrentRoom.NItem += 1
	idItem := fmt.Sprintf("%s_%s_%d", itemName, pl.CurrentRoom.Name, pl.CurrentRoom.NItem)
	dropItem := invItem
	dropItem.Count = n
	drop := structure.RoomDrop{
		Item:  dropItem,
		Count: n,
		Pos:   []float32{pl.Pos[0], pl.Pos[1]},
	}
	invItem.Count -= n
	if invItem.Count <= 0 {
		delete(pl.Inventory.Items, itemName)
	} else {
		pl.Inventory.Items[itemName] = invItem
	}
	pl.CurrentRoom.Items[idItem] = drop
	conf.ListPlay[playerID] = pl
	return "You droped a object"
}

func Take(conf *structure.World, playerID string, itemID string) string {
	pl := conf.ListPlay[playerID]
	item, ok := pl.CurrentRoom.Items[itemID]
	if !ok {
		return "no object in the room"
	}
	dx := pl.Pos[0] - item.Pos[0]
	dy := pl.Pos[1] - item.Pos[1]
	if math.Abs(float64(dx)) > 1 || math.Abs(float64(dy)) > 1 {
		return "The player is too far away to pickup the item"
	}
	qty := item.Count
	if qty <= 0 {
		qty = 1
	}
	if existing, exists := pl.Inventory.Items[item.Item.Name]; exists {
		existing.Count += qty
		pl.Inventory.Items[item.Item.Name] = existing
	} else {
		newItem := item.Item
		newItem.Count = qty
		pl.Inventory.Items[item.Item.Name] = newItem
	}
	delete(pl.CurrentRoom.Items, itemID)
	conf.ListPlay[playerID] = pl
	return "ft"
}

func Inventory(conf *structure.World, playerID string) structure.Items {
	return conf.ListPlay[playerID].Inventory
}

func Talk(conf *structure.World, playerID string, target string) string {
	npc, ok := conf.DataGame.ListNpcs.Npcs[target]
	if !ok {
		return "This npc does not exist"
	}
	pl := conf.ListPlay[playerID]
	if !InRange(conf, pl, npc) {
		return "You are not in the right place for doing this action"
	}
	if npc.Role == "quest_giver" {
		quest, started := pl.Quest.Quests[npc.QuestID]
		if !started {
			return strings.Join(npc.Dialogue["quest_offer"], "\n")
		} else {
			i := 0
			for j, obj := range quest.Objectives {
				switch obj.Type {
				case "deliver_item":
					_, ok := pl.Inventory.Items[obj.ItemID]
					if !ok || pl.Inventory.Items[obj.ItemID].Count < obj.Count || obj.Done {
						break
					}
					if pl.Inventory.Items[obj.ItemID].Count == obj.Count {
						delete(pl.Inventory.Items, obj.ItemID)
					} else if pl.Inventory.Items[obj.ItemID].Count > obj.Count {
						it := pl.Inventory.Items[obj.ItemID]
						it.Count -= obj.Count
						pl.Inventory.Items[obj.ItemID] = it
					}
					obj.Done = true
				}
				if obj.Done {
					i++
				}
				quest.Objectives[j] = obj
			}
			if i == len(quest.Objectives) && !quest.Finished {
				quest.Finished = true
				if pl.CurrentRoom.Npcs.Npcs == nil {
					pl.CurrentRoom.Npcs.Npcs = make(map[string]structure.Npc)
				}
				for _, npcID := range quest.Reward.SpawnNpc {
					if reward, ok := conf.DataGame.ListNpcs.Npcs[npcID]; ok {
						reward.Alive = true
						pl.CurrentRoom.Npcs.Npcs[npcID] = reward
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
				}
			}
			pl.Quest.Quests[npc.QuestID] = quest
		}
		allDone := quest.Finished
		if allDone {
			return strings.Join(npc.Dialogue["quest_complete"], "\n")
		}
		return strings.Join(npc.Dialogue["quest_in_progress"], "\n")
	}
	return strings.Join(npc.Dialogue["default"], "\n")
}

func Use(conf *structure.World, playerID string, itemID string) string {
	pl := conf.ListPlay[playerID]
	item, ok := conf.DataGame.Items.Items[itemID]
	if !ok {
		return "This item does not exist"
	}
	inv := pl.Inventory.Items
	invKey := ""
	b := false
	for k, it := range inv {
		if k == itemID || it.Name == item.Name {
			invKey = k
			b = true
			break
		}
	}
	if !b {
		return "You dont have the item in your inventory"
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
	return ""
}

func Equip(conf *structure.World, playerID string, itemID string) string {
	pl := conf.ListPlay[playerID]
	item, ok := conf.DataGame.Items.Items[itemID]
	if !ok {
		return "The iten does not exist"
	}
	inv := pl.Inventory.Items
	b := false
	for k, it := range inv {
		if k == itemID || it.Name == item.Name {
			b = true
			break
		}
	}
	if !b {
		return "You dont have the item in your inventory"
	}
	item = inv[itemID]
	if !item.Equipable {
		return "The object is not equipable"
	}
	pl.Equip = item
	pl.Equip.Count = 1
	if item.Count == 1 {
		delete(pl.Inventory.Items, itemID)
	} else {
		item.Count--
		pl.Inventory.Items[itemID] = item
	}
	conf.ListPlay[playerID] = pl
	return "you equiped the item"
}

func Attack(conf *structure.World, playerID string, target string) string {
	pl := conf.ListPlay[playerID]
	npc, ok := pl.CurrentRoom.Npcs.Npcs[target]
	if !ok {
		return "This npc does not exist"
	}
	if !InRange(conf, pl, npc) {
		return "You need to be close to do this action"
	}
	if !npc.Alive {
		return "This npc is already dead leave him alone"
	}
	if !npc.Hostile {
		return "This npc is not hostile, please focus."
	}
	damage := pl.Damage
	if pl.Equip.Name != "" {
		for _, eff := range pl.Equip.Effect {
			if val, ok := eff["hp"]; ok {
				damage += int(math.Abs(float64(val)))
			}
		}
	}
	if damage >= npc.Stats.Hp {
		npc.Alive = false
		npc.Stats.Hp = 0
		npc.Dtime = time.Now().Add(time.Duration(npc.Rtime) * time.Second)
		if !npc.Natural {
			delete(pl.CurrentRoom.Npcs.Npcs, target)
		}
		for _, drop := range npc.Drops {
			pl.CurrentRoom.Items[drop] = structure.RoomDrop{
				Item:  conf.DataGame.Items.Items[drop],
				Count: 1,
				Pos:   []float32{pl.Pos[0], pl.Pos[1]},
			}
		}
		pl.CurrentRoom.Npcs.Npcs[target] = npc
		conf.ListPlay[playerID] = pl
		return "you killed the monster"
	} else {
		npc.Stats.Hp -= damage
		pl.Health -= npc.Stats.Attack
		if pl.Health <= 0 {
			pl.CurrentRoom.Npcs.Npcs[target] = npc
			pl.CurrentRoom = conf.DataGame.Rooms.Rooms[constant.SpawnRoom]
			pl.Pos = []float32{constant.SpawnPos[0], constant.SpawnPos[1]}
			pl.Health = constant.MaxHealthPlayer
			conf.ListPlay[playerID] = pl
			return "You have been defeated by the monster"
		} else {
			pl.CurrentRoom.Npcs.Npcs[target] = npc
		}
	}
	conf.ListPlay[playerID] = pl
	return "you have attacked the monster"
}

func Status(conf *structure.World, playerID string) string {
	return fmt.Sprintf("[ %d / %d ]", conf.ListPlay[playerID].Health, constant.MaxHealthPlayer)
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

func Quests(conf *structure.World, playerID string) string {
	pl, ok := conf.ListPlay[playerID]
	if !ok || len(pl.Quest.Quests) == 0 {
		return "You have no quests"
	}
	ids := slices.Collect(maps.Keys(pl.Quest.Quests))

	lines := []string{}
	for _, id := range ids {
		q := pl.Quest.Quests[id]
		doneCount := 0
		for _, obj := range q.Objectives {
			if obj.Done {
				doneCount++
			}
		}
		status := "in_progress"
		if q.Finished {
			status = "completed"
		}
		lines = append(lines, fmt.Sprintf("- %s (%s): %s [%d/%d]", q.Title, id, status, doneCount, len(q.Objectives)))
	}
	return strings.Join(lines, "\n")
}

func Quest(conf *structure.World, playerID string, questID string) string {
	pl, ok := conf.ListPlay[playerID]
	if !ok {
		return "This player does not exist"
	}
	q, ok := pl.Quest.Quests[questID]
	if !ok {
		return "You do not have this quest"
	}

	done := []string{}
	remaining := []string{}
	for _, obj := range q.Objectives {
		label := obj.ItemID
		if it, exists := conf.DataGame.Items.Items[obj.ItemID]; exists && it.Name != "" {
			label = it.Name
		}
		line := fmt.Sprintf("  - %s: %d %s", obj.Type, obj.Count, label)
		if obj.Done {
			done = append(done, line)
		} else {
			remaining = append(remaining, line)
		}
	}

	status := "in_progress"
	if q.Finished {
		status = "completed"
	}

	out := []string{fmt.Sprintf("%s (%s) - %s", q.Title, questID, status)}
	out = append(out, "Completed objectives:")
	if len(done) == 0 {
		out = append(out, "  - none")
	} else {
		out = append(out, done...)
	}
	out = append(out, "Remaining objectives:")
	if len(remaining) == 0 {
		out = append(out, "  - none")
	} else {
		out = append(out, remaining...)
	}
	return strings.Join(out, "\n")
}
