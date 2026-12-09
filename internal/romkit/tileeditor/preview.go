package tileeditor

import (
	"encoding/json"
	"fmt"
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var (
	tilePreviewButton = image.Rect(750, 105, 832, 132)
	roomPreviewButton = image.Rect(841, 105, 925, 132)
	roomPreviewArea   = image.Rect(482, 141, 930, 273)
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
	if len(layout) == 0 || len(layout) > roomPreviewArea.Dy()/tile.Side {
		return nil, fmt.Errorf("layout must have 1 to %d rows", roomPreviewArea.Dy()/tile.Side)
	}
	columns := len(layout[0])
	if columns == 0 || columns > roomPreviewArea.Dx()/tile.Side {
		return nil, fmt.Errorf("layout must have 1 to %d columns", roomPreviewArea.Dx()/tile.Side)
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

func roomGeometry(area image.Rectangle, layout [][]int) (image.Rectangle, int) {
	columns, rows := len(layout[0]), len(layout)
	scale := min(area.Dx()/(columns*tile.Side), area.Dy()/(rows*tile.Side))
	size := image.Pt(columns*tile.Side*scale, rows*tile.Side*scale)
	origin := area.Min.Add(area.Size().Sub(size).Div(2))
	return image.Rectangle{Min: origin, Max: origin.Add(size)}, scale
}

func drawRoom(screen *ebiten.Image, area image.Rectangle, layout [][]int, project tile.Project) {
	bounds, scale := roomGeometry(area, layout)
	tileSize := tile.Side * scale
	rect(screen, area, background)
	for rowIndex, row := range layout {
		for columnIndex, index := range row {
			position := bounds.Min.Add(image.Pt(columnIndex*tileSize, rowIndex*tileSize))
			if index < len(project.Tiles) {
				drawTile(screen, position, scale, project.Tiles[index], project.Palette)
			} else {
				cell := image.Rectangle{Min: position, Max: position.Add(image.Pt(tileSize, tileSize))}
				border(screen, cell, 1, errorInk)
			}
		}
	}
}

func (editor *editor) clickRoomPreview(cursor image.Point) bool {
	if !editor.showRoom || !cursor.In(roomPreviewArea) {
		return false
	}
	bounds, scale := roomGeometry(roomPreviewArea, editor.previewLayout)
	if cursor.In(bounds) {
		cell := cursor.Sub(bounds.Min).Div(tile.Side * scale)
		index := editor.previewLayout[cell.Y][cell.X]
		if index < len(editor.project.Tiles) {
			editor.selectedTile = index
		} else {
			editor.report(fmt.Sprintf("Room layout uses missing tile %d.", index+1), true)
		}
	}
	return true
}
