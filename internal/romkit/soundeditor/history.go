package soundeditor

import (
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

type HistoryState struct {
	library      sound.Library
	effect, step int
}

func (view *View) EditRevision() uint64 { return view.editRevision }

func (view *View) CaptureHistory() HistoryState {
	return (HistoryState{view.project, view.selectedEffect, view.selected}).clone()
}

func (state HistoryState) clone() HistoryState {
	library := state.library
	library.Effects = slices.Clone(library.Effects)
	for i := range library.Effects {
		effect := &library.Effects[i]
		effect.Steps = slices.Clone(effect.Steps)
		for j := range effect.Steps {
			effect.Steps[j].Updates = slices.Clone(effect.Steps[j].Updates)
		}
	}
	return HistoryState{library, state.effect, state.step}
}

func (view *View) RestoreHistory(state HistoryState) {
	view.StopPreview()
	view.project = state.clone().library
	view.selectedEffect, view.selected = state.effect, state.step
	view.timeline = timelineState{}
	view.sliderDrag = nil
	view.revealEffect()
	view.changed()
	if view.mode() == "library" && view.generation.curation.publish {
		view.startPublishing()
	}
}
