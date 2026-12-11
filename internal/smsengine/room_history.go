package smsengine

import (
	"image"
	"image/color"
	"maps"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const roomHistoryLimit = 64

func roomHistoryButtons(toolbar ui.EditorToolbar) (image.Rectangle, image.Rectangle) {
	return toolbar.Right(1), toolbar.Right(0)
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
	room.history.undo, room.history.redo = nil, nil
}

func (room *roomEditor) forgetDefinitionHistory(id string) {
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
	room.selectedEntity, room.moveEntity, room.hasInspected = "", false, false
	room.dirty = history.current != history.saved
	room.redraw, room.confirmDiscard = true, false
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
	room.menu = noRoomMenu
	return true
}

func (w *workspace) drawRoomHistory(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	undo, redo := roomHistoryButtons(toolbar)
	for i, rect := range [...]image.Rectangle{undo, redo} {
		canEdit := len(w.room.history.undo) > 0
		if i == 1 {
			canEdit = len(w.room.history.redo) > 0
		}
		state := ui.ButtonDisabled
		if canEdit {
			state = ui.ButtonDefault
		}
		theme.DrawIconButton(screen, w.face.Source, rect, [...]string{"Undo", "Redo"}[i], state,
			func(x, y float32, tint color.Color) { drawHistoryArrow(screen, x, y, i == 1, tint) })
	}
}

func drawHistoryArrow(screen *ebiten.Image, x, y float32, redo bool, tint color.Color) {
	direction := float32(1)
	if redo {
		direction = -1
	}
	line := func(x1, y1, x2, y2 float32) {
		const scale = ui.ButtonIconSize / 14.0
		vector.StrokeLine(screen, x+x1*direction*scale, y+y1*scale, x+x2*direction*scale, y+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	startX, startY := float32(-6), float32(-2)
	line(startX, startY, -2, -6)
	line(startX, startY, -2, 2)
	lastX, lastY := startX, startY
	for i := 1; i <= 12; i++ {
		angle := math.Pi - float64(i)*math.Pi*1.4/12
		nextX, nextY := float32(6*math.Cos(angle)), float32(-2-6*math.Sin(angle))
		line(lastX, lastY, nextX, nextY)
		lastX, lastY = nextX, nextY
	}
}
