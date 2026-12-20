package tiles

import (
	"errors"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

// RestoresSheetFocus identifies edits that switch drawings as part of the operation.
func (view *View) RestoresSheetFocus() bool {
	return view.removal != nil || (view.setName != nil && view.setName.copyFrom != 0)
}

func (view *View) EditRevision() uint64 { return view.editRevision }

func (view *View) CaptureHistory() history.TileState {
	return (history.TileState{Project: view.project, Selected: view.selectedTile, Growth: view.growth}).Clone()
}

func (view *View) RestoreHistory(state history.TileState) {
	if commit, err := view.PrepareRestore(state); err == nil {
		commit(false)
	}
}

// PrepareRestore validates and owns the target before a workspace transaction
// changes any references. Call the returned commit last to notify observers.
func (view *View) PrepareRestore(state history.TileState) (func(saved bool), error) {
	return view.PrepareSheetRestore(state, 0)
}

// PrepareSheetRestore optionally focuses a specific sheet, including one
// with no hardware slot. Zero preserves the current tab when it survives.
func (view *View) PrepareSheetRestore(state history.TileState, focus tile.SetID) (func(saved bool), error) {
	if view.state == disposed || view.changes.Delivering() || view.gesture.Active() {
		return nil, errors.New("tile editor is busy or closed")
	}
	if err := state.Project.Validate(); err != nil {
		return nil, err
	}
	state = state.Clone()
	if err := state.Project.EnsureSheets(); err != nil {
		return nil, err
	}
	return func(saved bool) {
		view.project, view.selectedTile = state.Project, state.Selected
		view.growth = state.Growth
		view.tabs.prune(view.project)
		view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
		if view.sheet != nil {
			view.reloadSheet()
		}
		if focus != 0 && focus != view.ActiveSheet() {
			view.chooseSet(focus)
		}
		if view.sheet == nil {
			view.chooseSet(view.project.SetForSlot(view.selectedTile).ID)
		}
		view.setModified(!saved)
	}, nil
}
