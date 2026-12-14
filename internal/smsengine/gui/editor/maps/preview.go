package maps

import (
	"image"
	"image/color"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Preview collects per-cell palette indices and sprite demand for the map overlays.
type Preview struct {
	Palette                    [tilemap.Rows][tilemap.Columns]uint8
	SceneSprites, PeakScanline int
}

func Colors(paletteBytes tile.PalettePair) [2][tile.Colors]color.RGBA {
	var palettes [2][tile.Colors]color.RGBA
	for bank, colors := range paletteBytes {
		for i, value := range colors {
			palettes[bank][i] = tilepreview.Color(value)
		}
	}
	return palettes
}

func (p *Preview) Raster(layers tilemap.Layers, graphics tile.Project, library actor.Library, paletteBytes tile.PalettePair, visible func(bool) bool) (*image.RGBA, *image.RGBA) {
	theme := ui.DefaultTheme()
	palettes := Colors(paletteBytes)
	bounds := image.Rect(0, 0, tilemap.Columns*tile.Side, tilemap.Rows*tile.Side)
	preview, sprites := image.NewRGBA(bounds), image.NewRGBA(bounds)
	var priority [tilemap.Rows * tile.Side][tilemap.Columns * tile.Side]bool
	for row, cells := range layers.Visual {
		for column, base := range cells {
			scenery := layers.Scenery[row][column]

			pattern, palette, err := tilemap.Composite(base, scenery, graphics.Tiles, paletteBytes)
			if err == nil && (base.Priority || scenery != nil && scenery.Priority) {
				for pixel, value := range pattern {
					priority[row*tile.Side+pixel/tile.Side][column*tile.Side+pixel%tile.Side] = value != 0
				}
			}

			showBase := visible(base.Priority)
			showScenery := scenery != nil && visible(scenery.Priority)
			if !showBase && !showScenery {
				continue
			}
			switch {
			case !showBase:
				pattern, palette, err = tilemap.Composite(*scenery, nil, graphics.Tiles, paletteBytes)
			case scenery != nil && !showScenery:
				pattern, palette, err = tilemap.Composite(base, nil, graphics.Tiles, paletteBytes)
			}
			if err != nil {
				// Keep a palette conflict visible until the author resolves it.
				for y := range tile.Side {
					for x := range tile.Side {
						fill := theme.Background
						if (x+y)%2 == 0 {
							fill = theme.Warning
						}
						preview.SetRGBA(column*tile.Side+x, row*tile.Side+y, fill)
					}
				}
				continue
			}
			p.Palette[row][column] = palette
			tilepreview.Raster(preview, image.Pt(column, row).Mul(tile.Side), pattern, palettes[palette], !showBase)
		}
	}
	p.renderGameplay(sprites, layers.Placements, graphics, library, palettes[1], priority)
	return preview, sprites
}

// renderGameplay estimates the initial SAT in player-first placement order.
// Background priority masks only nonzero background indices.
func (p *Preview) renderGameplay(surface *image.RGBA, placements []tilemap.Placement, graphics tile.Project, library actor.Library, palette [tile.Colors]color.RGBA, priority [192][256]bool) {
	var scanlines, demand [192]int
	occupied := 0
	p.SceneSprites, p.PeakScanline = 0, 0
	for _, kind := range [...]tilemap.Object{tilemap.Spawn, tilemap.Pickup} {
		for _, placement := range placements {
			if placement.Type != kind {
				continue
			}
			definition, _ := library.Entity(placement.DefinitionID)
			sprite, _ := library.Graphic(definition, 0)
			capacity := len(sprite.Parts)
			if animation, ok := library.Animation(definition.Animation); ok {
				for _, frame := range animation.Frames {
					if graphic, ok := library.Sprite(frame.Sprite); ok {
						capacity = max(capacity, len(graphic.Parts))
					}
				}
			}
			if kind == tilemap.Spawn {
				capacity = max(1, capacity)
			}
			p.SceneSprites += capacity
			assigned := occupied+capacity <= 64
			if assigned {
				occupied += capacity
			}
			for _, part := range sprite.Parts {
				x := placement.Column*tile.Side + part.X - sprite.OriginX
				y := placement.Row*tile.Side + part.Y - sprite.OriginY
				if x < 0 || x >= 256 || y < 0 || y >= 192 || part.Tile < 0 || part.Tile >= len(graphics.Tiles) {
					continue
				}
				for dy := 0; dy < tile.Side && y+dy < 192; dy++ {
					py := y + dy
					demand[py]++
					p.PeakScanline = max(p.PeakScanline, demand[py])
					if !assigned {
						continue
					}
					scanlines[py]++
					if scanlines[py] > 8 {
						continue
					}
					for dx := 0; dx < tile.Side && x+dx < 256; dx++ {
						px := x + dx
						value := graphics.Tiles[part.Tile][dy*tile.Side+dx]
						if value != 0 && !priority[py][px] && surface.RGBAAt(px, py).A == 0 {
							surface.SetRGBA(px, py, palette[value])
						}
					}
				}
			}
		}
	}
}
