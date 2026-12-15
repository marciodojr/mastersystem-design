package sound

//go:generate go run ../../../../uigen -all -root ../../../../..

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type soundControl struct{ action, label, icon, hint string }
type soundControls []soundControl

func (controls soundControls) actionAt(cursor image.Point, bounds func(int) image.Rectangle) string {
	for i, c := range controls {
		if cursor.In(bounds(i)) {
			return c.action
		}
	}
	return ""
}

func (e *editor) toolbarActions() soundControls {
	if e.generation.open {
		return generatorTools
	}
	return editorTools
}

func (e *editor) runToolbarAction(action string) {
	if e.mode() == "library" {
		e.generation.curation.input.Blur()
	}
	e.execute("tool", action)
}

// ToolbarActionCount reports the number of visible Sound actions.
func (e *editor) ToolbarActionCount() int { return len(e.toolbarActions()) }

func (e *editor) toolbarButton(toolbar ui.EditorToolbar, index, count int) image.Rectangle {
	return toolbar.CenteredButton(index+2, count+2)
}

// DrawToolbar draws the secondary bar at native size, independently of the
// fitted Sound canvas in the integrated workspace.
func (e *editor) DrawToolbar(screen *ebiten.Image, toolbar ui.EditorToolbar, cursor image.Point) {
	title := editorTitle
	if e.generation.open {
		title = generatorTitle
		if e.generation.curation.open {
			title = soundLabels["library"]
		}
	}
	ui.DrawLabel(screen, &text.GoTextFace{Source: e.face, Size: ui.TitleFontSize}, title,
		toolbar.Bounds.Min.Add(image.Pt(ui.PanelPadding, 10)), buttonTheme.Text)
	actions := e.toolbarActions()
	for index, action := range actions {
		bounds := e.toolbarButton(toolbar, index, len(actions))
		active := action.action == "loop" && e.effect().Loop
		if action.action == "preview" && e.playing() {
			action.label = soundLabels["stop"]
			action.icon = "Stop"
			active = true
		}
		state := ui.ButtonDefault
		switch {
		case !e.enabled("tool", action.action):
			state = ui.ButtonDisabled
		case active:
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		buttonTheme.DrawActionFormat(screen, e.face, bounds, toolbar.Format, action.label, action.icon, state)
		if cursor.In(bounds) {
			description := action.hint
			if description == "" || action.icon == "Stop" {
				description = action.label
			}
			ui.Hint(screen, bounds, interaction.Shortcut("sound."+action.action).Hint(description))
		}
	}
}

// ClickToolbar handles a press in the native toolbar above the Sound surface.
func (e *editor) ClickToolbar(cursor image.Point, toolbar ui.EditorToolbar) {
	actions := e.toolbarActions()
	for index, action := range actions {
		if !cursor.In(e.toolbarButton(toolbar, index, len(actions))) {
			continue
		}
		e.gesture.Release()
		if e.commitEdits() {
			e.runToolbarAction(action.action)
		}
		return
	}
}
