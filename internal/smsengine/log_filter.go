package smsengine

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type logFilterOption struct {
	id, label string
	minimum   slog.Level
}

func (w *workspace) logToolbarControl(index int) image.Rectangle {
	toolbar := w.secondaryToolbar()
	slot := toolbar.CenteredField(index, ui.IconOnlyButtonSize, ui.IconOnlyButtonSize, logFilterWidth)
	if index == 2 {
		return slot
	}
	slot.Min.Y = toolbar.Bounds.Min.Y + (toolbar.Bounds.Dy()-ui.IconOnlyButtonSize)/2
	slot.Max.Y = slot.Min.Y + ui.IconOnlyButtonSize
	return slot
}

func (w *workspace) logFilterMenu() ui.Dropdown {
	return ui.NewDropdown(w.logToolbarControl(2))
}

func (w *workspace) includeLog(level slog.Level) bool {
	filter := logFilters[w.logFilter]
	return filter.id == "all" || level >= filter.minimum
}

func (w *workspace) setLogFilter(index int) {
	if index == w.logFilter {
		return
	}
	w.logFilter = index
	w.logRevision++
	w.logOffset = 0
	w.logAnchor, w.logCaret = logPosition{}, logPosition{}
	w.logDragging, w.logScrollDragging = false, false
}

func (w *workspace) updateLogFilter(cursor image.Point, clicked bool) bool {
	menu := w.logFilterMenu()
	if w.logFilterOpen {
		if clicked {
			if index := menu.RowAt(cursor, len(logFilters)); index >= 0 {
				w.setLogFilter(index)
			}
		}
		if clicked || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			w.logFilterOpen = false
		}
		return true
	}
	if clicked && cursor.In(menu.Trigger()) {
		w.logFilterOpen = true
		return true
	}
	return false
}

func (w *workspace) drawLogFilter(screen *ebiten.Image) {
	menu := w.logFilterMenu()
	theme.DrawDropdown(screen, w.face.Source, menu, logFilters[w.logFilter].label, w.logFilterOpen)
	if w.logFilterOpen {
		for i, filter := range logFilters {
			theme.DrawDropdownOption(screen, w.face.Source, menu, i, filter.label, i == w.logFilter)
		}
	}
}
