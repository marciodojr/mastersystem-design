package rombuild

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestReviewedPatternChanges(t *testing.T) {
	m, err := ReadProject("../../../romkit/examples/grimoires/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	// Leave room for the test sheet and its retained map pattern.
	m.Rooms[3].Scenery = nil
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
	// Grow and trim a movable sheet. Its two extra identities are beyond
	// the fixed slot limit and can still be kept by a map reference.
	if _, err = g.SizeSheet(id, "", 4, 1, 0); err != nil {
		t.Fatal(err)
	}
	sheet, _ := g.SheetFor(id)
	if err = g.AllocateSheet(id, sheet.Cells); err != nil {
		t.Fatal(err)
	}
	if _, err = g.SizeSheet(id, "", 2, 1, 0); err != nil {
		t.Fatal(err)
	}
	g.Tiles[n+2], g.Tiles[n+3] = tile.Tile{1}, tile.Tile{2}
	slots := g.Catalog.Slots
	sheet, _ = g.SheetFor(id)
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

// An obsolete Generator preview must neither pin slots nor change playable rooms.
func TestRetiredTileLayout(t *testing.T) {
	data, err := os.ReadFile("../../../romkit/examples/gopickuproom/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	original, err := ParseProject(data)
	if err != nil {
		t.Fatal(err)
	}
	legacy := bytes.Replace(data, []byte("{"), []byte(`{"tileLayout":[[0,9999]],`), 1)
	got, err := ParseProject(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Fatal("retired layout changed project data")
	}
	if _, err := got.PlanPatterns("", true, true); err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(saved, []byte(`"tileLayout"`)) {
		t.Fatal("saved retired layout")
	}
	reopened, err := ParseProject(saved)
	if err != nil || !reflect.DeepEqual(reopened, original) {
		t.Fatalf("project changed after reopening: %v", err)
	}
	if _, err := ParseProject(bytes.Replace(legacy, []byte("tileLayout"), []byte("tileLayouTypo"), 1)); err == nil {
		t.Fatal("accepted unknown manifest field")
	}
}
