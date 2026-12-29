package maps

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

// The picker and the rendered room can depend on different subsets of art.
func (w *Editor) TilesChanged(change projectassets.TileChange) {
	for i := range w.Rooms.Entries {
		w.Rooms.Entries[i].thumb.invalid = true
	}
	r := &w.Room
	r.hoverStamp.key = stampKey{}
	if change.Structure || change.Sets {
		graphics := w.Graphics()
		r.SyncPicker(graphics)
		return
	}
	if change.Palette {
		r.Redraw, r.PickerInvalid = true, true
		return
	}
	for _, slot := range r.PickerSlots {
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
