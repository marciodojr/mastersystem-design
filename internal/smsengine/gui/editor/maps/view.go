package maps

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
	ArtOverlay = iota
	SolidOverlay
	EntityOverlay
	priorityOverlay
	paletteOverlay
	GameplayOverlay
	NormalArtwork
	HighArtwork
)

func (room *Room) CanvasStatus(cell image.Point, hover bool) string {
	if room.brushStatus != "" {
		return room.brushStatus
	}
	tool := [...]string{"Base", "Scenery", "Solid", "Spawn", "Pickup", "Select", "Inspect"}[room.Tool]
	if room.Tool == InspectCells {
		tool += " · " + room.inspectionLayer()
	}
	if room.Tool == SelectCells {
		if room.Region.Pending {
			tool = "Paste · click destination"
		} else {
			tool = "Select · " + room.targets().String()
		}
	}
	if room.Tool.Layer() == 2 {
		switch {
		case room.MoveEntity:
			tool = "Move · click destination"
		case room.Entities.mode == "duplicate":
			tool = "Duplicate · click destination"
		case room.Entities.mode == "remove":
			tool = "Remove"
		case room.Entities.mode == "move":
			tool = "Move · choose instance"
		}
	}
	if !hover {
		return tool
	}
	status := fmt.Sprintf("%s    Cell %d,%d", tool, cell.X, cell.Y)
	return status
}

func (w *Editor) drawRoomViewport(screen *ebiten.Image, panel ui.CanvasPanel, graphics tile.Project) {
	room := &w.Room
	cursor := w.DrawCursor(screen)
	cell, hover := room.CellAt(cursor)
	hover = hover && !room.PickerFilter.Open && !room.Scroll.Dragging()
	view := theme.DrawCanvas(screen, w.Face.Source, panel, "", room.CanvasStatus(cell, hover))
	room.Pan.Cursor(screen, panel.Viewport)
	if room.Placement.Active() || room.Env.Dragging {
		ui.CaptureCursor(ebiten.CursorShapePointer)
	}
	content := room.Content()
	origin := content.Bounds.Min
	if room.Overlays[ArtOverlay] {
		DrawScaled(view, room.preview, origin, float64(room.Zoom))
	}
	showBrush := hover && room.Tool.Layer() == 0 && room.group.set != 0 && !room.Pan.Active() && !room.placementMenu
	var at image.Point
	if showBrush {
		at = room.placementOrigin(cursor)
		if !room.Placement.Active() {
			room.drawStampPreview(view, origin, at, graphics)
		}
	}
	if room.Overlays[GameplayOverlay] {
		DrawScaled(view, room.gameplayPreview, origin, float64(room.Zoom))
	}
	if !room.HideGrid {
		tilepreview.Grid(view, origin, room.CellSize(), tilemap.Columns, tilemap.Rows, true, Workspace.GridColor)
	}
	w.drawRoomOverlays(view, origin)
	room.drawSelection(view, origin, cell, hover, graphics)
	if room.Tool.Layer() == 2 || room.Tool == InspectCells && room.activeTool().Layer() == 2 {
		w.drawEntityEditing(view, graphics, origin, cell, hover && room.Tool != InspectCells)
	}
	if room.Tool == InspectCells && room.pin != nil {
		at := origin.Add(room.pin.Mul(room.CellSize()))
		vector.StrokeRect(view, float32(at.X)+1, float32(at.Y)+1, float32(room.CellSize()-2), float32(room.CellSize()-2), 2, theme.Focus, false)
	}
	if hover && room.Tool == PaintSolid {
		room.Footprint(cell, func(p image.Point) { theme.DrawCanvasHover(view, origin.Add(p.Mul(room.CellSize())), room.CellSize()) })
	} else if showBrush {
		room.drawGroupFootprint(view, origin, at)
		if reason := room.placementHint(at); reason != "" {
			ui.CursorTarget(screen, panel.Viewport, ebiten.CursorShapeNotAllowed)
			ui.Hint(screen, panel.Viewport, reason)
		}
	} else if hover {
		theme.DrawCanvasHover(view, origin.Add(cell.Mul(room.CellSize())), room.CellSize())
	}
	theme.DrawCanvasScrollbars(screen, content)
}

func (w *Editor) drawMapToolbar(screen *ebiten.Image, l Layout) {
	toolbar := l.Toolbar
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	if w.Room.Visual == nil {
		ui.DrawLabel(screen, w.Face, Toolbar.Title, Toolbar.TitleInset, theme.Text)
	}
	w.drawRoomHistory(screen, toolbar)
	if w.Room.Visual != nil {
		grid := Toolbar.ControlBounds(toolbar, "grid")
		theme.DrawGridFormat(screen, w.Face.Source, grid, ui.IconOnly, !w.Room.HideGrid, w.DrawCursor(screen).In(grid))
	}
	w.drawContextToolbar(screen, l)
}

func (w *Editor) drawRoomOverlays(screen *ebiten.Image, origin image.Point) {
	room := &w.Room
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
			if room.Overlays[SolidOverlay] && room.Environment[row][column].Properties&tilemap.Solid != 0 {
				drawSolid(screen, bounds, room.Env.Opacity)
			}
			scenery := room.Scenery[row][column]
			mark := max(float32(2), step*.22)
			showBase := room.priorityArtworkVisible(cell.Priority)
			showScenery := scenery != nil && room.priorityArtworkVisible(scenery.Priority)
			if room.Overlays[priorityOverlay] && (showBase && cell.Priority || showScenery && scenery.Priority) {
				vector.FillRect(screen, x+step-mark, y, mark, mark, color.RGBA{R: 181, G: 112, B: 251, A: 255}, false)
			}
			if room.Overlays[paletteOverlay] && (showBase || showScenery) {
				tint := color.RGBA{R: 69, G: 154, B: 245, A: 255}
				if room.Preview.Palette[row][column] == 1 {
					tint = color.RGBA{R: 243, G: 151, B: 53, A: 255}
				}
				vector.FillRect(screen, x, y+step-mark, mark, mark, tint, false)
			}
		}
	}
	if !room.Overlays[EntityOverlay] {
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

func (room *Room) priorityArtworkVisible(priority bool) bool {
	if priority {
		return room.Overlays[HighArtwork]
	}
	return room.Overlays[NormalArtwork]
}
