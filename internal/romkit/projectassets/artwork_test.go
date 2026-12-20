package projectassets

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestArtworkIdentity(t *testing.T) {
	red := [tile.Colors]byte{3: 3}
	p := NewPalettes(red)
	g := tile.NewProject()
	g.EnsureCatalog()
	p.BindSets(&g)
	before := p.Clone()
	reordered := [tile.Colors]byte{7: 3}
	next, ids, err := p.WithArtwork("Fruit", tile.PalettePair{red, reordered})
	if err != nil || ids != [2]PaletteID{1, 2} || !reflect.DeepEqual(before, *p) || !reflect.DeepEqual(next.Slots, p.Slots) {
		t.Fatal("ordered reuse", ids, err)
	}
	next.Slots[0] = ids[1]
	p.BindSets(&g)
	next.BindSets(&g)
	if pair, err := next.ArtworkPair(g.Catalog.Sets[0]); err != nil || pair[0] != red {
		t.Fatal("game reassignment recolored existing artwork")
	}
	if err := g.CreateSet("Fruit"); err != nil {
		t.Fatal(err)
	}
	next.BindSets(&g)
	if got := g.Catalog.Sets[1].PaletteIDs; got != [2]PaletteID{2, 1} {
		t.Fatal("new set missed game colors", got)
	}
	if err := g.DuplicateSet(g.Catalog.Sets[0].ID, "Copy"); err != nil || g.Catalog.Sets[2].PaletteIDs != g.Catalog.Sets[0].PaletteIDs {
		t.Fatal("duplicate lost pair", err)
	}
	more, matched, err := next.WithArtwork("Fruit", tile.PalettePair{reordered, reordered})
	if err != nil || matched != [2]PaletteID{2, 2} || !reflect.DeepEqual(more, next) {
		t.Fatal("repeated import added duplicate palette")
	}
	g.Catalog.Sets[1].PaletteIDs[1] = 77
	if next.ValidateSets(g) == nil {
		t.Fatal("accepted dangling artwork palette")
	}
}
