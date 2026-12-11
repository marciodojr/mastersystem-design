package soundeditor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// ButtonCatalog renders the production standalone Sound controls without playing audio.
func (view *View) ButtonCatalog() []ui.ButtonGroup {
	editor := *view.editor
	editor.embedded = false
	screen := ebiten.NewImage(width, height)
	defer screen.Dispose()
	groups := []ui.ButtonGroup{
		{Name: "Sound", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })},
	}
	editor.generateCues(0, 42)
	editor.generation.open = true
	groups = append(groups, ui.ButtonGroup{Name: "Sound Generator", Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	return groups
}
