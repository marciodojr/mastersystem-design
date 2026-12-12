package tileeditor

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestModesKeepSelectionAndPreviewState(t *testing.T) {
	project := tile.NewProject()
	if err := project.CreateSet("Second"); err != nil {
		t.Fatal(err)
	}
	editor := editor{
		project: project, selectedTile: len(project.Tiles) - 1, selectedColor: 3,
		dirty: true, editRevision: 4, zoomStep: 3,
		tileSets: assetlibrary.Library{Dir: t.TempDir()},
	}
	if err := editor.tileSets.PublishTileSet("Test tiles", project); err != nil {
		t.Fatal(err)
	}
	editor.selectMode(tileModeLibrary)
	editor.selectLibraryTileSet(editor.setLibrary.entries[0])
	editor.setLibrary.query = "Test"
	editor.setLibrary.search()
	editor.setLibrary.name = "Custom import name"
	editor.setLibrary.previewZoom = 6
	editor.setLibrary.previewY = 25
	editor.setLibrary.focus = libraryName
	id := editor.setLibrary.entry.ID
	editor.selectMode(tileModeGenerator)
	editor.generation.selected = 2
	editor.generation.previewOffset = image.Pt(8, 16)
	editor.selectMode(tileModeEditor)
	if editor.selectedTile != len(project.Tiles)-1 || editor.selectedColor != 3 ||
		editor.zoomStep != 3 || !editor.dirty || editor.editRevision != 4 {
		t.Fatal("mode switches changed the pixel editor selection, zoom, or edit state")
	}
	editor.selectMode(tileModeGenerator)
	if editor.generation.selected != 2 || editor.generation.previewOffset != image.Pt(8, 16) {
		t.Fatal("mode switches lost the Generator selection or preview offset")
	}
	editor.selectMode(tileModeLibrary)
	panel := editor.setLibrary
	if panel.focus != noLibraryField || panel.query != "Test" || panel.entry.ID != id ||
		panel.name != "Custom import name" || panel.previewZoom != 6 || panel.previewY != 25 {
		t.Fatal("mode switches lost Library state or restored stale text focus")
	}
	if !editor.layout().browser.Empty() {
		t.Fatal("the Library must use the full canvas and inspector without a bottom browser")
	}
	editor.setLibrary.publish = true
	editor.selectLocalTileSet(editor.project.SetForSlot(editor.selectedTile))
	editor.setLibrary.name = "Custom publication name"
	editor.selectMode(tileModeEditor)
	editor.project.Tiles[editor.selectedTile][0] = 5
	editor.selectMode(tileModeLibrary)
	if editor.setLibrary.name != "Custom publication name" || editor.setLibrary.preview.Tiles[0][0] != 5 {
		t.Fatal("returning to Publish should keep the name and preview the current local set")
	}
}

func TestRepeatedCloseRequestsKeepUnsavedDialogOpen(t *testing.T) {
	editor := editor{project: tile.NewProject(), dirty: true}
	editor.confirmRemoval(false)
	for range 2 {
		if editor.RequestClose() || !editor.confirmDialog.Open || editor.removal != nil ||
			editor.confirmDialog.Title != "Unsaved tile changes" {
			t.Fatal("the window should stay open until the user confirms")
		}
	}
}

func TestTileTransformChangesOnlySelectedPattern(t *testing.T) {
	project := tile.NewProject()
	if err := project.CreateSet("Second"); err != nil {
		t.Fatal(err)
	}
	project.Tiles[0][0] = 2
	project.Tiles[1][0] = 3
	editor := editor{project: project, selectedTile: 1, size: image.Pt(minWidth, minHeight)}
	editor.transformTile(tilemap.FlipHorizontal)
	if editor.project.Tiles[0][0] != 2 || editor.project.Tiles[1][0] != 0 || editor.project.Tiles[1][7] != 3 ||
		editor.project.Palette != project.Palette || !editor.dirty || editor.editRevision != 1 {
		t.Fatal("transform did not apply one dirty edit to only the selected pattern")
	}
	layout := editor.layout()
	for i := range 4 {
		bounds := layout.tileTransformButton(i)
		if bounds.Empty() || !bounds.In(layout.inspector) || bounds.Overlaps(layout.swatch(0)) {
			t.Fatalf("transform button %d does not fit the minimum inspector: %v", i, bounds)
		}
	}
}
