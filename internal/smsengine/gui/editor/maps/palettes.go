package maps

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

// Map history owns only slot assignments. Never restore an old copy of the colors.
type mapPaletteEdit struct {
	slot     int
	from, to projectassets.PaletteID
}

func (w *Editor) AssignMapPalette(slot, index int) {
	p := w.Palettes
	next := p.Catalog.Clone()
	old, id := next.Slots[slot], next.Assets[index].ID
	if old == id {
		return
	}
	next.Slots[slot] = id
	w.Room.History.Record(Snapshot{palette: &mapPaletteEdit{slot, id, old}})
	w.InstallPalettes(next, p.Selected)
	w.Room.MarkDirty()
}

func (w *Editor) prepareMapPalette(change mapPaletteEdit) (Snapshot, func(), error) {
	p := w.Palettes
	if p.Catalog.Slots[change.slot] != change.from || p.Catalog.Index(change.to) < 0 {
		return Snapshot{}, nil, edit.ErrHistoryConflict
	}
	next := p.Catalog.Clone()
	next.Slots[change.slot] = change.to
	return Snapshot{palette: &mapPaletteEdit{change.slot, change.to, change.from}}, func() {
		w.InstallPalettes(next, p.Selected)
		w.Room.Dirty = w.Room.History.Dirty()
	}, nil
}

func (w *Editor) RestoreMapHistory(redo bool) {
	if err := w.Room.moveHistory(redo, w); err != nil {
		w.Warn(err)
	}
}

func MapPaletteMenu(bar image.Rectangle, slot int) ui.Dropdown {
	width := min(204, (bar.Dx()/2-84)/2) - ui.PanelButtonGap
	return shell.ToolbarDropdown(bar, width, 1-slot).WithRowLimit(8)
}

func (w *Editor) mapPaletteMenus(screen *ebiten.Image, cursor image.Point, click bool) bool {
	p := w.Palettes
	if len(p.Catalog.Assets) == 0 || !Workspace.RegionEnabled("workspace_toolbar") {
		return false
	}
	bar := w.Layout().Toolbar.Bounds
	if bar.Empty() {
		return false
	}
	for slot, id := range p.Catalog.Slots {
		menu := MapPaletteMenu(bar, slot)
		index := p.Catalog.Index(id)
		if screen != nil {
			theme.DrawDropdown(screen, w.Face.Source, menu, fmt.Sprintf("%d · %s", slot, p.Catalog.Assets[index].Name), p.Menu == slot+1)
		} else if click && cursor.In(menu.Trigger()) {
			w.Room.PickerFilter.Open = false
			w.Room.SearchField.Blur()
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
	menu := MapPaletteMenu(bar, slot)
	if index := w.PaletteRows(screen, cursor, click, menu, p.Catalog.Index(p.Catalog.Slots[slot]), ""); index >= 0 {
		w.AssignMapPalette(slot, index)
	}
	return true
}

// paletteRows returns the chosen row, including an optional leading default.
func (w *Editor) PaletteRows(screen *ebiten.Image, cursor image.Point, click bool, menu ui.Dropdown, selected int, first string) int {
	p := w.Palettes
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
			theme.DrawDropdownOption(screen, w.Face.Source, menu, i, name, row == selected)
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
		w.PointerClaimed = true
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		p.Menu = 0
	}
	return choice
}
