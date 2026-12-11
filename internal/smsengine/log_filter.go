package smsengine

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var logFilters = [...]struct {
	label   string
	minimum slog.Level
}{
	{"All levels", logTrace},
	{"Info and above", slog.LevelInfo},
	{"Warnings and errors", slog.LevelWarn},
	{"Errors only", slog.LevelError},
}

func (w *workspace) logToolbarControl(index int) image.Rectangle {
	return w.secondaryToolbar().CenteredField(index, ui.ToolbarButtonWidth, ui.ToolbarButtonWidth, ui.ToolbarDropdownWidth)
}

func (w *workspace) logFilterMenu() ui.Dropdown {
	return ui.NewDropdown(w.logToolbarControl(2))
}

func (w *workspace) includeLog(level slog.Level) bool {
	return w.logFilter == 0 || level >= logFilters[w.logFilter].minimum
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
