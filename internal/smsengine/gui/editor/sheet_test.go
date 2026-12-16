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
	pview := w.placing
	cursor := pview.Panel.Viewport.Min.Add(pview.Panel.Viewport.Size().Div(2))
	wheel := func(y float64, shift, ctrl bool) {
		if err := w.dispatch(interaction.Input{Cursor: cursor, WheelY: y, Shift: shift, Primary: ctrl}); err != nil {
			t.Fatal(err)
		}
	}
	// The fitted room must overflow both axes before scrolling can move it.
	for next := pview.Zoom + 1; next <= 6; next++ {
		wheel(1, false, true)
		if pview.Zoom != next {
			t.Fatal("placement zoom", pview.Zoom, next)
		}
	}
	offset := pview.Offset
	wheel(-1, false, false)
	if pview.Offset.X != offset.X || pview.Offset.Y <= offset.Y {
		t.Fatal("placement vertical", offset, pview.Offset)
	}
	offset = pview.Offset
	wheel(-1, true, false)
	if pview.Offset.Y != offset.Y || pview.Offset.X <= offset.X || pview.Zoom != 6 {
		t.Fatal("placement horizontal", offset, pview.Offset)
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
	_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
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

// No held frame between the press and release, as with a quick mouse flick.
func TestQuickPencilReleaseHistory(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			if err := w.dispatch(interaction.Input{}); err != nil {
				t.Fatal(err)
			}
			if size.X == 1160 {
				// Swap in Active colors, then restore ink 1 with X after widening.
				w.Layout(848, 620)
				_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
				// One-row sheet header, Active colors heading and icon center.
				panel := cols.Right.Inset(8).Add(w.ContentBounds().Min)
				swap := image.Pt(panel.Max.X-ui.IconOnlyButtonSize/2, panel.Min.Y+88+28+ui.IconOnlyButtonSize/2)
				importClick(t, w, swap)
				w.Layout(size.X, size.Y)
				if err := w.dispatch(interaction.Input{Keys: []string{"X"}}); err != nil {
					t.Fatal(err)
				}
			}
			before := w.tiles.CaptureHistory().Project
			_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
			panel := ui.EditorCanvas.Layout(cols.Center)
			view := panel.Viewport
			// The working area can scroll when the toolbar wraps.
			z := max(1, min(view.Dx()/(33*8), view.Dy()/(25*8)))
			extent := image.Pt(33*8, 25*8).Mul(z)
			area := panel.Content(extent, extent.Sub(view.Size()).Div(2))
			origin := area.Bounds.Min.Add(image.Pt(16*8, 12*8).Mul(z)).Add(w.ContentBounds().Min)
			at := func(x int, down bool) {
				cursor := origin.Add(image.Pt(x, 7).Mul(z)).Add(image.Pt(z/2, z/2))
				if err := w.dispatch(interaction.Input{Cursor: cursor, Left: interaction.Button{Clicked: down, Down: down}}); err != nil {
					t.Fatal(err)
				}
			}
			at(1, true)
			at(4, false)
			want := before.Clone()
			for i := 57; i <= 60; i++ {
				want.Tiles[0][i] = 1
			}
			if got := w.tiles.CaptureHistory().Project; !reflect.DeepEqual(got, want) {
				t.Fatalf("expected only columns 1–4 painted in last row, got %v", got.Tiles[0][56:])
			}
			w.restore(false)
			if w.canRestore(false) || w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory().Project, before) {
				t.Fatal("one Undo must restore the complete original sheet")
			}
			w.restore(true)
			if !reflect.DeepEqual(w.tiles.CaptureHistory().Project, want) {
				t.Fatal("Redo lost the release endpoint")
			}
		})
	}
}

func TestSheetSearchAndPaintShareHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	dispatch := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	click := func(p image.Point) {
		dispatch(interaction.Input{Cursor: p, Left: interaction.Button{Clicked: true, Down: true}})
		dispatch(interaction.Input{Cursor: p})
	}
	undo := func() { dispatch(interaction.Input{Primary: true, Keys: []string{"Z"}, Text: []rune("z")}) }
	redo := func() { dispatch(interaction.Input{Primary: true, Keys: []string{"Y"}, Text: []rune("y")}) }
	search := image.Pt(210, 492)
	canvas := image.Pt(315, 305)
	click(canvas)
	edited := w.tiles.CaptureHistory()
	click(search)
	if !w.tiles.SearchFocused() || !w.canRestore(false) {
		t.Fatal("focus hid drawing history")
	}
	for _, frame := range []string{"D", "ef"} {
		dispatch(interaction.Input{Text: []rune(frame)})
	}
	dispatch(interaction.Input{Keys: []string{"Enter"}})
	if w.hasTextFocus() || !w.History.NextIsSearch(false) {
		t.Fatal("blur changed history order")
	}
	click(w.historyBounds(false).Min.Add(image.Pt(4, 4)))
	if w.tiles.SearchFocused() || w.History.NextIsSearch(false) || !w.History.NextIsSearch(true) || !w.hasUnsavedChanges() || !reflect.DeepEqual(edited.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("toolbar did not undo only the query")
	}
	click(search)
	undo()
	if w.canRestore(false) || w.hasUnsavedChanges() || !w.tiles.SearchFocused() {
		t.Fatal("drawing inaccessible while focused")
	}
	redo()
	if !w.History.NextIsSearch(true) || !reflect.DeepEqual(edited.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("redo drawing")
	}
	dispatch(interaction.Input{Primary: true, Shift: true, Keys: []string{"Z"}, Text: []rune("Z")})
	if w.canRestore(true) || !w.History.NextIsSearch(false) {
		t.Fatal("redo query")
	}
	undo()
	undo()
	dispatch(interaction.Input{Text: []rune("new")})
	if w.canRestore(true) || w.hasUnsavedChanges() {
		t.Fatal("new query must drop drawing redo without dirtying assets")
	}
	click(canvas)
	if w.History.NextIsSearch(false) || !w.hasUnsavedChanges() {
		t.Fatal("drawing after query")
	}
	undo()
	if !w.History.NextIsSearch(false) || w.hasUnsavedChanges() {
		t.Fatal("drawing undo must expose query")
	}
	undo()
	if w.canRestore(false) || !w.History.NextIsSearch(true) {
		t.Fatal("query undo after drawing")
	}
	click(canvas)
	if w.canRestore(true) {
		t.Fatal("drawing must drop query redo")
	}
}

func TestMapGroupBlankPolicyAndCancel(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	id, err := state.Project.SizeSheet(0, "Items", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := state.Project.SheetPixels(id)
	if err != nil {
		t.Fatal(err)
	}
	pixels[0][0] = 3
	state.Project, err = state.Project.PaintSheet(id, pixels, nil, 0, 512)
	if err != nil {
		t.Fatal(err)
	}
	w.tiles.RestoreHistory(state)
	w.selectTab(shell.MapTab)
	before := w.Map.Room.Snapshot().Layers
	r := &w.Map.Room
	r.Search = "Items"
	r.FilterPicker()
	l := w.Map.Layout()
	click := func(at image.Point) { w.Map.UpdateRoom(at, true, true); w.Map.UpdateRoom(at, false, false) }
	click(l.Picker.Min.Add(image.Pt(2, 2)))
	click(l.PickerOption(1).Min)
	at := r.ContentOrigin().Add(image.Pt(2, 2))
	w.Map.UpdateRoom(at, true, true)
	if w.placing != nil || r.Visual[0][0] == before.Visual[0][0] || r.Visual[0][1] != before.Visual[0][1] {
		t.Fatal("blank policy", r.BrushName(), r.Visual[0][:2])
	}
	r.Placement.Cancel()
	if !reflect.DeepEqual(before, r.Layers) || r.Dirty {
		t.Fatal("cancel changed workspace")
	}
	click(l.PickerOption(1).Min)
	w.Map.UpdateRoom(at, true, true)
	w.Map.UpdateRoom(at.Add(image.Pt(2*r.CellSize(), 0)), false, false)
	if r.Visual[0][1] == before.Visual[0][1] || r.Visual[0][2] != r.Visual[0][0] || r.Visual[0][3] != r.Visual[0][1] {
		t.Fatal("incomplete group drag", r.Visual[0][:4])
	}
	after := w.Map.Room.Snapshot().Layers
	w.Map.Room.RestoreHistory(false)
	if !reflect.DeepEqual(w.Map.Room.Layers, before) {
		t.Fatal("undo placement")
	}
	w.Map.Room.RestoreHistory(true)
	if !reflect.DeepEqual(w.Map.Room.Layers, after) {
		t.Fatal("redo placement")
	}
}
