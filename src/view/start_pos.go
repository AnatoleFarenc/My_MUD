package view

import "tap/src/world"

func (s *Scene) Start() []world.Event {
	cam := s.cfg.Camera.CamPos()
	evs := []world.Event{
		world.SelfMoved{X: cam.X, Y: cam.Y},
		world.SelfTurned{Angle: cam.Angle},
	}
	return append(evs, doorEvents(s.m)...)
}
