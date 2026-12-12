package soundeditor

//go:generate go run ../../uigen -all -root ../../..

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type soundControl struct{ action, label, icon string }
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
	if e.embedded {
		return editorTools
	}
	return slices.Concat(historyTools, editorTools, projectTools)
}

func (e *editor) runToolbarAction(action string) {
	if e.mode() == "library" {
		e.generation.curation.input.Blur()
		if e.generation.curation.pick == nil && action != "back" {
			return
		}
	}
	switch action {
	case "undo", "redo":
		e.restoreLocal(action == "redo")
	case "zoom_out", "zoom_in", "fit":
		e.zoomTimeline(action)
	case "restart", "step", "from", "channel":
		e.audition(action)
	case "loop":
		e.stop()
		e.effect().Loop = !e.effect().Loop
		e.changed()
	case "preview":
		if e.generation.open {
			e.preview(e.currentCue())
		} else {
			e.togglePreview()
		}
	case "back":
		e.closeGeneration()
	case "save":
		e.save()
	case "reopen":
		e.requestReopen()
	case "export":
		e.exportAll()
	}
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
		active := action.action == "loop" && e.effect().Loop || action.action == "export" || action.action == "save" && e.dirty
		if action.action == "preview" && e.playing() {
			action.label = soundLabels["stop"]
			action.icon = "Stop"
			active = true
		}
		state := ui.ButtonDefault
		switch {
		case e.mode() == "library" && e.generation.curation.pick == nil && action.action != "back":
			state = ui.ButtonDisabled
		case active:
			state = ui.ButtonSelected
		case cursor.In(bounds):
			state = ui.ButtonHovered
		}
		if action.action == "undo" || action.action == "redo" {
			redo := action.action == "redo"
			if redo && len(e.local.redo) == 0 || !redo && len(e.local.undo) == 0 {
				state = ui.ButtonDisabled
			}
			buttonTheme.DrawHistoryButton(screen, e.face, bounds, toolbar.Format, action.label, redo, state)
		} else {
			buttonTheme.DrawActionFormat(screen, e.face, bounds, toolbar.Format, action.label, action.icon, state)
		}
		if cursor.In(bounds) {
			buttonTheme.DrawToolbarHint(screen, e.face, toolbar, cursor, action.label)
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
		e.sliderDrag = nil
		if e.commitEdits() {
			e.runToolbarAction(action.action)
		}
		return
	}
}
