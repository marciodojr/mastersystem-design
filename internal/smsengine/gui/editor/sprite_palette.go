package editor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *workspace) spritePreviewColors(graphics tile.Project) [tile.Colors]byte {
	catalog := w.palettes.Catalog
	if i := catalog.Index(w.actors.PreviewPalette); i >= 0 {
		return catalog.Assets[i].Colors
	}
	return w.spritePalette(graphics)
}

func (w *workspace) spritePaletteMenu(screen *ebiten.Image, layout actorview.Layout, cursor image.Point, click bool) bool {
	p := &w.palettes
	if len(p.Catalog.Assets) == 0 {
		return false
	}
	menu := shell.ToolbarDropdown(layout.Toolbar.Bounds, 204, 0).WithRowLimit(8)
	selected := p.Catalog.Index(w.actors.PreviewPalette) + 1
	follow := "Map 1 · " + p.Catalog.Assets[p.Catalog.Index(p.Catalog.Slots[1])].Name
	if screen != nil {
		caption := "Game · Map 1"
		hint := "Game colors · " + follow
		if selected > 0 {
			caption = "Preview · " + p.Catalog.Assets[selected-1].Name
			hint = caption + " · Leaving Sprites restores game colors"
		}
		theme.DrawDropdown(screen, w.Face.Source, menu, w.Short(caption, menu.Trigger().Dx()-42), p.Menu != 0)
		ui.Hint(screen, menu.Trigger(), hint)
	} else if click && cursor.In(menu.Trigger()) {
		if p.Menu == 0 {
			p.Menu = 1
			p.MenuFirst = max(0, selected-7)
		} else {
			p.Menu = 0
		}
		return true
	}
	if p.Menu == 0 {
		return false
	}
	row := w.Map.PaletteRows(screen, cursor, click, menu, selected, follow)
	if row == 0 {
		w.actors.PreviewPalette = 0
	} else if row > 0 {
		w.actors.PreviewPalette = p.Catalog.Assets[row-1].ID
	}
	return true
}
