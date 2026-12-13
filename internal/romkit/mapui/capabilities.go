// Package mapui identifies Map capabilities shared by generation and desktop assembly.
package mapui

const (
	Toolbar   = "workspace_toolbar"
	Rail      = "left_rail"
	Canvas    = "center"
	Inspector = "right_inspector"
	Undo      = "map.undo"
	Redo      = "map.redo"
	Grid      = "map.toggle_grid"
)

func Action(control string) string {
	switch control {
	case "undo":
		return Undo
	case "redo":
		return Redo
	case "grid":
		return Grid
	}
	return ""
}
