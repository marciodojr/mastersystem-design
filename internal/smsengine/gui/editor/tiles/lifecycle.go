package tiles

import "github.com/marciodojr/mastersystem-design/internal/command"

type viewState uint8

const (
	prepared viewState = iota
	active
	inactive
	disposed
)

// Active reports whether this view can accept input.
func (v *View) Active() bool { return v.state == active }

// Activate enters the default mode once and resumes the same session thereafter.
func (v *View) Activate() {
	if v.state == disposed || v.state == active {
		return
	}
	first := v.state == prepared
	v.state = active
	if first && generatedDefaultTileMode != tileModeEditor {
		v.selectMode(generatedDefaultTileMode)
	}
	if v.setName != nil {
		v.setName.field.Focus(v.setName.name)
	}
}

// Deactivate releases input capture without discarding completed edits or drafts.
func (v *View) Deactivate() {
	if !v.Active() {
		return
	}
	v.state = inactive
	v.endArrangement()
	v.CancelGesture()
	v.releaseInput()
	v.CancelRemoval()
	if v.setName != nil {
		v.setName.field.Blur()
	}
}

// Dispose permanently detaches the host and frees session-owned panel resources.
func (v *View) Dispose() {
	if v.state == disposed {
		return
	}
	if v.changes != nil {
		v.changes.Close()
	}
	v.notify = nil
	v.recordSearch = nil
	v.recordDraft = nil
	v.Deactivate()
	v.groups.Dispose()
	v.groups = groupBrowser{}
	v.sheet = nil
	v.state = disposed
	v.remapTiles = nil
	v.commands = command.Registry[*editorLayout]{}
	for i := len(v.module.factories) - 1; i >= 0; i-- {
		if release := v.panels[v.module.factories[i].ID].dispose; release != nil {
			release()
		}
	}
	v.panels = nil
	v.tileSession = tileSession{}
}

// CancelGeneratorStroke abandons only an unfinished draft placement on focus loss.
func (v *View) CancelGeneratorStroke() bool {
	if !v.generation.stroke.Active() {
		return false
	}
	v.generation.stroke.Cancel()
	return true
}

// CancelGesture releases an unfinished canvas edit when a host modal takes input.
func (v *View) CancelGesture() {
	v.generation.stroke.Cancel()
	v.generation.inspector.menuID = ""
	v.resizeDrag = resizeDrag{}
	v.cancelStroke()
	v.colors.choices.open = false
	v.cancelSheetPreview()
}

// A host prompt and the preview's Cancel button must return the same draft.
func (e *editor) cancelSheetPreview() {
	if e.sheet == nil || e.sheet.pending == nil {
		return
	}
	e.confirmDialog.Open = false
	if draft := e.sheet.pendingPrefix; draft != nil {
		e.setName = draft
	}
	if e.sheet.boundsPreview {
		e.report("Bounds unchanged.", false)
	}
	e.reloadSheet()
}

// CommitGesture finishes a stroke before the host snapshots the project for Save.
func (v *View) CommitGesture() { v.gesture.Release() }
