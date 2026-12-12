package tileeditor

import (
	"slices"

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
	project := state.Project
	project.Tiles = slices.Clone(project.Tiles)
	if project.Catalog != nil {
		catalog := *project.Catalog
		catalog.Sets = slices.Clone(catalog.Sets)
		catalog.Slots = slices.Clone(catalog.Slots)
		project.Catalog = &catalog
	}
	layout := slices.Clone(state.layout)
	for i := range layout {
		layout[i] = slices.Clone(layout[i])
	}
	return HistoryState{project, layout, state.selected}
}

func (view *View) RestoreHistory(state HistoryState) {
	state = state.clone()
	view.project, view.previewLayout, view.selectedTile = state.Project, state.layout, state.selected
	view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
	view.tileFilter = TileSetFilter{}
	view.showRoom = view.showRoom && len(view.previewLayout) > 0
	view.painting = false
	if view.setLibrary.open && view.setLibrary.publish {
		view.refreshLocalTileSet()
	}
	view.markDirty()
}
