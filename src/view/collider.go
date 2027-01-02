package view

import "tap/src/world"

type collider struct{ s *Scene }

func (s *Scene) Collider() world.Collider { return collider{s: s} }

const bodyRadius = 0.25

func (c collider) Walkable(x, y float64) bool {
	for _, dx := range [...]float64{-bodyRadius, bodyRadius} {
		for _, dy := range [...]float64{-bodyRadius, bodyRadius} {
			if !c.s.cfg.Walkable(c.s.m, x+dx, y+dy) {
				return false
			}
		}
	}
	return !c.s.cfg.Entities.Blocks(x, y)
}
