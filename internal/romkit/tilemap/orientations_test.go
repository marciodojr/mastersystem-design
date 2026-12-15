package tilemap

import (
	"os"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// TestOrientationSheet checks the independent indexed reference for artwork import.
func TestOrientationSheet(t *testing.T) {
	data, err := os.ReadFile("testdata/orientations.txt")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(rows) != 24 {
		t.Fatalf("got %d rows, want 24", len(rows))
	}
	var cells [12]tile.Tile
	for y, row := range rows {
		if len(row) != 32 {
			t.Fatalf("row %d has %d pixels, want 32", y, len(row))
		}
		for x, index := range row {
			if index < '0' || index > '3' {
				t.Fatalf("bad index at (%d,%d)", x, y)
			}
			cells[y/8*4+x/8][y%8*8+x%8] = byte(index - '0')
		}
	}
	order := []Transform{Identity, Rotate90, Rotate180, Rotate270, FlipHorizontal, FlipVertical, FlipDiagonal, FlipAntidiagonal}
	seen := map[tile.Tile]bool{}
	for i, transform := range order {
		if transform.Apply(cells[0]) != cells[i] || seen[cells[i]] {
			t.Fatalf("cell %d must be a distinct %q orientation", i, transform)
		}
		seen[cells[i]] = true
		if transform.Apply(cells[9]) != cells[9] {
			t.Fatalf("symmetric control changed under %q", transform)
		}
	}
	near := cells[0]
	near[63] = 3
	if cells[8] != cells[0] || cells[10] != cells[9] || cells[11] != near || seen[near] || seen[cells[9]] || cells[9] == near {
		t.Fatal("expected repeat, symmetric pair and distinct one-pixel variant")
	}
}
