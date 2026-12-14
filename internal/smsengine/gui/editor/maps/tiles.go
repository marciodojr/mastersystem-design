package maps

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// The picker and the rendered room can depend on different subsets of art.
func (w *Editor) TilesChanged(change projectassets.TileChange) {
	r := &w.Room
	if change.Structure {
		graphics, _ := w.Graphics()
		if len(graphics.Tiles) != r.TileCount {
			r.Selected = min(w.SelectedTile(), tilemap.PatternLimit-1)
			r.Transform = tilemap.Identity
			r.TileCount = len(graphics.Tiles)
		}
		if r.PickerFilter.Set != 0 && graphics.SetForSlot(r.Selected).ID != r.PickerFilter.Set {
			r.PickerFilter.Set = 0
		}
		r.SyncPicker(graphics)
		r.SelectFilteredTile()
		return
	}
	if change.Palette {
		r.Redraw, r.PickerInvalid = true, true
		return
	}
	for _, slot := range r.VisibleSlots() {
		if change.Changed(slot) {
			r.PickerInvalid = true
			break
		}
	}
	if r.Visual != nil && r.usesChangedTile(change, w.Actors.Library) {
		r.Redraw = true
	}
}

func (r *Room) usesChangedTile(change projectassets.TileChange, library actor.Library) bool {
	if change.Changed(r.Selected) {
		return true
	}
	for y, row := range r.Visual {
		for x, base := range row {
			overlay := r.Scenery[y][x]
			if change.Changed(base.Tile) || overlay != nil && change.Changed(overlay.Tile) {
				return true
			}
		}
	}
	// The gameplay overlay renders the initial animation frame.
	for _, placement := range r.Placements {
		definition, _ := library.Entity(placement.DefinitionID)
		sprite, _ := library.Graphic(definition, 0)
		for _, part := range sprite.Parts {
			if change.Changed(part.Tile) {
				return true
			}
		}
	}
	return false
}
