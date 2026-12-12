package tileeditor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// ButtonCatalog renders the editor's production controls with an in-memory tile.
func (view *View) ButtonCatalog(screen *ebiten.Image) []ui.ButtonGroup {
	editor := *view.editor
	editor.selectMode(tileModeEditor)
	editor.previewLayout = [][]int{{0}}
	groups := []ui.ButtonGroup{
		{Name: "Tiles", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })},
	}
	if panel := generatedTileTransforms; len(panel.Controls) > 0 {
		panel.Visible = true
		groups = append(groups, ui.ButtonGroup{Name: "Tile transforms", Samples: ui.CaptureButtons(func() {
			editor.drawTileTransforms(screen, editor.layout(), panel)
		})})
	}
	editor.embedded = false
	groups = append(groups, ui.ButtonGroup{Name: "Tiles · Standalone", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	editor.embedded = true
	editor.openGeneration()
	if editor.generation.open {
		groups = append(groups, ui.ButtonGroup{Name: "Tile Generator", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
		editor.embedded = false
		groups = append(groups, ui.ButtonGroup{Name: "Tile Generator · Standalone", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
		editor.embedded = true
		editor.generateVisual(3, 0, 0, 42)
		groups = append(groups, ui.ButtonGroup{Name: "Tile Generator · Hazard", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	}
	editor.generation.open = false
	editor.setLibrary = tileSetLibraryPanel{open: true, preview: tile.NewProject(), name: "Sample set"}
	groups = append(groups, ui.ButtonGroup{Name: "Tile Library · Browse", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	editor.setLibrary.publish = true
	editor.selectLocalTileSet(editor.project.SetForSlot(0))
	groups = append(groups, ui.ButtonGroup{Name: "Tile Library · Publish", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	return groups
}
