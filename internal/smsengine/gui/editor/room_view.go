package editor

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	maxRoomZoom = ui.ZoomSteps
)

const (
	artOverlay = iota
	solidOverlay
	entityOverlay
	priorityOverlay
	paletteOverlay
	gameplayOverlay
	normalArtwork
	highArtwork
)

func (room *roomEditor) canvasStatus(cell image.Point, hover bool) string {
	tool := [...]string{"Base", "Scenery", "Solid", "Spawn", "Pickup", "Select"}[room.tool]
	if room.tool == paintSolid && room.env.operation == "inspect" {
		tool = "Inspect"
	}
	if room.tool == selectCells {
		if room.region.pending {
			tool = "Paste · click destination"
		} else {
			tool += fmt.Sprintf("  %d", room.selectionCount())
		}
	}
	if room.tool.layer() == 2 {
		switch {
		case room.moveEntity:
			tool = "Move · click destination"
		case room.entities.mode == "duplicate":
			tool = "Duplicate · click destination"
		case room.entities.mode == "remove":
			tool = "Remove"
		case room.entities.mode == "move":
			tool = "Move · choose instance"
		}
	}
	if !hover {
		return tool
	}
	status := fmt.Sprintf("%s    Cell %d,%d", tool, cell.X, cell.Y)
	if room.tool.layer() == 0 || room.tool == selectCells {
		pattern := &room.Visual[cell.Y][cell.X]
		if room.tool == paintScenery {
			pattern = room.Scenery[cell.Y][cell.X]
		} else if room.tool == selectCells {
			pattern = room.artworkCell(cell)
		}
		if pattern != nil {
			status += fmt.Sprintf("    Tile %d    P%d", pattern.Tile, pattern.Palette)
		}
	}
	return status
}

func (w *workspace) drawRoomViewport(screen *ebiten.Image, panel ui.CanvasPanel, graphics tile.Project) {
	room := &w.room
	title := fmt.Sprintf("%d × %d tiles    %d × %d px    %d×", tilemap.Columns, tilemap.Rows, tilemap.Columns*tile.Side, tilemap.Rows*tile.Side, room.Zoom)
	cell, hover := room.CellAt(w.drawCursor(screen))
	hover = hover && !room.pickerFilter.Open && !room.Scroll.Dragging()
	view := theme.DrawCanvas(screen, w.face.Source, panel, title, room.canvasStatus(cell, hover))
	room.Pan.Cursor(screen, panel.Viewport)
	if room.placement.Active() || room.env.dragging {
		ui.CaptureCursor(ebiten.CursorShapePointer)
	}
	content := room.Content()
	origin := content.Bounds.Min
	if room.overlays[artOverlay] {
		drawScaled(view, room.preview, origin, float64(room.Zoom))
	}
	if room.overlays[gameplayOverlay] {
		drawScaled(view, room.gameplayPreview, origin, float64(room.Zoom))
	}
	if !room.hideGrid {
		tilepreview.Grid(view, origin, room.CellSize(), tilemap.Columns, tilemap.Rows, true, generatedMapWorkspace.GridColor)
	}
	w.drawRoomOverlays(view, origin)
	room.drawSelection(view, origin, cell, hover, graphics)
	if room.tool.layer() == 2 {
		w.drawEntityEditing(view, graphics, origin, cell, hover)
	}
	if hover && room.tool == paintSolid && room.env.operation != "inspect" {
		room.footprint(cell, func(p image.Point) { theme.DrawCanvasHover(view, origin.Add(p.Mul(room.CellSize())), room.CellSize()) })
	} else if hover {
		theme.DrawCanvasHover(view, origin.Add(cell.Mul(room.CellSize())), room.CellSize())
	}
	theme.DrawCanvasScrollbars(screen, content)
}

func (w *workspace) drawMapToolbar(screen *ebiten.Image, toolbar ui.EditorToolbar) {
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	if w.room.Visual == nil {
		ui.DrawLabel(screen, w.face, generatedMapToolbar.Title, generatedMapToolbar.TitleInset, theme.Text)
	}
	w.drawRoomHistory(screen, toolbar)
	if w.room.Visual == nil {
		return
	}
	grid := generatedMapToolbar.controlBounds(toolbar, "grid")
	theme.DrawGridFormat(screen, w.face.Source, grid, ui.IconOnly, !w.room.hideGrid, w.drawCursor(screen).In(grid))
}

func (w *workspace) drawRoomOverlays(screen *ebiten.Image, origin image.Point) {
	room := &w.room
	size := room.CellSize()
	for row, cells := range room.Visual {
		for column, cell := range cells {
			min := origin.Add(image.Pt(column*size, row*size))
			bounds := image.Rectangle{Min: min, Max: min.Add(image.Pt(size, size))}
			if !bounds.Overlaps(room.Panel.Viewport) {
				continue
			}
			x, y := float32(min.X), float32(min.Y)
			step := float32(size)
			if room.overlays[solidOverlay] && room.Environment[row][column].Properties&tilemap.Solid != 0 {
				drawSolid(screen, bounds, room.env.opacity)
			}
			scenery := room.Scenery[row][column]
			mark := max(float32(2), step*.22)
			showBase := room.priorityArtworkVisible(cell.Priority)
			showScenery := scenery != nil && room.priorityArtworkVisible(scenery.Priority)
			if room.overlays[priorityOverlay] && (showBase && cell.Priority || showScenery && scenery.Priority) {
				vector.FillRect(screen, x+step-mark, y, mark, mark, color.RGBA{R: 181, G: 112, B: 251, A: 255}, false)
			}
			if room.overlays[paletteOverlay] && (showBase || showScenery) {
				tint := color.RGBA{R: 69, G: 154, B: 245, A: 255}
				if room.Preview.Palette[row][column] == 1 {
					tint = color.RGBA{R: 243, G: 151, B: 53, A: 255}
				}
				vector.FillRect(screen, x, y+step-mark, mark, mark, tint, false)
			}
		}
	}
	if !room.overlays[entityOverlay] {
		return
	}
	for _, entry := range room.Placements {
		x := float32(origin.X + entry.Column*size)
		y := float32(origin.Y + entry.Row*size)
		step := float32(size)
		if entry.Type == tilemap.Spawn {
			cx, cy, r := x+step*.38, y+step*.38, step*.18
			green := color.RGBA{R: 80, G: 231, B: 154, A: 255}
			vector.FillCircle(screen, cx, cy, r, green, true)
			vector.StrokeLine(screen, cx-r*.7, cy, cx, cy+r*2, 2, green, true)
			vector.StrokeLine(screen, cx+r*.7, cy, cx, cy+r*2, 2, green, true)
		} else {
			cx, cy, r := x+step*.65, y+step*.55, step*.2
			gold := color.RGBA{R: 255, G: 215, B: 78, A: 255}
			vector.StrokeLine(screen, cx-r, cy, cx, cy-r, 2, gold, true)
			vector.StrokeLine(screen, cx, cy-r, cx+r, cy, 2, gold, true)
			vector.StrokeLine(screen, cx+r, cy, cx, cy+r, 2, gold, true)
			vector.StrokeLine(screen, cx, cy+r, cx-r, cy, 2, gold, true)
		}
	}
}

func (room *roomEditor) priorityArtworkVisible(priority bool) bool {
	if priority {
		return room.overlays[highArtwork]
	}
	return room.overlays[normalArtwork]
}
