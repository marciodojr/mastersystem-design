package smsengine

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
	next := p.catalog.Clone()
	old, id := next.Slots[slot], next.Assets[index].ID
	if old == id {
		return
	}
	next.Slots[slot] = id
	w.room.history.Record(roomSnapshot{palette: &mapPaletteEdit{slot, id, old}})
	w.installPalettes(next, p.selected)
	w.room.markDirty()
}

func (w *workspace) prepareMapPalette(edit mapPaletteEdit) (roomSnapshot, func(), error) {
	p := &w.palettes
	if p.catalog.Slots[edit.slot] != edit.from || p.catalog.Index(edit.to) < 0 {
		return roomSnapshot{}, nil, errHistoryConflict
	}
	next := p.catalog.Clone()
	next.Slots[edit.slot] = edit.to
	return roomSnapshot{palette: &mapPaletteEdit{edit.slot, edit.to, edit.from}}, func() {
		w.installPalettes(next, p.selected)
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
	if len(p.catalog.Assets) == 0 || !generatedMapWorkspace.regionEnabled("workspace_toolbar") {
		return false
	}
	bar := w.mapLayout().toolbar.Bounds
	if bar.Empty() {
		return false
	}
	for slot, id := range p.catalog.Slots {
		menu := mapPaletteMenu(bar, slot)
		index := p.catalog.Index(id)
		if screen != nil {
			theme.DrawDropdown(screen, w.face.Source, menu, fmt.Sprintf("%d · %s", slot, p.catalog.Assets[index].Name), p.menu == slot+1)
		} else if click && cursor.In(menu.Trigger()) {
			w.room.pickerFilter.Open = false
			w.room.searchField.Blur()
			if p.menu == slot+1 {
				p.menu = 0
			} else {
				p.menu = slot + 1
				p.menuFirst = max(0, index-7)
			}
			return true
		}
	}
	if p.menu == 0 {
		return false
	}
	slot := p.menu - 1
	menu := mapPaletteMenu(bar, slot)
	if index := w.paletteRows(screen, cursor, click, menu, p.catalog.Index(p.catalog.Slots[slot]), ""); index >= 0 {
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
	count := len(p.catalog.Assets) + offset
	n := menu.VisibleRows(count)
	p.menuFirst = min(p.menuFirst, count-n)
	if screen != nil {
		for i := range n {
			row := i + p.menuFirst
			name := first
			if row >= offset {
				name = p.catalog.Assets[row-offset].Name
			}
			theme.DrawDropdownOption(screen, w.face.Source, menu, i, name, row == selected)
		}
		return -1
	}
	choice := -1
	_, wheel := ebiten.Wheel()
	p.menuFirst = max(0, min(count-n, p.menuFirst-int(wheel)))
	if click {
		if row := menu.RowAt(cursor, n); row >= 0 {
			choice = p.menuFirst + row
		}
		p.menu = 0
		w.pointerClaimed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		p.menu = 0
	}
	return choice
}
