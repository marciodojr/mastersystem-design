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
	bounds, scale := roomGeometry(roomPreviewArea, layout)
	if !editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, tile.Side*scale+1))) || editor.selectedTile != 1 {
		t.Fatal("expected the lower-left room cell to select tile slot 1")
	}
	editor.project.Tiles = editor.project.Tiles[:2]
	editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, 1)))
	if !editor.failed || editor.selectedTile != 1 {
		t.Fatal("a missing tile slot should report an error and preserve the selection")
	}
}
