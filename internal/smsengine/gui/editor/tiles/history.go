package tiles

import (
	"errors"
	"slices"

	editorview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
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
	state.Project.EnsureCatalog()
	return func(saved bool) {
		sameRegion := view.selectedTile == state.Selected && view.project.Catalog != nil && state.Project.Catalog != nil && slices.Equal(view.project.Catalog.Slots, state.Project.Catalog.Slots)

		view.project, view.previewLayout, view.selectedTile = state.Project, state.Layout, state.Selected
		view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
		if view.sheet != nil {
			view.reloadSheet()
			if view.sheet == nil {
				view.tileFilter = editorview.TileSetFilter{}
			}
		} else if !sameRegion {
			view.tileFilter = editorview.TileSetFilter{}
			view.resetArt()
		}
		view.showRoom = view.showRoom && len(view.previewLayout) > 0
		view.setModified(!saved)
	}, nil
}
