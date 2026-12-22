package sim

import (
	"math"
	"testing"
	"time"

	"tap/src/world"
)

func TestTakeRemovesItem(t *testing.T) {
	cfg := Default()
	cfg.Respawn = time.Hour
	s := New(cfg)
	defer s.Close()

	s.Send(world.Request{Name: "TAKE", Args: []string{cfg.ItemID}})

	timeout := time.After(time.Second)
	for {
		select {
		case ev := <-s.Events():
			if g, ok := ev.(world.ItemGone); ok && g.ID == cfg.ItemID {
				return
			}
		case <-timeout:
			t.Fatal("no ItemGone after TAKE")
		}
	}
}

func TestPatrolSteps(t *testing.T) {
	path := patrol([]world.Position{{X: 4.5, Y: 5.5}, {X: 4.5, Y: 6.5}})
	if path[0] != (world.Position{X: 4.5, Y: 5.5}) {
		t.Fatalf("start = %+v", path[0])
	}
	for i := 1; i < len(path); i++ {
		dx, dy := path[i].X-path[i-1].X, path[i].Y-path[i-1].Y
		if math.Hypot(dx, dy) > botStep+1e-9 {
			t.Fatalf("jump of %v between %d and %d", math.Hypot(dx, dy), i-1, i)
		}
	}
	// the loop wraps back to the start without a jump
	last, first := path[len(path)-1], path[0]
	if math.Hypot(first.X-last.X, first.Y-last.Y) > botStep+1e-9 {
		t.Fatal("the loop does not close smoothly")
	}
}

func waitFor(t *testing.T, s *Server, match func(world.Event) bool, what string) {
	t.Helper()
	timeout := time.After(time.Second)
	for {
		select {
		case ev := <-s.Events():
			if match(ev) {
				return
			}
		case <-timeout:
			t.Fatal(what)
		}
	}
}

func TestDoorAnnounced(t *testing.T) {
	cfg := Default()
	s := New(cfg)
	defer s.Close()
	waitFor(t, s, func(ev world.Event) bool {
		d, ok := ev.(world.DoorSpawned)
		return ok && d.ID == cfg.DoorID && d.Exit == cfg.DoorExit
	}, "no DoorSpawned at start")
}

func TestMoveThroughDoor(t *testing.T) {
	cfg := Default()
	s := New(cfg)
	defer s.Close()
	s.Send(world.Request{Name: "MOVE", Args: []string{cfg.DoorExit}})
	waitFor(t, s, func(ev world.Event) bool {
		_, ok := ev.(world.Notice)
		return ok
	}, "no Notice after MOVE")
}
