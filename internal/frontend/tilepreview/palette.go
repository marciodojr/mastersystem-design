package tilepreview

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	// PaletteGridHeight matches the two rows of buttons in Tiles → Import.
	PaletteGridHeight = 2*ui.PanelButtonHeight + ui.PanelButtonGap
	// Import reserves the scrollbar even when all sections fit.
	PaletteScrollGutter = 8
)

// PaletteBounds centers an Import-sized palette, including on a wider canvas.
func PaletteBounds(area image.Rectangle, top, inspectorWidth int) image.Rectangle {
	width := inspectorWidth - 2*ui.PanelPadding - PaletteScrollGutter
	x := area.Min.X + (area.Dx()-width)/2
	return image.Rect(x, top, x+width, top+PaletteGridHeight)
}

// PaletteCell is the drawing and hit rectangle for one ink, 0–7 above 8–F.
func PaletteCell(grid image.Rectangle, i int) image.Rectangle {
	// PanelButtonBounds adds its own horizontal padding.
	grid.Min.X -= ui.PanelPadding
	grid.Max.X += ui.PanelPadding
	return ui.PanelButtonBounds(grid, (i/8)*(ui.PanelButtonHeight+ui.PanelButtonGap), i%8, 8, ui.PanelButtonHeight)
}

// DrawPaletteGrid shows inks 0–7 above 8–F in a read-only preview.
func DrawPaletteGrid(s *ebiten.Image, source *text.GoTextFaceSource, b image.Rectangle, colors [tile.Colors]byte, sprite bool) {
	if s == nil || !b.Overlaps(s.Bounds()) {
		return
	}
	for i, value := range colors {
		cell := PaletteCell(b, i)
		transparent := sprite && i == 0
		DrawIndexedInk(s, source, cell, i, value, transparent)
		if ui.Hovered(s, cell) {
			hint := fmt.Sprintf("Ink %X · SMS $%02X", i, value)
			if transparent {
				hint += " · Transparent"
			}
			ui.Hint(s, cell, hint)
		}
	}
}

// DrawIndexedInk keeps the index readable on both SMS colors and transparent ink.
func DrawIndexedInk(s *ebiten.Image, source *text.GoTextFaceSource, b image.Rectangle, index int, value byte, transparent bool) {
	DrawInk(s, b, value, transparent)
	// Linear light for the four possible levels of each SMS channel.
	levels := [...]float64{0, 0.091, 0.402, 1}
	luminance := .2126*levels[value&3] + .7152*levels[value>>2&3] + .0722*levels[value>>4&3]
	fg := color.White
	if transparent || luminance > .179 {
		fg = color.Black
	}
	label := fmt.Sprintf("%X", index)
	face := &text.GoTextFace{Source: source, Size: ui.ButtonFontSize}
	width, _ := text.Measure(label, face, 0)
	at := b.Min.Add(image.Pt((b.Dx()-int(width))/2, (b.Dy()-ui.ButtonFontSize-4)/2))
	ui.DrawLabel(s, face, label, at, fg)
}
