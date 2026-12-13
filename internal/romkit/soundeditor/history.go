package soundeditor

import (
	"errors"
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
	return HistoryState{cloneLibrary(state.library), state.effect, state.step}
}

func cloneLibrary(library sound.Library) sound.Library {
	library.Effects = slices.Clone(library.Effects)
	for i := range library.Effects {
		effect := &library.Effects[i]
		effect.Steps = slices.Clone(effect.Steps)
		for j := range effect.Steps {
			effect.Steps[j].Updates = slices.Clone(effect.Steps[j].Updates)
		}
	}
	return library
}

// Validate checks a history target before moving the project cursor.
func (state HistoryState) Validate() error {
	if err := state.library.Validate(); err != nil {
		return err
	}
	if state.effect < 0 || state.effect >= len(state.library.Effects) || state.step < 0 || state.step >= len(state.library.Effects[state.effect].Steps) {
		return errors.New("invalid sound history selection")
	}
	return nil
}

func (view *View) RestoreHistory(state HistoryState) {
	view.Deactivate()
	view.project = state.clone().library
	view.selectedEffect, view.selected = state.effect, state.step
	view.timeline = timelineState{}
	view.revealEffect()
	view.changed()
	if view.mode() == "library" && view.generation.curation.publish {
		view.startPublishing()
	}
}
