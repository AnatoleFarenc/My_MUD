package commands


    import (
        "fmt"
        "log"
        "mud/src/constant"
        "mud/src/parsing"
        "mud/src/structure"
		"strings"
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
	for _, pl := conf.List_play{
		if pl.Username == username{
			log.Fatalf("This username: %v already exist", username)
		}
	}
	player := Structure.Player{
		Pos : Constant.Spawn_pos,
		C_room : conf.Data_game.Rooms.Rooms[Constant.Spawn_room],
		Equip : Structure.Item{},
		Health : Constant.Max_health_player,
		Group : []Structure.Player{},
		Quest : false,
		Inventory : Structure.Items{},
	}	
	conf.List_play[player_id] = player
}

func REMOVE_PLAYER(conf *Structure.World, player_id string){
	conf.List_playplayer_id[player_id] = nil
	delete(conf.List_playplayer_id, player_id)
}

func LOOK(conf *Structure.World, player_id string){
	room := conf.List_play[player_id].C_room
	detail_room := fmt.Sprintf("The room is like: ", room.Description)
	detail_drop = []string
	for _, it := range room.RoomDrop{
		detail := fmt.Sprintf("There is %d %s at %f\n", it.Count, it.Item.Name, it.Pos)
		detail_drop = append(detail_drop, detail)
	}
	pl_in_room = []string
	for _, pl := range conf.List_play{
		if pl.C_room.Name == room.Name{
			pl_in_room = append(pl_in_room, pl.Username)
		}
	}
	detail_pl := fmt.Sprintf("There is other lost soul like you:\n%s\n", strings.Join(pl_in_room, "\n"))
	detail := [3]string{detail_room, detail_drop, detail_pl}
	return strings.Join(detail, "\n") + "\n"
}

