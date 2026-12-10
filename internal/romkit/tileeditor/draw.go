package tileeditor

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var (
	background = color.RGBA{17, 22, 34, 255}
	surface    = color.RGBA{25, 33, 49, 255}
	control    = color.RGBA{42, 55, 75, 255}
	outline    = color.RGBA{60, 77, 100, 255}
	ink        = color.RGBA{240, 246, 255, 255}
	muted      = color.RGBA{165, 182, 204, 255}
	accent     = color.RGBA{155, 245, 190, 255}
	errorInk   = color.RGBA{255, 166, 159, 255}
)

func (editor *editor) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	if editor.generation.open {
		editor.drawGeneration(screen)
		return
	}
	editor.label(screen, "SMS Tile Editor", 24, 19, 30, ink)
	if !editor.embedded {
		editor.label(screen, filepath.Base(editor.projectPath), 25, 57, 14, muted)
	}
	editor.button(screen, generateBounds, "Generate", false)
	if !editor.embedded {
		editor.button(screen, saveBounds, "Save", editor.dirty)
		editor.button(screen, reopenBounds, "Reopen", false)
		editor.button(screen, exportBounds, "Export", true)
	}

	rect(screen, image.Rect(24, 96, 420, 529), surface)
	rect(screen, image.Rect(452, 96, 956, 529), surface)
	rect(screen, image.Rect(24, 540, 956, 665), surface)
	pattern := editor.project.Tiles[editor.selectedTile]
	editor.label(screen, fmt.Sprintf("Tile %d", editor.selectedTile+1), 42, 109, 20, ink)
	editor.label(screen, "8 × 8 pixels", 303, 114, 14, muted)

	drawTile(screen, gridBounds.Min, pixelSize, pattern, editor.project.Palette)
	for line := 1; line < tile.Side; line++ {
		offset := line * pixelSize
		gridLine := color.RGBA{102, 116, 137, 255}
		rect(screen, image.Rect(gridBounds.Min.X+offset, gridBounds.Min.Y, gridBounds.Min.X+offset+1, gridBounds.Max.Y), gridLine)
		rect(screen, image.Rect(gridBounds.Min.X, gridBounds.Min.Y+offset, gridBounds.Max.X, gridBounds.Min.Y+offset+1), gridLine)
	}
	cursor := editor.cursor
	if cursor.In(gridBounds) {
		cell := cursor.Sub(gridBounds.Min).Div(pixelSize).Mul(pixelSize).Add(gridBounds.Min)
		border(screen, image.Rectangle{Min: cell, Max: cell.Add(image.Pt(pixelSize, pixelSize))}, 2, ink)
	}

	editor.drawPreview(screen, pattern)
	editor.drawPalette(screen)
	editor.drawTileList(screen)

	messageInk := muted
	if editor.failed {
		messageInk = errorInk
	}
	if !editor.embedded {
		editor.label(screen, editor.status, 25, 676, 15, messageInk)
	}
	if editor.dirty {
		editor.label(screen, "Unsaved", 888, 676, 15, accent)
	}
}

func (editor *editor) drawPreview(screen *ebiten.Image, pattern tile.Tile) {
	editor.label(screen, "Preview", 482, 109, 20, ink)
	if editor.previewLayout != nil {
		editor.button(screen, tilePreviewButton, "Tile", !editor.showRoom)
		editor.button(screen, roomPreviewButton, "Room", editor.showRoom)
		if editor.showRoom {
			drawRoom(screen, roomPreviewArea, editor.previewLayout, editor.project)
			editor.label(screen, "Click a room tile to edit it", 482, 278, 14, muted)
			return
		}
	}
	rect(screen, image.Rect(481, 141, 613, 273), outline)
	drawTile(screen, image.Pt(483, 143), 16, pattern, editor.project.Palette)

	editor.label(screen, "Tiled preview", 649, 109, 15, muted)
	rect(screen, image.Rect(648, 141, 908, 273), outline)
	for y := range 2 {
		for x := range 4 {
			drawTile(screen, image.Pt(650+x*64, 143+y*64), 8, pattern, editor.project.Palette)
		}
	}
}

func (editor *editor) drawPalette(screen *ebiten.Image) {
	value := editor.project.Palette[editor.selectedColor]
	editor.label(screen, "Palette", 482, 301, 20, ink)
	editor.label(screen, fmt.Sprintf("Color %02X  ·  $%02X", editor.selectedColor, value), 780, 306, 15, muted)
	for index, packed := range editor.project.Palette {
		bounds := swatchBounds(index)
		rect(screen, bounds, smsColor(packed))
		if byte(index) == editor.selectedColor {
			border(screen, bounds.Inset(-2), 2, accent)
		}
		rect(screen, image.Rect(bounds.Min.X, bounds.Max.Y-19, bounds.Min.X+19, bounds.Max.Y), background)
		editor.label(screen, fmt.Sprintf("%X", index), bounds.Min.X+5, bounds.Max.Y-18, 13, ink)
	}
	for channel, name := range []string{"R", "G", "B"} {
		editor.label(screen, name, 483+channel*150, 452, 16, ink)
		for level := range 4 {
			editor.button(screen, levelBounds(channel, level), fmt.Sprint(level), int(value>>(channel*2)&3) == level)
		}
	}
	editor.label(screen, "Paint with left mouse  ·  Pick a color with right mouse", 482, 493, 14, muted)
}

func (editor *editor) drawTileList(screen *ebiten.Image) {
	editor.label(screen, "Tiles", 42, 551, 20, ink)
	editor.label(screen, fmt.Sprintf("%d / %d", editor.selectedTile+1, len(editor.project.Tiles)), 101, 556, 14, muted)
	editor.moveButton(screen, moveLeftBounds, "Move left", editor.selectedTile > 0)
	editor.moveButton(screen, moveRightBounds, "Move right", editor.selectedTile+1 < len(editor.project.Tiles))
	editor.button(screen, previousBounds, "<", false)
	editor.button(screen, nextBounds, ">", false)
	editor.button(screen, addBounds, "Add tile", false)
	start := editor.pageStart()
	for index := start; index < min(start+tilesPerPage, len(editor.project.Tiles)); index++ {
		bounds := thumbnailBounds(index - start)
		rect(screen, bounds, control)
		if index == editor.selectedTile {
			border(screen, bounds, 2, accent)
		}
		drawTile(screen, bounds.Min.Add(image.Pt(6, 5)), 6, editor.project.Tiles[index], editor.project.Palette)
		editor.label(screen, fmt.Sprint(index+1), bounds.Min.X+61, bounds.Min.Y+17, 15, ink)
	}
}

func (editor *editor) moveButton(screen *ebiten.Image, bounds image.Rectangle, caption string, enabled bool) {
	if enabled {
		editor.button(screen, bounds, caption, false)
		return
	}
	face := &text.GoTextFace{Source: editor.face, Size: 15}
	width, _ := text.Measure(caption, face, 0)
	editor.label(screen, caption, bounds.Min.X+(bounds.Dx()-int(width))/2, bounds.Min.Y+(bounds.Dy()-19)/2, 15, muted)
}

func (editor *editor) button(screen *ebiten.Image, bounds image.Rectangle, caption string, highlighted bool) {
	fill, foreground := control, ink
	if highlighted {
		fill, foreground = accent, background
	} else {
		if editor.cursor.In(bounds) {
			fill = outline
		}
	}
	rect(screen, bounds, fill)
	face := &text.GoTextFace{Source: editor.face, Size: 15}
	width, _ := text.Measure(caption, face, 0)
	editor.label(screen, caption, bounds.Min.X+(bounds.Dx()-int(width))/2, bounds.Min.Y+(bounds.Dy()-19)/2, 15, foreground)
}

func (editor *editor) label(screen *ebiten.Image, caption string, x, y int, size float64, foreground color.RGBA) {
	options := &text.DrawOptions{}
	options.GeoM.Translate(float64(x), float64(y))
	options.ColorScale.ScaleWithColor(foreground)
	text.Draw(screen, caption, &text.GoTextFace{Source: editor.face, Size: size}, options)
}

func drawTile(screen *ebiten.Image, position image.Point, scale int, pattern tile.Tile, palette [tile.Colors]byte) {
	for index, value := range pattern {
		x, y := position.X+(index%tile.Side)*scale, position.Y+(index/tile.Side)*scale
		rect(screen, image.Rect(x, y, x+scale, y+scale), smsColor(palette[value]))
	}
}

func smsColor(value byte) color.RGBA {
	return color.RGBA{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85, 255}
}

func rect(screen *ebiten.Image, bounds image.Rectangle, fill color.RGBA) {
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx()), float32(bounds.Dy()), fill, false)
}

func border(screen *ebiten.Image, bounds image.Rectangle, width int, fill color.RGBA) {
	rect(screen, image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Min.Y+width), fill)
	rect(screen, image.Rect(bounds.Min.X, bounds.Max.Y-width, bounds.Max.X, bounds.Max.Y), fill)
	rect(screen, image.Rect(bounds.Min.X, bounds.Min.Y+width, bounds.Min.X+width, bounds.Max.Y-width), fill)
	rect(screen, image.Rect(bounds.Max.X-width, bounds.Min.Y+width, bounds.Max.X, bounds.Max.Y-width), fill)
}
