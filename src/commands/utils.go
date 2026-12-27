package commands

    import (
		"math"
        "mud/src/structure"
    )

func InRange(conf *Structure.World, pl Structure.Player, npc Structure.Npc) bool {
	inRoom := false
	for _, locID := range npc.Loc {
		if conf.Data_game.Rooms.Rooms[locID] == pl.C_room {
			inRoom = true
			break
		}
	}
	if !inRoom {
		return false
	}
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
		return false
	}
	return true
}