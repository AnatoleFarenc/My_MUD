package commands


    import (
        "fmt"
        "log"
		"strings"
		"os"
		"math"
		"maps"
		"slices"
        "mud/src/constant"
        "mud/src/parsing"
        "mud/src/structure"
		"time"
    )


func Load_world(conf *Structure.World){
	paths := []string{
		Constant.Path_item,
		Constant.Path_npcs,
		Constant.Path_quests,
		Constant.Path_rooms,
	}
	data := Structure.DataGame{}
	Parsing.GetContent(paths, &data)
	if err := Parsing.Validate(&data); err != nil {
		log.Fatalf("invalid world data: %v", err)
	}
	fmt.Println("World data loaded and validated successfully!")
	for _, room := range data.Rooms.Rooms {
		if room.Items == nil {
			room.Items = make(map[string]Structure.RoomDrop)
		}
	}
	conf.Data_game = data
	if conf.List_play == nil {
		conf.List_play = make(map[string]Structure.Player)
	}
}

func Add_player(conf *Structure.World, player_id string, username string){
	slices := []float32{Constant.Spawn_pos[0], Constant.Spawn_pos[1]}
	for _, pl := range conf.List_play{
		if pl.Username == username{
			log.Fatalf("This username: %v already exist", username)
		}
	}
	player := Structure.Player{
		Pos : slices,
		C_room : conf.Data_game.Rooms.Rooms[Constant.Spawn_room],
		Equip : Structure.Item{},
		Health : Constant.Max_health_player,
		Group : []Structure.Player{},
		Quest : Structure.Quests{
			Quests: make(map[string]Structure.Quest),
		},
		Inventory : Structure.Items{
			Items: make(map[string]Structure.Item),
		},
		Username: username,
	}	
	conf.List_play[player_id] = player
}

func Remove_player(conf *Structure.World, player_id string){
	delete(conf.List_play, player_id)
}

func LOOK(conf *Structure.World, player_id string) string {
	room := conf.List_play[player_id].C_room
	npcs := []string{}
	for _, sp := range room.Spawns{
		detail := fmt.Sprintf("In your room you see the presence of: %d %s\n", sp.Count, sp.NpcType)
		npcs = append(npcs, detail)
	}
	detail_npc := strings.Join(npcs, "\n")
	detail_room := fmt.Sprintf("The room is like: %s\n", room.Description)
	drop := []string{}
	for _, it := range room.Items{
		detail := fmt.Sprintf("There is %d %s at %f, %f\n", it.Count, it.Item.Name, it.Pos[0], it.Pos[1])
		drop = append(drop, detail)
	}
	detail_drop := strings.Join(drop, "")
	pl_in_room := []string{}
	for _, pl := range conf.List_play{
		if pl.C_room.Name == room.Name && pl.Username != conf.List_play[player_id].Username{
			pl_in_room = append(pl_in_room, pl.Username)
		}
	}
	detail_pl := fmt.Sprintf("There is other lost soul like you:\n%s\n", strings.Join(pl_in_room, "\n"))
	detail := []string{detail_room, detail_npc, detail_drop, detail_pl}
	return strings.Join(detail, "\n") + "\n"
}

func Walk(conf *Structure.World, player_id string, new_pos []float32) error {
	path := "map/" + conf.List_play[player_id].C_room.Name + ".txt"
	contenu, err := os.ReadFile(path)
	if err != nil{
		return err
	}
	carte := [][]rune{}
	for _, line := range strings.Split(string(contenu), "\n"){
		carte = append(carte, []rune(line))
	}
	row := int(math.Floor(float64(new_pos[1])))
	col := int(math.Floor(float64(new_pos[0])))
	if row < 0 || col < 0 || row >= len(carte) || col >= len(carte[row]) {
		return fmt.Errorf("The new position is out of bound")
	}
	if strings.ContainsRune(Constant.Blocked_char, carte[row][col]) {
		return fmt.Errorf("The new position is invalid")
	}
	conf.List_play[player_id].Pos[0] = new_pos[0]
	conf.List_play[player_id].Pos[1] = new_pos[1]
	return nil
}

func Move(conf *Structure.World, player_id string, dir string) string {
	if slices.Contains(Constant.Dir, dir) == false{
		return ""
	}
	exit := conf.List_play[player_id].C_room
	if slices.Contains(slices.Collect(maps.Keys(conf.Data_game.Rooms.Rooms)), exit.Exits[dir]) == false{
		return ""
	}
	pl := conf.List_play[player_id]
	pl.Pos = []float32{exit.PosExits[dir][0], exit.PosExits[dir][1]}
	pl.C_room = conf.Data_game.Rooms.Rooms[exit.Exits[dir]]
	conf.List_play[player_id] = pl
	return exit.Exits[dir]
}

func Drop(conf *Structure.World, player_id string, item_name string, n int) string {
	pl := conf.List_play[player_id]
	invItem, ok := pl.Inventory.Items[item_name]
	if !ok {
		return "The player not had the Item"
	}
	if n <= 0 || n > invItem.Count {
		return "Invalid item count"
	}
	pl.C_room.N_item += 1
	id_item := fmt.Sprintf("%s_%s_%d", item_name, pl.C_room.Name, pl.C_room.N_item)
	dropItem := invItem
	dropItem.Count = n
	drop := Structure.RoomDrop{
		Item:  dropItem,
		Count: n,
		Pos:   []float32{pl.Pos[0], pl.Pos[1]},
	}
	invItem.Count -= n
	if invItem.Count <= 0 {
		delete(pl.Inventory.Items, item_name)
	} else {
		pl.Inventory.Items[item_name] = invItem
	}
	pl.C_room.Items[id_item] = drop
	conf.List_play[player_id] = pl
	return "You droped a object"
}

func Take(conf *Structure.World, player_id string, item_id string) string {
	pl := conf.List_play[player_id]
	item, ok := pl.C_room.Items[item_id]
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
	delete(pl.C_room.Items, item_id)
	conf.List_play[player_id] = pl
	return "ft"
}

func Inventory(conf *Structure.World, player_id string) Structure.Items{
	return conf.List_play[player_id].Inventory
}

func Talk(conf *Structure.World, player_id string, target string) string {
	npc, ok := conf.Data_game.ListNpcs.Npcs[target]
	if !ok {
		return "This npc does not exist"
	}
	pl := conf.List_play[player_id]
	if !InRange(conf, pl, npc) {
		return "You are not in the right place for doing this action"
	}
	if npc.Role == "quest_giver" {
		quest, started := pl.Quest.Quests[npc.QuestID]
		if !started {
			return strings.Join(npc.Dialogue["quest_offer"], "\n")
		}else {
			i := 0
			for j, obj := range quest.Objectives{
				switch obj.Type{
					case "deliver_item":
						_, ok := pl.Inventory.Items[obj.ItemID]
						if !ok ||  pl.Inventory.Items[obj.ItemID].Count < obj.Count || obj.Done{
							break
						}
						if pl.Inventory.Items[obj.ItemID].Count == obj.Count {
							delete(pl.Inventory.Items, obj.ItemID)
						}else if pl.Inventory.Items[obj.ItemID].Count > obj.Count {
							it := pl.Inventory.Items[obj.ItemID]
							it.Count -= obj.Count
							pl.Inventory.Items[obj.ItemID] = it
						}
						obj.Done = true
				}
				if obj.Done {i++}
				quest.Objectives[j] = obj
			}
			if i == len(quest.Objectives) && !quest.Finished {
				quest.Finished = true
				if pl.C_room.Npcs.Npcs == nil {
					pl.C_room.Npcs.Npcs = make(map[string]Structure.Npc)
				}
				for _, npcID := range quest.Reward.SpawnNpc {
					if reward, ok := conf.Data_game.ListNpcs.Npcs[npcID]; ok {
						reward.Alive = true
						pl.C_room.Npcs.Npcs[npcID] = reward
					}
				}
				for _, itemID := range quest.Reward.GiveItems {
					if existing, ok := pl.Inventory.Items[itemID]; ok {
						existing.Count++
						pl.Inventory.Items[itemID] = existing
					} else if baseItem, ok := conf.Data_game.Items.Items[itemID]; ok {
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

func Use(conf *Structure.World, player_id string, item_id string) string {
	pl := conf.List_play[player_id]
	item, ok := conf.Data_game.Items.Items[item_id]
	if !ok {
		return "This item does not exist"
	}
	inv := pl.Inventory.Items
	invKey := ""
	b := false
	for k, it := range inv {
		if k == item_id || it.Name == item.Name {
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
				newItem := conf.Data_game.Items.Items[get]
				newItem.Count = 1
				pl.Inventory.Items[get] = newItem
			}
		}
	}
	conf.List_play[player_id] = pl
	return ""
}

func Equip(conf *Structure.World, player_id string, item_id string) string {
	pl := conf.List_play[player_id]
	item, ok := conf.Data_game.Items.Items[item_id]
	if !ok{
		return "The iten does not exist"
	}
	inv := pl.Inventory.Items
	b := false
	for k, it := range inv {
		if k == item_id || it.Name == item.Name {
			b = true
			break
		}
	}
	if !b {
		return "You dont have the item in your inventory"
	}
	item = inv[item_id]
	if !item.Equipable {
		return "The object is not equipable"
	}
	pl.Equip = item
	pl.Equip.Count = 1
	if item.Count == 1 {
		delete(pl.Inventory.Items, item_id)
	} else {
		item.Count--
		pl.Inventory.Items[item_id] = item
	}
	conf.List_play[player_id] = pl
	return "you equiped the item"
}

func Attack(conf *Structure.World, player_id string, target string) string {
	pl := conf.List_play[player_id]
	npc, ok := pl.C_room.Npcs.Npcs[target]
	if !ok {
		return "This npc does not exist"
	}
	if !InRange(conf, pl, npc) {
		return "You need to be close to do this action"
	}
	if !npc.Alive{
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
			delete(pl.C_room.Npcs.Npcs, target)
		}
		for _, drop := range npc.Drops{
			pl.C_room.Items[drop] = Structure.RoomDrop{
			Item: conf.Data_game.Items.Items[drop],
			Count: 1,
			Pos: []float32{pl.Pos[0], pl.Pos[1]},
			}
		}
		pl.C_room.Npcs.Npcs[target] = npc
		conf.List_play[player_id] = pl
		return "you killed the monster"
	} else {
		npc.Stats.Hp -= damage
		pl.Health -= npc.Stats.Attack
		if pl.Health <= 0 {
			pl.C_room.Npcs.Npcs[target] = npc
			pl.C_room = conf.Data_game.Rooms.Rooms[Constant.Spawn_room]
			pl.Pos = []float32{Constant.Spawn_pos[0], Constant.Spawn_pos[1]}
			pl.Health = Constant.Max_health_player
			conf.List_play[player_id] = pl
			return "You have been defeated by the monster"
		} else {
			pl.C_room.Npcs.Npcs[target] = npc
		}
	}
	conf.List_play[player_id] = pl
	return "you have attacked the monster"
}

func Status(conf *Structure.World, player_id string) string {
	return fmt.Sprintf("[ %d / %d ]", conf.List_play[player_id].Health, Constant.Max_health_player)
}

func Respawn(conf *Structure.World) {
	for _, room := range conf.Data_game.Rooms.Rooms {
		for id_npc, npc := range room.Npcs.Npcs {
			remaining := time.Until(npc.Dtime)
			if !npc.Alive && remaining <= 0 {
				npc.Alive = true
				npc.Stats.Hp = npc.Maxhp
				room.Npcs.Npcs[id_npc] = npc
			}
		}
	}
}

func Quests(conf *Structure.World, player_id string) string {
	pl, ok := conf.List_play[player_id]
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

func Quest(conf *Structure.World, player_id string, quest_id string) string {
	pl, ok := conf.List_play[player_id]
	if !ok {
		return "This player does not exist"
	}
	q, ok := pl.Quest.Quests[quest_id]
	if !ok {
		return "You do not have this quest"
	}

	done := []string{}
	remaining := []string{}
	for _, obj := range q.Objectives {
		label := obj.ItemID
		if it, exists := conf.Data_game.Items.Items[obj.ItemID]; exists && it.Name != "" {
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

	out := []string{fmt.Sprintf("%s (%s) - %s", q.Title, quest_id, status)}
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