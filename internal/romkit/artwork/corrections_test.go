package artwork

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestScopedCorrections(t *testing.T) {
	src := encode(t, image.NewGray(image.Rect(0, 0, 16, 8)))
	r := Recipe{Name: "Mirrors", Columns: 2, Rows: 1, Palette: tile.NewProject().Palette, Optimize: true, Overrides: []Pixel{{0, 0, 1}, {15, 0, 1}}}
	r.Corrections = []Correction{{Pixel{14, 0, 2}, "shared"}, {Pixel{3, 0, 3}, "local"}}
	a := checkReplay(t, src, nil, r, nil)
	at := func(x int) byte { c := a.Cells[x/8]; return c.Transform.Apply(a.Patterns[c.Pattern])[x%8] }
	if at(1) != 2 || at(14) != 2 || at(3) != 3 || at(12) != 0 || len(a.Patterns) != 2 || a.ColorRMSE <= 0 {
		t.Fatal(a)
	}
	for _, bad := range []Correction{{Pixel{1, 0, 3}, "shared"}, {Pixel{0, 0, 1}, ""}, {Pixel{16, 0, 1}, "local"}, {Pixel{3, 0, 4}, "local"}} {
		r.Corrections = append(r.Corrections[:2], bad)
		if _, err := Convert(src, nil, r, nil); err == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
}
