package palettes

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestProjectPaletteBadges(t *testing.T) {
	e := &Editor{Catalog: projectassets.Palettes{Slots: []tile.PaletteID{1, 2}}}
	e.Graphics = func() (tile.Project, [][]int) {
		return tile.Project{Catalog: &tile.Catalog{Sets: []tile.TileSet{
			{PaletteIDs: [2]tile.PaletteID{3, 3}},
			{PaletteIDs: [2]tile.PaletteID{1, 4}},
			{PaletteIDs: [2]tile.PaletteID{4, 2}},
		}}}, nil
	}
	v := palettePass{Editor: e, artwork: e.artworkCounts()}
	for id, want := range map[tile.PaletteID]string{1: "Slot 0", 2: "Slot 1", 3: "Artwork", 4: "Artwork", 5: "Unused"} {
		if got := v.badge(id); got != want {
			t.Errorf("palette %d: got %q, want %q", id, got, want)
		}
	}
	for id, want := range map[tile.PaletteID]string{3: "1 tile set", 4: "2 tile sets"} {
		if got := e.usage(id, v.artwork[id]); got != want {
			t.Errorf("palette %d: got %q, want %q", id, got, want)
		}
	}
	e.Catalog.Slots[1] = 1
	if v.badge(1) != "0 + 1" || v.badge(2) != "Artwork" {
		t.Fatal("shared game assignment did not update badges")
	}
}
