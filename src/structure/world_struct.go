package Structure


type Player struct{
    Pos []float32
    C_room *Room
    Equip Item
    Health int
    Damage int
    Group []Player
    Quest Quests
    Inventory Items
    Username string
}

type World struct{
    Data_game DataGame
    // varaible qui contient un dictionnaire qui avec la clee (player_id) donne la classe joueur qui a ete cree pour lui
    List_play map[string]Player
}
