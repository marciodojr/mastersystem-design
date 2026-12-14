package tiles

import (
	"errors"
	"slices"

	editorview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// HistoryState owns the tile data and preview layout for one editor edit.
type HistoryState struct {
	Project  tile.Project
	layout   [][]int
	selected int
}

func (view *View) EditRevision() uint64 { return view.editRevision }

func (view *View) CaptureHistory() HistoryState {
	return (HistoryState{view.project, view.previewLayout, view.selectedTile}).clone()
}

func (state HistoryState) clone() HistoryState {
	project := state.Project.Clone()
	layout := slices.Clone(state.layout)
	for i := range layout {
		layout[i] = slices.Clone(layout[i])
	}
	return HistoryState{project, layout, state.selected}
}

func (view *View) RestoreHistory(state HistoryState) {
	if commit, err := view.PrepareRestore(state); err == nil {
		commit(false)
	}
}

// PrepareRestore validates and owns the target before a workspace transaction
// changes any references. Call the returned commit last to notify observers.
func (view *View) PrepareRestore(state HistoryState) (func(saved bool), error) {
	if view.state == disposed || view.changes.Delivering() || view.gesture.Active() {
		return nil, errors.New("tile editor is busy or closed")
	}
	if err := state.Project.Validate(); err != nil {
		return nil, err
	}
	if len(state.layout) > 0 {
		if _, err := validatePreviewLayout(state.layout); err != nil {
			return nil, err
		}
	}
	state = state.clone()
	state.Project.EnsureCatalog()
	return func(saved bool) {
		sameRegion := view.selectedTile == state.selected && view.project.Catalog != nil && state.Project.Catalog != nil && slices.Equal(view.project.Catalog.Slots, state.Project.Catalog.Slots)

		view.project, view.previewLayout, view.selectedTile = state.Project, state.layout, state.selected
		view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
		if !sameRegion {
			view.tileFilter = editorview.TileSetFilter{}
			view.resetArt()
		}
		view.showRoom = view.showRoom && len(view.previewLayout) > 0
		view.setModified(!saved)
	}, nil
}
