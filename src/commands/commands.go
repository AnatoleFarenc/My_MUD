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


func LOAD_WORLD(conf *Structure.World){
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
	conf.Data_game = data
}

func ADD_PLAYER(conf *Structure.World, player_id string, username string){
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
		Quest : false, // une seul quete donc false si pas commencer
		Inventory : Structure.Items{},
		Username: username,
	}	
	conf.List_play[player_id] = player
}

func REMOVE_PLAYER(conf *Structure.World, player_id string){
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

func WALK(conf *Structure.World, player_id string, new_pos []float32) error {
	path := "map/" + conf.List_play[player_id].C_room.Name + ".txt"
	contenu, err := os.ReadFile(path)
	if err != nil{
		return err
	}
	carte := [][]rune{}
	for _, line := range strings.Split(string(contenu), "\n"){
		carte = append(carte, []rune(line))
	}
	row := int(math.Floor(float64(new_pos[0])))
	col := int(math.Floor(float64(new_pos[1])))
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

func MOVE(conf *Structure.World, player_id string, dir string) string {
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