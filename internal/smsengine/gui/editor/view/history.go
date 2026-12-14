package view

import "runtime"

// HistoryHint keeps the shortcut labels consistent across editor toolbars.
func HistoryHint(label string, redo bool) string {
	modifier := "Ctrl"
	if runtime.GOOS == "darwin" {
		modifier = "Cmd"
	}
	if redo {
		return label + "  [" + modifier + "+Shift+Z or " + modifier + "+Y]"
	}
	return label + "  [" + modifier + "+Z]"
}
