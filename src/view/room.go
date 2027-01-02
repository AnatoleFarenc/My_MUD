package view

import (
	"math"
	"os"
	"path/filepath"
	"strings"

	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
)

var doorDigit = func() map[string]byte {
	m := map[string]byte{}
	for digit, exit := range doorDirs {
		m[exit] = digit
	}
	return m
}()

func (s *Scene) mapFile(roomID string) (string, bool) {
	_, name, found := strings.Cut(roomID, ".")
	if !found || name == "" {
		return "", false
	}
	for _, r := range name {
		ok := r == '_' || r == '-' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if !ok {
			return "", false
		}
	}
	file := filepath.Join(s.mapsDir, name+".txt")
	if _, err := os.Stat(file); err != nil {
		return "", false
	}
	return file, true
}

func (s *Scene) EnterRoom(roomID, entry string) []world.Event {
	if roomID == s.room {
		return nil
	}
	s.room = roomID
	file, ok := s.mapFile(roomID)
	if !ok {
		return nil
	}
	name := strings.TrimSuffix(filepath.Base(file), ".txt")
	cfg := s.lookOf(name)
	m, err := cfg.LoadMap(file)
	if err != nil && cfg != s.base {
		cfg = s.base
		m, err = cfg.LoadMap(file)
	}
	if err != nil {
		return nil
	}
	s.useConfig(cfg)
	s.m = m
	s.synced = false

	pos, angle := arrival(m, entry, func(x, y float64) bool { return cfg.Walkable(m, x, y) })
	evs := []world.Event{
		world.DoorsCleared{},
		world.SelfMoved{X: pos.X, Y: pos.Y},
		world.SelfTurned{Angle: angle},
	}
	return append(evs, doorEvents(m)...)
}

func arrival(m rendu.Map, entry string, walkable func(x, y float64) bool) (world.Position, float64) {
	if digit, ok := doorDigit[entry]; ok {
		for y, line := range m {
			for x := range len(line) {
				if line[x] != digit {
					continue
				}
				for _, d := range [...][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
					nx, ny := x+d[0], y+d[1]
					if inside(m, nx, ny) && !isDoor(m[ny][nx]) && walkable(float64(nx)+0.5, float64(ny)+0.5) {
						return world.Position{X: float64(nx) + 0.5, Y: float64(ny) + 0.5},
							math.Atan2(float64(d[1]), float64(d[0]))
					}
				}
			}
		}
	}
	for y, line := range m {
		for x := range len(line) {
			if !isDoor(line[x]) && walkable(float64(x)+0.5, float64(y)+0.5) {
				return world.Position{X: float64(x) + 0.5, Y: float64(y) + 0.5}, 0
			}
		}
	}
	return world.Position{X: 1.5, Y: 1.5}, 0
}

func inside(m rendu.Map, x, y int) bool {
	return y >= 0 && y < len(m) && x >= 0 && x < len(m[y])
}

func isDoor(c byte) bool {
	_, ok := doorDirs[c]
	return ok
}

func (s *Scene) lookOf(name string) *rendu.Config {
	if cfg, ok := s.looks[name]; ok {
		return cfg
	}
	cfg := s.base
	file := filepath.Join(s.confDir, "config_"+name+".json")
	if _, err := os.Stat(file); err == nil {
		if own, err := rendu.LoadConfig(file); err == nil {
			cfg = own
		}
	}
	s.looks[name] = cfg
	return cfg
}

func (s *Scene) useConfig(cfg *rendu.Config) {
	if cfg == s.cfg {
		return
	}
	for name := range s.managed {
		delete(s.cfg.Entities, name)
	}
	clear(s.managed)
	s.cfg = cfg
}
