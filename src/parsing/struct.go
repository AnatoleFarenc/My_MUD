package parsing

type Items struct{
    Items map[string]Item
}

type Item struct{
    Name string
    Description string
    Obtainable bool
    Heal int
    Damage int
    Target string
}

type List_Npcs struct{
	Npcs map[string]Npc
}

type Npc struct{
    Name string
    Role string
    Description string
    Quest_id string
    Stats Stats
    Dialogue map[string][]string
	Drops []string
	Selling []map[string]Selling
}

type Selling struct{
    Price map[string]int
}

type Stats struct{
	Hp int
	Hostile bool
	Attack int
}

type Quests struct{
    Quests map[string] Quest
}

type Quest struct{
    Title string
    Giver string
    Description string
    Objectives []Objectives
    Reward Reward
}

type Objectives struct{
    Type string
    Item_id string
    Count int
}

type Reward struct{
    Spawn_npc map[string] string
    Message string
}

type World struct{
    World map[string]Room
}

type Room struct{
    Name string
    Description string
    Safe_zone bool
    Exits map[string]string
    Spawns []Spawns
    Items []Room_drop
}

type Spawns struct{
    Npc_type string
    Count int
}

type Room_drop struct{
    Item_id string
    Count int
}