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
	lib.Sprites = mergeEntry(lib.Sprites, sprites, index, current, func(s actor.Sprite) string { return s.ID })
	if err := p.SaveConfig(cfg); err != nil {
		return actor.Library{}, err
	}
	return *lib, nil
}

// SaveEntity merges one definition. Even when the live maps no longer use it,
// a saved room can still require its old kind.
func (p Project) SaveEntity(live actor.Library, index int, graphics tile.Project, pair tile.PalettePair) (actor.Library, error) {
	if index < 0 || index >= len(live.Entities) {
		return actor.Library{}, fmt.Errorf("select an entity first")
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		return actor.Library{}, err
	}
	if cfg.ActorLibrary == nil {
		cfg.ActorLibrary = &actor.Library{}
	}
	lib := cfg.ActorLibrary
	current := live.Entities[index]
	disk, colors, err := cfg.Graphics()
	if err != nil {
		return actor.Library{}, err
	}
	if current.Sprite != "" || current.Animation != "" {
		if !savedGraphic(current, live, *lib, graphics, disk) {
			return actor.Library{}, ProjectSaveRequired{"The graphic uses unsaved sprites, animation or tiles"}
		}
		if colors[1] != pair[1] {
			return actor.Library{}, ProjectSaveRequired{"This graphic uses an unsaved sprite palette"}
		}
	}
	if current.Pickup != nil {
		options := *current.Pickup
		current.Pickup = &options
	}
	lib.Entities = mergeEntry(lib.Entities, live.Entities, index, current, func(e actor.Definition) string { return e.ID })
	// Validate the definition itself before offering to include map changes.
	if err := lib.Validate(len(disk.Tiles)); err != nil {
		return actor.Library{}, err
	}
	if err := cfg.ValidateArtwork(); err != nil {
		return actor.Library{}, ProjectSaveRequired{fmt.Sprintf("Saved project conflict: %v", err)}
	}
	if err := p.SaveConfig(cfg); err != nil {
		return actor.Library{}, err
	}
	return *lib, nil
}

// New entries can be saved in any order. Insert before the next saved sibling
// without adding the other unsaved entries.
func mergeEntry[T any](disk, live []T, index int, current T, id func(T) string) []T {
	find := func(t T) int {
		return slices.IndexFunc(disk, func(s T) bool { return id(s) == id(t) })
	}
	if i := find(current); i >= 0 {
		disk[i] = current
		return disk
	}
	for _, next := range live[index+1:] {
		if i := find(next); i >= 0 {
			return slices.Insert(disk, i, current)
		}
	}
	return append(disk, current)
}
