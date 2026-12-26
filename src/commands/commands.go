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
	inventory := conf.List_play[player_id].Inventory.Items
	room := conf.List_play[player_id].C_room
	if slices.Contains(slices.Collect(maps.Keys(inventory)), item_name) == false{
		return "The player not had the Item"
	}
	pl := conf.List_play[player_id]
	pl.C_room.N_item += 1
	conf.List_play[player_id] = pl
	id_item := fmt.Sprintf("%s_%s_%d", item_name, room.Name, room.N_item)
	drop := Structure.RoomDrop{
		Item : inventory[item_name],
		Count : n,
		Pos : []float32{conf.List_play[player_id].Pos[0], conf.List_play[player_id].Pos[1]},
	}
	delete(conf.List_play[player_id].Inventory.Items, item_name)
	conf.List_play[player_id].C_room.Items[id_item] = drop
	return "You droped a object"
}

func Take(conf *Structure.World, player_id string, item_id string) string {
	pl := conf.List_play[player_id]
	item, ok := pl.C_room.Items[item_id]
	if !ok { return "no object in the room" }
	dx := pl.Pos[0] - item.Pos[0]
	dy := pl.Pos[1] - item.Pos[1]
	if  math.Abs(float64(dx)) > 1 ||  math.Abs(float64(dy)) > 1{
		return "The player is too far away to pickup the item"
	}
	pl.Inventory.Items[item.Item.Name] = item.Item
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
	inRange := false
	for _, pos := range npc.Pos {
		dx := math.Floor(float64(pl.Pos[0])) - math.Floor(float64(pos[0]))
		dy := math.Floor(float64(pl.Pos[1])) - math.Floor(float64(pos[1]))
		if math.Abs(dx) <= 1 && math.Abs(dy) <= 1 {
			inRange = true
			break
		}
	}
	if !inRange {
		return "The npc is too far away to talk"
	}
	if npc.Role == "quest_giver" {
		quest, started := pl.Quest.Quests[npc.QuestID]
		if !started {
			return strings.Join(npc.Dialogue["quest_offer"], "\n")
		}
		allDone := quest.Finished
		if !allDone && len(quest.Objectives) > 0 {
			allDone = true
			for _, obj := range quest.Objectives {
				if !obj.Done {
					allDone = false
					break
				}
			}
		}
		if allDone {
			return strings.Join(npc.Dialogue["quest_complete"], "\n")
		}
		return strings.Join(npc.Dialogue["quest_in_progress"], "\n")
	}
	return strings.Join(npc.Dialogue["default"], "\n")
}