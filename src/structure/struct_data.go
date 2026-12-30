package structure

import (
	"time"
)

type DataGame struct {
	Items    Items
	ListNpcs ListNpcs
	Quests   Quests
	Rooms    Rooms
}

type Items struct {
	Items map[string]Item `yaml:"items"`
}

type Item struct {
	Name        string           `yaml:"name"`
	Equipable   bool             `yaml:"equipable"`
	Description string           `yaml:"description"`
	Obtainable  bool             `yaml:"obtainable"`
	Target      string           `yaml:"target,omitempty"`
	Effect      []map[string]int `yaml:"effect,omitempty"`
	Get         string           `yaml:"get,omitempty"`
	Count       int
}

type ListNpcs struct {
	Npcs map[string]Npc `yaml:"npcs"`
}

type Npc struct {
	Name        string               `yaml:"name"`
	Natural     bool                 `yaml:"natural"`
	Hostile     bool                 `yaml:"hostile"`
	Maxhp       int                  `yaml:"maxhp"`
	Loc         []string             `yaml:"loc"`
	Pos         [][]float32          `yaml:"pos"`
	Role        string               `yaml:"role"`
	Description string               `yaml:"description"`
	QuestID     string               `yaml:"quest_id"`
	Stats       Stats                `yaml:"stats"`
	Dialogue    map[string][]string  `yaml:"dialogue"`
	Drops       []string             `yaml:"drops"`
	Selling     []map[string]Selling `yaml:"selling"`
	Alive       bool
	Rtime       int
	Dtime       time.Time
}

type Selling struct {
	Price map[string]int `yaml:"price"`
}

type Stats struct {
	Hp      int  `yaml:"hp"`
	Hostile bool `yaml:"hostile"`
	Attack  int  `yaml:"attack"`
}

type Quests struct {
	Quests map[string]Quest `yaml:"quests"`
}

type Quest struct {
	Title       string      `yaml:"title"`
	Giver       string      `yaml:"giver"`
	Description string      `yaml:"description"`
	Objectives  []Objective `yaml:"objectives"`
	Reward      Reward      `yaml:"reward"`
	Finished    bool
}

type Objective struct {
	Type   string `yaml:"type"`
	ItemID string `yaml:"item_id"`
	Count  int    `yaml:"count"`
	Done   bool   `yaml:"done"`
}

type Reward struct {
	SpawnNpc  []string `yaml:"spawn_npc"`
	GiveItems []string `yaml:"give_items,omitempty"`
	Message   string   `yaml:"message"`
}

type Rooms struct {
	Rooms map[string]*Room `yaml:"rooms"`
}

type Room struct {
	Name        string               `yaml:"name"`
	Description string               `yaml:"description"`
	SafeZone    bool                 `yaml:"safe_zone"`
	PlayerIn    []Player             `yaml:"player_in"`
	Exits       map[string]string    `yaml:"exits"`
	PosExits    map[string][]float32 `yaml:"pos_exits"`
	Spawns      []Spawn              `yaml:"spawns"`
	Items       map[string]RoomDrop  `yaml:"-"`
	NItem       int
	Npcs        ListNpcs
}

type Spawn struct {
	NpcType string `yaml:"npc_type"`
	Count   int    `yaml:"count"`
}

type RoomDrop struct {
	Item  Item
	Count int
	Pos   []float32
}
