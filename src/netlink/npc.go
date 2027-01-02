package netlink

import (
	"encoding/json"
	"fmt"
	"strings"

	"tap/src/world"
)

type combartReply struct {
	AttackerHP  *int   `json:"attacker_hp"`
	TargetHP    *int   `json:"target_hp"`
	Damage      *int   `json:"damage"`
	Status      string `json:"status"`
	RespawnRoom string `json:"respawn_room"`
}

type questReply struct {
	ID          string `json:"quest_id"`
	Description string `json:"description"`
	Reward      string `json:"reward"`
	Status      string `json:"status"`
	Progress    string `json:"progress"`
}

func translateCombat(data string) ([]world.Event, bool) {
	var r combartReply
	if err := json.Unmarshal([]byte(data), &r); err != nil {
		return nil, false
	}
	var parts []string
	if r.Damage != nil {
		parts = append(parts, fmt.Sprintf("damage %d", *r.Damage))
	}
	if r.AttackerHP != nil {
		parts = append(parts, fmt.Sprintf("you %d hp", *r.AttackerHP))
	}
	if r.TargetHP != nil {
		parts = append(parts, fmt.Sprintf("target %d hp", *r.TargetHP))
	}
	if r.Status != "" {
		parts = append(parts, r.Status)
	}
	if len(parts) == 0 {
		return nil, false
	}
	evs := notice("ATTACK: " + strings.Join(parts, ", "))
	if r.AttackerHP != nil {
		evs = append(evs, world.HPChanged{HP: *r.AttackerHP, Condition: r.Status})
	}
	if r.RespawnRoom != "" {
		evs = append(evs, world.RoomChanged{ID: r.RespawnRoom})
	}
	return evs, true
}

func (q questReply) text() string {
	line := q.ID
	if q.Status != "" {
		line += " [" + q.Status + "]"
	}
	if q.Progress != "" {
		line += " " + q.Progress
	}
	if q.Description != "" {
		line += ": " + q.Description
	}
	if q.Reward != "" {
		line += " (reward: " + q.Reward + ")"
	}
	return strings.TrimSpace(line)
}

func translateQuest(data string) ([]world.Event, bool) {
	var q questReply
	if err := json.Unmarshal([]byte(data), &q); err != nil || q.text() == "" {
		return nil, false
	}
	return notice("QUEST " + q.text()), true
}

func translateQuests(data string) ([]world.Event, bool) {
	var qs []questReply
	if err := json.Unmarshal([]byte(data), &qs); err != nil {
		return nil, false
	}
	if len(qs) == 0 {
		return notice("QUESTS: none"), true
	}
	var evs []world.Event
	for _, q := range qs {
		evs = append(evs, notice("QUESTS "+q.text())...)
	}
	return evs, true
}
