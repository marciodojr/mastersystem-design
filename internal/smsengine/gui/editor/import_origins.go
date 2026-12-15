package editor

import (
	"fmt"
	"image"
	"image/color"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
)

func (a *artImport) origin(p image.Point) artwork.PixelOrigin {
	return a.review.Source.Origins[p.Y*a.review.Grid.Bounds().Dx()+p.X]
}

func (a *artImport) pixelStatus(p image.Point, index byte) string {
	origin := a.origin(p)
	label := [...]string{"Opaque", "Transparent", "Partial alpha", "Padding"}[origin]
	kind := "Index"
	if origin == artwork.Transparent || origin == artwork.Padding {
		kind = "Backdrop"
	}
	for _, edit := range a.edits {
		if edit.X == p.X && edit.Y == p.Y {
			kind = "Edited"
			break
		}
	}
	return fmt.Sprintf("Pixel %d,%d · %s · %s %02d · Ink %02d", p.X, p.Y, label, kind, index, a.ink)
}

// Rasterize only the visible region. Corrections remain visible over the source
// markings so the overlay can stay enabled while painting.
func (a *artImport) originPreview(region image.Rectangle, z int) *image.RGBA {
	dst := image.NewRGBA(image.Rectangle{Max: region.Size().Mul(z)})
	edited := make(map[image.Point]bool, len(a.edits))
	for _, e := range a.edits {
		edited[image.Pt(e.X, e.Y)] = true
	}
	step := max(1, min(6, z/2))
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			p := image.Pt(x, y)
			origin := a.origin(p)
			base := a.review.Grid.RGBAAt(x, y)
			if edited[p] {
				origin = artwork.Opaque
			}
			for j := range z {
				for i := range z {
					u, v := x*z+i, y*z+j
					c := base
					switch origin {
					case artwork.Transparent:
						c = color.RGBA{122, 136, 153, 255}
						if (u/step+v/step)%2 == 0 {
							c = color.RGBA{189, 201, 214, 255}
						}
					case artwork.Padding:
						c = color.RGBA{46, 48, 70, 255}
						if (u+v)%8 < 2 {
							c = color.RGBA{183, 164, 225, 255}
						}
					case artwork.PartialAlpha:
						if u%5 == 0 && v%5 == 0 {
							c = color.RGBA{255, 255, 255, 255}
						}
					}
					dst.SetRGBA(u-region.Min.X*z, v-region.Min.Y*z, c)
				}
			}
		}
	}
	return dst
}
