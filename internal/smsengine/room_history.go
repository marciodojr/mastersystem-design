package smsengine

import (
	"image"

	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const roomHistoryLimit = 64

func (room *roomEditor) historyButtons(toolbar ui.EditorToolbar) (image.Rectangle, image.Rectangle) {
	if room.Visual == nil {
		return toolbar.CenteredButton(0, 2), toolbar.CenteredButton(1, 2)
	}
	return generatedMapToolbar.controlBounds(toolbar, "undo"), generatedMapToolbar.controlBounds(toolbar, "redo")
}

type roomSnapshot struct {
	layers    tilemap.Layers
	selection map[image.Point]bool
	revision  uint64
}

type roomHistory struct {
	undo, redo     []roomSnapshot
	current, next  uint64
	saved          uint64
	strokeRecorded bool
}

func (room *roomEditor) snapshot() roomSnapshot {
	var layers tilemap.Layers
	if room.Visual != nil {
		layers = tilemap.NewLayers()
		for row, cells := range room.Visual {
			copy(layers.Visual[row], cells)
			copy(layers.Environment[row], room.Environment[row])
			for column, cell := range room.Scenery[row] {
				if cell != nil {
					entry := *cell
					layers.Scenery[row][column] = &entry
				}
			}
		}
		layers.Placements = slices.Clone(room.Placements)
	}
	return roomSnapshot{layers, maps.Clone(room.selection), room.history.current}
}

func (room *roomEditor) recordEdit() {
	history := &room.history
	if len(history.undo) == roomHistoryLimit {
		history.undo = slices.Delete(history.undo, 0, 1)
	}
	history.undo = append(history.undo, room.snapshot())
	history.redo = nil
	room.newRevision()
}

func (room *roomEditor) newRevision() {
	room.history.next++
	room.history.current = room.history.next
	room.markDirty()
}

func (room *roomEditor) recordStroke() {
	if room.history.strokeRecorded {
		// Draw may have refreshed the preview since the previous cell.
		room.markDirty()
		return
	}
	room.recordEdit()
	room.history.strokeRecorded = true
}

func (room *roomEditor) clearHistory() {
	room.region.clipboard = regionData{}
	room.region.pending = false
	room.history.undo, room.history.redo = nil, nil
}

func (room *roomEditor) forgetDefinitionHistory(id string) {
	for _, p := range room.region.clipboard.placements {
		if placementDefinition(p) == id {
			room.region.clipboard = regionData{}
			room.region.pending = false
			break
		}
	}
	for _, stack := range [][]roomSnapshot{room.history.undo, room.history.redo} {
		for _, snapshot := range stack {
			for _, placement := range snapshot.layers.Placements {
				if placement.DefinitionID == id {
					room.clearHistory()
					return
				}
			}
		}
	}
}

func (room *roomEditor) restoreHistory(redo bool) {
	history := &room.history
	from, to := &history.undo, &history.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return
	}
	last := len(*from) - 1
	state := (*from)[last]
	*to = append(*to, room.snapshot())
	*from = slices.Delete(*from, last, last+1)
	room.clearSelection()
	room.Layers, room.selection, history.current = state.layers, state.selection, state.revision
	room.entities.mode = ""
	room.selectedEntity, room.moveEntity, room.hasInspected = "", false, false
	room.dirty = history.current != history.saved
	room.redraw = true
}

func (room *roomEditor) updateHistoryShortcut() bool {
	if !(ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return false
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyZ):
		room.restoreHistory(ebiten.IsKeyPressed(ebiten.KeyShift))
	case inpututil.IsKeyJustPressed(ebiten.KeyY):
		room.restoreHistory(true)
	default:
		return false
	}

	return true
}

func (w *workspace) drawRoomHistory(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	undo, redo := w.room.historyButtons(toolbar)
	for i, rect := range [...]image.Rectangle{undo, redo} {
		canEdit := len(w.room.history.undo) > 0
		if i == 1 {
			canEdit = len(w.room.history.redo) > 0
		}
		w.drawHistoryButton(screen, rect, i == 1, canEdit)
	}
}

func (w *workspace) drawHistoryButton(screen *ebiten.Image, rect image.Rectangle, redo, enabled bool) {
	state := ui.ButtonDisabled
	if enabled {
		state = ui.ButtonDefault
		if w.drawCursor(screen).In(rect) {
			state = ui.ButtonHovered
		}
	}
	label := "Undo"
	if redo {
		label = "Redo"
	}
	if w.tab == tilesTab && w.tiles != nil {
		label = w.tiles.HistoryLabel(redo)
	}
	theme.DrawHistoryButton(screen, w.face.Source, rect, ui.IconOnly, label, redo, state)
}
