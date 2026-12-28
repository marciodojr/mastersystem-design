// Package mapui identifies Map capabilities shared by generation and desktop assembly.
package mapui

const (
	Browser   = "bottom_panel"
	Selection = "map.tool.selection"
	Inspect   = "map.tool.inspect"
	Save      = "map.save"
	New       = "map.new"
	Duplicate = "map.duplicate_room"
	Rename    = "map.rename"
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
	case "selection":
		return Selection
	case "inspect":
		return Inspect
	case "grid":
		return Grid
	}
	return ""
}
