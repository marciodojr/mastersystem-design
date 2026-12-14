package editor

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

func (w *workspace) spriteTilesChanged(change projectassets.TileChange) {
	if change.Structure || change.Palette && w.Map.Room.AlternatePalette == nil {
		clear(w.actors.Patterns)
		return
	}
	for _, entry := range change.Patterns() {
		delete(w.actors.Patterns, entry.ID)
	}
}
