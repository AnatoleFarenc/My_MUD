package view

import (
	"strings"
	"fmt"
	"math"

	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
)

const (
	playerSprite = "../sprites/player/player.png"
	playerHeight = 0.45
	playerRadius = 0.3
	probeName    = "probe"
)

type Scene struct {
	cfg    *rendu.Config
	m rendu.Map
	cam rendu.CamPos
	frame string
	cols, rows  int
	synced bool
	seen uint64
	managed map[string]bool
}


func NewScene(pathConf string) (*Scene, error) {
	cfg, err := rendu.LoadConfig(pathConf)
	if err != nil {
		return nil, fmt.Errorf("error invalid path conf: %w\n", err)
	}

	m, err := cfg.LoadMap(cfg.Map)
	if err != nil {
		return nil, fmt.Errorf("error invalid map : %w\n", err)
	}

	if err := cfg.AddEntity(probeName, playerEntity(world.Position{})); err != nil {
		return nil, fmt.Errorf("player sprite: %w", err)
	}
	delete(cfg.Entities, probeName)
	return &Scene{cfg: cfg, m: m, cam: cfg.Camera.CamPos(), managed: map[string]bool{}}, nil
}

func playerEntity(p world.Position) rendu.Entity {
	return rendu.Entity{Sprite: playerSprite, X: p.X, Y: p.Y, Height: playerHeight, Radius: playerRadius}
}

func (s *Scene)	Frame (cols, rows int, state *world.State) string {
	if cols <= 0 || rows <= 0 {
        return ""
    }
	stale := !s.synced || state.Version != s.seen
	if stale {
		s.sync(state)
		s.synced, s.seen = true, state.Version
	}
	if stale || cols != s.cols || rows != s.rows {
        s.frame = strings.TrimSuffix(s.cfg.Render(s.m, s.cam, cols, rows), "\n")
        s.cols, s.rows = cols, rows
    }
    return s.frame
}

func (s *Scene) sync(state *world.State) {
	s.cam = rendu.CamPos{X: state.Self.X, Y: state.Self.Y, Angle: angleOf(state.Facing)}
 
	for id, p := range state.Others {
		if s.managed[id] {
			e := s.cfg.Entities[id]
			e.X, e.Y = p.X, p.Y
			continue
		}
		if _, taken := s.cfg.Entities[id]; taken {
			continue
		}
		if err := s.cfg.AddEntity(id, playerEntity(p)); err == nil {
			s.managed[id] = true
		}
	}
 
	for id := range s.managed {
		if _, here := state.Others[id]; !here {
			delete(s.cfg.Entities, id)
			delete(s.managed, id)
		}
	}
}

func angleOf(d world.Dir) float64 {
	switch d {
	case world.East:
		return 0
	case world.West:
		return math.Pi
	case world.North:
		return -math.Pi / 2
	default: // south
		return math.Pi / 2
	}
}