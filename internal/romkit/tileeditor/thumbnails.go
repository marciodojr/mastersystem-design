package tileeditor

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Cache by content so painting, history restoration and bank switches all
// invalidate the same way. Only visible slots are rasterized.
type thumbnailCache struct {
	sheet    *ebiten.Image
	buffer   *image.RGBA
	patterns [tile.MaxTiles]tile.Tile
	valid    [tile.MaxTiles]bool
	palette  [tile.Colors]byte
	colors   [tile.Colors]color.RGBA
}

func (c *thumbnailCache) draw(screen *ebiten.Image, bounds image.Rectangle, project tile.Project, slot int) {
	const columns = 32
	if c.sheet == nil || c.palette != project.Palette {
		if c.sheet == nil {
			c.sheet = ebiten.NewImage(columns*8, tile.MaxTiles/columns*8)
			c.buffer = image.NewRGBA(box(0, 0, 8, 8))
		}
		clear(c.valid[:])
		c.palette = project.Palette
		for i, v := range project.Palette {
			c.colors[i] = tilepreview.Color(v)
		}
	}
	src := c.sheet.SubImage(box(slot%columns*8, slot/columns*8, 8, 8)).(*ebiten.Image)
	if !c.valid[slot] || c.patterns[slot] != project.Tiles[slot] {
		c.patterns[slot] = project.Tiles[slot]
		c.valid[slot] = true
		tilepreview.Raster(c.buffer, image.Point{}, project.Tiles[slot], c.colors, false)
		src.WritePixels(c.buffer.Pix)
	}
	var op ebiten.DrawImageOptions
	scale := float64(bounds.Dx() / 8)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
	screen.DrawImage(src, &op)
}

func (c *thumbnailCache) dispose() {
	if c.sheet != nil {
		c.sheet.Dispose()
	}
	*c = thumbnailCache{}
}
