package sound

import (
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (view *View) EditRevision() uint64 { return view.editRevision }

func (view *View) CaptureHistory() history.SoundState {
	return (history.SoundState{Library: view.project, Effect: view.selectedEffect, Step: view.selected}).Clone()
}

func (view *View) RestoreHistory(state history.SoundState) {
	view.Deactivate()
	view.project = state.Clone().Library
	view.selectedEffect, view.selected = state.Effect, state.Step
	view.timeline = timelineState{}
	view.revealEffect()
	view.changed()
	if view.mode() == "library" && view.generation.curation.publish {
		view.startPublishing()
	}
}
