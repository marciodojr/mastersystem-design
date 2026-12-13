package smsengine

import (
	"fmt"
	"image"
	"log/slog"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type logFilterOption struct {
	id, label string
	level     slog.Level
}

func (w *workspace) logFilterMenu() ui.Dropdown {
	toolbar := w.secondaryToolbar()
	available := toolbar.Bounds.Max.X - toolbarDropdownInset - toolbar.CenteredButton(1, 2).Max.X - ui.PanelButtonGap
	menu := toolbarDropdown(toolbar.Bounds, min(logFilterWidth, available), 0)
	menu.MultiSelect = logMultiSelect
	return menu
}

// The first menu row toggles the whole selection. Level rows follow YAML order.
type logSelection [len(logFilters)]bool

func (s logSelection) all() bool {
	for _, selected := range s {
		if !selected {
			return false
		}
	}
	return true
}

func (s logSelection) label() string {
	if s.all() {
		return logAllLabel
	}
	var labels []string
	for i, selected := range s {
		if selected {
			labels = append(labels, logFilters[i].label)
		}
	}
	switch len(labels) {
	case 0:
		return "No levels"
	case 1, 2:
		return strings.Join(labels, ", ")
	default:
		return fmt.Sprintf("%d levels", len(labels))
	}
}

func (w *workspace) includeLog(level slog.Level) bool {
	for i, option := range logFilters {
		if option.level == level {
			return w.logFilter[i]
		}
	}
	return false
}

func (w *workspace) setLogFilter(selection logSelection) {
	if selection == w.logFilter {
		return
	}
	w.logFilter = selection
	w.logRevision++
	w.logOffset = 0
	w.logAnchor, w.logCaret = logPosition{}, logPosition{}
	w.logDragging, w.logScrollDragging = false, false
}

func (s logSelection) choose(row int, multi bool) logSelection {
	if row == 0 {
		selectAll := !multi || !s.all()
		for i := range s {
			s[i] = selectAll
		}
	} else if multi {
		s[row-1] = !s[row-1]
	} else {
		s = logSelection{}
		s[row-1] = true
	}
	return s
}

func (w *workspace) updateLogFilter(cursor image.Point, clicked bool) bool {
	menu := w.logFilterMenu()
	if !w.logFilterOpen {
		w.logFilterOpen = clicked && cursor.In(menu.Trigger())
		return w.logFilterOpen
	}
	if clicked {
		row := menu.RowAt(cursor, len(logFilters)+1)
		if row >= 0 {
			w.setLogFilter(w.logFilter.choose(row, menu.MultiSelect))
		}
		w.logFilterOpen = row >= 0 && menu.MultiSelect
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		w.logFilterOpen = false
	}
	return true
}

func (w *workspace) drawLogFilter(screen *ebiten.Image) {
	menu := w.logFilterMenu()
	theme.DrawDropdown(screen, w.face.Source, menu, w.logFilter.label(), w.logFilterOpen)
	if !w.logFilterOpen {
		return
	}
	all := w.logFilter.all()
	theme.DrawDropdownOption(screen, w.face.Source, menu, 0, logAllLabel, all)
	for i, filter := range logFilters {
		theme.DrawDropdownOption(screen, w.face.Source, menu, i+1, filter.label, w.logFilter[i] && (menu.MultiSelect || !all))
	}
}
