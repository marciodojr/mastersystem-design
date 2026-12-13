package smsengine

import (
	"image"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (room *roomEditor) historyButtons(toolbar ui.EditorToolbar) (image.Rectangle, image.Rectangle) {
	if room.Visual == nil {
		return toolbar.CenteredButton(0, 2), toolbar.CenteredButton(1, 2)
	}
	return generatedMapToolbar.controlBounds(toolbar, "undo"), generatedMapToolbar.controlBounds(toolbar, "redo")
}

type roomSnapshot struct {
	palette   *mapPaletteEdit
	layers    tilemap.Layers
	selection map[image.Point]bool
	revision  uint64
}

type roomHistory struct {
	edit.History[roomSnapshot]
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
	return roomSnapshot{layers: layers, selection: maps.Clone(room.selection), revision: room.history.Position()}
}

func (room *roomEditor) recordEdit() {
	room.history.Record(room.snapshot())
	room.markDirty()
}

func (room *roomEditor) newRevision() {
	room.history.Advance()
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
	room.history.Clear()
	room.history.strokeRecorded = false
}

func (room *roomEditor) forgetDefinitionHistory(id string) {
	for _, p := range room.region.clipboard.placements {
		if placementDefinition(p) == id {
			room.region.clipboard = regionData{}
			room.region.pending = false
			break
		}
	}
	if room.history.Any(func(snapshot roomSnapshot) bool {
		for _, placement := range snapshot.layers.Placements {
			if placement.DefinitionID == id {
				return true
			}
		}
		return false
	}) {
		room.clearHistory()
	}
}

func (room *roomEditor) restoreHistory(redo bool) {
	room.moveHistory(redo, nil)
}
func (room *roomEditor) moveHistory(redo bool, w *workspace) error {
	return room.history.Move(redo, func(state roomSnapshot) (roomSnapshot, func(), error) {
		if w != nil && w.roomCount() > 1 && state.palette == nil && state.layers.Visual == nil {
			return roomSnapshot{}, nil, errHistoryConflict
		}
		if state.palette != nil {
			if w == nil {
				return roomSnapshot{}, nil, errHistoryConflict
			}
			return w.prepareMapPalette(*state.palette)
		}
		return room.snapshot(), func() {
			room.clearSelection()
			room.Layers, room.selection = state.layers, state.selection
			room.entities.mode = ""
			room.selectedEntity, room.moveEntity, room.hasInspected = "", false, false
			room.dirty = room.history.Dirty()
			room.redraw = true
		}, nil
	})
}

func mapHistoryCommand(redo bool) string {
	if redo {
		return generatedMapToolbar.controlAction("redo")
	}
	return generatedMapToolbar.controlAction("undo")
}

func (w *workspace) updateHistoryShortcut() bool {
	if !(ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return false
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyZ):
		w.executeMap(mapHistoryCommand(ebiten.IsKeyPressed(ebiten.KeyShift)))
	case inpututil.IsKeyJustPressed(ebiten.KeyY):
		w.executeMap(mapHistoryCommand(true))
	default:
		return false
	}

	return true
}

func (w *workspace) drawRoomHistory(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	undo, redo := w.room.historyButtons(toolbar)
	for i, rect := range [...]image.Rectangle{undo, redo} {
		canEdit := w.mapModule.commands.Enabled(mapHistoryCommand(i == 1))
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
