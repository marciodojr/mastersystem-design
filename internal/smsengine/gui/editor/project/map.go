package project

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// MapDraft contains one editable room. ID is the stable export identity.
// A legacy project without room bindings uses "main" in the editor.
type MapDraft struct {
	ID, Name string
	Layers   tilemap.Layers
}

func hasData[T comparable](rows [][]T) bool {
	var zero T
	for _, row := range rows {
		for _, cell := range row {
			if cell != zero {
				return true
			}
		}
	}
	return false
}

// Apply uses catalog IDs for both whole-project and individual map saves.
// Keep omitted primary layers omitted until the author puts something in them.
func (d MapDraft) Apply(cfg *Config, graphics tile.Project, primary bool) error {
	l, err := d.Layers.WithTileIDs(graphics)
	if err != nil {
		return fmt.Errorf("room %q: %w", d.ID, err)
	}
	if primary {
		cfg.RoomName = d.Name
		cfg.Tilemap = &l.Visual
		if cfg.Environment != nil || hasData(l.Environment) {
			cfg.Environment = l.Environment
		}
		if cfg.Scenery != nil || hasData(l.Scenery) {
			cfg.Scenery = l.Scenery
		}
		cfg.Placements = l.Placements
		return nil
	}
	r := rombuild.Room{ID: d.ID, Name: d.Name, Tilemap: l.Visual, Scenery: l.Scenery, Environment: l.Environment, Placements: l.Placements}
	if i := slices.IndexFunc(cfg.Rooms, func(room rombuild.Room) bool { return room.ID == d.ID }); i >= 0 {
		cfg.Rooms[i] = r
	} else {
		cfg.Rooms = append(cfg.Rooms, r)
	}
	return nil
}

// ProjectSaveRequired tells the workspace when it can offer the whole-project save.
type ProjectSaveRequired struct{ Reason string }

func (e ProjectSaveRequired) Error() string { return e.Reason + " · Save the project first" }

// SaveMap merges only the selected room into the latest manifest. Never
// allocate bindings, publish shared edits or overwrite another room here.
func (p Project) SaveMap(d MapDraft, graphics tile.Project, pair tile.PalettePair, lib actor.Library) error {
	cfg, err := p.ReadConfig()
	if err != nil {
		return err
	}
	primary := d.ID == cfg.RoomID || cfg.RoomID == "" && d.ID == "main"
	if cfg.Tilemap == nil || !primary && !slices.ContainsFunc(cfg.Rooms, func(r rombuild.Room) bool { return r.ID == d.ID }) {
		return ProjectSaveRequired{fmt.Sprintf("New map %q needs project bindings", d.ID)}
	}
	disk, colors, err := cfg.Graphics()
	if err != nil {
		return err
	}
	if err = d.Apply(&cfg, graphics, primary); err != nil {
		return err
	}
	// A stamp can allocate a pattern without marking a Tiles sheet dirty.
	// Compare only the dependencies this room uses, including sprite frames.
	slots := make(map[tile.TileID]int)
	if disk.Catalog != nil {
		for i, s := range disk.Catalog.Slots {
			slots[s.ID] = i
		}
	}
	check := func(c tilemap.Cell) error {
		i, ok := slots[graphics.Catalog.Slots[c.Tile].ID]
		if !ok || i >= len(disk.Tiles) || disk.Tiles[i] != graphics.Tiles[c.Tile] {
			return ProjectSaveRequired{fmt.Sprintf("Tile %d has unsaved artwork", c.Tile)}
		}
		if c.Palette > 1 || colors[c.Palette] != pair[c.Palette] {
			return ProjectSaveRequired{"This map uses an unsaved palette"}
		}
		return nil
	}
	for y, row := range d.Layers.Visual {
		for x, c := range row {
			if err := check(c); err != nil {
				return err
			}
			if s := d.Layers.Scenery[y][x]; s != nil {
				if err := check(*s); err != nil {
					return err
				}
			}
		}
	}
	var saved actor.Library
	if cfg.ActorLibrary != nil {
		saved = *cfg.ActorLibrary
	}
	for _, entry := range d.Layers.Placements {
		if entry.DefinitionID == "" {
			continue
		}
		if !savedDefinition(entry.DefinitionID, lib, saved, graphics, disk) || colors[1] != pair[1] {
			return ProjectSaveRequired{fmt.Sprintf("Placement %q uses unsaved entity assets", entry.ID)}
		}
	}
	return p.SaveConfig(cfg)
}

func savedDefinition(id string, live, saved actor.Library, graphics, disk tile.Project) bool {
	entity, ok := live.Entity(id)
	prior, exists := saved.Entity(id)
	if !ok || !exists || !reflect.DeepEqual(entity, prior) {
		return false
	}
	return savedGraphic(entity, live, saved, graphics, disk)
}

func savedGraphic(entity actor.Definition, live, saved actor.Library, graphics, disk tile.Project) bool {
	spriteMatches := func(id string) bool {
		sprite, ok := live.Sprite(id)
		other, exists := saved.Sprite(id)
		if !ok || !exists || !reflect.DeepEqual(sprite, other) {
			return false
		}
		for _, p := range sprite.Parts {
			if p.Tile < 0 || p.Tile >= len(graphics.Tiles) || p.Tile >= len(disk.Tiles) || graphics.Tiles[p.Tile] != disk.Tiles[p.Tile] {
				return false
			}
		}
		return true
	}
	if entity.Sprite != "" && !spriteMatches(entity.Sprite) {
		return false
	}
	if entity.Animation != "" {
		animation, ok := live.Animation(entity.Animation)
		other, exists := saved.Animation(entity.Animation)
		if !ok || !exists || !reflect.DeepEqual(animation, other) {
			return false
		}
		for _, f := range animation.Frames {
			if !spriteMatches(f.Sprite) {
				return false
			}
		}
	}
	return true
}
