package logs

import (
	"fmt"
	"image"
	"log/slog"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *Editor) LogFilterMenu() ui.Dropdown {
	toolbar := w.SecondaryToolbar()
	available := toolbar.Bounds.Max.X - shell.ToolbarDropdownInset - toolbar.CenteredButton(1, 2).Max.X - ui.PanelButtonGap
	menu := shell.ToolbarDropdown(toolbar.Bounds, min(shell.LogFilterWidth, available), 0)
	menu.MultiSelect = shell.LogMultiSelect
	return menu
}

// The first menu row toggles the whole selection. Level rows follow YAML order.
type Selection [len(shell.LogFilters)]bool

func (s Selection) all() bool {
	for _, selected := range s {
		if !selected {
			return false
		}
	}
	return true
}

func (s Selection) label() string {
	if s.all() {
		return shell.LogAllLabel
	}
	var labels []string
	for i, selected := range s {
		if selected {
			labels = append(labels, shell.LogFilters[i].Label)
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

func (w *Editor) includeLog(level slog.Level) bool {
	for i, option := range shell.LogFilters {
		if option.Level == level {
			return w.LogFilter[i]
		}
	}
	return false
}

func (w *Editor) SetLogFilter(selection Selection) {
	if selection == w.LogFilter {
		return
	}
	w.LogFilter = selection
	w.logRevision++
	w.LogOffset = 0
	w.logAnchor, w.logCaret = logPosition{}, logPosition{}
	w.LogDragging, w.LogScrollDragging = false, false
}

func (s Selection) Choose(row int, multi bool) Selection {
	if row == 0 {
		selectAll := !multi || !s.all()
		for i := range s {
			s[i] = selectAll
		}
	} else if multi {
		s[row-1] = !s[row-1]
	} else {
		s = Selection{}
		s[row-1] = true
	}
	return s
}

func (w *Editor) UpdateLogFilter(cursor image.Point, clicked bool) bool {
	menu := w.LogFilterMenu()
	if !w.LogFilterOpen {
		w.LogFilterOpen = clicked && cursor.In(menu.Trigger())
		return w.LogFilterOpen
	}
	if clicked {
		row := menu.RowAt(cursor, len(shell.LogFilters)+1)
		if row >= 0 {
			w.SetLogFilter(w.LogFilter.Choose(row, menu.MultiSelect))
		}
		w.LogFilterOpen = row >= 0 && menu.MultiSelect
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		w.LogFilterOpen = false
	}
	return true
}

func (w *Editor) drawLogFilter(screen *ebiten.Image) {
	menu := w.LogFilterMenu()
	theme.DrawDropdown(screen, w.Face.Source, menu, w.LogFilter.label(), w.LogFilterOpen)
	if !w.LogFilterOpen {
		return
	}
	all := w.LogFilter.all()
	theme.DrawDropdownOption(screen, w.Face.Source, menu, 0, shell.LogAllLabel, all)
	for i, filter := range shell.LogFilters {
		theme.DrawDropdownOption(screen, w.Face.Source, menu, i+1, filter.Label, w.LogFilter[i] && (menu.MultiSelect || !all))
	}
}
