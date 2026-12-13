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
	palettes [tile.MaxTiles][tile.Colors]byte
}

func (c *thumbnailCache) draw(screen *ebiten.Image, bounds image.Rectangle, project tile.Project, slot int) {
	const columns = 32
	if c.sheet == nil {
		c.sheet = ebiten.NewImage(columns*8, tile.MaxTiles/columns*8)
		c.buffer = image.NewRGBA(box(0, 0, 8, 8))
	}
	src := c.sheet.SubImage(box(slot%columns*8, slot/columns*8, 8, 8)).(*ebiten.Image)
	if !c.valid[slot] || c.palettes[slot] != project.Palette || c.patterns[slot] != project.Tiles[slot] {
		c.patterns[slot] = project.Tiles[slot]
		c.valid[slot] = true
		c.palettes[slot] = project.Palette
		var colors [tile.Colors]color.RGBA
		for i, v := range project.Palette {
			colors[i] = tilepreview.Color(v)
		}
		tilepreview.Raster(c.buffer, image.Point{}, project.Tiles[slot], colors, false)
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
