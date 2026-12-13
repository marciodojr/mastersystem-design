package smsengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (w *workspace) spritePreviewColors(graphics tile.Project) [tile.Colors]byte {
	catalog := w.palettes.catalog
	if i := catalog.Index(w.actors.previewPalette); i >= 0 {
		return catalog.Assets[i].Colors
	}
	return w.spritePalette(graphics)
}

func (w *workspace) spritePaletteMenu(screen *ebiten.Image, layout actorLayout, cursor image.Point, click bool) bool {
	p := &w.palettes
	if len(p.catalog.Assets) == 0 {
		return false
	}
	menu := toolbarDropdown(layout.toolbar.Bounds, 204, 0).WithRowLimit(8)
	selected := p.catalog.Index(w.actors.previewPalette) + 1
	follow := "Map 1 · " + p.catalog.Assets[p.catalog.Index(p.catalog.Slots[1])].Name
	if screen != nil {
		label := follow
		if selected > 0 {
			label = p.catalog.Assets[selected-1].Name
		}
		theme.DrawDropdown(screen, w.face.Source, menu, "Preview · "+label, p.menu != 0)
	} else if click && cursor.In(menu.Trigger()) {
		if p.menu == 0 {
			p.menu = 1
			p.menuFirst = max(0, selected-7)
		} else {
			p.menu = 0
		}
		return true
	}
	if p.menu == 0 {
		return false
	}
	row := w.paletteRows(screen, cursor, click, menu, selected, follow)
	if row == 0 {
		w.actors.previewPalette = 0
	} else if row > 0 {
		w.actors.previewPalette = p.catalog.Assets[row-1].ID
	}
	return true
}
