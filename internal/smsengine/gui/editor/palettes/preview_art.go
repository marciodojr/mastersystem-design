package palettes

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The gem and hatchling are indexed drawings local to the inspector. Neither
// consumes a project pattern, an actor ID or a game palette slot.
var gem = tile.Tile{
	0, 0, 3, 4, 4, 3, 0, 0,
	0, 3, 6, 1, 6, 5, 3, 0,
	3, 6, 1, 6, 5, 4, 5, 3,
	4, 1, 6, 5, 5, 4, 4, 3,
	3, 5, 5, 4, 4, 3, 4, 2,
	0, 3, 5, 4, 3, 4, 2, 0,
	0, 0, 3, 5, 4, 2, 0, 0,
	0, 0, 0, 3, 2, 0, 0, 0,
}

var hatchling = [16][16]byte{
	{0, 0, 0, 0, 0, 0, 0, 0, 2, 2, 2, 2, 2, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 0, 2, 6, 6, 6, 5, 5, 2, 0, 0},
	{0, 0, 0, 0, 0, 0, 2, 5, 6, 5, 5, 5, 5, 5, 2, 0},
	{0, 0, 0, 0, 0, 2, 9, 2, 5, 5, 1, 1, 5, 5, 5, 2},
	{0, 0, 0, 0, 0, 2, 9, 2, 5, 5, 1, 2, 5, 5, 2, 2},
	{0, 0, 0, 0, 0, 0, 2, 4, 5, 5, 1, 2, 5, 5, 5, 2},
	{0, 0, 0, 0, 2, 2, 9, 2, 4, 5, 5, 5, 2, 2, 2, 0},
	{0, 2, 0, 2, 9, 9, 2, 4, 5, 5, 6, 6, 6, 2, 0, 0},
	{2, 5, 2, 0, 2, 2, 4, 5, 9, 5, 6, 2, 2, 0, 0, 0},
	{2, 5, 5, 2, 4, 5, 5, 5, 5, 5, 6, 6, 2, 0, 0, 0},
	{2, 4, 5, 5, 5, 9, 5, 5, 5, 4, 5, 5, 5, 2, 0, 0},
	{0, 2, 4, 4, 5, 5, 5, 4, 5, 4, 2, 2, 2, 0, 0, 0},
	{0, 0, 2, 2, 4, 4, 4, 5, 4, 6, 6, 2, 0, 0, 0, 0},
	{0, 0, 0, 2, 4, 4, 4, 2, 2, 4, 4, 2, 0, 0, 0, 0},
	{0, 0, 0, 2, 4, 5, 5, 2, 0, 2, 4, 5, 2, 0, 0, 0},
	{0, 0, 0, 2, 2, 2, 2, 2, 0, 2, 2, 2, 2, 0, 0, 0},
}

func spritePicture(g tile.Project, sprite actor.Sprite, colors [tile.Colors]byte) *image.RGBA {
	bounds := sprite.Bounds()
	if bounds.Empty() {
		img := image.NewRGBA(image.Rect(0, 0, 16, 16))
		for y, row := range hatchling {
			for x, ink := range row {
				if ink != 0 {
					img.SetRGBA(x, y, tilepreview.Color(colors[ink]))
				}
			}
		}
		return img
	}
	img := image.NewRGBA(image.Rectangle{Max: bounds.Size()})
	inks := tilepreview.Colors(tile.PalettePair{colors})[0]
	origin := image.Pt(sprite.OriginX, sprite.OriginY).Add(bounds.Min)
	for _, part := range sprite.Parts {
		if part.Tile >= 0 && part.Tile < len(g.Tiles) {
			tilepreview.Raster(img, image.Pt(part.X, part.Y).Sub(origin), g.Tiles[part.Tile], inks, true)
		}
	}
	return img
}

func tilePicture(g tile.Project, set tile.SetID, cell int, colors [tile.Colors]byte) *image.RGBA {
	pattern := gem
	if sheet, ok := g.SheetFor(set); ok {
		if pixels, err := g.SheetPixels(set); err == nil {
			if cell < 1 || cell > len(pixels) {
				return tilepreview.SheetRaster(sheet, pixels, tile.PalettePair{colors, colors})
			}
			pattern = pixels[cell-1]
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, tile.Side, tile.Side))
	tilepreview.Raster(img, image.Point{}, pattern, tilepreview.Colors(tile.PalettePair{colors})[0], false)
	return img
}

// Only the active sample owns a texture. Leaving Palettes releases it so
// returning from Tiles or Sprites always reads the latest project artwork.
func (p *previewState) clearImage() {
	if p.picture != nil {
		p.picture.Dispose()
		p.picture = nil
	}
}

func (p *previewState) draw(screen *ebiten.Image, area image.Rectangle, g tile.Project, sprite actor.Sprite, colors [tile.Colors]byte) {
	if p.picture == nil || p.colors != colors {
		p.clearImage()
		var img *image.RGBA
		if p.sprite {
			img = spritePicture(g, sprite, colors)
		} else {
			img = tilePicture(g, p.set, p.cell, colors)
		}
		p.picture, p.colors = ebiten.NewImageFromImage(img), colors
	}
	size := p.picture.Bounds().Size()
	b := previewBounds(area, size)
	if p.sprite {
		tilepreview.Checkerboard(screen, b, 6)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(b.Dx())/float64(size.X), float64(b.Dy())/float64(size.Y))
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	screen.DrawImage(p.picture, &op)
}

// Enlarge small drawings at integer zoom and fit even the longest sheets.
func previewBounds(area image.Rectangle, size image.Point) image.Rectangle {
	zoom := min(area.Dx()/size.X, area.Dy()/size.Y)
	if zoom > 0 {
		size = size.Mul(zoom)
	} else if area.Dx()*size.Y < area.Dy()*size.X {
		size = image.Pt(area.Dx(), max(1, size.Y*area.Dx()/size.X))
	} else {
		size = image.Pt(max(1, size.X*area.Dy()/size.Y), area.Dy())
	}
	return image.Rectangle{Max: size}.Add(area.Min.Add(area.Size().Sub(size).Div(2)))
}
