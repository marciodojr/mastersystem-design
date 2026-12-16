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
	v.refreshPreviews()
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
	v.checkSheet = nil
	v.patternUses = nil
	v.placeSheet = nil
	v.Deactivate()
	v.sheet = nil
	v.state = disposed
	v.tileLimit, v.remapTiles = nil, nil
	v.commands = command.Registry[*editorLayout]{}
	for i := len(v.module.factories) - 1; i >= 0; i-- {
		if release := v.panels[v.module.factories[i].ID].dispose; release != nil {
			release()
		}
	}
	v.panels = nil
	v.tileSession = tileSession{}
}

// CancelGesture releases an unfinished canvas edit when a host modal takes input.
func (v *View) CancelGesture() {
	v.cancelStroke()
	if v.sheet != nil && v.sheet.pending != nil {
		v.confirmDialog.Open = false
		v.reloadSheet()
	}
}

// CommitGesture finishes a stroke before the host snapshots the project for Save.
func (v *View) CommitGesture() { v.gesture.Release() }
