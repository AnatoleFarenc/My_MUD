package view

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"tap/src/world"

	rendu "github.com/AnatoleFarenc/3d-Term-View/rendu"
)

func TestMapFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "alley1.txt"), []byte("###\n"), 0o644)
	s := &Scene{mapsDir: dir}
	for _, c := range []struct {
		id string
		ok bool
	}{
		{"loc.alley1", true},
		{"loc.alley9", false}, // no such file
		{"alley1", false},     // not an id
		{"loc.", false},
		{"loc../../etc/passwd", false},
		{"loc.Village Bakery", false}, // the name of another server
		{"", false},
	} {
		got, ok := s.mapFile(c.id)
		if ok != c.ok {
			t.Errorf("mapFile(%q) ok = %v, want %v (%s)", c.id, ok, c.ok, got)
		}
	}
}

// free: everything is walkable except the walls of the test maps.
func free(m rendu.Map) func(x, y float64) bool {
	return func(x, y float64) bool {
		return inside(m, int(x), int(y)) && m[int(y)][int(x)] != '#'
	}
}

func TestArrival(t *testing.T) {
	m := rendu.Map{
		"#####",
		"#...#",
		"#...3", // east door
		"##5##", // south door
	}
	for _, c := range []struct {
		entry string
		want  world.Position
		angle float64
	}{
		{"south", world.Position{X: 2.5, Y: 2.5}, -math.Pi / 2}, // one cell above the door, looking north
		{"east", world.Position{X: 3.5, Y: 2.5}, math.Pi},       // one cell left of the door, looking west
		{"north", world.Position{X: 1.5, Y: 1.5}, 0},            // no such door: first free cell
		{"", world.Position{X: 1.5, Y: 1.5}, 0},
	} {
		pos, angle := arrival(m, c.entry, free(m))
		if pos != c.want || math.Abs(angle-c.angle) > 1e-9 {
			t.Errorf("arrival(%q) = %v, %v; want %v, %v", c.entry, pos, angle, c.want, c.angle)
		}
	}
}

func TestEnterRoomChangesTheMap(t *testing.T) {
	s, err := NewScene(testConfig)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("#####\n#...#\n#...#\n##5##\n"), 0o644)
	s.mapsDir = dir
	col := s.Collider()
	st := world.NewState(col)
	st.Apply(world.DoorSpawned{ID: "door_old", Exit: "east", X: 9.5, Y: 9.5}) // a door of the previous map

	if !col.Walkable(10.5, 1.5) { // free in the donjon, outside the new map
		t.Skip("the donjon changed: pick another cell")
	}
	if evs := s.EnterRoom("loc.nowhere", "south"); evs != nil {
		t.Fatalf("a room without map must change nothing, got %v", evs)
	}
	evs := s.EnterRoom("loc.b", "south")
	if again := s.EnterRoom("loc.b", ""); again != nil {
		t.Errorf("entering the room we are in must do nothing, got %v", again)
	}
	for _, ev := range evs {
		st.Apply(ev)
	}
	if st.Self.X != 2.5 || st.Self.Y != 2.5 {
		t.Errorf("player at %v, want in front of the south door (2.5, 2.5)", st.Self)
	}
	if _, stale := st.Doors["door_old"]; stale {
		t.Error("the doors of the old map must be forgotten")
	}
	if d, ok := st.Doors["door_south"]; !ok || d.Pos.Y != 3.5 {
		t.Errorf("the doors of the new map must be created: %+v", st.Doors)
	}
	if col.Walkable(10.5, 1.5) {
		t.Error("the collider still reads the old map")
	}
}

// writeLook writes config_<name>.json in dir: the default config with another
// wall texture, and without "map" and "camera" (the code gives both).
func writeLook(t *testing.T, dir, name string) {
	t.Helper()
	data, err := os.ReadFile(testConfig)
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	base := filepath.Dir(testConfig)
	abs := func(p string) string { a, _ := filepath.Abs(filepath.Join(base, p)); return a }
	c["floor"] = abs(c["floor"].(string))
	c["ceiling"] = abs(c["ceiling"].(string))
	tiles := c["tiles"].(map[string]any)
	for char, def := range tiles {
		d := def.(map[string]any)
		if _, ok := d["wall"].(string); ok {
			d["wall"] = abs("../sprites/textures/plafond.png") // another picture than mur.png
		}
		tiles[char] = d
	}
	delete(c, "map")
	delete(c, "camera")
	out, _ := json.Marshal(c)
	if err := os.WriteFile(filepath.Join(dir, "config_"+name+".json"), out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEachRoomCanHaveItsOwnLook(t *testing.T) {
	s, err := NewScene(testConfig)
	if err != nil {
		t.Fatal(err)
	}
	maps, confs := t.TempDir(), t.TempDir()
	m := "#####\n#...#\n#...#\n##5##\n"
	for _, n := range []string{"red", "plain", "broken"} {
		os.WriteFile(filepath.Join(maps, n+".txt"), []byte(m), 0o644)
	}
	writeLook(t, confs, "red")
	os.WriteFile(filepath.Join(confs, "config_broken.json"), []byte("{oops"), 0o644)
	s.mapsDir, s.confDir = maps, confs
	s.managed["item:old"] = true // a sprite placed in the look we leave

	s.EnterRoom("loc.red", "south")
	if s.cfg == s.base {
		t.Fatal("loc.red has a config file of its own, the scene must use it")
	}
	if len(s.managed) != 0 {
		t.Errorf("the sprites of the old look must be forgotten: %v", s.managed)
	}
	red := s.cfg

	s.EnterRoom("loc.plain", "south")
	if s.cfg != s.base {
		t.Error("a room without config file uses the default look")
	}
	s.EnterRoom("loc.broken", "south")
	if s.cfg != s.base || s.room != "loc.broken" {
		t.Error("a config file that cannot be read must be ignored, the room still loads")
	}
	s.EnterRoom("loc.red", "south")
	if s.cfg != red {
		t.Error("a look is loaded once and then kept")
	}
}
