package tileeditor

import (
	"encoding/json"
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	previewMaxRows    = 16
	previewMaxColumns = 56
)

// loadPreviewLayout reads the layout from a terrain batch manifest. The cells
// are zero-based positions in the project's exported tile order.
func loadPreviewLayout(path string) ([][]int, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Layout [][]int `json:"layout"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	return validatePreviewLayout(manifest.Layout)
}

func validatePreviewLayout(layout [][]int) ([][]int, error) {
	if len(layout) == 0 || len(layout) > previewMaxRows {
		return nil, fmt.Errorf("layout must have 1 to %d rows", previewMaxRows)
	}
	columns := len(layout[0])
	if columns == 0 || columns > previewMaxColumns {
		return nil, fmt.Errorf("layout must have 1 to %d columns", previewMaxColumns)
	}
	for rowIndex, row := range layout {
		if len(row) != columns {
			return nil, fmt.Errorf("layout row %d must have %d columns", rowIndex+1, columns)
		}
		for columnIndex, index := range row {
			if index < 0 || index >= tile.MaxTiles {
				return nil, fmt.Errorf("layout cell (%d, %d) has invalid tile index %d", rowIndex+1, columnIndex+1, index)
			}
		}
	}
	return layout, nil
}

func fitRoomZoom(area image.Rectangle, layout [][]int) int {
	return max(1, min(area.Dx()/(len(layout[0])*tile.Side), area.Dy()/(len(layout)*tile.Side)))
}

func roomGeometryAtZoom(area image.Rectangle, layout [][]int, offset image.Point, scale int) image.Rectangle {
	columns, rows := len(layout[0]), len(layout)
	size := image.Pt(columns*tile.Side*scale, rows*tile.Side*scale)
	space := area.Size().Sub(size)
	origin := area.Min.Add(image.Pt(
		max(0, space.X)/2-min(max(0, offset.X), max(0, -space.X)),
		max(0, space.Y)/2-min(max(0, offset.Y), max(0, -space.Y)),
	))
	return image.Rectangle{Min: origin, Max: origin.Add(size)}
}

func drawRoom(screen *ebiten.Image, area image.Rectangle, layout [][]int, project tile.Project, offset image.Point, scale int) {
	bounds := roomGeometryAtZoom(area, layout, offset, scale)
	tileSize := tile.Side * scale
	rect(screen, area, theme.Background)
	if !bounds.In(area) {
		screen = screen.SubImage(area).(*ebiten.Image)
	}
	for rowIndex, row := range layout {
		for columnIndex, index := range row {
			position := bounds.Min.Add(image.Pt(columnIndex*tileSize, rowIndex*tileSize))
			if index < len(project.Tiles) {
				tilepreview.Draw(screen, position, scale, project.Tiles[index], project.Palette, false)
			} else {
				cell := image.Rectangle{Min: position, Max: position.Add(image.Pt(tileSize, tileSize))}
				border(screen, cell, 1, theme.Warning)
			}
		}
	}
	limit := bounds.Size().Sub(area.Size())
	for _, bar := range ui.CanvasBars(area, limit, ui.ScrollCanvas(offset, limit, 0, 0)) {
		theme.DrawScrollbar(screen, bar)
	}
}

func roomScrollLimit(area image.Rectangle, layout [][]int, zoom int) image.Point {
	size := roomGeometryAtZoom(area, layout, image.Point{}, zoom).Size()
	return size.Sub(area.Size())
}

func updateRoomScroll(area image.Rectangle, layout [][]int, zoom *int, offset *image.Point, drag *ui.CanvasScroll, cursor image.Point, clicked, pressed bool) bool {
	scale := *zoom
	if scale == 0 {
		scale = fitRoomZoom(area, layout)
	}
	limit := roomScrollLimit(area, layout, scale)
	*offset = ui.ScrollCanvas(*offset, limit, 0, 0)
	if drag.Update(ui.CanvasBars(area, limit, *offset), offset, cursor, clicked, pressed) {
		return true
	}
	if cursor.In(area) && !pressed {
		x, y, wheel := ui.CanvasWheel()
		if wheel != 0 {
			next := ui.ZoomByWheel(min(scale, ui.ZoomSteps), wheel)
			current := roomGeometryAtZoom(area, layout, *offset, scale)
			position := cursor.Sub(current.Min).Mul(next).Div(scale)
			centered := roomGeometryAtZoom(area, layout, image.Point{}, next)
			*zoom, *offset = next, centered.Min.Add(position).Sub(cursor)
			limit = roomScrollLimit(area, layout, next)
		}
		*offset = ui.ScrollCanvas(*offset, limit, x, y)
	}
	return false
}

func (editor *editor) clickRoomPreview(cursor image.Point) bool {
	area := editor.layout().roomPreview()
	if !editor.showRoom || len(editor.previewLayout) == 0 || !cursor.In(area) {
		return false
	}
	scale := editor.roomPreviewZoom(area)
	bounds := roomGeometryAtZoom(area, editor.previewLayout, editor.previewOffset, scale)
	if cursor.In(bounds) {
		cell := cursor.Sub(bounds.Min).Div(tile.Side * scale)
		index := editor.previewLayout[cell.Y][cell.X]
		if index < len(editor.project.Tiles) {
			editor.selectedTile = index
			if editor.tileFilter.Set != 0 && editor.project.SetForSlot(index).ID != editor.tileFilter.Set {
				editor.tileFilter.Set = 0
			}
		} else {
			editor.report(fmt.Sprintf("Room layout uses missing tile %d.", index+1), true)
		}
	}
	return true
}

func (editor *editor) roomPreviewZoom(area image.Rectangle) int {
	if editor.roomZoom == 0 {
		return fitRoomZoom(area, editor.previewLayout)
	}
	return editor.roomZoom
}
