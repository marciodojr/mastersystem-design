// Package tilepreview draws SMS patterns for desktop authoring views.
package tilepreview

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Color expands a Mode 4 palette entry to an opaque display color.
func Color(value byte) color.RGBA {
	return color.RGBA{R: (value & 3) * 85, G: (value >> 2 & 3) * 85, B: (value >> 4 & 3) * 85, A: 255}
}

func pixels(pattern tile.Tile, transparent bool, draw func(x, y int, index byte)) {
	for i, index := range pattern {
		if !transparent || index != 0 {
			draw(i%tile.Side, i/tile.Side, index)
		}
	}
}

// Draw renders a pattern at an integer scale. Sprite callers can leave index 0 transparent.
func Draw(screen *ebiten.Image, origin image.Point, scale int, pattern tile.Tile, palette [tile.Colors]byte, transparent bool) {
	pixels(pattern, transparent, func(x, y int, index byte) {
		x, y = origin.X+x*scale, origin.Y+y*scale
		ui.FillRect(screen, image.Rect(x, y, x+scale, y+scale), Color(palette[index]))
	})
}

// Raster writes a native-size pattern to a software buffer for cached previews.
func Raster(surface *image.RGBA, origin image.Point, pattern tile.Tile, palette [tile.Colors]color.RGBA, transparent bool) {
	pixels(pattern, transparent, func(x, y int, index byte) {
		surface.SetRGBA(origin.X+x, origin.Y+y, palette[index])
	})
}

// Grid draws one-pixel guides across an integer-scaled cell grid.
func Grid(screen *ebiten.Image, origin image.Point, cellSize, columns, rows int, edges bool, tint color.Color) {
	first, last := 1, 0
	if edges {
		first, last = 0, 1
	}
	end := origin.Add(image.Pt(columns, rows).Mul(cellSize))
	for i := first; i < columns+last; i++ {
		x := origin.X + i*cellSize
		ui.FillRect(screen, image.Rect(x, origin.Y, x+1, end.Y), tint)
	}
	for i := first; i < rows+last; i++ {
		y := origin.Y + i*cellSize
		ui.FillRect(screen, image.Rect(origin.X, y, end.X, y+1), tint)
	}
}

// SpritePattern stores only visible pixels, at native resolution, so moving
// or zooming a sprite can reuse the same decoded artwork.
type SpritePattern struct{ pixels []spritePixel }
type spritePixel struct {
	at    image.Point
	color color.RGBA
}

func DecodeSprite(pattern tile.Tile, palette [tile.Colors]byte) SpritePattern {
	var out SpritePattern
	pixels(pattern, true, func(x, y int, index byte) {
		out.pixels = append(out.pixels, spritePixel{image.Pt(x, y), Color(palette[index])})
	})
	return out
}

func (p SpritePattern) Draw(screen *ebiten.Image, origin image.Point, scale int) {
	for _, pixel := range p.pixels {
		at := origin.Add(pixel.at.Mul(scale))
		ui.FillRect(screen, image.Rectangle{Min: at, Max: at.Add(image.Pt(scale, scale))}, pixel.color)
	}
}

// Colors expands both game slots for rendering mixed sheets and rooms.
func Colors(paletteBytes tile.PalettePair) [2][tile.Colors]color.RGBA {
	var palettes [2][tile.Colors]color.RGBA
	for bank, colors := range paletteBytes {
		for i, value := range colors {
			palettes[bank][i] = Color(value)
		}
	}
	return palettes
}

// DrawScaled fits a part into a thumbnail using the same scale and anchor
// for every part, including poses larger than the thumbnail.
func (p SpritePattern) DrawScaled(screen *ebiten.Image, origin, offset image.Point, numerator, denominator int) {
	for _, pixel := range p.pixels {
		point := offset.Add(pixel.at)
		lo := origin.Add(point.Mul(numerator).Div(denominator))
		hi := origin.Add(point.Add(image.Pt(1, 1)).Mul(numerator).Div(denominator))
		if lo.X < hi.X && lo.Y < hi.Y {
			ui.FillRect(screen, image.Rectangle{Min: lo, Max: hi}, pixel.color)
		}
	}
}

// DrawTint reuses the decoded sprite mask, preserving transparent ink zero.
func (p SpritePattern) DrawTint(screen *ebiten.Image, origin image.Point, scale int, tint color.RGBA, alpha uint8) {
	c := color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: alpha}
	for _, px := range p.pixels {
		at := origin.Add(px.at.Mul(scale))
		ui.FillRect(screen, image.Rectangle{Min: at, Max: at.Add(image.Pt(scale, scale))}, c)
	}
}

// SheetRasterSize bounds thumbnail memory even for long strips.
func SheetRasterSize(s tile.Sheet) image.Point {
	size := image.Pt(s.Columns, s.Rows).Mul(tile.Side)
	if longest := max(size.X, size.Y); longest > 512 {
		size = size.Mul(512).Div(longest)
	}
	return image.Pt(max(1, size.X), max(1, size.Y))
}

// SheetRaster fits the oriented cells of an assembled sheet into a bounded
// thumbnail. Padding stays transparent. Use the same colors in both banks
// to try a single palette without changing the sheet's assignments.
func SheetRaster(s tile.Sheet, patterns []tile.Tile, palettes tile.PalettePair) *image.RGBA {
	banks := Colors(palettes)
	img := image.NewRGBA(image.Rectangle{Max: SheetRasterSize(s)})
	for y := range img.Rect.Dy() {
		py := y * s.Rows * 8 / img.Rect.Dy()
		for x := range img.Rect.Dx() {
			px := x * s.Columns * 8 / img.Rect.Dx()
			i := py/8*s.Columns + px/8
			if i >= len(patterns) {
				continue
			}
			bank := s.Cells[i].Palette
			img.SetRGBA(x, y, banks[bank][patterns[i][py%8*8+px%8]])
		}
	}
	return img
}
