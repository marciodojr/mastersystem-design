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
