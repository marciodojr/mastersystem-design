package smsengine

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// The picker and the rendered room can depend on different subsets of art.
func (w *workspace) mapTilesChanged(change projectassets.TileChange) {
	r := &w.room
	if change.Structure {
		graphics, _ := w.tiles.Snapshot()
		if len(graphics.Tiles) != r.tileCount {
			r.selected = min(w.tiles.SelectedTile(), tilemap.PatternLimit-1)
			r.transform = tilemap.Identity
			r.tileCount = len(graphics.Tiles)
		}
		if r.pickerFilter.Set != 0 && graphics.SetForSlot(r.selected).ID != r.pickerFilter.Set {
			r.pickerFilter.Set = 0
		}
		r.syncPicker(graphics)
		r.selectFilteredTile()
		return
	}
	if change.Palette {
		r.redraw, r.pickerInvalid = true, true
		return
	}
	for _, slot := range r.visibleSlots() {
		if change.Changed(slot) {
			r.pickerInvalid = true
			break
		}
	}
	if r.Visual != nil && r.usesChangedTile(change, w.actors.library) {
		r.redraw = true
	}
}

func (r *roomEditor) usesChangedTile(change projectassets.TileChange, library actor.Library) bool {
	if change.Changed(r.selected) {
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
		definition, _ := library.Entity(placementDefinition(placement))
		sprite, _ := library.Graphic(definition, 0)
		for _, part := range sprite.Parts {
			if change.Changed(part.Tile) {
				return true
			}
		}
	}
	return false
}

func (w *workspace) spriteTilesChanged(change projectassets.TileChange) {
	if change.Structure || change.Palette && w.room.alternatePalette == nil {
		clear(w.actors.patterns)
		return
	}
	for _, entry := range change.Patterns() {
		delete(w.actors.patterns, entry.ID)
	}
}
