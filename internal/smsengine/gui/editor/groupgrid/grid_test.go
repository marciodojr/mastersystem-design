package groupgrid

import (
	"image"
	"image/color"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestPictureBanksAndSpriteTransparency(t *testing.T) {
	src := Source{Sheet: tile.Sheet{Columns: 2, Rows: 1, Cells: []tile.SheetCell{{Palette: 0}, {Palette: 1}}}, Pixels: []tile.Tile{{1}, {1}}}
	colors := tilepreview.Colors(tile.PalettePair{{3, 12}, {48, 63}})
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for _, sprite := range []bool{false, true} {
		src.Sprite = sprite
		src.Paint(img, img.Bounds(), image.Rect(0, 0, 2, 1), colors, tile.Identity, nil)
		first, zero := colors[0][1], colors[0][0]
		if sprite {
			first, zero = colors[1][1], tilepreview.CheckerColor(2, 0, 4)
		}
		if img.RGBAAt(0, 8) != first || img.RGBAAt(16, 8) != colors[1][1] || img.RGBAAt(2, 8) != zero || img.RGBAAt(0, 7) != (color.RGBA{}) {
			t.Fatal("incorrect centering, palette or transparency", sprite)
		}
	}
}

func TestDefaultGridAndZoom(t *testing.T) {
	for _, panel := range []image.Rectangle{image.Rect(20, 30, 368, 198), image.Rect(20, 30, 298, 430), image.Rect(20, 30, 384, 600)} {
		grid := New(panel, DefaultZoom)
		if grid.Columns != 8 || grid.Rows != 7 || !grid.Bounds.In(panel) || grid.Limit(56) != 0 || grid.Limit(57) != 1 {
			t.Fatal(grid)
		}
		for i := range 56 {
			if grid.Index(grid.Picture(i).Add(grid.Bounds.Min).Min, 0) != i {
				t.Fatal("picture hit", i)
			}
		}
		larger, smaller := New(panel, DefaultZoom+1), New(panel, DefaultZoom-1)
		if larger.Columns >= 8 || smaller.Columns <= 8 || larger.Panel != grid.Panel || smaller.Panel != grid.Panel {
			t.Fatal("zoom changed the viewport or direction", larger, smaller)
		}
	}
}

func TestPreviewDimensions(t *testing.T) {
	for _, tc := range []struct {
		preview Preview
		want    string
	}{
		{Preview{Region: image.Rect(4, 2, 5, 3)}, "1 × 1 tile"},
		{Preview{Region: image.Rect(0, 0, 1, 3)}, "1 × 3 tiles"},
		{Preview{Region: image.Rect(0, 0, 2, 1), Transform: tile.Rotate90, Mixed: true}, "1 × 2 tiles · P0 + P1"},
	} {
		if got := tc.preview.dimensions(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
