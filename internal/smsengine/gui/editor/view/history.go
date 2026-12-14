package view

import "github.com/marciodojr/mastersystem-design/internal/frontend/interaction"

func HistoryHint(label string, redo bool) string {
	if redo {
		return interaction.Shortcut("redo").Hint(label)
	}
	return interaction.Shortcut("undo").Hint(label)
}
