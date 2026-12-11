package smsengine

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type tileSlotChange struct {
	slot *int
	next int
}

// remapRemovedTiles validates every live workspace reference before updating
// any of them. Room history predates the new slot order and is cleared.
func (w *workspace) remapRemovedTiles(remap tile.SlotRemap, count int) error {
	var roomChanges, spriteChanges []tileSlotChange
	for row, cells := range w.room.Visual {
		for column := range cells {
			slot := &cells[column].Tile
			next, survives := remap.Slot(*slot)
			if !survives {
				return fmt.Errorf("Map base row %d, column %d uses tile %d", row+1, column+1, *slot+1)
			}
			if next != *slot {
				roomChanges = append(roomChanges, tileSlotChange{slot, next})
			}
			if scenery := w.room.Scenery[row][column]; scenery != nil {
				next, survives := remap.Slot(scenery.Tile)
				if !survives {
					return fmt.Errorf("Map scenery row %d, column %d uses tile %d", row+1, column+1, scenery.Tile+1)
				}
				if next != scenery.Tile {
					roomChanges = append(roomChanges, tileSlotChange{&scenery.Tile, next})
				}
			}
		}
	}
	for _, sprite := range w.actors.library.Sprites {
		for index := range sprite.Parts {
			slot := &sprite.Parts[index].Tile
			next, survives := remap.Slot(*slot)
			if !survives {
				return fmt.Errorf("sprite %q, part %d uses tile %d", sprite.Name, index+1, *slot+1)
			}
			if next != *slot {
				spriteChanges = append(spriteChanges, tileSlotChange{slot, next})
			}
		}
	}
	for _, change := range roomChanges {
		*change.slot = change.next
	}
	for _, change := range spriteChanges {
		*change.slot = change.next
	}
	w.room.clearHistory()
	w.room.cancelSelectionMove()
	w.room.redraw = true
	if len(roomChanges) != 0 {
		w.room.newRevision()
	}
	if len(spriteChanges) != 0 {
		w.actors.changed()
	}
	if selected, survives := remap.Slot(w.room.selected); survives {
		w.room.selected = selected
	} else {
		w.room.selected = 0
	}
	w.room.tileCount = count
	if pattern, survives := remap.Slot(w.actors.pattern); survives {
		w.actors.pattern = pattern
	} else {
		w.actors.pattern = 0
	}
	w.actors.page = min(w.actors.page, (count-1)/48)
	return nil
}
