package editor

import (
	"image"
	"image/draw"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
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
	w.Map.Room.AlternatePalette = nil
	if next.Slots[0] != next.Slots[1] {
		w.Map.Room.AlternatePalette = &pair[1]
	}
	w.tiles.SetMapPalettes(pair[0], w.Map.Room.AlternatePalette)
	w.Map.Room.Redraw, w.Map.Room.PickerInvalid = true, true
	clear(w.actors.Patterns)
}

func (w *workspace) openTilePalette(slot, ink int) {
	p := &w.palettes
	selected := p.Catalog.Index(w.tiles.ArtworkPalette(slot))
	if selected < 0 {
		return
	}
	w.selectTab(shell.PalettesTab)
	p.FocusInk(selected, ink)
}

// Render against the current unsaved room without changing any live assignment.
func (w *workspace) palettePreview(pair tile.PalettePair) *image.RGBA {
	if w.Map.Room.Visual == nil {
		return nil
	}
	graphics, _ := w.tiles.Snapshot()
	var preview maps.Preview
	scene, sprites := preview.Raster(w.Map.Room.Layers, graphics, w.actors.Library, pair, func(bool) bool { return true })
	draw.Draw(scene, scene.Bounds(), sprites, image.Point{}, draw.Over)
	return scene
}
