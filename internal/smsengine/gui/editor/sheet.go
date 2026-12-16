package editor

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

// Recount generated rotations and composites against the live rooms, including
// unsaved changes. Numeric references in game code cannot be enumerated.
func (w *workspace) checkSheet(next tile.Project) (string, error) {
	before, layout := w.tiles.Snapshot()
	cfg, err := w.sheetConfig(next, layout)
	if err != nil {
		return "", err
	}
	if err := cfg.ValidateWorkspace(); err != nil {
		return "", err
	}
	usage, err := cfg.BackgroundUsage()
	if err != nil {
		return "", err
	}
	if usage.Slots > tilemap.PatternLimit {
		return "", fmt.Errorf("sheet needs %d more slots", usage.Slots-tilemap.PatternLimit)
	}
	changed := map[int]bool{}
	for i, pattern := range before.Tiles {
		if pattern != next.Tiles[i] {
			changed[i] = true
		}
	}
	cells, parts := w.patternUses(changed)
	return fmt.Sprintf(", %d map uses, %d parts", cells, parts), nil
}

func (w *workspace) patternUses(changed map[int]bool) (int, int) {
	cells, parts := 0, 0
	for i := range w.Map.RoomCount() {
		r := w.Map.RoomAt(i)
		for _, row := range r.Visual {
			for _, c := range row {
				if changed[c.Tile] {
					cells++
				}
			}
		}
		for _, row := range r.Scenery {
			for _, c := range row {
				if c != nil && changed[c.Tile] {
					cells++
				}
			}
		}
	}
	for _, sprite := range w.actors.Library.Sprites {
		for _, part := range sprite.Parts {
			if changed[part.Tile] {
				parts++
			}
		}
	}
	return cells, parts
}

func (w *workspace) sheetConfig(next tile.Project, layout [][]int) (project.Config, error) {
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return cfg, err
	}
	palettes := w.palettes.Catalog.Clone()
	cfg.Palettes = &palettes
	cfg.ActorLibrary = &w.actors.Library
	cfg.TileLayout = layout
	if err := cfg.SetGraphics(next); err != nil {
		return cfg, err
	}
	if w.Map.Room.Visual != nil {
		if err := w.Map.SaveRooms(&cfg, next); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}
