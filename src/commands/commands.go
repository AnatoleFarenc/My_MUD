package commands


    import (
        "fmt"
        "log"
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

func ADD_PLAYER(conf *Structure.World, player_id string){
	player := Structure.Player{
		Pos : Constant.Spawn_pos,
		C_room : *conf.Data_Game.Rooms.Rooms[Constant.Spawn_room],
		Equip : Structure.Item{},
		Health : Constant.Max_health_player,
		Group : []Structure.Player{},
		Quest : false,
		Inventory : Structure.Items{},
	}	
	conf.List_play[player_id] = player
}