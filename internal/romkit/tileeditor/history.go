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
	sameRegion := view.selectedTile == state.selected && view.project.Catalog != nil && state.Project.Catalog != nil && slices.Equal(view.project.Catalog.Slots, state.Project.Catalog.Slots)
	state = state.clone()
	view.project, view.previewLayout, view.selectedTile = state.Project, state.layout, state.selected
	view.selectedTile = min(view.selectedTile, len(view.project.Tiles)-1)
	if !sameRegion {
		view.tileFilter = TileSetFilter{}
		view.resetArt()
	}
	view.showRoom = view.showRoom && len(view.previewLayout) > 0
	view.painting = false
	if view.setLibrary.open && view.setLibrary.publish {
		view.refreshLocalTileSet()
	}
	view.markDirty()
}

// Standalone windows have no workspace history owner.
type localHistory struct {
	pending    *HistoryState
	revision   uint64
	undo, redo []HistoryState
}

func (e *editor) beginHistory() {
	h := &e.history
	if h.pending == nil && StartsEdit() {
		state := (&View{e}).CaptureHistory()
		h.pending = &state
		h.revision = e.editRevision
	}
}

func (e *editor) finishHistory() {
	h := &e.history
	if h.pending == nil || mouseHeld() {
		return
	}
	if h.revision != e.editRevision {
		h.undo = append(h.undo, *h.pending)
		if len(h.undo) > 64 {
			h.undo = slices.Delete(h.undo, 0, 1)
		}
		h.redo = nil
	}
	h.pending = nil
}

func (e *editor) undoEdit(redo bool) {
	h := &e.history
	from, to := &h.undo, &h.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return
	}
	view := &View{e}
	*to = append(*to, view.CaptureHistory())
	i := len(*from) - 1
	view.RestoreHistory((*from)[i])
	*from = (*from)[:i]
	h.pending = nil
}
