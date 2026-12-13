package smsengine

import "github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"

func (w *workspace) remapRemovedTiles(plan projectassets.Removal) error {
	changes, err := plan.ApplyReferences(w.room.Layers, w.actors.library)
	if err != nil {
		return err
	}
	count := len(plan.Project.Tiles)
	// Room history and clipboard entries predate the new slot order.
	w.room.clearHistory()
	w.clearActorHistory()
	w.room.cancelSelectionMove()
	w.room.redraw = true
	if changes.Map {
		w.room.newRevision()
	}
	if changes.Sprites {
		w.actors.changed()
	}
	if selected, survives := plan.Slot(w.room.selected); survives {
		w.room.selected = selected
	} else {
		w.room.selected = 0
	}
	w.room.tileCount = count
	if pattern, survives := plan.Slot(w.actors.pattern); survives {
		w.actors.pattern = pattern
	} else {
		w.actors.pattern = 0
	}
	w.actors.page = min(w.actors.page, (count-1)/48)
	return nil
}
