package soundeditor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// ButtonCatalog renders the production standalone Sound controls without playing audio.
func (view *View) ButtonCatalog() []ui.ButtonGroup {
	editor := *view.editor
	editor.monitor = monitorState{}
	editor.waves = waveformCache{}
	editor.player = nil
	editor.generation = generationPanel{}
	editor.embedded = false
	editor.Layout(width, height)
	editor.generation.open = false
	screen := ebiten.NewImage(width, height)
	defer screen.Dispose()
	groups := []ui.ButtonGroup{
		{Name: editorTitle, Samples: ui.CaptureButtons(func() { editor.Draw(screen) })},
	}
	editor.generateCues(0, 42)
	editor.generation.open = true
	groups = append(groups, ui.ButtonGroup{Name: generatorTitle, Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	editor.generation.curation.open = true
	editor.startPublishing()
	groups = append(groups, ui.ButtonGroup{Name: soundLabels["library"], Samples: ui.CaptureButtons(func() { editor.Draw(screen) })})
	editor.generation.curation = soundCuration{}
	editor.embedded = true
	toolbar, _ := ui.LayoutWorkspaceToolbar(screen.Bounds().Size())
	for _, generator := range []bool{false, true} {
		editor.generation.open = generator
		name := editorTitle
		if generator {
			name = generatorTitle
		}
		groups = append(groups, ui.ButtonGroup{Name: name + " · Workspace", Samples: ui.CaptureButtons(func() { editor.DrawToolbar(screen, toolbar, editor.cursor) })})
	}
	return groups
}
