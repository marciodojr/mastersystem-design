package maps

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestGeneratedLayoutBoundsUseSharedGeometry(t *testing.T) {
	bounds := image.Rect(20, 30, 820, 630)
	grid := layoutDefinition{Type: "grid", Columns: 3, Rows: 2, Gap: 8}.bounds(bounds)
	if len(grid) != 6 {
		t.Fatalf("grid generated %d cells, want 6", len(grid))
	}
	for i, cell := range grid {
		if !cell.In(bounds) {
			t.Fatalf("grid cell %d escaped %v: %v", i, bounds, cell)
		}
	}
	split := layoutDefinition{Type: "split", Axis: "vertical", Gap: 10, Regions: []layoutRegionConfig{
		{ID: "header", Type: "fixed", Fixed: 96, Minimum: 60},
		{ID: "content", Type: "flexible", Minimum: 80},
	}}.bounds(bounds)
	if len(split) != 2 || !split[0].In(bounds) || !split[1].In(bounds) || split[0].Max.Y+10 != split[1].Min.Y {
		t.Fatalf("split bounds are incorrect: %v", split)
	}
}

func TestMapToolbarControlOrderUsesGeneratedConfiguration(t *testing.T) {
	toolbar, _ := ui.LayoutWorkspaceToolbar(image.Pt(600, 400))
	definition := mapToolbarDefinition{Controls: []mapToolbarControl{{ID: "grid", Action: "map.toggle_grid"}, {ID: "undo", Action: "map.undo"}, {ID: "redo", Action: "map.redo"}}}
	grid := definition.ControlBounds(toolbar, "grid")
	undo := definition.ControlBounds(toolbar, "undo")
	redo := definition.ControlBounds(toolbar, "redo")
	if grid.Min.X >= undo.Min.X || undo.Min.X >= redo.Min.X || grid.Size() != ui.IconOnly.Size() {
		t.Fatalf("toolbar controls did not follow generated order: grid=%v undo=%v redo=%v", grid, undo, redo)
	}
	if !definition.ControlBounds(toolbar, "unknown").Empty() {
		t.Fatal("unconfigured toolbar control received a hit region")
	}
	for id, want := range map[string]string{"undo": "map.undo", "redo": "map.redo", "grid": "map.toggle_grid", "selection": "map.tool.selection", "inspect": "map.tool.inspect"} {
		if got := Toolbar.controlAction(id); got != want {
			t.Fatalf("toolbar control %q action = %q, want %q", id, got, want)
		}
	}
}

func TestMapTilePickerUsesConfiguredDefaultZoom(t *testing.T) {
	room := Room{}
	if got := room.pickerZoom(); got != Workspace.TilePickerZoom {
		t.Fatalf("default tile picker zoom = %d×, want configured %d×", got, Workspace.TilePickerZoom)
	}
	room.thumbnailZoom = 6
	if got := room.pickerZoom(); got != 6 {
		t.Fatalf("explicit tile picker zoom = %d×, want 6×", got)
	}
}
