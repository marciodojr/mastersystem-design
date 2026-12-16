package tiles

import (
	"errors"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (view *View) EditRevision() uint64 { return view.editRevision }

func (view *View) CaptureHistory() history.TileState {
	return (history.TileState{Project: view.project, Layout: view.previewLayout, Selected: view.selectedTile}).Clone()
}

func (view *View) RestoreHistory(state history.TileState) {
	if commit, err := view.PrepareRestore(state); err == nil {
		commit(false)
	}
}

// PrepareRestore validates and owns the target before a workspace transaction
// changes any references. Call the returned commit last to notify observers.
func (view *View) PrepareRestore(state history.TileState) (func(saved bool), error) {
	if view.state == disposed || view.changes.Delivering() || view.gesture.Active() {
		return nil, errors.New("tile editor is busy or closed")
	}
	if err := state.Project.Validate(); err != nil {
		return nil, err
	}
	if len(state.Layout) > 0 {
		if _, err := validatePreviewLayout(state.Layout); err != nil {
			return nil, err
		}
	}
	state = state.Clone()
	if err := state.Project.EnsureSheets(); err != nil {
		return nil, err
	}
	return func(saved bool) {
		view.project, view.previewLayout, view.selectedTile = state.Project, state.Layout, state.Selected
		view.tabs.prune(view.project)
		view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
		if view.sheet != nil {
			view.reloadSheet()
		}
		if view.sheet == nil {
			view.chooseSet(view.project.SetForSlot(view.selectedTile).ID)
		}
		view.showRoom = view.showRoom && len(view.previewLayout) > 0
		view.setModified(!saved)
	}, nil
}
