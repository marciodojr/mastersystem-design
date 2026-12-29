package maps

import (
	"image"
	"maps"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (w *Editor) updateRoomSelection(cursor image.Point, layout Layout, clicked, pressed bool) bool {
	room := &w.Room
	if anchor := room.selectionAnchor; anchor != nil {
		cell, valid := room.CellAt(cursor)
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
			clip := &room.Region.Clipboard
			if valid && !room.dragLeftAnchor && len(room.Selection) > 1 && clip.replaceArtwork && clip.targets == room.targets() {
				room.SelectionStart = cell
				room.selectionBefore = nil
				room.SelectRectangle(cell)
			} else if valid {
				if err := room.MoveSelectedTiles(room.selectionDelta); err != nil {
					w.Warn(err)
				}
			}
			room.CancelSelectionMove()
		}
		return true
	}
	cell, valid := room.CellAt(cursor)
	if !pressed {
		// Include the release cell even on a drag shorter than one update.
		if room.selectionDragging && valid && !room.Region.single {
			room.SelectRectangle(cell)
		}
		room.selectionDragging = false
		room.selectionOriginal = nil
		room.selectionBefore = nil
	}
	if !valid {
		return false
	}
	if room.Region.Pending {
		if clicked {
			if err := room.PasteRegion(cell); err != nil {
				w.Warn(err)
			}
		}
		return true
	}
	if clicked {
		add := w.Events.Held("map.add_selection")
		if !add && room.Selection[cell] && room.included(cell) {
			room.selectionAnchor = &cell
			room.dragLeftAnchor = false
			room.selectionDropValid = true
			return true
		}
		room.SelectionStart = cell
		room.selectionOriginal = room.Selection
		room.selectionDragging = true
		room.selectionBefore = nil
		if add {
			room.selectionBefore = maps.Clone(room.Selection)
		}
	}
	if room.selectionDragging && pressed {
		if room.Region.single {
			cell = room.SelectionStart
		}
		room.SelectRectangle(cell)
	}
	return true
}

func (room *Room) SelectRectangle(end image.Point) {
	start := room.SelectionStart
	room.Region.Attributes = [2]string{}
	room.Selection = make(map[image.Point]bool)
	maps.Copy(room.Selection, room.selectionBefore)
	for row := min(start.Y, end.Y); row <= max(start.Y, end.Y); row++ {
		for column := min(start.X, end.X); column <= max(start.X, end.X); column++ {
			position := image.Pt(column, row)
			if room.included(position) {
				room.Selection[position] = true
			}
		}
	}
}

func (room *Room) transformSelection(transform tilemap.Transform) {
	room.editSelection(func(cell *tilemap.Cell) {
		cell.Transform = cell.Transform.Then(transform)
	})
}

func (room *Room) artworkCell(position image.Point) *tilemap.Cell {
	if room.SelectionScenery {
		return room.Scenery[position.Y][position.X]
	}
	return &room.Visual[position.Y][position.X]
}

func (room *Room) SelectionCell(position image.Point) *tilemap.Cell {
	cell := room.artworkCell(position)
	if room.Region.NoVisual || cell == nil || !room.priorityArtworkVisible(cell.Priority) {
		return nil
	}
	return cell
}

func (room *Room) SelectionCount() int {
	count := 0
	for position := range room.Selection {
		if room.included(position) {
			count++
		}
	}
	return count
}

func (room *Room) editSelection(edit func(*tilemap.Cell)) {
	recorded := false
	for position := range room.Selection {
		if cell := room.SelectionCell(position); cell != nil {
			next := *cell
			edit(&next)
			if next != *cell {
				if !recorded {
					room.RecordEdit()
					recorded = true
				}
				*cell = next
			}
		}
	}
}

func (room *Room) ClearSelection() {
	room.Region.Attributes = [2]string{}
	room.Selection = nil
	room.selectionBefore = nil
	room.selectionDragging = false
	room.selectionOriginal = nil
	room.CancelSelectionMove()
}

func (room *Room) CancelSelectionMove() {
	room.Region.Pending = false
	room.selectionAnchor = nil
	room.selectionDelta = image.Point{}
	room.selectionDropValid = false
}

func (room *Room) selectionAttribute(valueAt func(*tilemap.Cell) int) int {
	value := -2
	for position := range room.Selection {
		if cell := room.SelectionCell(position); cell != nil {
			next := valueAt(cell)
			if value >= 0 && value != next {
				return -1
			}
			value = next
		}
	}
	return value
}
