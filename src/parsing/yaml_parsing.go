package Parsing

import (
	"fmt"
	"log"
	Constant "mud/src/constant"
	"mud/src/structure"
	"os"

	"gopkg.in/yaml.v3"
)

func GetMonster(rooms Structure.Rooms, npcs Structure.ListNpcs) Structure.Rooms {
	for k, room := range rooms.Rooms {
		room.Npcs.Npcs = make(map[string]Structure.Npc)
		for n, npc := range npcs.Npcs {
			for _, l := range npc.Loc{
				if l == k && npc.Natural{
					npc.Alive = true
					npc.Rtime = Constant.RespawnTime
					room.Npcs.Npcs[n] = npc
					break
				}
			}
		}
	}
	return rooms
}

func GetContent(paths []string, conf *Structure.DataGame) {
	var raws [][]byte
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		raws = append(raws, data)
	}
	item := Structure.Items{}
	npc := Structure.ListNpcs{}
	quests := Structure.Quests{}
	rooms := Structure.Rooms{}
	errs := []error{
		yaml.Unmarshal(raws[0], &item),
		yaml.Unmarshal(raws[1], &npc),
		yaml.Unmarshal(raws[2], &quests),
		yaml.Unmarshal(raws[3], &rooms),
	}
	for _, err := range errs {
		if err != nil {
			log.Fatal(err)
		}
	}
	rooms = GetMonster(rooms, npc)
	conf.Items = item
	conf.ListNpcs = npc
	conf.Quests = quests
	conf.Rooms = rooms
}

func Validate(data *Structure.DataGame) error {
	if len(data.Rooms.Rooms) == 0 {
		return fmt.Errorf("world has no rooms")
	}

	hasSafeZone := false
	for roomID, room := range data.Rooms.Rooms {
		if room.SafeZone {
			hasSafeZone = true
		}
		for dir, targetID := range room.Exits {
			if _, ok := data.Rooms.Rooms[targetID]; !ok {
				return fmt.Errorf("room %q: exit %q points to unknown room %q", roomID, dir, targetID)
			}
		}
		for _, spawn := range room.Spawns {
			if _, ok := data.ListNpcs.Npcs[spawn.NpcType]; !ok {
				return fmt.Errorf("room %q: spawn references unknown npc %q", roomID, spawn.NpcType)
			}
			if spawn.Count <= 0 {
				return fmt.Errorf("room %q: spawn %q has invalid count %d", roomID, spawn.NpcType, spawn.Count)
			}
		}
	}
	if !hasSafeZone {
		return fmt.Errorf("world has no safe_zone room for respawn")
	}

	for npcID, npc := range data.ListNpcs.Npcs {
		if npc.QuestID != "" {
			if _, ok := data.Quests.Quests[npc.QuestID]; !ok {
				return fmt.Errorf("npc %q: references unknown quest %q", npcID, npc.QuestID)
			}
		}
		for _, itemID := range npc.Drops {
			if _, ok := data.Items.Items[itemID]; !ok {
				return fmt.Errorf("npc %q: drop references unknown item %q", npcID, itemID)
			}
		}
		for _, offer := range npc.Selling {
			for soldItemID, selling := range offer {
				if _, ok := data.Items.Items[soldItemID]; !ok {
					return fmt.Errorf("npc %q: selling unknown item %q", npcID, soldItemID)
				}
				for priceItemID, qty := range selling.Price {
					if _, ok := data.Items.Items[priceItemID]; !ok {
						return fmt.Errorf("npc %q: price for %q references unknown item %q", npcID, soldItemID, priceItemID)
					}
					if qty <= 0 {
						return fmt.Errorf("npc %q: price for %q has invalid quantity %d", npcID, soldItemID, qty)
					}
				}
			}
		}
	}

	for questID, quest := range data.Quests.Quests {
		if _, ok := data.ListNpcs.Npcs[quest.Giver]; !ok {
			return fmt.Errorf("quest %q: giver references unknown npc %q", questID, quest.Giver)
		}
		for _, obj := range quest.Objectives {
			if obj.ItemID != "" {
				if _, ok := data.Items.Items[obj.ItemID]; !ok {
					return fmt.Errorf("quest %q: objective references unknown item %q", questID, obj.ItemID)
				}
			}
			if obj.Count <= 0 {
				return fmt.Errorf("quest %q: objective for %q has invalid count %d", questID, obj.ItemID, obj.Count)
			}
		}
		if len(quest.Reward.SpawnNpc) > 0 {
			npcID := quest.Reward.SpawnNpc["npc_id"]
			if _, ok := data.ListNpcs.Npcs[npcID]; !ok {
				return fmt.Errorf("quest %q: reward spawn_npc references unknown npc %q", questID, npcID)
			}
			locID := quest.Reward.SpawnNpc["location"]
			if _, ok := data.Rooms.Rooms[locID]; !ok {
				return fmt.Errorf("quest %q: reward spawn_npc references unknown room %q", questID, locID)
			}
		}
		for _, itemID := range quest.Reward.GiveItems {
			if _, ok := data.Items.Items[itemID]; !ok {
				return fmt.Errorf("quest %q: reward give_items references unknown item %q", questID, itemID)
			}
		}
	}

	return nil
}
