package smsengine

import (
	"reflect"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type paletteEditor struct {
	catalog                 projectassets.Palettes
	revision                uint64
	selected, index, offset int
	library                 assetlibrary.Library
	entries                 []assetlibrary.Entry
	previews                map[string][tile.Colors]byte

	browse                      bool
	publish                     bool
	libraryIndex, galleryOffset int
	query                       string
	search                      ui.TextInput
	height, grab                int
	resizing                    bool
	sprite                      bool
	sample                      int
	folded                      [3]bool
	scroll                      int
	menu, menuFirst             int
	action, name, problem       string
	field                       ui.TextInput
	replacement                 projectassets.PaletteID
	imported                    [tile.Colors]byte
}

func (p *paletteEditor) cancel() {
	p.action, p.problem = "", ""
	p.field.Blur()
	p.replacement = 0

}

func (p *paletteEditor) refresh() {
	entries, err := p.library.Palettes()
	if err != nil {
		p.problem = err.Error()
	}
	p.entries = nil
	p.previews = make(map[string][tile.Colors]byte)
	for _, entry := range entries {
		colors, err := p.library.LoadPalette(entry)
		if err != nil {
			p.problem = err.Error()
			continue
		}
		p.previews[entry.ID] = colors
		p.entries = append(p.entries, entry)
	}
	p.libraryIndex, p.galleryOffset = 0, 0
	p.offset = 0
}

func (w *workspace) installPalettes(next projectassets.Palettes, selected int) {
	pair, err := next.Resolve()
	if err != nil {
		w.palettes.problem = err.Error()
		return
	}
	p := &w.palettes
	p.catalog, p.selected = next, selected
	if next.Index(w.actors.previewPalette) < 0 {
		w.actors.previewPalette = 0
	}
	p.revision++
	p.cancel()
	w.room.alternatePalette = nil
	if next.Slots[0] != next.Slots[1] {
		w.room.alternatePalette = &pair[1]
	}
	w.tiles.SetMapPalettes(pair[0], w.room.alternatePalette)
	w.room.redraw, w.room.pickerInvalid = true, true
	clear(w.actors.patterns)
}

func (p *paletteEditor) begin(action string) {
	p.cancel()
	p.search.Blur()
	p.action = action
	if action != "Import" && action != "Publish" {
		p.browse = false
		p.query = ""
	}
	p.name = p.catalog.Assets[p.selected].Name
	switch action {
	case "Delete":
		p.offset = p.selected
		return
	case "New":
		p.name = ""
	case "Duplicate":
		p.name += " copy"
	}
	p.field.Focus(p.name)
}

func (w *workspace) applyPalette(action string, value int) {
	p := &w.palettes
	next := p.catalog.Clone()
	selected := p.selected
	a := &next.Assets[selected]
	var err error
	switch action {
	case "New", "Duplicate", "Import":
		colors := a.Colors
		if action == "New" {
			colors = [tile.Colors]byte{}
		}
		if action == "Import" {
			colors = p.imported
		}
		_, err = next.Add(p.name, colors)
		selected = len(next.Assets) - 1
	case "Rename":
		err = next.Rename(a.ID, p.name)
	case "Delete":
		err = next.Remove(a.ID, p.replacement)
		selected = max(0, min(selected, len(next.Assets)-1))
	case "color":
		a.Colors[p.index] = byte(value)
	case "Publish":
		err = p.library.PublishPalette(strings.TrimSpace(p.name), a.Colors)
		if err == nil {
			p.cancel()
			p.refresh()
			w.editorNotifier("PALETTES")("Palette available in the shared library", false)
			return
		}
	default:
		return
	}
	if err != nil {
		p.problem = err.Error()
		return
	}
	p.cancel()
	if !reflect.DeepEqual(next, p.catalog) {
		w.installPalettes(next, selected)
		p.browse = false
		p.query = ""
		if selected < p.offset || selected >= p.offset+5 {
			p.offset = selected
		}
	}
}

func paletteUsage(p projectassets.Palettes, id projectassets.PaletteID) string {
	switch {
	case p.Slots[0] == id && p.Slots[1] == id:
		return "Map slots 0 and 1 · Sprites"
	case p.Slots[0] == id:
		return "Map slot 0"
	case p.Slots[1] == id:
		return "Map slot 1 · Sprites"
	default:
		return "Unused in this map"
	}
}
