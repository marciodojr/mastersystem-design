package soundeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type toolbarAction struct {
	label  string
	active bool
	run    func()
}

func (e *editor) toolbarActions() []toolbarAction {
	if e.generation.open {
		return []toolbarAction{{label: "Back", run: e.closeGeneration}}
	}
	preview := "Preview"
	if e.player != nil {
		preview = "Stop"
	}
	actions := []toolbarAction{
		{label: "Generate", run: e.openGeneration},
		{label: preview, active: e.player != nil, run: e.togglePreview},
	}
	if !e.embedded {
		actions = append(actions,
			toolbarAction{label: "Save", active: e.dirty, run: e.save},
			toolbarAction{label: "Reopen", run: e.reopen},
			toolbarAction{label: "Export", active: true, run: e.exportAll})
	}
	return actions
}

// ToolbarActionCount reports the number of visible Sound actions.
func (e *editor) ToolbarActionCount() int { return len(e.toolbarActions()) }

func (e *editor) toolbarButton(toolbar ui.EditorToolbar, index, count int) image.Rectangle {
	if e.embedded {
		index, count = index+2, count+2
	}
	return toolbar.CenteredButton(index, count)
}

// DrawToolbar draws the secondary bar at native size, independently of the
// fitted Sound canvas in the integrated workspace.
func (e *editor) DrawToolbar(screen *ebiten.Image, toolbar ui.EditorToolbar, cursor image.Point) {
	if !e.embedded {
		ui.FillRect(screen, toolbar.Bounds, buttonTheme.Panel)
	}
	title := "Sound"
	if e.generation.open {
		title = "Generate audio"
	}
	ui.DrawLabel(screen, &text.GoTextFace{Source: e.face, Size: 22}, title,
		toolbar.Bounds.Min.Add(image.Pt(ui.PanelPadding, 10)), buttonTheme.Text)
	actions := e.toolbarActions()
	for index, action := range actions {
		bounds := e.toolbarButton(toolbar, index, len(actions))
		state := ui.ButtonDefault
		switch {
		case action.active:
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		buttonTheme.DrawActionButton(screen, e.face, bounds, action.label, state)
	}
}

// ClickToolbar handles a press in the native toolbar above the Sound surface.
func (e *editor) ClickToolbar(cursor image.Point, toolbar ui.EditorToolbar) {
	actions := e.toolbarActions()
	for index, action := range actions {
		if !cursor.In(e.toolbarButton(toolbar, index, len(actions))) {
			continue
		}
		if action.label != "Reopen" {
			e.confirmReopen = false
		}
		e.sliderDrag = nil
		if e.commitEdits() {
			action.run()
		}
		return
	}
}
