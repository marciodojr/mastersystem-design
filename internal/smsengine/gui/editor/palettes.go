package editor

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

func (w *workspace) installPalettes(next projectassets.Palettes, selected int) {
	pair, err := next.Resolve()
	if err != nil {
		w.palettes.Problem = err.Error()
		return
	}
	p := &w.palettes
	p.Catalog, p.Selected = next, selected
	if next.Index(w.actors.PreviewPalette) < 0 {
		w.actors.PreviewPalette = 0
	}
	p.Revision++
	p.Cancel()
	w.room.alternatePalette = nil
	if next.Slots[0] != next.Slots[1] {
		w.room.alternatePalette = &pair[1]
	}
	w.tiles.SetMapPalettes(pair[0], w.room.alternatePalette)
	w.room.redraw, w.room.pickerInvalid = true, true
	clear(w.actors.Patterns)
}
