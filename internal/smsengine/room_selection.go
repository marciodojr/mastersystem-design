package smsengine

import (
	"image"

	"maps"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (w *workspace) updateRoomSelection(cursor image.Point, layout mapLayout, clicked, pressed bool) bool {
	room := &w.room
	if anchor := room.selectionAnchor; anchor != nil {
		cell, valid := room.cellAt(cursor)
		room.selectionDropValid = valid
		if !valid || cell != *anchor {
			room.dragLeftAnchor = true
		}
		if valid {
			room.selectionDelta = cell.Sub(*anchor)
		}
		if !pressed {
			// A click inside a copied block picks a paste destination.
			// Wait for release so a drag still moves the entire selection.
			clip := &room.region.clipboard
			if valid && !room.dragLeftAnchor && len(room.selection) > 1 && clip.replaceArtwork && clip.scenery == room.selectionScenery {
				room.selectionStart = cell
				room.selectionBefore = nil
				room.selectRectangle(cell)
			} else if valid {
				if err := room.moveSelectedTiles(room.selectionDelta); err != nil {
					w.warn(err)
				}
			}
			room.cancelSelectionMove()
		}
		return true
	}
	if !pressed {
		room.selectionDragging = false
		room.selectionBefore = nil
	}
	cell, valid := room.cellAt(cursor)
	if !valid {
		return false
	}
	if room.region.pending {
		if clicked {
			if err := room.pasteRegion(cell); err != nil {
				w.warn(err)
			}
		}
		return true
	}
	if clicked {
		add := ebiten.IsKeyPressed(ebiten.KeyShift)
		if !add && room.selection[cell] && room.included(cell) {
			room.selectionAnchor = &cell
			room.dragLeftAnchor = false
			room.selectionDropValid = true
			return true
		}
		room.selectionStart = cell
		room.selectionDragging = true
		room.selectionBefore = nil
		if add {
			room.selectionBefore = maps.Clone(room.selection)
		}
	}
	if room.selectionDragging && pressed {
		if room.region.single {
			cell = room.selectionStart
		}
		room.selectRectangle(cell)
	}
	return true
}

func (room *roomEditor) selectRectangle(end image.Point) {
	start := room.selectionStart
	room.region.attributes = [2]string{}
	room.selection = make(map[image.Point]bool)
	maps.Copy(room.selection, room.selectionBefore)
	for row := min(start.Y, end.Y); row <= max(start.Y, end.Y); row++ {
		for column := min(start.X, end.X); column <= max(start.X, end.X); column++ {
			position := image.Pt(column, row)
			if room.included(position) {
				room.selection[position] = true
			}
		}
	}
}

func (room *roomEditor) transformSelection(transform tilemap.Transform) {
	room.editSelection(func(cell *tilemap.Cell) {
		cell.Transform = cell.Transform.Then(transform)
	})
}

func (room *roomEditor) artworkCell(position image.Point) *tilemap.Cell {
	if room.selectionScenery {
		return room.Scenery[position.Y][position.X]
	}
	return &room.Visual[position.Y][position.X]
}

func (room *roomEditor) selectionCell(position image.Point) *tilemap.Cell {
	cell := room.artworkCell(position)
	if room.region.noVisual || cell == nil || !room.priorityArtworkVisible(cell.Priority) {
		return nil
	}
	return cell
}

func (room *roomEditor) selectionCount() int {
	count := 0
	for position := range room.selection {
		if room.included(position) {
			count++
		}
	}
	return count
}

func (room *roomEditor) editSelection(edit func(*tilemap.Cell)) {
	recorded := false
	for position := range room.selection {
		if cell := room.selectionCell(position); cell != nil {
			next := *cell
			edit(&next)
			if next != *cell {
				if !recorded {
					room.recordEdit()
					recorded = true
				}
				*cell = next
			}
		}
	}
}

func (room *roomEditor) clearSelection() {
	room.region.attributes = [2]string{}
	room.selection = nil
	room.selectionBefore = nil
	room.selectionDragging = false
	room.cancelSelectionMove()
}

func (room *roomEditor) cancelSelectionMove() {
	room.region.pending = false
	room.selectionAnchor = nil
	room.selectionDelta = image.Point{}
	room.selectionDropValid = false
}

func (room *roomEditor) selectionAttribute(valueAt func(*tilemap.Cell) int) int {
	value := -2
	for position := range room.selection {
		if cell := room.selectionCell(position); cell != nil {
			next := valueAt(cell)
			if value >= 0 && value != next {
				return -1
			}
			value = next
		}
	}
	return value
}
