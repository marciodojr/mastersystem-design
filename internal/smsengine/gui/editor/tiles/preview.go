package tiles

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func fitRoomZoom(area image.Rectangle, layout [][]int) int {
	return max(1, min(area.Dx()/(len(layout[0])*tile.Side), area.Dy()/(len(layout)*tile.Side)))
}

func roomSize(layout [][]int, scale int) image.Point {
	return image.Pt(len(layout[0]), len(layout)).Mul(tile.Side * scale)
}

func roomGeometryAtZoom(area image.Rectangle, layout [][]int, offset image.Point, scale int) image.Rectangle {
	return (ui.CanvasPanel{Viewport: area}).Content(roomSize(layout, scale), offset).Bounds
}

func drawRoom(screen *ebiten.Image, panel ui.CanvasPanel, layout [][]int, project tile.Project, offset image.Point, scale int) {
	area := panel.Viewport
	content := panel.Content(roomSize(layout, scale), offset)
	theme.DrawCanvasScrollbars(screen, content)
	bounds := content.Bounds
	tileSize := tile.Side * scale
	rect(screen, area, theme.Background)
	if !bounds.In(area) {
		screen = screen.SubImage(area).(*ebiten.Image)
	}
	for rowIndex, row := range layout {
		for columnIndex, index := range row {
			position := bounds.Min.Add(image.Pt(columnIndex*tileSize, rowIndex*tileSize))
			if !box(position.X, position.Y, tileSize, tileSize).Overlaps(area) {
				continue
			}
			if index < len(project.Tiles) {
				tilepreview.Draw(screen, position, scale, project.Tiles[index], project.Palette, false)
			} else {
				cell := image.Rectangle{Min: position, Max: position.Add(image.Pt(tileSize, tileSize))}
				border(screen, cell, 1, theme.Warning)
			}
		}
	}
}

func updateRoomScroll(in interaction.Input, panel ui.CanvasPanel, layout [][]int, zoom *int, offset *image.Point, drag *ui.CanvasScroll, cursor image.Point, clicked, pressed bool) bool {
	area := panel.Viewport
	scale := *zoom
	if scale == 0 {
		scale = fitRoomZoom(area, layout)
	}
	content := panel.Content(roomSize(layout, scale), *offset)
	*offset = content.Offset
	if drag.Update(content.Bars, offset, cursor, clicked, pressed) {
		return true
	}
	if !pressed {
		x, y, wheel := in.CanvasWheelAt(cursor, area)
		if wheel != 0 {
			next := max(1, min(128, scale+wheelStep(wheel)))
			current := roomGeometryAtZoom(area, layout, *offset, scale)
			position := cursor.Sub(current.Min).Mul(next).Div(scale)
			centered := roomGeometryAtZoom(area, layout, image.Point{}, next)
			*zoom, *offset = next, centered.Min.Add(position).Sub(cursor)
			content = panel.Content(roomSize(layout, next), *offset)
		}
		*offset = ui.ScrollCanvas(*offset, content.Limit, x, y)
	}
	return false
}
