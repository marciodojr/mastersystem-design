package maps

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// placementOrigin snaps the group's center to the closest possible location.
// A room-spanning axis has only one valid origin, even in a zoomed viewport.
func (r *Room) placementOrigin(cursor image.Point) image.Point {
	size := r.groupSize()
	cell := r.CellSize()
	pos := cursor.Sub(r.ContentOrigin())
	axis := func(pixel, tiles, limit int) int {
		if tiles == limit {
			return 0
		}
		// Even spans center on a grid line. Round before subtracting the
		// half-width so a negative origin still fails the room bounds check.
		if tiles%2 == 0 {
			pixel += cell / 2
		}
		return pixel/cell - tiles/2
	}
	return image.Pt(axis(pos.X, size.X, tilemap.Columns), axis(pos.Y, size.Y, tilemap.Rows))
}

// Cache at native resolution so moving the pointer and zooming only reposition
// and scale the image. Sheet edits invalidate the key in TilesChanged and syncGroups.
type stampKey struct {
	group         groupChoice
	transform     tile.Transform
	colors        tile.PalettePair
	palette       int
	scenery, skip bool
}

type stampPreview struct {
	key     stampKey
	picture *ebiten.Image
}

func (r *Room) drawStampPreview(view *ebiten.Image, origin, at image.Point, p tile.Project) {
	size := r.groupSize()
	if size.X > tilemap.Columns || size.Y > tilemap.Rows {
		return
	}
	key := stampKey{group: r.group, transform: r.Transform, colors: r.MapPalettes(p), palette: r.paletteChoice(), scenery: r.Tool == PaintScenery, skip: r.skipBlanks}
	cached := &r.hoverStamp
	if cached.picture == nil || cached.key != key {
		img := image.NewRGBA(image.Rectangle{Max: size.Mul(tile.Side)})
		src := sourceFor(p, r.group.set)
		src.SkipBlank, src.TransparentZero = key.skip, key.scenery
		src.Paint(img, img.Bounds(), r.group.region, tilepreview.Colors(key.colors), r.Transform, r.brushPalette())
		if cached.picture == nil || cached.picture.Bounds() != img.Bounds() {
			cached.picture = ebiten.NewImageFromImage(img)
		} else {
			cached.picture.WritePixels(img.Pix)
		}
		cached.key = key
	}
	pos := origin.Add(at.Mul(r.CellSize()))
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(r.Zoom), float64(r.Zoom))
	op.GeoM.Translate(float64(pos.X), float64(pos.Y))
	op.ColorScale.ScaleAlpha(0.75)
	view.DrawImage(cached.picture, &op)
}
