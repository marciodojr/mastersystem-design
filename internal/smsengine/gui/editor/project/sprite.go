package project

import (
	"fmt"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// SaveSprite merges one pose into the persisted project. All other assets,
// including the patterns the sprite references, come from the manifest.
func (p Project) SaveSprite(sprites []actor.Sprite, index int, graphics tile.Project) (actor.Library, error) {
	if index < 0 || index >= len(sprites) {
		return actor.Library{}, fmt.Errorf("select a sprite first")
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		return actor.Library{}, err
	}
	current := sprites[index]
	disk, _, err := cfg.Graphics()
	if err != nil {
		return actor.Library{}, err
	}
	for _, part := range current.Parts {
		i := part.Tile
		if i < 0 || i >= len(disk.Tiles) || i >= len(graphics.Tiles) || disk.Tiles[i] != graphics.Tiles[i] {
			return actor.Library{}, fmt.Errorf("tile %d has unsaved artwork · Save the project first", i)
		}
	}
	if cfg.ActorLibrary == nil {
		cfg.ActorLibrary = &actor.Library{}
	}
	lib := cfg.ActorLibrary
	current.Parts = slices.Clone(current.Parts)
	i := slices.IndexFunc(lib.Sprites, func(s actor.Sprite) bool { return s.ID == current.ID })
	if i >= 0 {
		lib.Sprites[i] = current
	} else {
		// New sprites can be saved in any order. Insert before the next saved
		// sibling without adding any of the other unsaved sprites.
		at := len(lib.Sprites)
		for _, next := range sprites[index+1:] {
			before := slices.IndexFunc(lib.Sprites, func(s actor.Sprite) bool { return s.ID == next.ID })
			if before >= 0 {
				at = before
				break
			}
		}
		lib.Sprites = slices.Insert(lib.Sprites, at, current)
	}
	if err := p.SaveConfig(cfg); err != nil {
		return actor.Library{}, err
	}
	return *lib, nil
}
