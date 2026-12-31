package grimoires_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Measure the playable game including the four stepping stones.
func TestGrimoiresDungeonBudget(t *testing.T) {
	m, err := rombuild.ReadProject(romtest.ManifestName)
	if err != nil {
		t.Fatal(err)
	}
	game, err := rombuild.BuildWithUsage(romtest.ManifestName, filepath.Join(t.TempDir(), "game.sms"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("game: %s, static RAM %d B, stack budget %d B", game, game.StaticRAMBytes, game.StackBudgetBytes)
	bg, err := m.BackgroundUsage()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d patterns, %d background slots left", bg.Slots, bg.Remaining)
}

func TestGrimoiresRuinsLayout(t *testing.T) {
	m, err := rombuild.ReadProject(romtest.ManifestName)
	if err != nil {
		t.Fatal(err)
	}
	forest, ruins := m.Rooms[0], m.Rooms[1]
	if len(ruins.Placements) != 1 || ruins.Placements[0].Type != tilemap.Spawn || ruins.Placements[0].Column != 0 || ruins.Placements[0].Row != 16 {
		t.Fatal("expected a landing at the west doorway")
	}
	check := func(r rombuild.Room, x, y int, blocked bool) {
		t.Helper()
		if (r.Environment[y][x].Properties&tilemap.Solid != 0) != blocked {
			t.Fatalf("%s (%d,%d): want solid=%v", r.ID, x, y, blocked)
		}
		if !blocked && (r.Tilemap[y][x].Priority || r.Tilemap[y-1][x].Priority) {
			t.Fatalf("priority hides traveler at %s (%d,%d)", r.ID, x, y)
		}
	}
	graphics, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	sheet, ok := graphics.SheetFor(2)
	if !ok || sheet.Columns != 2 || sheet.Rows != 2 || len(sheet.Cells) != 4 {
		t.Fatal("missing broken pillar sheet")
	}
	for i, c := range sheet.Cells {
		x, y := 5+i%2, 10+i/2
		check(ruins, x, y, false)
		cell := ruins.Tilemap[y][x]
		if cell.TileID != c.TileID || cell.Palette != 1 || cell.Transform != c.Transform || ruins.Scenery[y][x] != nil || ruins.Environment[y][x].Properties != 0 {
			t.Fatalf("broken pillar at (%d,%d)", x, y)
		}
	}
	// The stepped stone surround narrows to three tiles at the crown.
	for y, halfWidth := range []int{1, 2, 2, 3, 3} {
		for x := 25; x <= 31; x++ {
			check(forest, x, 9+y, x >= 28-halfWidth && x <= 28+halfWidth)
		}
	}
	for x := 25; x <= 31; x++ {
		check(forest, x, 14, x != 28)
	}
	for y := 15; y <= 17; y++ {
		for x := 14; x <= 29; x++ {
			check(forest, x, y, false)
		}
		for x := 0; x < 14; x++ {
			check(ruins, x, y, x < 2 && y != 16)
		}
	}
	for _, y := range []int{14, 18} {
		check(ruins, 0, y, true)
	}
	for y := range ruins.Environment {
		for x := 14; x <= 17; x++ {
			check(ruins, x, y, true)
		}
	}
	for x := 18; x <= 24; x++ {
		check(ruins, x, 16, false)
	}
	for y := 10; y <= 16; y++ {
		check(ruins, 24, y, false)
	}
	check(ruins, 24, 9, true)
	check(ruins, 24, 8, true)
}

func TestGrimoiresSheetPaint(t *testing.T) {
	m, err := rombuild.ReadProject(romtest.ManifestName)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	original := g.Clone()
	set := g.Catalog.Sheets[0].Set
	for i := range 2 {
		pixels, err := g.SheetPixels(set)
		if err != nil {
			t.Fatal(err)
		}
		pixels[0][i] ^= 1
		g, err = g.PaintSheet(set, pixels, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := g.SheetPixels(set)
		if !slices.Equal(got, pixels) || !slices.Equal(g.Catalog.Slots, original.Catalog.Slots) {
			t.Fatal("paint changed other cells or allocated slots")
		}
	}
	before, err := m.BackgroundUsage()
	if err != nil {
		t.Fatal(err)
	}
	if err = m.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	after, err := m.BackgroundUsage()
	if err != nil || before != after {
		t.Fatal("unplaced change affected ROM", before, after, err)
	}
	if err := m.ValidateWorkspace(); err != nil {
		t.Fatal(err)
	}
}
