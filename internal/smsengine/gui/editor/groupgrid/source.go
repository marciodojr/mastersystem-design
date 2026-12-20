package groupgrid

import (
	"image"
	"image/color"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Source accepts saved sheet pixels or the editor's live drawing.
type Source struct {
	Sheet                      tile.Sheet
	Pixels                     []tile.Tile
	Sprite                     bool
	SkipBlank, TransparentZero bool
}

func (src Source) Paint(img *image.RGBA, box, region image.Rectangle, colors [2][tile.Colors]color.RGBA, t tile.Transform, palette *byte) {
	if region.Empty() {
		return
	}
	extent := region.Size().Mul(tile.Side)
	_, oriented := tilemap.TransformPoint(image.Point{}, extent, t)
	size := extent.Mul(box.Dx()).Div(oriented.X)
	if oriented.Y*box.Dx() > oriented.X*box.Dy() {
		size = extent.Mul(box.Dy()).Div(oriented.Y)
	}
	size = image.Pt(max(1, size.X), max(1, size.Y))
	_, rotated := tilemap.TransformPoint(image.Point{}, size, t)
	origin := box.Min.Add(box.Size().Sub(rotated).Div(2))
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			sx, sy := x*extent.X/size.X, y*extent.Y/size.Y
			i := (region.Min.Y+sy/tile.Side)*src.Sheet.Columns + region.Min.X + sx/tile.Side
			if i >= len(src.Pixels) || i >= len(src.Sheet.Cells) {
				continue
			}
			bank := src.Sheet.Cells[i].Palette
			if palette != nil {
				bank = *palette
			}
			at, _ := tilemap.TransformPoint(image.Pt(x, y), size, t)
			ink := src.Pixels[i][sy%tile.Side*tile.Side+sx%tile.Side]
			if ink == 0 && (src.TransparentZero || src.SkipBlank && src.Pixels[i] == (tile.Tile{})) {
				continue
			}
			pixel := colors[bank][ink]
			if src.Sprite {
				pixel = colors[1][ink]
				if ink == 0 {
					pixel = tilepreview.CheckerColor(x, y, 4)
				}
			}
			img.SetRGBA(origin.X+at.X, origin.Y+at.Y, pixel)
		}
	}
}

func (src Source) differs(region image.Rectangle, art, game tile.PalettePair, override *byte) bool {
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			i := y*src.Sheet.Columns + x
			if i >= len(src.Pixels) {
				continue
			}
			from := src.Sheet.Cells[i].Palette
			to := from
			if override != nil {
				to = *override
			}
			for _, index := range src.Pixels[i] {
				if art[from][index] != game[to][index] {
					return true
				}
			}
		}
	}
	return false
}
