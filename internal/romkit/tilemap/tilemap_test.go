package tilemap

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestEncodeQuarterTurnAtPatternLimit(t *testing.T) {
	rows := make([][]Cell, Rows)
	for i := range rows {
		rows[i] = make([]Cell, Columns)
	}
	rows[4][6] = Cell{Tile: 1, Transform: Rotate90}
	patterns := make([]tile.Tile, PatternLimit)
	patterns[1][1] = 1
	if _, _, err := Encode(rows, patterns); err == nil || !strings.Contains(err.Error(), "(4, 6)") {
		t.Fatalf("expected a capacity error for cell (4, 6), got %v", err)
	}

	// An existing 270° pattern can supply 90° with both native flips.
	patterns[2] = Rotate270.Apply(patterns[1])
	data, added, err := Encode(rows, patterns)
	if err != nil {
		t.Fatal(err)
	}
	if word := binary.LittleEndian.Uint16(data[(4*Columns+6)*2:]); word != 2|horizontalFlag|verticalFlag || len(added) != 0 {
		t.Fatalf("expected existing pattern with both flips, got word %#x and %d new patterns", word, len(added))
	}
}

func TestTransformCompositionMatchesSequentialDrawing(t *testing.T) {
	var pattern tile.Tile
	for index := range pattern {
		pattern[index] = byte(index)
	}
	for _, current := range orientations {
		for _, operation := range orientations {
			want := operation.Apply(current.Apply(pattern))
			if got := current.Then(operation).Apply(pattern); got != want {
				t.Errorf("composing %q then %q differs from drawing sequentially", current, operation)
			}
		}
	}
}

func TestOptimizedRotationAtCapacity(t *testing.T) {
	p := tile.Project{Tiles: make([]tile.Tile, PatternLimit)}
	p.EnsureCatalog()
	p.Tiles[0] = tile.Tile{1, 2, 3, 4}
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 1, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}}}}
	layers := NewLayers()
	layers.Visual[0][0] = Cell{Transform: Rotate90, Palette: 1, Priority: true}
	target := Rotate90.Apply(p.Tiles[0])
	p.Tiles[447] = FlipHorizontal.Apply(target)
	if _, _, err := layers.EncodeProjectBackground(p, tile.PalettePair{}); err == nil {
		t.Fatal("legacy allocation unexpectedly changed")
	}
	p.Catalog.Sheets[0].Optimize = true
	for _, tc := range []struct {
		flip  Transform
		flags uint16
	}{
		{Identity, 0}, {FlipHorizontal, horizontalFlag}, {FlipVertical, verticalFlag}, {Rotate180, horizontalFlag | verticalFlag},
	} {
		p.Tiles[447] = tc.flip.Apply(target)
		data, extra, err := layers.EncodeProjectBackground(p, tile.PalettePair{})
		if err != nil || len(extra) != 0 || binary.LittleEndian.Uint16(data) != 447|tc.flags|priorityFlag|paletteFlag {
			t.Fatalf("%s: unexpected allocation or flags: %v", tc.flip, err)
		}
	}
	p.Tiles[447] = tile.Tile{}
	if _, _, err := layers.EncodeProjectBackground(p, tile.PalettePair{}); err == nil {
		t.Fatal("accepted rotation beyond 448 slots")
	}
}
