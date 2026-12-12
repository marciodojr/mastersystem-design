package tileeditor

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestRoomPreviewSelectsExportedTileSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "batch.json")
	if err := os.WriteFile(path, []byte(`{"recipe":"grass","layout":[[2,0],[1,0]]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	layout, err := loadPreviewLayout(path)
	if err != nil {
		t.Fatal(err)
	}
	editor := editor{project: tile.NewProject(), previewLayout: layout, showRoom: true}
	editor.project.Tiles = make([]tile.Tile, 3)
	area := editor.layout().panel.Viewport
	scale := editor.roomPreviewZoom(area)
	bounds := roomGeometryAtZoom(area, layout, image.Point{}, scale)
	if !editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, tile.Side*scale+1))) || editor.selectedTile != 1 {
		t.Fatal("expected the lower-left room cell to select tile slot 1")
	}
	editor.project.Tiles = editor.project.Tiles[:2]
	editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, 1)))
	if !editor.failed || editor.selectedTile != 1 {
		t.Fatal("a missing tile slot should report an error and preserve the selection")
	}
}

func TestRoomPreviewClampsPanAtIntegerScale(t *testing.T) {
	area := image.Rect(10, 20, 42, 36)
	layout := [][]int{make([]int, 8), make([]int, 8), make([]int, 8)}
	scale := fitRoomZoom(area, layout)
	start := roomGeometryAtZoom(area, layout, image.Point{}, scale)
	if scale != 1 || start.Min != area.Min {
		t.Fatalf("preview must start at the canvas origin at 1×: bounds %v, scale %d", start, scale)
	}
	end := roomGeometryAtZoom(area, layout, image.Pt(1000, 1000), scale)
	if scale != 1 || end.Max != area.Max {
		t.Fatalf("panning must reveal the far edge at 1×: bounds %v, scale %d", end, scale)
	}
}

func TestTileRemovalPreservesRoomPreviewReferences(t *testing.T) {
	project := tile.NewProject()
	project.Tiles = []tile.Tile{{}, {1}, {2}}
	view := editor{project: project, previewLayout: [][]int{{2}}, selectedTile: 1}
	if err := view.removeTiles([]int{1}); err == nil {
		t.Fatal("standalone removal would have changed the external preview")
	}
	view.embedded = true
	if err := view.removeTiles([]int{2}); err == nil {
		t.Fatal("embedded removal would have deleted a preview tile")
	}
	if len(view.project.Tiles) != 3 || view.previewLayout[0][0] != 2 || view.dirty {
		t.Fatal("a blocked removal edited the project")
	}
	if err := view.removeTiles([]int{1}); err != nil {
		t.Fatal(err)
	}
	if view.previewLayout[0][0] != 1 || view.project.Tiles[1][0] != 2 || !view.dirty {
		t.Fatal("embedded preview did not retain its tile")
	}
}
