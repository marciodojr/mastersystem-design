package rombuild

import (
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestReviewedPatternChanges(t *testing.T) {
	m, err := ReadProject("../../../romkit/examples/grimoires/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	id, err := g.SizeSheet(0, "Test", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	plan, err := m.PlanPatterns("Test", false, false)
	if err != nil {
		t.Fatal(err)
	}
	n := len(g.Tiles)
	if len(plan.After) != n+2 || plan.Exported[n] != plan.Exported[n+1] || plan.After[n] == plan.After[n+1] {
		t.Fatal("allocation or export reuse")
	}
	src, _, _ := m.Graphics()
	original, _ := src.SheetFor(id)
	if len(src.Tiles) != n || len(original.Stored) != 2 {
		t.Fatal("preview modified source")
	}
	m = plan.Project
	g, _, _ = m.Graphics()
	if err = g.AddTiles(id, []tile.Tile{{1}, {2}}); err != nil {
		t.Fatal(err)
	}
	slots := g.Catalog.Slots
	for i := n + 2; i < n+4; i++ {
		slots[i].SheetOnly = true
	}
	sheet, _ := g.SheetFor(id)
	slices.Reverse(sheet.Cells)
	(*m.Tilemap)[0][0].TileID = slots[n+2].ID
	if err = m.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	plan, err = m.PlanPatterns("", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plan.Before[:plan.Fixed], plan.After[:plan.Fixed]) || !slices.Contains(plan.After, slots[n+2].ID) || slices.Contains(plan.After, slots[n+3].ID) || !slices.Contains(plan.Unused, slots[n+3].ID) || slices.Index(plan.After, slots[n].ID) < slices.Index(plan.After, slots[n+1].ID) {
		t.Fatal("order, references or cleanup")
	}
}
