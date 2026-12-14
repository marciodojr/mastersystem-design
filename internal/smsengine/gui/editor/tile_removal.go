package editor

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (w *workspace) remapRemovedTiles(plan projectassets.Removal) error {
	pending := make([]tilemap.Layers, w.roomCount())
	var conflicts []string
	for i := range pending {
		layers := w.roomAt(i).snapshot().layers
		change, err := plan.ApplyReferences(layers, actor.Library{})
		if err != nil {
			conflicts = append(conflicts, fmt.Sprintf("%s: %v", w.roomID(i), err))
		}
		if change.Map {
			pending[i] = layers
		}
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("%s", strings.Join(conflicts, "; "))
	}
	changes, err := plan.ApplyReferences(tilemap.Layers{}, w.actors.Library)
	if err != nil {
		return err
	}
	count := len(plan.Project.Tiles)
	w.clearActorHistory()
	for i, l := range pending {
		r := w.roomAt(i)
		r.clearHistory()
		r.cancelSelectionMove()
		r.redraw = true
		if l.Visual != nil {
			r.Layers = l
			r.newRevision()
		}
	}
	if changes.Sprites {
		w.actors.Changed()
	}
	if selected, survives := plan.Slot(w.room.selected); survives {
		w.room.selected = selected
	} else {
		w.room.selected = 0
	}
	w.room.tileCount = count
	if pattern, survives := plan.Slot(w.actors.Pattern); survives {
		w.actors.Pattern = pattern
	} else {
		w.actors.Pattern = 0
	}
	w.actors.Page = min(w.actors.Page, (count-1)/48)
	return nil
}
