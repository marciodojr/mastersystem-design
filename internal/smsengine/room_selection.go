package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"maps"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (w *workspace) updateRoomSelection(cursor image.Point, layout mapLayout, clicked, pressed bool) bool {
	room := &w.room
	if anchor := room.selectionAnchor; anchor != nil {
		cell, valid := room.cellAt(cursor)
		room.selectionDropValid = valid
		if valid {
			room.selectionDelta = cell.Sub(*anchor)
		}
		if !pressed {
			if valid {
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
	if clicked {
		switch {
		case cursor.In(layout.contextButton(1)):
			room.clearSelection()
			return true
		}
		switch {
		case cursor.In(layout.selectionAttribute(0)):
			palette := nextTileAttribute(room.selectionAttribute(func(cell *tilemap.Cell) int { return int(cell.Palette) }))
			room.editSelection(func(cell *tilemap.Cell) { cell.Palette = uint8(palette) })
			return true
		case cursor.In(layout.selectionAttribute(1)):
			priority := nextTileAttribute(room.selectionAttribute(func(cell *tilemap.Cell) int { return priorityValue(cell.Priority) }))
			room.editSelection(func(cell *tilemap.Cell) { cell.Priority = priority == 1 })
			return true
		}
		for i, transform := range roomTransforms {
			if cursor.In(layout.selectionControl(i)) {
				room.transformSelection(transform.value)
				return true
			}
		}
	}
	cell, valid := room.cellAt(cursor)
	if !valid {
		return false
	}
	if clicked {
		add := ebiten.IsKeyPressed(ebiten.KeyShift)
		if !add && room.selection[cell] && room.selectionCell(cell) != nil {
			room.selectionAnchor = &cell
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
		room.selectRectangle(cell)
	}
	return true
}

func (room *roomEditor) selectRectangle(end image.Point) {
	start := room.selectionStart
	room.selection = make(map[image.Point]bool)
	maps.Copy(room.selection, room.selectionBefore)
	for row := min(start.Y, end.Y); row <= max(start.Y, end.Y); row++ {
		for column := min(start.X, end.X); column <= max(start.X, end.X); column++ {
			position := image.Pt(column, row)
			if room.selectionCell(position) != nil {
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
	if cell == nil || !room.priorityArtworkVisible(cell.Priority) {
		return nil
	}
	return cell
}

func (room *roomEditor) selectionCount() int {
	count := 0
	for position := range room.selection {
		if room.selectionCell(position) != nil {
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
	room.selection = nil
	room.selectionBefore = nil
	room.selectionDragging = false
	room.cancelSelectionMove()
}

func (room *roomEditor) cancelSelectionMove() {
	room.selectionAnchor = nil
	room.selectionDelta = image.Point{}
	room.selectionDropValid = false
}

func (room *roomEditor) moveSelectedTiles(delta image.Point) error {
	if delta == (image.Point{}) {
		return nil
	}
	sources := make(map[image.Point]tilemap.Cell)
	for position := range room.selection {
		if cell := room.selectionCell(position); cell != nil {
			destination := position.Add(delta)
			if !destination.In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) {
				return fmt.Errorf("the selection would extend outside the map")
			}
			if target := room.artworkCell(destination); target != nil && *target != (tilemap.Cell{}) && !room.priorityArtworkVisible(target.Priority) {
				return fmt.Errorf("destination (%d, %d) contains hidden artwork", destination.X, destination.Y)
			}
			sources[position] = *cell
		}
	}
	if len(sources) == 0 {
		return nil
	}
	room.recordEdit()
	for position := range sources {
		if room.selectionScenery {
			room.Scenery[position.Y][position.X] = nil
		} else {
			room.Visual[position.Y][position.X] = tilemap.Cell{}
		}
	}
	room.selection = make(map[image.Point]bool, len(sources))
	for position, cell := range sources {
		destination := position.Add(delta)
		if room.selectionScenery {
			room.Scenery[destination.Y][destination.X] = &cell
		} else {
			room.Visual[destination.Y][destination.X] = cell
		}
		room.selection[destination] = true
	}
	return nil
}

func (layout mapLayout) selectionControl(index int) image.Rectangle {
	return layout.tileControl(layout.contextButton(2).Min, index)
}

func (layout mapLayout) selectionAttribute(index int) image.Rectangle {
	return layout.selectionControl(5 - index)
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

func nextTileAttribute(value int) int {
	if value == 1 {
		return 0
	}
	return 1
}

func (w *workspace) drawSelectionContext(screen *ebiten.Image, layout mapLayout) {
	w.button(screen, layout.contextButton(1), "Clear selection", false)
	w.drawMapTransformButtons(screen, layout.selectionControl)
	graphics, _ := w.tiles.Snapshot()
	palette := w.room.selectionAttribute(func(cell *tilemap.Cell) int { return int(cell.Palette) })
	priority := w.room.selectionAttribute(func(cell *tilemap.Cell) int { return priorityValue(cell.Priority) })
	w.drawPaletteButton(screen, layout.selectionAttribute(0), palette, graphics.Palette)
	w.drawPriorityButton(screen, layout.selectionAttribute(1), priority)
	y := layout.selectionControl(5).Max.Y + 16
	x := layout.context.X
	w.label(screen, fmt.Sprintf("%d selected", w.room.selectionCount()), x, y, theme.Text)
	w.label(screen, "Drag selected tiles to move them", x, y+24, theme.SecondaryText)
	w.label(screen, "Shift + click or drag to add", x, y+46, theme.SecondaryText)
}

func (room *roomEditor) drawSelection(screen *ebiten.Image, origin image.Point) {
	if room.tool != selectCells {
		return
	}
	size := room.cellSize()
	offset := image.Point{}
	if room.selectionAnchor != nil && room.selectionDropValid {
		offset = room.selectionDelta
	}
	for position := range room.selection {
		at := origin.Add(position.Add(offset).Mul(size))
		if room.selectionCell(position) != nil && (image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}).Overlaps(room.bounds) {
			vector.FillRect(screen, float32(at.X), float32(at.Y), float32(size), float32(size), color.NRGBA{R: 183, G: 183, B: 183, A: 118}, false)
		}
	}
}
