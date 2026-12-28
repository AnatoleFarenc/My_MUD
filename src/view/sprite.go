
package view
 
import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

const spritesFile = "sprites.json"

type spriteTable struct {
	Items map[string]string `json:"items"`
	NPCs  map[string]string `json:"npcs"`
}

func builtinSprites() spriteTable {
	return spriteTable{
		Items: map[string]string{"default": "../sprites/entities/key.png"},
		NPCs:  map[string]string{"default": "../sprites/player/player.png"},
	}
}

func loadSprites(path string) (spriteTable, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return builtinSprites(), nil
	}
	if err != nil {
		return spriteTable{}, err
	}
	var t spriteTable
	if err := json.Unmarshal(data, &t); err != nil {
		return spriteTable{}, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func pick(m map[string]string, fallback string, id, kind string) string {
	_, short, _ := strings.Cut(id, ".")
	for _, key := range []string{id, short, kind, "default"} {
		if f, ok := m[key]; ok && key != "" {
			return f
		}
	}
	return fallback
}

func (t spriteTable) itemSprite(id, kind string) string {
	return pick(t.Items, builtinSprites().Items["default"], id, kind)
}

func (t spriteTable) npcSprite(id, kind string) string {
	return pick(t.NPCs, builtinSprites().NPCs["default"], id, kind)
}
