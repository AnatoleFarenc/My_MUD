package view

import (
	"fmt"
	"path/filepath"
	"strings"

	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
)

const (
	playerSprite = "../sprites/player/player.png"
	playerHeight = 0.45
	playerRadius = 0
	probeName    = "probe"
)

const (
	itemHeight = 0.3
	itemRadius = 0
)

const (
	npcHeight = 0.6
	npcRadius = 0
)

const (
	doorSprite = "../sprites/entities/door.png"
	doorHeight = 1.0
	doorRadius = 0.3
)

type Scene struct {
	cfg        *rendu.Config
	m          rendu.Map
	cam        rendu.CamPos
	frame      string
	cols, rows int
	synced     bool
	seen       uint64
	managed    map[string]bool
	sprites    spriteTable
	mapsDir    string
	room       string
	base       *rendu.Config
	confDir    string
	looks      map[string]*rendu.Config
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

	sprites, err := loadSprites(filepath.Join(filepath.Dir(pathConf), spritesFile))
	if err != nil {
		return nil, fmt.Errorf("sprites table: %w", err)
	}
	return &Scene{cfg: cfg, m: m, cam: cfg.Camera.CamPos(), managed: map[string]bool{},
		sprites: sprites, mapsDir: filepath.Dir(cfg.Map), base: cfg,
		confDir: filepath.Dir(pathConf), looks: map[string]*rendu.Config{}}, nil
}

func playerEntity(p world.Position) rendu.Entity {
	return rendu.Entity{Sprite: playerSprite, X: p.X, Y: p.Y, Height: playerHeight, Radius: playerRadius}
}

func (s *Scene) Frame(cols, rows int, state *world.State) string {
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
	s.cam = rendu.CamPos{X: state.Self.X, Y: state.Self.Y, Angle: state.Angle}

	want := map[string]bool{}
	for id, p := range state.Others {
		want[id] = true
		s.place(id, playerSprite, playerHeight, playerRadius, p.X, p.Y)
	}
	for id, it := range state.Items {
		name := "item:" + id
		want[name] = true
		s.place(name, s.sprites.itemSprite(id, it.Kind), itemHeight, itemRadius, it.Pos.X, it.Pos.Y)
	}
	for id, n := range state.NPCs {
		name := "npc:" + id
		want[name] = true
		s.place(name, s.sprites.npcSprite(id, n.Kind), npcHeight, npcRadius, n.Pos.X, n.Pos.Y)
	}
	for id, d := range state.Doors {
		name := "door:" + id
		want[name] = true
		s.place(name, doorSprite, doorHeight, doorRadius, d.Pos.X, d.Pos.Y)
	}
	for name := range s.managed {
		if !want[name] {
			delete(s.cfg.Entities, name)
			delete(s.managed, name)
		}
	}
}

func (s *Scene) place(name, sprite string, h, r, x, y float64) {
	if s.managed[name] {
		e := s.cfg.Entities[name]
		e.X, e.Y = x, y
		return
	}
	if _, exists := s.cfg.Entities[name]; exists {
		return
	}
	if err := s.cfg.AddEntity(name, rendu.Entity{
		Sprite: sprite, X: x, Y: y, Height: h, Radius: r,
	}); err != nil {
		return
	}
	s.managed[name] = true
}
