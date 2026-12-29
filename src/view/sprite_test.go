package view

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPickOrder(t *testing.T) {
	tab := spriteTable{
		Items: map[string]string{"default": "d.png", "herbs": "h.png", "item.coin": "c.png"},
		NPCs:  map[string]string{"baker": "b.png"},
	}
	for _, c := range []struct{ id, kind, want string }{
		{"item.coin", "herbs", "c.png"}, // full id first
		{"item.herbs", "zzz", "h.png"},  // id without prefix
		{"item.x", "herbs", "h.png"},    // then the type
		{"item.x", "unknown", "d.png"},  // then default
	} {
		if got := tab.itemSprite(c.id, c.kind); got != c.want {
			t.Errorf("itemSprite(%q,%q) = %q, want %q", c.id, c.kind, got, c.want)
		}
	}
	if got := tab.npcSprite("npc.baker", "baker"); got != "b.png" {
		t.Errorf("npcSprite = %q", got)
	}
	if got := tab.npcSprite("npc.ghost", "ghost"); got != builtinSprites().NPCs["default"] {
		t.Errorf("an npc without entry must use the built-in default, got %q", got)
	}
}

func TestLoadSprites(t *testing.T) {
	dir := t.TempDir()
	tab, err := loadSprites(filepath.Join(dir, "none.json"))
	if err != nil || tab.Items["default"] == "" {
		t.Fatalf("missing file must give the built-in table, got %v, %v", tab, err)
	}
	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`{"items":{"default":"a.png"},"npcs":{"baker":"b.png"}}`), 0o644)
	tab, err = loadSprites(good)
	if err != nil || tab.Items["default"] != "a.png" || tab.NPCs["baker"] != "b.png" {
		t.Fatalf("good file: %v, %v", tab, err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`{oops`), 0o644)
	if _, err := loadSprites(bad); err == nil {
		t.Fatal("a broken file must be an error")
	}
}
