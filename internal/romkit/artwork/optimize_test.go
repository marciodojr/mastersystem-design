package artwork

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestEightOrientations(t *testing.T) {
	src, r, _ := orientationSheet(t)
	// Crop to the first two rows, containing the eight views of A.
	r.Crop.Max.Y = 33
	r.Rows = 2
	r.Slot = 1
	imported, _, err := ImportSheet(src, r)
	if err != nil {
		t.Fatal(err)
	}
	result := checkReplay(t, src, nil, imported.Recipe, nil)
	if result.Usage != (Usage{SourceCells: 8, ExactPatterns: 8, Editable: 1, Generated: 1, Slots: 2, PatternBytes: 64, ExactBytes: 256, SavedBytes: 192}) {
		t.Fatal(result.Usage)
	}
	p, err := result.Project()
	if err != nil {
		t.Fatal(err)
	}
	layers := tilemap.NewLayers()
	for i, cell := range result.Cells {
		layers.Visual[0][i] = tilemap.Cell{Tile: cell.Pattern, Transform: cell.Transform, Palette: cell.Palette}
	}
	_, generated, err := layers.EncodeProjectBackground(p, tile.PalettePair{})
	if err != nil || len(generated) != 1 {
		t.Fatal(generated, err)
	}
}

func TestSymmetricTiesAndDuplicateColors(t *testing.T) {
	r := Recipe{Name: "Distinct indices", Columns: 3, Rows: 1, Palette: tile.NewProject().Palette, Optimize: true}
	r.Palette[15] = r.Palette[1]
	// A corner can reach the upper right by either a flip or a rotation.
	r.Overrides = []Pixel{{0, 0, 1}, {15, 0, 1}, {23, 0, 15}}
	result := checkReplay(t, encode(t, image.NewGray(image.Rect(0, 0, 24, 8))), nil, r, nil)
	if result.Cells[1] != (Cell{Transform: tile.FlipHorizontal}) || result.Cells[2] != (Cell{Pattern: 1}) || result.Usage.Generated != 0 || result.Usage.SavedBytes != 32 {
		t.Fatal(result)
	}
}
