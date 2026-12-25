package groupgrid

import (
	"image"
	"image/color"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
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
		if grid.Columns != 7 || grid.Rows != 7 || !grid.Bounds.In(panel) || grid.Limit(49) != 0 || grid.Limit(50) != 1 {
			t.Fatal(grid)
		}
		for i := range 49 {
			if grid.Index(grid.Picture(i).Add(grid.Bounds.Min).Min, 0) != i {
				t.Fatal("picture hit", i)
			}
		}
		larger, smaller := New(panel, DefaultZoom+1), New(panel, DefaultZoom-1)
		if larger.Columns >= 7 || smaller.Columns <= 7 || larger.Panel != grid.Panel || smaller.Panel != grid.Panel {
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

func TestFractionalScrollAndLimits(t *testing.T) {
	panel := image.Rect(0, 0, 270, 168)
	g := New(panel, DefaultZoom)
	var b Browser
	at := g.Bounds.Min.Add(image.Pt(4, 4))
	wheel := func(y float64, count int) bool {
		return b.Wheel(interaction.Input{WheelY: y}, at, panel, g, count, DefaultZoom, nil)
	}
	if wheel(-.25, 49) {
		t.Fatal("list that fits should hand off the wheel")
	}
	for i := 1; i <= 8; i++ {
		if !wheel(-.25, 81) || b.PickerRow != i/4 {
			t.Fatal(i, b.PickerRow)
		}
	}
	for range 4 {
		wheel(.25, 81)
	}
	if b.PickerRow != 1 {
		t.Fatal("reverse", b.PickerRow)
	}
	wheel(-8.75, 81)
	wheel(1, 81)
	if b.PickerRow != g.Limit(81)-1 {
		t.Fatal("retained overscroll at bottom", b.PickerRow)
	}
	wheel(9.5, 81)
	wheel(-1, 81)
	if b.PickerRow != 1 {
		t.Fatal("retained overscroll at top", b.PickerRow)
	}
	wheel(-.75, 81)
	b.Wheel(interaction.Input{Primary: true, WheelY: 1}, at, panel, g, 81, DefaultZoom, func(z int) Layout { return New(panel, z) })
	row := b.PickerRow
	wheel(-.25, 81)
	if b.PickerRow != row {
		t.Fatal("zoom retained fractional scroll")
	}
	b.ResetScroll()
	wheel(-.75, 81)
	b.ResetScroll()
	wheel(-.25, 81)
	if b.PickerRow != 0 {
		t.Fatal("new list inherited partial scroll")
	}
}

func TestClippedGridScrollbar(t *testing.T) {
	g := New(image.Rect(0, 0, 270, 168), DefaultZoom).ClipRows(image.Rect(0, 0, 270, 26))
	if g.Columns != 7 || g.Rows != 1 || g.Limit(81) != 11 {
		t.Fatal(g)
	}
	var b Browser
	bar := b.Scrollbar(g, 81)
	if bar.Thumb.Empty() || !bar.Track.In(g.Panel) {
		t.Fatal(bar)
	}
	b.Drag(bar.Thumb.Min, true, true, bar)
	b.Drag(bar.Track.Max, false, true, bar)
	b.Drag(bar.Track.Max, false, false, bar)
	if b.Dragging || g.Index(g.Picture(3).Min.Add(g.Bounds.Min), b.PickerRow) != 80 {
		t.Fatal("last group unreachable", b.PickerRow)
	}
}

func TestMapPreviewBlankAndSceneryPixels(t *testing.T) {
	src := Source{Sheet: tile.Sheet{Columns: 2, Cells: []tile.SheetCell{{}, {}}}, Pixels: []tile.Tile{{1}, {}}}
	colors := tilepreview.Colors(tile.PalettePair{{3, 12}, {48, 63}})
	bank := byte(1)
	for _, tc := range []struct {
		skip, scenery bool
		zero, blank   uint8
	}{{false, false, 255, 255}, {true, false, 255, 0}, {false, true, 0, 0}} {
		src.SkipBlank, src.TransparentZero = tc.skip, tc.scenery
		img := image.NewRGBA(image.Rect(0, 0, 8, 16))
		src.Paint(img, img.Bounds(), image.Rect(0, 0, 2, 1), colors, tile.Rotate90, &bank)
		if img.RGBAAt(7, 0) != colors[1][1] || img.RGBAAt(6, 0).A != tc.zero || img.RGBAAt(7, 8).A != tc.blank {
			t.Errorf("incorrect rotated preview for %+v", tc)
		}
	}
}

func TestPreferredHeightUsesHorizontalSpace(t *testing.T) {
	for _, tc := range []struct{ width, height, cell int }{
		{344, 0, 40}, {258, 0, 31}, {264, 0, 32}, {336, MinHeight, 39}, {352, 210, 42},
	} {
		h := PreferredHeight(tc.width, tc.height)
		g := New(image.Rect(0, 0, tc.width, h), DefaultZoom)
		if g.Cell != tc.cell || g.Columns != 7 || g.Rows != 7 || g.Bounds.Max.X > tc.width-scrollbarWidth {
			t.Fatalf("wrong picker sizing at %d × %d: %+v", tc.width, tc.height, g)
		}
	}
}
