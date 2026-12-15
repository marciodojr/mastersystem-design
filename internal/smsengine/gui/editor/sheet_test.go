package editor

import (
	"image"
	"os"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSheetPlacementReview(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	path := importFixture(t, w)
	w.selectArtwork(path)
	w.importer.setSize(image.Pt(2, 2))
	w.previewImport()
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	g, _ := w.tiles.Snapshot()
	s := g.Catalog.Sheets[len(g.Catalog.Sheets)-1]
	before := w.Map.Room.Snapshot().Layers
	start := func() { w.beginSheetPlacement(s.Set, image.Rect(0, 0, 2, 1)) }
	key := func(k string) {
		if err := w.dispatch(interaction.Input{Keys: []string{k}}); err != nil {
			t.Fatal(err)
		}
	}
	start()
	if w.Tab != shell.MapTab || !w.placing.valid {
		t.Fatal(w.placing.message)
	}
	key("Escape")
	if w.Tab != shell.TilesTab || !reflect.DeepEqual(before, w.Map.Room.Layers) {
		t.Fatal("cancelled placement")
	}
	start()
	p := w.placing
	p.where.X = 31
	w.previewPlacement()
	key("Enter")
	if p.valid || w.placing == nil || !reflect.DeepEqual(before, w.Map.Room.Layers) {
		t.Fatal("accepted overflow")
	}
	p.where.X = 12
	p.where.Y = 10
	w.previewPlacement()
	if !p.valid {
		t.Fatal(p.message)
	}
	key("Enter")
	after := w.Map.Room.Snapshot().Layers
	if w.placing != nil || !reflect.DeepEqual(before.Scenery, after.Scenery) || !reflect.DeepEqual(before.Placements, after.Placements) || !reflect.DeepEqual(before.Environment, after.Environment) {
		t.Fatal("unrelated layers changed")
	}
	for i, c := range s.Cells[:2] {
		dest := after.Visual[10][12+i]
		if g.Catalog.Slots[dest.Tile].ID != c.TileID || dest.Transform != c.Transform || dest.Palette != c.Palette {
			t.Fatal("wrong placement", dest, c)
		}
	}
	w.Map.Room.RestoreHistory(false)
	if !reflect.DeepEqual(w.Map.Room.Layers, before) {
		t.Fatal("placement undo")
	}
	w.Map.Room.RestoreHistory(true)
	if !reflect.DeepEqual(w.Map.Room.Layers, after) {
		t.Fatal("placement redo")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	reopened, _ := w.tiles.Snapshot()
	if !reflect.DeepEqual(g.Catalog.Sheets, reopened.Catalog.Sheets) || !reflect.DeepEqual(after, w.Map.Room.Layers) {
		t.Fatal("reopen changed project")
	}
}

func TestWorkspaceSheetSeamHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	path := importFixture(t, w)
	w.selectArtwork(path)
	w.importer.setSize(image.Pt(2, 2))
	w.previewImport()
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.TilesTab)
	w.dispatch(interaction.Input{})
	before := w.tiles.CaptureHistory()
	s := before.Project.Catalog.Sheets[len(before.Project.Catalog.Sheets)-1]
	_, cols, _ := ui.LayoutArtworkEditor(w.ContentBounds().Size(), 108)
	view := ui.EditorCanvas.Layout(cols.Center).Viewport.Add(w.ContentBounds().Min)
	center := view.Min.Add(view.Size().Div(2))
	z := max(1, min(view.Dx()/256, view.Dy()/192))
	stroke := func(x int, first bool) {
		if err := w.dispatch(interaction.Input{Cursor: center.Add(image.Pt(x*z+z/2, z/2)), Left: interaction.Button{Down: true, Clicked: first}}); err != nil {
			t.Fatal(err)
		}
	}
	stroke(-2, true)
	stroke(1, false)
	if err := w.dispatch(interaction.Input{}); err != nil {
		t.Fatal(err)
	}
	if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil {
		t.Fatal(err)
	}
	edited := w.tiles.CaptureHistory()
	pixels, err := edited.Project.SheetPixels(s.Set)
	if err != nil || pixels[2][7] != 1 || pixels[3][0] != 1 || pixels[1][0] != 1 || len(edited.Project.Tiles) != len(before.Project.Tiles) {
		t.Fatal("seam or linked tile", pixels, err, w.Logs.Latest)
	}
	w.restore(false)
	if !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("seam undo")
	}
	w.restore(true)
	if !reflect.DeepEqual(edited.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("seam redo")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	saved := w.tiles.CaptureHistory()
	if !reflect.DeepEqual(saved.Project, edited.Project) {
		t.Fatal("sheet changed on reopen")
	}
}

func TestStoredSheetSparsePlacement(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	original, _ := w.tiles.Snapshot()
	w.selectArtwork("../../../../docs/games/grimoires/art/environments/dungeon/concept.webp")
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	g, _ := w.tiles.Snapshot()
	s := g.Catalog.Sheets[len(g.Catalog.Sheets)-1]
	if len(s.Stored) <= 512 || len(g.Tiles) != len(original.Tiles) {
		t.Fatal("lost sheet or allocated too early", len(s.Stored))
	}
	before := w.Map.Room.Snapshot().Layers
	w.beginSheetPlacement(s.Set, image.Rect(0, 0, 32, 24))
	if w.placing.valid {
		t.Fatal("whole room should exceed capacity")
	}
	w.updateSheetPlacementWithKeyForTest(t, "Escape")
	mask := map[image.Point]bool{{0, 0}: true, {2, 0}: true}
	w.beginSelectionPlacement(s.Set, image.Rect(0, 0, 3, 1), mask)
	if !w.placing.valid {
		t.Fatal(w.placing.message)
	}
	w.updateSheetPlacementWithKeyForTest(t, "Enter")
	placed, _ := w.tiles.Snapshot()
	if len(placed.Tiles) <= len(g.Tiles) || len(placed.Tiles) > len(g.Tiles)+2 {
		t.Fatal("wrong allocation")
	}
	for _, i := range []int{0, 2} {
		if placed.Catalog.Slots[w.Map.Room.Layers.Visual[0][i].Tile].ID != s.Cells[i].TileID {
			t.Fatal("wrong tile", i)
		}
	}
	if before.Visual[0][1] != w.Map.Room.Layers.Visual[0][1] {
		t.Fatal("gap overwritten")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	actual, _ := w.tiles.Snapshot()
	if !reflect.DeepEqual(actual.Catalog, placed.Catalog) {
		t.Fatal("catalog changed")
	}
}

func (w *workspace) updateSheetPlacementWithKeyForTest(t *testing.T, key string) {
	t.Helper()
	if err := w.dispatch(interaction.Input{Keys: []string{key}}); err != nil {
		t.Fatal(err)
	}
}
