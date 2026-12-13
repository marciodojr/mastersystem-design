// Package projectassets coordinates edits across ROM kit assets.
package projectassets

import (
	"fmt"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Removal holds replacement data to install only after ApplyReferences succeeds.
type Removal struct {
	Project tile.Project
	Preview [][]int
	remap   tile.SlotRemap
}

// PlanRemoval preserves catalog identities and remaps the project preview.
func PlanRemoval(project tile.Project, slots []int, preview [][]int) (Removal, error) {
	next, remap, err := project.WithoutSlots(slots)
	if err != nil {
		return Removal{}, err
	}
	layout := slices.Clone(preview)
	for row, cells := range preview {
		layout[row] = slices.Clone(cells)
		for col, old := range cells {
			slot, ok := remap.Slot(old)
			if !ok {
				return Removal{}, fmt.Errorf("room preview row %d, column %d uses affected tile %d", row+1, col+1, old+1)
			}
			layout[row][col] = slot
		}
	}
	return Removal{next, layout, remap}, nil
}

// Slot translates an editor selection to the new slot order.
func (r Removal) Slot(old int) (int, bool) { return r.remap.Slot(old) }

type Changes struct {
	Map, Sprites bool
}

// ApplyReferences checks every live reference before writing any slot.
// The caller owns history, selection and installation of the replacement data.
func (r Removal) ApplyReferences(room tilemap.Layers, library actor.Library) (Changes, error) {
	type change struct {
		slot *int
		next int
	}
	var pending []change
	stage := func(slot *int) bool {
		if *slot < 0 || *slot >= len(r.remap) {
			return false
		}
		next, ok := r.Slot(*slot)
		if !ok {
			return false
		}
		if next != *slot {
			pending = append(pending, change{slot, next})
		}
		return true
	}
	check := func(cell *tilemap.Cell, layer string, row, col int) error {
		if cell.TileID != 0 {
			return fmt.Errorf("Map %s row %d, column %d has unresolved tile ID %d", layer, row+1, col+1, cell.TileID)
		}
		if cell.Tile >= tilemap.PatternLimit || !stage(&cell.Tile) {
			return fmt.Errorf("Map %s row %d, column %d uses tile %d", layer, row+1, col+1, cell.Tile+1)
		}
		return nil
	}
	for row, cells := range room.Visual {
		for col := range cells {
			if err := check(&cells[col], "base", row, col); err != nil {
				return Changes{}, err
			}
		}
	}
	for row, cells := range room.Scenery {
		for col, cell := range cells {
			if cell != nil {
				if err := check(cell, "scenery", row, col); err != nil {
					return Changes{}, err
				}
			}
		}
	}
	mapChanges := len(pending)
	for _, sprite := range library.Sprites {
		for i := range sprite.Parts {
			part := &sprite.Parts[i]
			if !stage(&part.Tile) {
				return Changes{}, fmt.Errorf("sprite %q, part %d uses tile %d", sprite.Name, i+1, part.Tile+1)
			}
		}
	}
	for _, c := range pending {
		*c.slot = c.next
	}
	return Changes{Map: mapChanges > 0, Sprites: len(pending) > mapChanges}, nil
}
