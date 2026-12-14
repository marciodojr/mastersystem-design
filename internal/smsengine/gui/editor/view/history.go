package view

import "github.com/marciodojr/mastersystem-design/internal/frontend/ui"

func HistoryHint(label string, redo bool) string {
	if redo {
		return ui.Shortcut("redo").Hint(label)
	}
	return ui.Shortcut("undo").Hint(label)
}
