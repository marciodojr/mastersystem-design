package tileeditor

import (
	"encoding/json"
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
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

func roomGeometry(area image.Rectangle, layout [][]int, offset image.Point) (image.Rectangle, int) {
	columns, rows := len(layout[0]), len(layout)
	scale := max(1, min(area.Dx()/(columns*tile.Side), area.Dy()/(rows*tile.Side)))
	size := image.Pt(columns*tile.Side*scale, rows*tile.Side*scale)
	space := area.Size().Sub(size)
	origin := area.Min.Add(image.Pt(
		max(0, space.X)/2-min(max(0, offset.X), max(0, -space.X)),
		max(0, space.Y)/2-min(max(0, offset.Y), max(0, -space.Y)),
	))
	return image.Rectangle{Min: origin, Max: origin.Add(size)}, scale
}

func drawRoom(screen *ebiten.Image, area image.Rectangle, layout [][]int, project tile.Project, offset image.Point) {
	bounds, scale := roomGeometry(area, layout, offset)
	tileSize := tile.Side * scale
	rect(screen, area, theme.Background)
	if !bounds.In(area) {
		screen = screen.SubImage(area).(*ebiten.Image)
	}
	for rowIndex, row := range layout {
		for columnIndex, index := range row {
			position := bounds.Min.Add(image.Pt(columnIndex*tileSize, rowIndex*tileSize))
			if index < len(project.Tiles) {
				drawTile(screen, position, scale, project.Tiles[index], project.Palette)
			} else {
				cell := image.Rectangle{Min: position, Max: position.Add(image.Pt(tileSize, tileSize))}
				border(screen, cell, 1, theme.Warning)
			}
		}
	}
}

func (editor *editor) clickRoomPreview(cursor image.Point) bool {
	area := editor.layout().roomPreview()
	if !editor.showRoom || len(editor.previewLayout) == 0 || !cursor.In(area) {
		return false
	}
	bounds, scale := roomGeometry(area, editor.previewLayout, editor.previewOffset)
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
