package editor

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

// Map history owns only slot assignments. Never restore an old copy of the colors.
type mapPaletteEdit struct {
	slot     int
	from, to projectassets.PaletteID
}

func (w *workspace) assignMapPalette(slot, index int) {
	p := &w.palettes
	next := p.Catalog.Clone()
	old, id := next.Slots[slot], next.Assets[index].ID
	if old == id {
		return
	}
	next.Slots[slot] = id
	w.room.history.Record(roomSnapshot{palette: &mapPaletteEdit{slot, id, old}})
	w.installPalettes(next, p.Selected)
	w.room.markDirty()
}

func (w *workspace) prepareMapPalette(edit mapPaletteEdit) (roomSnapshot, func(), error) {
	p := &w.palettes
	if p.Catalog.Slots[edit.slot] != edit.from || p.Catalog.Index(edit.to) < 0 {
		return roomSnapshot{}, nil, errHistoryConflict
	}
	next := p.Catalog.Clone()
	next.Slots[edit.slot] = edit.to
	return roomSnapshot{palette: &mapPaletteEdit{edit.slot, edit.to, edit.from}}, func() {
		w.installPalettes(next, p.Selected)
		w.room.dirty = w.room.history.Dirty()
	}, nil
}

func (w *workspace) restoreMapHistory(redo bool) {
	if err := w.room.moveHistory(redo, w); err != nil {
		w.warn(err)
	}
}

func mapPaletteMenu(bar image.Rectangle, slot int) ui.Dropdown {
	width := min(204, (bar.Dx()/2-84)/2) - ui.PanelButtonGap
	return toolbarDropdown(bar, width, 1-slot).WithRowLimit(8)
}

func (w *workspace) mapPaletteMenus(screen *ebiten.Image, cursor image.Point, click bool) bool {
	p := &w.palettes
	if len(p.Catalog.Assets) == 0 || !generatedMapWorkspace.regionEnabled("workspace_toolbar") {
		return false
	}
	bar := w.mapLayout().toolbar.Bounds
	if bar.Empty() {
		return false
	}
	for slot, id := range p.Catalog.Slots {
		menu := mapPaletteMenu(bar, slot)
		index := p.Catalog.Index(id)
		if screen != nil {
			theme.DrawDropdown(screen, w.face.Source, menu, fmt.Sprintf("%d · %s", slot, p.Catalog.Assets[index].Name), p.Menu == slot+1)
		} else if click && cursor.In(menu.Trigger()) {
			w.room.pickerFilter.Open = false
			w.room.searchField.Blur()
			if p.Menu == slot+1 {
				p.Menu = 0
			} else {
				p.Menu = slot + 1
				p.MenuFirst = max(0, index-7)
			}
			return true
		}
	}
	if p.Menu == 0 {
		return false
	}
	slot := p.Menu - 1
	menu := mapPaletteMenu(bar, slot)
	if index := w.paletteRows(screen, cursor, click, menu, p.Catalog.Index(p.Catalog.Slots[slot]), ""); index >= 0 {
		w.assignMapPalette(slot, index)
	}
	return true
}

// paletteRows returns the chosen row, including an optional leading default.
func (w *workspace) paletteRows(screen *ebiten.Image, cursor image.Point, click bool, menu ui.Dropdown, selected int, first string) int {
	p := &w.palettes
	offset := 0
	if first != "" {
		offset = 1
	}
	count := len(p.Catalog.Assets) + offset
	n := menu.VisibleRows(count)
	p.MenuFirst = min(p.MenuFirst, count-n)
	if screen != nil {
		for i := range n {
			row := i + p.MenuFirst
			name := first
			if row >= offset {
				name = p.Catalog.Assets[row-offset].Name
			}
			theme.DrawDropdownOption(screen, w.face.Source, menu, i, name, row == selected)
		}
		return -1
	}
	choice := -1
	_, wheel := ebiten.Wheel()
	p.MenuFirst = max(0, min(count-n, p.MenuFirst-int(wheel)))
	if click {
		if row := menu.RowAt(cursor, n); row >= 0 {
			choice = p.MenuFirst + row
		}
		p.Menu = 0
		w.pointerClaimed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		p.Menu = 0
	}
	return choice
}
