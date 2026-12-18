package main

type Player struct{
    Pos []int
    C_room Rooms
    Equip Item
    Health int
    Group []Player
    Quest bool
    Inventory Items
}

type World struct{
    Data_game Data_Game
    // varaible qui contient un dictionnaire qui avec la clee (player_id) donne la classe joueur qui a ete cree pour lui
    List_play map[string]Player
}