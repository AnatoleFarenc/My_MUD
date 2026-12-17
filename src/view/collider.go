package view

import (
	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
)

type collider struct {
	cfg *rendu.Config
	m rendu.Map
}

func (s *Scene) Collider() world.Collider {
	return collider{cfg: s.cfg, m: s.m}
}

const bodyRadius = 0.25

func (c collider) Walkable(x, y float64) bool {
	for _, dx := range [...]float64{-bodyRadius, bodyRadius} {
        for _, dy := range [...]float64{-bodyRadius, bodyRadius} {
            if !c.cfg.Walkable(c.m, x+dx, y+dy) {
                return false
            }
        }
    }
    return !c.cfg.Entities.Blocks(x, y)
}
