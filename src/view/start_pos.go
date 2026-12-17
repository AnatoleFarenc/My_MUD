package view

import (
	"math"

	"tap/src/world"
)

func (s *Scene) Start() world.SelfMoved {
    cam := s.cfg.Camera.CamPos()
    return world.SelfMoved{X: cam.X, Y: cam.Y, Facing: facingFromAngle(cam.Angle)}
}

func facingFromAngle(rad float64) world.Dir {
    a := math.Mod(rad, 2*math.Pi)
    if a < 0 {
        a += 2 * math.Pi
    }
    switch int(math.Round(a/(math.Pi/2))) % 4 {
    case 0:
        return world.East
    case 1:
        return world.South
    case 2:
        return world.West
    default:
        return world.North
    }
}