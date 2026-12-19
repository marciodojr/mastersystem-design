package maps

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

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
	wheel := w.Events.WheelY
	p.MenuFirst = max(0, min(count-n, p.MenuFirst-int(wheel)))
	if click {
		if row := menu.RowAt(cursor, n); row >= 0 {
			choice = p.MenuFirst + row
		}
		p.Menu = 0
		w.PointerClaimed = true
	} else if w.Events.Pressed("cancel") || w.Events.Right.Clicked {
		p.Menu = 0
	}
	return choice
}

func (w *Editor) choosePlacementColors(l Layout, cursor image.Point, clicked bool) {
	r := &w.Room
	if w.Events.Pressed("cancel") || w.Events.Right.Clicked || l.BrushPreview.Empty() {
		r.placementMenu = false
		return
	}
	if !clicked {
		return
	}
	w.PointerClaimed = true
	r.placementMenu = false
	if !cursor.In(l.Clip) {
		return
	}
	if row := l.PlacementColors().RowAt(cursor, 3); row >= 0 {
		r.overridePalette = row > 0
		if row > 0 {
			r.palette = byte(row - 1)
		}
		r.Redraw = true
	}
}

func (w *Editor) drawPlacementColors(screen *ebiten.Image, l Layout) {
	r := &w.Room
	menu := l.PlacementColors()
	link := l.PaletteShortcut()
	labelSlot := w.Palettes.SlotLabel(max(0, r.paletteChoice()))
	theme.DrawActionFormat(screen, w.Face.Source, link, ui.IconOnly, "Palettes", "Palettes", ui.SelectionState(false, w.inspectorCursor().In(link)))
	ui.Hint(screen, link, "Open game palette "+labelSlot+" in Palettes")
	labels := [3]string{"Use tile colors", w.Palettes.SlotLabel(0), w.Palettes.SlotLabel(1)}
	choice := 0
	if r.overridePalette {
		choice = int(r.palette) + 1
	}
	if r.group.set == 0 {
		theme.DrawCenteredButton(screen, w.Face.Source, menu.Trigger(), "Use tile colors", ui.ButtonDisabled, 1)
		ui.Hint(screen, menu.Trigger(), "Select a group to choose placement colors")
		return
	}
	if source := r.group.sourcePalette; source == mixedPalette {
		labels[0] += " · Mixed"
	} else {
		labels[0] += " · " + labels[source+1]
	}
	label := labels[choice]
	if choice != 0 {
		label = "Placement · " + label
	}
	theme.DrawDropdown(screen, w.Face.Source, menu, label, r.placementMenu)
	ui.Hint(screen, menu.Trigger(), "Placement colors · Only affects the next placements")
	if r.placementMenu {
		for i, name := range labels {
			theme.DrawDropdownOption(screen, w.Face.Source, menu, i, name, i == choice)
			ui.Hint(screen, menu.Row(i), name+" · Existing map cells keep their slots")
		}
	}
}
