package maps

import (
	"image"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (room *Room) HistoryButtons(toolbar ui.EditorToolbar) (image.Rectangle, image.Rectangle) {
	if room.Visual == nil {
		return toolbar.CenteredButton(0, 2), toolbar.CenteredButton(1, 2)
	}
	return Toolbar.ControlBounds(toolbar, "undo"), Toolbar.ControlBounds(toolbar, "redo")
}

type Snapshot struct {
	// An allocating stroke owns the sheet change as well as the painted cells.
	PrepareAllocation func(redo bool) (func(), error)
	Layers            tilemap.Layers
	selection         map[image.Point]bool
	Revision          uint64
}

type roomHistory struct {
	edit.History[Snapshot]
	StrokeRecorded bool
}

func (room *Room) Snapshot() Snapshot {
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
	return Snapshot{Layers: layers, selection: maps.Clone(room.Selection), Revision: room.History.Position()}
}

func (room *Room) RecordEdit() {
	room.History.Record(room.Snapshot())
	room.MarkDirty()
}

func (room *Room) NewRevision() {
	room.History.Advance()
	room.MarkDirty()
}

func (room *Room) recordStroke() {
	if room.History.StrokeRecorded {
		// Draw may have refreshed the preview since the previous cell.
		room.MarkDirty()
		return
	}
	room.RecordEdit()
	room.History.StrokeRecorded = true
}

func (room *Room) ClearHistory() {
	room.Region.Clipboard = regionData{}
	room.Region.Pending = false
	room.History.Clear()
	room.History.StrokeRecorded = false
}

func (room *Room) ForgetDefinitionHistory(id string) {
	for _, p := range room.Region.Clipboard.placements {
		if p.DefinitionID == id {
			room.Region.Clipboard = regionData{}
			room.Region.Pending = false
			break
		}
	}
	if room.History.Any(func(snapshot Snapshot) bool {
		for _, placement := range snapshot.Layers.Placements {
			if placement.DefinitionID == id {
				return true
			}
		}
		return false
	}) {
		room.ClearHistory()
	}
}

func (room *Room) RestoreHistory(redo bool) {
	room.moveHistory(redo, nil)
}

func (room *Room) moveHistory(redo bool, w *Editor) error {
	return room.History.Move(redo, func(state Snapshot) (Snapshot, func(), error) {
		if w != nil && w.RoomCount() > 1 && state.Layers.Visual == nil {
			return Snapshot{}, nil, edit.ErrHistoryConflict
		}
		inverse := room.Snapshot()
		var install func()
		if state.PrepareAllocation != nil {
			var err error
			install, err = state.PrepareAllocation(redo)
			if err != nil {
				return Snapshot{}, nil, err
			}
			inverse.PrepareAllocation = state.PrepareAllocation
		}
		return inverse, func() {
			room.ClearSelection()
			room.Layers, room.Selection = state.Layers, state.selection
			room.Entities.mode = ""
			room.SelectedEntity, room.MoveEntity, room.hasInspected = "", false, false
			room.Dirty = room.History.Dirty()
			room.Redraw = true
			if install != nil {
				install()
			}
		}, nil
	})
}

func MapHistoryCommand(redo bool) string {
	if redo {
		return Toolbar.controlAction("redo")
	}
	return Toolbar.controlAction("undo")
}

func (w *Editor) updateHistoryShortcut() bool {
	if w.Events.Left.Down {
		return false
	}
	redo, ok := w.Events.HistoryShortcut()
	if ok {
		w.ExecuteMap(MapHistoryCommand(redo))
	}
	return ok
}

func (w *Editor) drawRoomHistory(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	undo, redo := w.Room.HistoryButtons(toolbar)
	for i, rect := range [...]image.Rectangle{undo, redo} {
		canEdit := w.Module.Commands.Enabled(MapHistoryCommand(i == 1))
		w.DrawHistoryButton(screen, rect, i == 1, canEdit, []string{"Undo", "Redo"}[i])
	}
}

func (w *Editor) RestoreMapHistory(redo bool) {
	if err := w.Room.moveHistory(redo, w); err != nil {
		w.Warn(err)
	}
}
