package editor

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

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
	original, err := before.Project.SheetPixels(s.Set)
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := edited.Project.SheetPixels(s.Set)
	if err != nil || pixels[2][7] != 1 || pixels[3][0] != 1 || !reflect.DeepEqual(pixels[:2], original[:2]) || len(edited.Project.Tiles) != len(before.Project.Tiles) {
		t.Fatal("seam leaked into untouched tile", pixels, err, w.Logs.Latest)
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
				// Swap in Colors, then restore ink 1 with X after widening.
				w.Layout(848, 620)
				_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
				panel := cols.Right.Inset(8).Add(w.ContentBounds().Min)
				swap := image.Pt(panel.Max.X-ui.IconOnlyButtonSize/2, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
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
	if !w.tiles.SearchFocused() || !w.History.NextIsSearch(false) {
		t.Fatal("Enter changed search focus or history order")
	}
	click(w.historyBounds(false).Min.Add(image.Pt(4, 4)))
	if !w.tiles.SearchFocused() || w.tiles.SheetQuery() != "" || w.History.NextIsSearch(false) || !w.History.NextIsSearch(true) || !w.hasUnsavedChanges() || !reflect.DeepEqual(edited.Project, w.tiles.CaptureHistory().Project) {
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

func TestMapBrushCapacityRollback(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	id, err := state.Project.SizeSheet(0, "Overflow", 32, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	pixels := make([]tile.Tile, 768)
	for i := range pixels {
		pixels[i] = tile.Tile{15, byte(i % 16), byte(i / 16 % 16), byte(i / 256), 1}
	}
	state.Project, err = state.Project.EditSheet(id, pixels)
	if err != nil {
		t.Fatal(err)
	}
	state.Project, err = state.Project.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Overflow sample", Width: 2, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	w.tiles.RestoreHistory(state)
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	before := r.Snapshot().Layers
	r.Search = "Overflow"
	r.FilterPicker()
	at := w.Map.Layout().Picker.Min.Add(image.Pt(2, 2))
	w.Map.UpdateRoom(at, true, true)
	w.Map.UpdateRoom(at, false, false)
	at = r.ContentOrigin().Add(image.Pt(1, 1))
	w.Map.UpdateRoom(at, true, true)
	if !strings.Contains(r.BrushStatus(), "Over by") {
		t.Fatal(r.BrushName(), r.BrushStatus())
	}
	w.Map.UpdateRoom(at, false, false)
	g := w.tiles.Snapshot()
	if r.Dirty || r.BrushStatus() != "" || !reflect.DeepEqual(before, r.Layers) || !reflect.DeepEqual(g.Catalog, state.Project.Catalog) {
		t.Fatal("rejected stroke changed room or allocated patterns")
	}
	if r.History.Pending() != nil || r.History.Len(false) != 0 {
		t.Fatal("overflow left pending history")
	}
	// Retry with a smaller group from the same sheet, skipping intermediate input samples.
	pick := w.Map.Layout().Picker.Min.Add(image.Pt(w.Map.Layout().PickerCell+2, 2))
	w.Map.UpdateRoom(pick, true, true)
	w.Map.UpdateRoom(pick, false, false)
	at = at.Add(image.Pt(r.CellSize(), 0))
	w.Map.UpdateRoom(at, true, true)
	end := at.Add(image.Pt(6*r.CellSize(), 0))
	w.Map.UpdateRoom(end, false, true)
	if !strings.HasPrefix(r.BrushStatus(), "8 changed · ") {
		t.Fatal(r.BrushName(), r.BrushStatus())
	}
	w.Map.UpdateRoom(end, false, false)
	if r.BrushStatus() != "" || r.History.Len(false) != 1 {
		t.Fatal("retry did not finish as a single stroke")
	}
	w.Map.RestoreMapHistory(false)
	if !reflect.DeepEqual(before, r.Layers) || r.Dirty {
		t.Fatal("undo did not restore pre-overflow room")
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
	state.Project, err = state.Project.PaintSheet(id, pixels, nil, 0)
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
	at := r.ContentOrigin().Add(image.Pt(r.CellSize(), r.CellSize()/2)) // Center of the first 2 × 1 stamp.
	w.Map.UpdateRoom(at, true, true)
	if r.Visual[0][0] == before.Visual[0][0] || r.Visual[0][1] != before.Visual[0][1] {
		t.Fatal("blank policy", r.BrushName(), r.Visual[0][:2])
	}
	if status := r.CanvasStatus(image.Point{}, true); !strings.Contains(status, "1 changed") || !strings.Contains(status, "/448") {
		t.Fatal(status)
	}
	r.Placement.Cancel()
	if strings.Contains(r.CanvasStatus(image.Point{}, true), "/448") {
		t.Fatal("stale preview")
	}
	if !reflect.DeepEqual(before, r.Layers) || r.Dirty || r.History.Pending() != nil || r.History.Len(false) != 0 || r.History.Len(true) != 0 {
		t.Fatal("cancel changed workspace")
	}
	click(l.PickerOption(1).Min)
	w.Map.UpdateRoom(at, true, true)
	w.Map.UpdateRoom(at.Add(image.Pt(2*r.CellSize(), 0)), false, false)
	if r.Visual[0][1] == before.Visual[0][1] || r.Visual[0][2] != r.Visual[0][0] || r.Visual[0][3] != r.Visual[0][1] {
		t.Fatal("incomplete group drag", r.Visual[0][:4])
	}
	want := r.Snapshot().Layers
	copy(want.Visual[0][:4], before.Visual[0][:4])
	if !reflect.DeepEqual(want, before) {
		t.Fatal("blank replacement changed other cells or layers")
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
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.Map.Room.Layers, after) {
		t.Fatal("placement changed on reopen")
	}
}

func TestSearchDoesNotEnableSave(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	importClick(t, w, image.Pt(210, 492))
	if err := w.dispatch(interaction.Input{Text: []rune("missing")}); err != nil {
		t.Fatal(err)
	}
	if w.tiles.SheetQuery() != "missing" || w.statusBar().Unsaved || w.hasUnsavedChanges() {
		t.Fatal("filter alone enabled Save")
	}
	w.restore(false)
	w.restore(true)
	if w.statusBar().Unsaved {
		t.Fatal("query history enabled Save")
	}
	w.selectTab(shell.SpritesTab)
	w.actors.Field = "name"
	if w.statusBar().Unsaved || !w.hasUnsavedChanges() {
		t.Fatal("draft must only affect discard protection")
	}
	w.Map.Room.MarkDirty()
	if !w.statusBar().Unsaved {
		t.Fatal("draft hid existing edits")
	}
}

func TestSearchSaveOnlyPersistsArtwork(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	save := func() { send(interaction.Input{Primary: true, Keys: []string{"S"}, Text: []rune("s")}) }
	read := func() string {
		data, err := os.ReadFile(w.project.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := read()
	search := image.Pt(210, 492)
	importClick(t, w, search)
	send(interaction.Input{Text: []rune("missing")})
	save()
	if read() != before || w.tiles.SheetQuery() != "missing" || w.hasUnsavedChanges() {
		t.Fatal("search alone must not save or consume text")
	}
	importClick(t, w, image.Pt(315, 305))
	importClick(t, w, search)
	send(interaction.Input{Primary: true, Keys: []string{"A"}})
	root := w.project.Root
	w.project.Root = w.project.Manifest
	save()
	w.project.Root = root
	if !w.hasUnsavedChanges() || read() != before || !w.tiles.SearchFocused() || w.tiles.SheetQuery() != "missing" {
		t.Fatal("failed save lost edits or changed search")
	}
	save()
	if w.hasUnsavedChanges() || read() == before || !w.tiles.SearchFocused() || w.tiles.SheetQuery() != "missing" {
		t.Fatal("save must preserve filter and save artwork")
	}
	send(interaction.Input{Text: []rune("find")})
	if w.tiles.SheetQuery() != "find" {
		t.Fatal("selection lost")
	}
	w.restore(false)
	if w.tiles.SheetQuery() != "missing" || w.hasUnsavedChanges() {
		t.Fatal("undo query crossed save point")
	}
	if err := w.open(root); err != nil || w.tiles.SheetQuery() != "" {
		t.Fatal("search survived reopen", err)
	}
}

func TestTileSaveReportsPatternReuse(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	importClick(t, w, image.Pt(315, 305))
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	for _, line := range w.Logs.Lines {
		if strings.Contains(line.Text, "Saved artwork") && strings.Contains(line.Text, "unique=1") && strings.Contains(line.Text, "reused=0") && strings.Contains(line.Text, "flipped=0") {
			return
		}
	}
	t.Fatal("missing pattern summary", w.Logs.Lines)
}

func TestSheetDeleteAndSearchShareHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	key := func(name string, primary bool) {
		send(interaction.Input{Keys: []string{name}, Primary: primary})
	}
	click := func(p image.Point) {
		send(interaction.Input{Cursor: p, Left: interaction.Button{Clicked: true, Down: true}})
		send(interaction.Input{Cursor: p})
	}

	before := w.tiles.CaptureHistory()
	key("A", true)
	key("Delete", false)
	rev := w.tiles.EditRevision()
	if !w.hasUnsavedChanges() || reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("Delete did not clear the selected drawing")
	}
	key("Delete", false)
	if w.tiles.EditRevision() != rev {
		t.Fatal("repeated Delete created a second revision")
	}

	click(image.Pt(210, 492)) // Search tile sets
	send(interaction.Input{Text: []rune("def")})
	key("A", true)
	key("Delete", false)
	if w.tiles.SheetQuery() != "" || w.tiles.EditRevision() != rev {
		t.Fatal("focused Delete must affect only the query")
	}
	key("Z", true)
	if w.tiles.SheetQuery() != "def" {
		t.Fatal("first Undo should restore the deleted query")
	}
	key("Z", true)
	if w.tiles.SheetQuery() != "" || !w.hasUnsavedChanges() || w.History.NextIsSearch(false) {
		t.Fatal("undoing typing should leave the drawing edit next")
	}
	key("Z", true)
	if !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) || w.hasUnsavedChanges() || !w.canRestore(true) {
		t.Fatal("one more Undo should restore the saved drawing and allow Redo")
	}

	key("Escape", false) // Leave Search.
	key("Escape", false) // Deselect.
	key("B", false)
	click(image.Pt(315, 305))
	if !w.hasUnsavedChanges() || w.canRestore(true) {
		t.Fatal("painting after Undo should replace the Delete redo branch")
	}
}

func TestSheetFitPreservesHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	send := func(in interaction.Input) {
		t.Helper()
		in.Cursor = image.Pt(315, 305)
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	zoomAndFit := func() {
		send(interaction.Input{Primary: true, WheelY: 1})
		send(interaction.Input{Keys: []string{"F"}})
	}
	zoomAndFit()
	if w.canRestore(false) || w.hasUnsavedChanges() {
		t.Fatal("Fit added an edit to a clean project")
	}
	send(interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
	send(interaction.Input{})
	painted := w.tiles.CaptureHistory()
	send(interaction.Input{Primary: true, Keys: []string{"Z"}})
	zoomAndFit()
	if w.hasUnsavedChanges() || !w.canRestore(true) {
		t.Fatal("Fit after Undo should preserve the saved state and Redo")
	}
	send(interaction.Input{Primary: true, Keys: []string{"Y"}})
	if !w.hasUnsavedChanges() || !reflect.DeepEqual(painted.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("Redo after Fit must restore the painting")
	}
}

func TestSheetCopyPreservesRedoAndSearchHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	cursor := image.Pt(315, 305)
	send := func(in interaction.Input) {
		t.Helper()
		in.Cursor = cursor
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	shortcut := func(key string) {
		send(interaction.Input{Keys: []string{key}, Primary: true})
	}
	click := func() {
		send(interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		send(interaction.Input{})
	}

	before := w.tiles.CaptureHistory()
	click()
	if !w.hasUnsavedChanges() {
		t.Fatal("expected a Pencil edit")
	}
	painted := w.tiles.CaptureHistory()
	shortcut("Z")
	rev := w.tiles.EditRevision()
	shortcut("A")
	shortcut("C")
	shortcut("C")
	if !strings.Contains(w.statusBar().Message, "Copied") {
		t.Fatal("expected a successful sheet copy")
	}
	send(interaction.Input{Keys: []string{"Escape"}})
	shortcut("C")
	if !strings.Contains(w.statusBar().Message, "Select pixels or tiles to copy") {
		t.Fatal("empty Copy should replace the previous success message")
	}
	if !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) || w.tiles.EditRevision() != rev || w.hasUnsavedChanges() {
		t.Fatal("Copy changed the restored drawing")
	}
	if w.canRestore(false) || !w.canRestore(true) {
		t.Fatal("Copy must preserve the redo branch without adding an undo step")
	}
	shortcut("Y")
	if !reflect.DeepEqual(painted.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("Redo after Copy must restore the Pencil edit")
	}

	cursor = image.Pt(210, 492) // Search tile sets
	click()
	send(interaction.Input{Text: []rune("def")})
	shortcut("A")
	rev = w.tiles.EditRevision()
	message := w.statusBar().Message
	send(interaction.Input{Primary: true, Keys: []string{"C"}, Text: []rune("c")})
	if w.statusBar().Message != message || w.tiles.SheetQuery() != "def" || w.tiles.EditRevision() != rev || !w.History.NextIsSearch(false) {
		t.Fatal("focused Copy should leave the sheet, status and query history alone")
	}
	shortcut("Z")
	if w.tiles.SheetQuery() != "" || !reflect.DeepEqual(painted.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("Undo after copying text should revert only the query")
	}
}

func TestSheetPanPreservesHistory(t *testing.T) {
	for _, gesture := range []string{"middle", "space-left"} {
		t.Run(gesture, func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(848, 620)
			center := image.Pt(315, 305)
			send := func(at image.Point, in interaction.Input) {
				t.Helper()
				in.Cursor = at
				if err := w.dispatch(in); err != nil {
					t.Fatal(err)
				}
			}
			pan := func() {
				in := interaction.Input{Space: gesture == "space-left"}
				button := &in.Middle
				if in.Space {
					button = &in.Left
				}
				*button = interaction.Button{Clicked: true, Down: true}
				send(center, in)
				// Releasing Space first must not turn motion into a Pencil stroke.
				button.Clicked = false
				in.Space = false
				send(image.Pt(256, 260), in)
				toolbar := image.Pt(8, 8)
				send(toolbar, in)
				send(toolbar, interaction.Input{})
			}

			send(center, interaction.Input{Primary: true, WheelY: 1})
			pan()
			if w.canRestore(false) || w.hasUnsavedChanges() {
				t.Fatal("pan added an edit to a clean project")
			}
			send(center, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(center, interaction.Input{})
			if !w.hasUnsavedChanges() {
				t.Fatal("Pencil did not resume after releasing over the toolbar")
			}
			painted := w.tiles.CaptureHistory()
			send(center, interaction.Input{Primary: true, Keys: []string{"Z"}})
			pan()
			if w.hasUnsavedChanges() || w.canRestore(false) || !w.canRestore(true) {
				t.Fatal("pan after Undo should preserve the saved state and Redo")
			}
			send(center, interaction.Input{Primary: true, Keys: []string{"Y"}})
			if !w.hasUnsavedChanges() || !reflect.DeepEqual(painted.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("Redo after pan must restore the painting")
			}
		})
	}
}

func TestSheetEscapePreservesRedo(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	cursor := image.Pt(315, 305)
	send := func(in interaction.Input) {
		t.Helper()
		in.Cursor = cursor
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	press := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
	hold := interaction.Input{Left: interaction.Button{Down: true}}
	send(press)
	send(interaction.Input{})
	if !w.hasUnsavedChanges() {
		t.Fatal("expected a Pencil edit")
	}
	edited := w.tiles.CaptureHistory()
	send(interaction.Input{Primary: true, Keys: []string{"Z"}})
	before := w.tiles.CaptureHistory()
	rev := w.tiles.EditRevision()

	send(press)
	cursor.X += 17
	send(hold)
	send(interaction.Input{Left: hold.Left, Keys: []string{"Escape"}})
	// Motion before release must not start another stroke.
	cursor.X += 9
	send(hold)
	send(interaction.Input{})
	if w.tiles.EditRevision() != rev || w.hasUnsavedChanges() || !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("cancelled stroke changed the restored drawing")
	}
	if w.canRestore(false) || !w.canRestore(true) {
		t.Fatal("cancellation must preserve Redo without adding an Undo entry")
	}
	send(interaction.Input{Primary: true, Keys: []string{"Y"}})
	if !reflect.DeepEqual(edited.Project, w.tiles.CaptureHistory().Project) {
		t.Fatal("Redo did not restore the original Pencil edit")
	}
}

func TestPrimarySwatchThenCanvasPress(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	send := func(pt image.Point, right, down bool) {
		t.Helper()
		input := interaction.Input{Cursor: pt}
		button := interaction.Button{Down: down, Clicked: down}
		if right {
			input.Right = button
		} else {
			input.Left = button
		}
		if err := w.dispatch(input); err != nil {
			t.Fatal(err)
		}
	}
	// Switch directly from the compact Painting grid to the same canvas pixel.
	canvas := image.Pt(315, 305)
	paint := func(ink byte, right bool) {
		t.Helper()
		rev := w.tiles.EditRevision()
		swatch := image.Pt(570+33*int(ink%8), 276+28*int(ink/8))
		send(swatch, right, true)
		send(swatch, right, false)
		if w.tiles.EditRevision() != rev {
			t.Fatal("swatch committed an edit")
		}
		send(canvas, right, true)
		if w.tiles.EditRevision() != rev {
			t.Fatal("stroke committed before release")
		}
		send(canvas, right, false)
		if w.tiles.EditRevision() != rev+1 {
			t.Fatalf("right=%t ink %X: missing or duplicate stroke", right, ink)
		}
		project := w.tiles.CaptureHistory().Project
		pixels, err := project.SheetPixels(project.Catalog.Sheets[0].Set)
		if err != nil {
			t.Fatal(err)
		}
		if got := pixels[0][4*tile.Side+4]; got != ink {
			t.Fatalf("painted %X, want %X", got, ink)
		}
	}
	for _, ink := range []byte{3, 4, 3, 4} {
		paint(ink, false)
	}
	// Offset R by half a palette so each consecutive stroke must change the pixel.
	for ink := range byte(tile.Colors) {
		paint(ink, false)
		paint((ink+tile.Colors/2)%tile.Colors, true)
	}
}

func openSliceDraft(t *testing.T) (*workspace, func(interaction.Input)) {
	t.Helper()
	w, send, _ := openGroupSelection(t, 0)
	importClick(t, w, image.Pt(620, 330)) // Slice sheet.
	return w, send
}

func openGroupSelection(t *testing.T, groupX int, others ...tile.SheetGroup) (*workspace, func(interaction.Input), image.Point) {
	t.Helper()
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	state := w.tiles.CaptureHistory()
	s := &state.Project.Catalog.Sheets[0]
	s.Columns, s.Rows = 3, 2
	row := []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}
	s.Cells = append(row, row...)
	s.Groups = []tile.SheetGroup{{ID: 1, Name: "Run 2", X: groupX, Width: 1, Height: 1}}
	s.Groups = append(s.Groups, others...)
	restore, err := w.tiles.PrepareRestore(state)
	if err != nil {
		t.Fatal(err)
	}
	restore(true)
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	send(interaction.Input{})
	importClick(t, w, image.Pt(607, 174)) // Fold Painting.
	importClick(t, w, image.Pt(357, 105)) // Select tiles.
	_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
	view := ui.EditorCanvas.Layout(cols.Center).Viewport.Add(w.ContentBounds().Min)
	cell := view.Min.Add(view.Size().Div(2)).Sub(image.Pt(0, 1))
	importClick(t, w, cell)
	importClick(t, w, image.Pt(604, 276)) // Expand Groups.
	return w, send, cell
}

func TestCancelBoundsPreservesRedo(t *testing.T) {
	w, send, cell := openGroupSelection(t, 1)
	key := func(k string) { send(interaction.Input{Keys: []string{k}}); send(interaction.Input{}) }
	bounds := func() { importClick(t, w, image.Pt(765, 330)) }
	before := w.tiles.CaptureHistory()
	bounds()
	key("Enter")
	after := w.tiles.CaptureHistory()
	if len(after.Project.Catalog.Sheets[0].Cells) != 1 {
		t.Fatal("expected one retained cell", w.Logs.Latest)
	}
	w.restore(false)
	importClick(t, w, cell)
	rev := w.tiles.EditRevision()
	for _, route := range []string{"Cancel", "Escape"} {
		bounds()
		if route == "Cancel" {
			button := ui.LayoutDialog(w.ContentBounds().Size(), 560, 68).Cancel.Add(w.ContentBounds().Min)
			importClick(t, w, button.Min.Add(button.Size().Div(2)))
		} else {
			key(route)
		}
		if !strings.Contains(w.Logs.Latest.Text, "Bounds unchanged") || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) || w.tiles.EditRevision() != rev || !w.canRestore(true) || w.canRestore(false) {
			t.Fatal(route, "changed selection, sheet or history", w.Logs.Latest)
		}
	}
	w.restore(true)
	if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
		t.Fatal("Redo lost the crop")
	}
}

func TestConfirmSliceBatchHistory(t *testing.T) {
	w, send := openSliceDraft(t)
	before := w.tiles.CaptureHistory()
	rev := w.tiles.EditRevision()
	send(interaction.Input{Text: []rune("walk")})
	send(interaction.Input{Keys: []string{"Enter"}})
	send(interaction.Input{})
	if !w.tiles.HasTextFocus() || w.tiles.EditRevision() != rev {
		t.Fatal("preview unavailable or committed early", w.Logs.Latest)
	}
	button := ui.LayoutDialog(w.ContentBounds().Size(), 560, 68).Confirm.Add(w.ContentBounds().Min)
	at := button.Min.Add(button.Size().Div(2))
	send(interaction.Input{Cursor: at, Keys: []string{"Enter"}, Left: interaction.Button{Clicked: true, Down: true}})
	send(interaction.Input{Cursor: at, Left: interaction.Button{Down: true}})
	send(interaction.Input{Cursor: at})
	after := w.tiles.CaptureHistory()
	if w.tiles.EditRevision() != rev+1 || w.tiles.HasTextFocus() {
		t.Fatal("confirmation must commit once", w.Logs.Latest)
	}
	want := before.Project.Clone()
	for i, name := range []string{"walk 1", "walk 2", "walk 3", "walk 4", "walk 5", "walk 6"} {
		sheet := &want.Catalog.Sheets[0]
		sheet.Groups = append(sheet.Groups, tile.SheetGroup{ID: uint64(i + 2), Name: name, X: i % 3, Y: i / 3, Width: 1, Height: 1})
	}
	if !reflect.DeepEqual(after.Project, want) {
		t.Fatal("unexpected slice result", after.Project.Catalog.Sheets[0].Groups)
	}
	w.restore(false)
	if w.canRestore(false) || !reflect.DeepEqual(w.tiles.CaptureHistory().Project, before.Project) {
		t.Fatal("one Undo must restore the original sheet")
	}
	w.restore(true)
	if !reflect.DeepEqual(w.tiles.CaptureHistory().Project, want) {
		t.Fatal("one Redo must restore all six groups")
	}
}

func TestCloseDuringSlicePreview(t *testing.T) {
	for _, mode := range []string{"clean", "dirty", "undone"} {
		t.Run(mode, func(t *testing.T) {
			w, send := openSliceDraft(t)
			key := func(k string) { send(interaction.Input{Keys: []string{k}}) }
			typeText := func(s string) { send(interaction.Input{Text: []rune(s)}) }
			manifest := w.project.Manifest
			saved, err := os.ReadFile(manifest)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "clean" {
				typeText("walk")
				key("Enter")
				key("Enter")
				if mode == "undone" {
					w.restore(false)
				}
				importClick(t, w, image.Pt(620, 330))
			}
			before := w.tiles.CaptureHistory()
			rev := w.tiles.EditRevision()
			typeText("jump")
			key("ArrowLeft")
			key("Enter")
			if !w.hasUnsavedChanges() || w.hasProjectEdits() != (mode == "dirty") {
				t.Fatal("draft protection or save eligibility")
			}
			closePreview := func() {
				t.Helper()
				if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
					t.Fatalf("Close: %v, %v", err, w.Dialog)
				}
			}
			closePreview()
			key("Escape")
			if w.Dialog != shell.NoDialog || !w.tiles.HasTextFocus() || w.tiles.EditRevision() != rev || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("cancelling Close changed the project or lost the draft")
			}
			if w.History.CanRestore(history.Tiles, false) != (mode == "dirty") || w.History.CanRestore(history.Tiles, true) != (mode == "undone") {
				t.Fatal("cancelling Close changed Undo or Redo availability")
			}
			typeText("x")
			key("Enter")
			key("Enter")
			groups := w.tiles.CaptureHistory().Project.Catalog.Sheets[0].Groups
			if len(groups) != len(before.Project.Catalog.Sheets[0].Groups)+6 || groups[len(groups)-1].Name != "jumxp 6" {
				t.Fatalf("lost prefix, selection or caret: %+v", groups)
			}
			w.restore(false)
			if !reflect.DeepEqual(w.tiles.CaptureHistory().Project, before.Project) {
				t.Fatal("Undo did not restore pre-interruption project")
			}
			importClick(t, w, image.Pt(620, 330))
			typeText("skip")
			key("Enter")
			closePreview()
			if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != ebiten.Termination {
				t.Fatalf("discard: %v", err)
			}
			if current, err := os.ReadFile(manifest); err != nil || !bytes.Equal(current, saved) {
				t.Fatal("discard changed saved project", err)
			}
		})
	}
}

func TestShowInMapHistory(t *testing.T) {
	w, _, cell := openGroupSelection(t, 1)
	original := w.tiles.CaptureHistory().Project
	hidden := original.Clone()
	hidden.Catalog.Sheets[0].Groups[0].PoseOnly = true
	mapClick := func(at image.Point) {
		w.Map.UpdateRoom(at, true, true)
		w.Map.UpdateRoom(at, false, false)
	}
	w.selectTab(shell.MapTab)
	mapClick(w.Map.Layout().CreateButton().Min.Add(image.Pt(5, 5)))
	room := &w.Map.Room
	layers := room.Snapshot().Layers
	pick := func(search string) string {
		room.Search = search
		room.FilterPicker()
		mapClick(w.Map.Layout().Picker.Min.Add(image.Pt(2, 2)))
		return room.BrushName()
	}
	if got := pick("Run 2"); !strings.HasPrefix(got, "Run 2") {
		t.Fatal("could not activate the group before hiding it", got)
	}
	w.selectTab(shell.TilesTab)
	toggle := func(message string) {
		t.Helper()
		importClick(t, w, cell)
		importClick(t, w, image.Pt(765, 300))
		if !strings.Contains(w.Logs.Latest.Text, message) {
			t.Fatal(w.Logs.Latest)
		}
	}
	check := func(visible bool) {
		t.Helper()
		want := hidden
		if visible {
			want = original
		}
		if !reflect.DeepEqual(w.tiles.CaptureHistory().Project, want) {
			t.Fatal("unexpected tile project change", visible)
		}
		w.selectTab(shell.MapTab)
		if !visible && room.BrushName() != "" {
			t.Fatal("hidden group remained the active brush", room.BrushName())
		}
		if !reflect.DeepEqual(room.Layers, layers) {
			t.Fatal("changing group visibility modified the map")
		}
		if got := pick("Whole set"); !strings.HasPrefix(got, "Whole set") {
			t.Fatal("missing whole set", got)
		}
		if got := pick("Run 2"); strings.HasPrefix(got, "Run 2") != visible {
			t.Fatal("wrong picker visibility", visible, got)
		}
		if !reflect.DeepEqual(room.Layers, layers) {
			t.Fatal("selecting a brush changed the map")
		}
		w.selectTab(shell.TilesTab)
	}
	toggle("Run 2 is hidden from Map.")
	check(false)
	toggle("Run 2 is available in Map.")
	check(true)
	w.restore(false)
	check(false)
	w.restore(true)
	check(true)
}

func TestConfirmGroupRemovalHistory(t *testing.T) {
	other := tile.SheetGroup{ID: 17, Name: "Coin", X: 2, Width: 1, Height: 1, PoseOnly: true}
	w, send, _ := openGroupSelection(t, 1, other)
	before := w.tiles.CaptureHistory().Project
	after := before.Clone()
	after.Catalog.Sheets[0].Groups = []tile.SheetGroup{other}
	set := before.Catalog.Sheets[0].Set
	pixels, err := before.SheetPixels(set)
	if err != nil {
		t.Fatal(err)
	}
	check := func(want tile.Project) {
		t.Helper()
		got := w.tiles.CaptureHistory().Project
		if !reflect.DeepEqual(got, want) {
			t.Fatal("unexpected project change", got.Catalog.Sheets[0].Groups)
		}
		if art, err := got.SheetPixels(set); err != nil || !reflect.DeepEqual(art, pixels) {
			t.Fatal("removal changed rendered sheet pixels", err)
		}
	}
	rev := w.tiles.EditRevision()
	remove := image.Pt(765, 362)
	importClick(t, w, remove)
	send(interaction.Input{Keys: []string{"Escape"}})
	send(interaction.Input{})
	check(before)
	if w.tiles.EditRevision() != rev || strings.Contains(w.Logs.Latest.Text, "Removed Run 2") {
		t.Fatal("cancel reported or committed removal", w.Logs.Latest)
	}
	importClick(t, w, remove)
	button := ui.LayoutDialog(w.ContentBounds().Size(), 560, 68).Confirm.Add(w.ContentBounds().Min)
	at := button.Min.Add(button.Size().Div(2))
	send(interaction.Input{Cursor: at, Keys: []string{"Enter"}, Left: interaction.Button{Clicked: true, Down: true}})
	send(interaction.Input{Cursor: at, Left: interaction.Button{Down: true}})
	send(interaction.Input{Cursor: at})
	check(after)
	if w.tiles.EditRevision() != rev+1 || !strings.Contains(w.Logs.Latest.Text, "Removed Run 2. Artwork kept.") {
		t.Fatal("expected one named removal", w.Logs.Latest)
	}
	w.restore(false)
	check(before)
	// Cancelling a second proposal must preserve the real workspace redo branch.
	status := w.Logs.Latest.Text
	importClick(t, w, remove)
	if !w.tiles.HasTextFocus() {
		t.Fatal("removal dialog did not reopen after Undo")
	}
	cancel := ui.LayoutDialog(w.ContentBounds().Size(), 560, 68).Cancel.Add(w.ContentBounds().Min)
	importClick(t, w, cancel.Min.Add(cancel.Size().Div(2)))
	check(before)
	if w.tiles.HasTextFocus() || w.Logs.Latest.Text != status || !w.canRestore(true) {
		t.Fatal("cancel changed the status or lost Redo", w.Logs.Latest)
	}
	w.restore(true)
	check(after)
}

func TestUnchangedResizePreservesHistory(t *testing.T) {
	w, send, _ := openGroupSelection(t, 1)
	key := func(k string) { send(interaction.Input{Keys: []string{k}}); send(interaction.Input{}) }
	key("Escape")
	resize := func(keys ...string) {
		importClick(t, w, image.Pt(765, 330))
		if !w.tiles.HasTextFocus() {
			t.Fatal("resize dialog did not open")
		}
		for _, k := range keys {
			key(k)
		}
		key("Enter")
		if w.tiles.HasTextFocus() {
			t.Fatal("resize dialog stayed open")
		}
	}
	unchanged := func(keys ...string) {
		t.Helper()
		before, rev := w.tiles.CaptureHistory(), w.tiles.EditRevision()
		dirty, undo, redo := w.hasProjectEdits(), w.canRestore(false), w.canRestore(true)
		resize(keys...)
		if !reflect.DeepEqual(before, w.tiles.CaptureHistory()) || rev != w.tiles.EditRevision() ||
			dirty != w.hasProjectEdits() || undo != w.canRestore(false) || redo != w.canRestore(true) {
			t.Fatal("unchanged size changed the sheet, dirty state or history")
		}
	}
	unchanged()
	resize("ArrowRight", "ArrowDown")
	if !strings.Contains(w.Logs.Latest.Text, "4 × 3 tiles") || !w.hasProjectEdits() {
		t.Fatal("missing resize feedback", w.Logs.Latest)
	}
	unchanged()
	w.restore(false)
	if !w.canRestore(true) || w.canRestore(false) {
		t.Fatal("expected one resize")
	}
	unchanged("ArrowRight", "ArrowLeft")
	w.restore(true)
	s := w.tiles.CaptureHistory().Project.Catalog.Sheets[0]
	if s.Columns != 4 || s.Rows != 3 {
		t.Fatal("lost resize redo")
	}
}

func TestSaveReportsOnlyChangedTileSets(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	state := w.tiles.CaptureHistory()
	p := &state.Project
	// Four direct occurrences and two horizontal mirrors share one pattern.
	p.Tiles[0] = tile.Tile{0, 3}
	s := &p.Catalog.Sheets[0]
	s.Columns, s.Rows = 3, 2
	row := []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}
	s.Cells = append(row, row...)
	id, err := p.SizeSheet(0, "Blank", 2, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	apply := func() {
		t.Helper()
		restore, err := w.tiles.PrepareRestore(state)
		if err != nil {
			t.Fatal(err)
		}
		restore(false)
	}
	save := func(want ...string) {
		t.Helper()
		start := len(w.Logs.Lines)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, line := range w.Logs.Lines[start:] {
			if _, summary, ok := strings.Cut(line.Text, "Saved artwork "); ok {
				got = append(got, summary)
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("summaries = %q, want %q", got, want)
		}
	}
	apply()
	save(`set="Default Tile Set" cells=6 unique=1 reused=5 flipped=2`, "set=Blank cells=4 unique=1 reused=3 flipped=0")
	save()
	if _, err := p.SizeSheet(id, "", 3, 2, 0); err != nil {
		t.Fatal(err)
	}
	apply()
	save("set=Blank cells=6 unique=1 reused=5 flipped=0")
}

func TestNamedRegionPreviewAfterReopen(t *testing.T) {
	w, _, _ := openGroupSelection(t, 1)
	state := w.tiles.CaptureHistory()
	// Add a blank right column and bottom row to the mirrored 3 × 2 fixture.
	pattern := tile.Tile{1, 2, 3, 4, 5, 6, 7, 8, 9}
	state.Project.Tiles[0] = pattern
	p, err := state.Project.FrameSheet(1, image.Rect(0, 0, 4, 3), 0)
	if err != nil {
		t.Fatal(err)
	}
	sheet, _ := p.SheetFor(1)
	region := image.Rect(1, 1, 4, 3)
	batch, err := sheet.GroupFrames(region, region.Size(), "badge")
	if err != nil {
		t.Fatal(err)
	}
	state.Project, err = p.WithGroups(1, append(sheet.Groups, batch...))
	if err != nil {
		t.Fatal(err)
	}
	restore, err := w.tiles.PrepareRestore(state)
	if err != nil {
		t.Fatal(err)
	}
	restore(false)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}

	saved := w.tiles.CaptureHistory().Project
	if !reflect.DeepEqual(saved, state.Project) {
		t.Fatal("saved artwork or group metadata changed on reopen")
	}
	sheet, _ = saved.SheetFor(1)
	if len(sheet.Groups) != 2 || sheet.Groups[1].Bounds() != region || sheet.Groups[1].Name != "badge" {
		t.Fatal(sheet.Groups)
	}
	pixels, err := saved.SheetPixels(1)
	if err != nil {
		t.Fatal(err)
	}
	source := groupgrid.Source{Sheet: sheet, Pixels: pixels}
	var colors [2][tile.Colors]color.RGBA
	for i := range colors[0] {
		colors[0][i] = color.RGBA{R: byte(i), A: 255}
	}
	img := image.NewRGBA(image.Rect(0, 0, 24, 16))
	source.Paint(img, img.Bounds(), sheet.Groups[1].Bounds(), colors, tile.Identity, nil)
	// The group has a three-cell stride, while the parent sheet has four.
	want := [6]tile.Tile{tile.FlipHorizontal.Apply(pattern), pattern}
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			cell := want[(y/tile.Side)*3+x/tile.Side]
			ink := cell[(y%tile.Side)*tile.Side+x%tile.Side]
			if got := img.RGBAAt(x, y); got != colors[0][ink] {
				t.Fatalf("preview pixel (%d, %d) = %v, want ink %d", x, y, got, ink)
			}
		}
	}
}

func TestGroupRenameHistory(t *testing.T) {
	other := tile.SheetGroup{ID: 17, Name: "Coin", X: 2, Width: 1, Height: 1, PoseOnly: true}
	w, send, _ := openGroupSelection(t, 1, other)
	before := w.tiles.CaptureHistory().Project
	// The selected cell shares its pattern with unflipped neighbors.
	check := func(name string) {
		t.Helper()
		want := before.Clone()
		want.Catalog.Sheets[0].Groups[0].Name = name
		if got := w.tiles.CaptureHistory().Project; !reflect.DeepEqual(want, got) {
			t.Fatalf("expected only a rename to %q, got groups %+v", name, got.Catalog.Sheets[0].Groups)
		}
	}
	rename := func(name string) {
		t.Helper()
		importClick(t, w, image.Pt(620, 362))
		send(interaction.Input{Primary: true, Keys: []string{"A"}})
		send(interaction.Input{})
		send(interaction.Input{Text: []rune(name)})
		send(interaction.Input{})
		send(interaction.Input{Keys: []string{"Enter"}})
		send(interaction.Input{})
	}
	rev := w.tiles.EditRevision()
	rename("Run 2")
	check("Run 2")
	rename("Cedar")
	check("Cedar")
	if w.tiles.EditRevision() != rev+1 {
		t.Fatal("expected a single rename revision")
	}
	w.restore(false)
	check("Run 2")

	rename("Coin")
	if !w.tiles.HasTextFocus() {
		t.Fatal("duplicate closed the rename field")
	}
	send(interaction.Input{Keys: []string{"Escape"}})
	send(interaction.Input{})
	check("Run 2")
	if w.tiles.HasTextFocus() || !w.canRestore(true) {
		t.Fatal("cancel should release focus and preserve redo")
	}
	w.restore(true)
	check("Cedar")
	w.restore(false)
	rename("Pine")
	check("Pine")
	if w.canRestore(true) {
		t.Fatal("new rename retained obsolete redo")
	}
}

func checkSavedLayout(t *testing.T, w *workspace, want tile.Project) {
	t.Helper()
	root := w.project.Root
	// A second cycle catches ID allocation or padding changes on an existing layout.
	for cycle := 1; cycle <= 2; cycle++ {
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		got := w.tiles.Snapshot()
		if !reflect.DeepEqual(got.Catalog, want.Catalog) || !reflect.DeepEqual(got.Tiles, want.Tiles) {
			t.Fatalf("save cycle %d changed the catalog or pattern pixels", cycle)
		}
	}
}

func TestSavedSparseSheetLayout(t *testing.T) {
	for _, size := range []image.Point{{1, 1}, {3, 2}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(848, 620)
			state := w.tiles.CaptureHistory()
			p := state.Project
			if _, err := p.SizeSheet(1, "Default Tile Set", size.X, size.Y, 0); err != nil {
				t.Fatal(err)
			}
			pixels := make([]tile.Tile, size.X*size.Y)
			pixels[0][0] = 7
			if len(pixels) > 1 {
				pixels[len(pixels)-1][3] = 6
			}
			want, err := p.EditSheet(1, pixels)
			if err != nil {
				t.Fatal(err)
			}
			state.Project = want
			w.tiles.RestoreHistory(state)
			checkSavedLayout(t, w, want)
			got, err := w.tiles.Snapshot().SheetPixels(1)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, pixels) {
				t.Fatal("painted or blank cells moved on reopen")
			}
		})
	}
}

func TestSavedLayoutFromSlots(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	p := w.tiles.Snapshot().Clone()
	p.Catalog.Sheets = nil
	if err := p.AddTiles(1, make([]tile.Tile, 8)); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	if err = w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err = w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}

	// Only nine cells exist. The rest of the second row is display padding.
	s := tile.Sheet{Set: 1, Columns: 8, Rows: 2, Padding: 7}
	for _, slot := range p.Catalog.Slots {
		s.Cells = append(s.Cells, tile.SheetCell{TileID: slot.ID})
	}
	p.Catalog.Sheets = []tile.Sheet{s}
	checkSavedLayout(t, w, p)
}

func TestNewTileSetHistory(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			original := w.tiles.ActiveSheet()
			button := image.Pt(size.X-200, size.Y-126) // New tile set in Project tile sets.
			states := []history.TileState{w.tiles.CaptureHistory()}
			for _, name := range []string{"Tile set 01", "Tile set 02"} {
				rev := w.tiles.EditRevision()
				importClick(t, w, button)
				state := w.tiles.CaptureHistory()
				sets := state.Project.Catalog.Sets
				if len(sets) != len(states)+1 || w.tiles.EditRevision() != rev+1 || w.tiles.HasTextFocus() {
					t.Fatalf("expected one immediate creation of %s", name)
				}
				set := sets[len(sets)-1]
				sheet, ok := state.Project.SheetFor(set.ID)
				if !ok || set.Name != name || w.tiles.ActiveSheet() != set.ID {
					t.Fatalf("expected %s to open on creation", name)
				}
				if sheet.Columns != 32 || sheet.Rows != 24 || len(sheet.Cells) != 768 || len(state.Project.Tiles) != len(states[0].Project.Tiles) {
					t.Fatalf("unexpected layout or hardware allocation for %s", name)
				}
				if !strings.Contains(w.Logs.Latest.Text, "Created "+name+" · 32 × 24 tiles.") {
					t.Fatal("wrong creation message", w.Logs.Latest.Text)
				}
				states = append(states, state)
			}
			for _, step := range []struct {
				redo  bool
				index int
			}{{false, 1}, {false, 0}, {true, 1}, {true, 2}} {
				w.restore(step.redo)
				if !reflect.DeepEqual(w.tiles.CaptureHistory(), states[step.index]) || w.hasUnsavedChanges() != (step.index != 0) {
					t.Fatalf("redo=%v: expected state %d", step.redo, step.index)
				}
				if w.tiles.ActiveSheet() != original {
					t.Fatal("history reopened a created sheet")
				}
			}
			w.restore(false)
			importClick(t, w, button)
			if w.canRestore(true) || !reflect.DeepEqual(w.tiles.CaptureHistory(), states[2]) {
				t.Fatal("new creation should replace the redo branch")
			}
		})
	}
}

func TestNewTileSetAllocationFailure(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	state := w.tiles.CaptureHistory()
	// Allow some blank cells to be allocated before the candidate runs out of IDs.
	state.Project.Catalog.NextID = ^tile.TileID(0) - 3
	restore, err := w.tiles.PrepareRestore(state)
	if err != nil {
		t.Fatal(err)
	}
	restore(true)
	before, rev, active := w.tiles.CaptureHistory(), w.tiles.EditRevision(), w.tiles.ActiveSheet()
	importClick(t, w, image.Pt(648, 494))
	if !strings.Contains(w.Logs.Latest.Text, "tile identity range exhausted") {
		t.Fatal("missing allocation error", w.Logs.Latest)
	}
	if !reflect.DeepEqual(before, w.tiles.CaptureHistory()) || w.tiles.EditRevision() != rev || w.tiles.ActiveSheet() != active || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("failed creation changed project, history or active sheet")
	}
}

func TestResizeSecondTileSet(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			state := w.tiles.CaptureHistory()
			id, err := state.Project.SizeSheet(0, "Second", 3, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			p := &state.Project
			w.palettes.Catalog.BindSets(p)
			second := &p.Catalog.Sheets[1]
			second.Groups = []tile.SheetGroup{{ID: 3, Name: "Idle", X: 2, Y: 1, Width: 1, Height: 1}}
			second.Stored[4].Pixels[4] = 7
			second.Cells[4].Transform = tile.Rotate90
			second.Cells[4].Palette = 1
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)
			w.tiles.RevealImportedSet(id)
			at := image.Pt(size.X-160, size.Y-126)
			send := func(in interaction.Input) {
				t.Helper()
				if err := w.dispatch(in); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k string) { send(interaction.Input{Keys: []string{k}}); send(interaction.Input{}) }
			open := func() {
				importClick(t, w, at)
				if !w.tiles.HasTextFocus() {
					t.Fatal("dialog closed")
				}
			}
			before := w.tiles.CaptureHistory()
			rev := w.tiles.EditRevision()

			open()
			key("ArrowLeft")
			key("Enter")
			if !w.tiles.HasTextFocus() {
				t.Fatal("accepted invalid size")
			}
			checkStatus := func(want string) {
				t.Helper()
				if got := w.Logs.Latest.Text; !strings.Contains(got, want) {
					t.Fatalf("status %q, want %q", got, want)
				}
			}
			checkStatus("Idle")
			key("ArrowLeft")
			checkStatus("Idle")
			key("Escape")
			checkStatus("Resize cancelled.")
			if w.tiles.EditRevision() != rev || w.canRestore(false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("cancel changed project")
			}

			open()
			key("ArrowRight")
			key("ArrowDown")
			key("Enter")
			checkStatus("4 × 3 tiles")
			after := w.tiles.CaptureHistory()
			if w.tiles.ActiveSheet() != id || w.tiles.EditRevision() != rev+1 || !reflect.DeepEqual(before.Project.Catalog.Sheets[0], after.Project.Catalog.Sheets[0]) {
				t.Fatal("wrong sheet or revision")
			}
			s, _ := after.Project.SheetFor(id)
			if s.Columns != 4 || s.Rows != 3 || !reflect.DeepEqual(s.Groups, second.Groups) {
				t.Fatal("layout")
			}
			a, _ := before.Project.SheetPixels(id)
			b, _ := after.Project.SheetPixels(id)
			for i, c := range second.Cells {
				j := i/3*4 + i%3
				if s.Cells[j] != c || a[i] != b[j] {
					t.Fatal("moved", i)
				}
			}
			w.restore(false)
			if !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("undo", w.Logs.Latest.Text)
			}

			for _, route := range []string{"Cancel", "Escape"} {
				cancel := func() {
					if route == "Escape" {
						key("Escape")
						return
					}
					content := w.ContentBounds()
					button := ui.LayoutDialog(content.Size(), 560, 302).Cancel.Add(content.Min)
					importClick(t, w, button.Min.Add(button.Size().Div(2)))
				}
				revision, dirty := w.tiles.EditRevision(), w.hasProjectEdits()
				status := w.Logs.Latest.Text
				open()
				cancel()
				if w.Logs.Latest.Text != status || w.tiles.HasTextFocus() {
					t.Fatal(route, "untouched dismissal changed status or retained focus")
				}
				open()
				key("ArrowRight")
				cancel()
				checkStatus("Resize cancelled.")
				if w.tiles.HasTextFocus() || w.tiles.ActiveSheet() != id ||
					w.tiles.EditRevision() != revision || w.hasProjectEdits() != dirty ||
					!reflect.DeepEqual(before, w.tiles.CaptureHistory()) || !w.canRestore(true) || w.canRestore(false) {
					t.Fatal(route, "changed the active sheet, focus or history")
				}
				w.restore(true)
				if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
					t.Fatal(route, "lost the confirmed resize")
				}
				w.restore(false)
			}

			open()
			key("ArrowLeft")
			key("Enter")
			checkStatus("Idle")
			key("ArrowRight")
			checkStatus("All groups fit")
			key("Enter")
			checkStatus("Tile set size unchanged.")
			if !w.canRestore(true) {
				t.Fatal("lost redo")
			}
			w.restore(true)
			if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
				t.Fatal("redo")
			}

			open()
			key("ArrowLeft")
			key("ArrowUp")
			key("Enter")
			resized := w.tiles.CaptureHistory()
			if !reflect.DeepEqual(resized.Project.Catalog.Sheets[1], before.Project.Catalog.Sheets[1]) {
				t.Fatal("shrink changed retained sheet")
			}
		})
	}
}

func TestRenameSecondTileSet(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			state := w.tiles.CaptureHistory()
			id, err := state.Project.SizeSheet(0, "Second", 3, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			p := &state.Project
			w.palettes.Catalog.BindSets(p)
			p.Catalog.Sheets[1].Groups = []tile.SheetGroup{{ID: 3, Name: "Idle", X: 2, Y: 1, Width: 1, Height: 1}}
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)
			w.tiles.RevealImportedSet(id)
			at := image.Pt(size.X-116, size.Y-126)
			send := func(in interaction.Input) {
				t.Helper()
				if err := w.dispatch(in); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k string) { send(interaction.Input{Keys: []string{k}}); send(interaction.Input{}) }
			open := func() {
				importClick(t, w, at)
				if !w.tiles.HasTextFocus() {
					t.Fatal("draft closed")
				}
			}
			replace := func(s string) {
				send(interaction.Input{Primary: true, Keys: []string{"A"}})
				send(interaction.Input{Text: []rune(s)})
			}
			before := w.tiles.CaptureHistory()
			rev := w.tiles.EditRevision()
			checkStatus := func(want string) {
				t.Helper()
				if got := w.Logs.Latest.Text; !strings.HasSuffix(got, want) {
					t.Fatalf("status %q, want suffix %q", got, want)
				}
			}

			open()
			open()
			replace(p.Catalog.Sets[0].Name)
			key("Enter")
			checkStatus("already exists")
			if !w.tiles.HasTextFocus() || rev != w.tiles.EditRevision() {
				t.Fatal("duplicate accepted")
			}
			replace("  ")
			checkStatus("a tile set needs a name")
			key("Escape")
			checkStatus("Rename cancelled.")
			if w.hasUnsavedChanges() || w.canRestore(false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("cancel changed project or history")
			}

			open()
			replace(" ")
			key("Enter")
			checkStatus("a tile set needs a name")
			replace("  Fox  ")
			checkStatus("Name available. Press Enter to confirm.")
			key("Enter")
			key("Enter")
			checkStatus("Tile set renamed: Fox")
			after := w.tiles.CaptureHistory()
			expected := before.Project.Clone()
			expected.Catalog.Sets[1].Name = "Fox"
			if !reflect.DeepEqual(expected, after.Project) || w.tiles.EditRevision() != rev+1 {
				t.Fatal("unexpected rename delta")
			}
			w.restore(false)
			if !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("undo")
			}
			rev = w.tiles.EditRevision()

			for _, draft := range []string{"Second", "  Second  "} {
				open()
				if draft != "Second" {
					replace(draft)
				}
				key("Enter")
				checkStatus("Tile set name unchanged.")
				if w.tiles.HasTextFocus() || w.tiles.EditRevision() != rev || w.hasUnsavedChanges() || !w.canRestore(true) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
					t.Fatalf("confirming %q changed project or history", draft)
				}
			}
			w.restore(true)
			if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
				t.Fatal("redo")
			}
			w.restore(false)
			rev = w.tiles.EditRevision()
			open()
			replace("second")
			key("Enter")
			if w.canRestore(true) || w.tiles.EditRevision() != rev+1 || w.tiles.CaptureHistory().Project.Catalog.Sets[1].Name != "second" {
				t.Fatal("case change should branch once")
			}
		})
	}
}

func TestDuplicateTileSetHistory(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			state := w.tiles.CaptureHistory()
			id, err := state.Project.SizeSheet(0, "Second", 3, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			p := &state.Project
			w.palettes.Catalog.BindSets(p)
			p.Catalog.Sheets[1].Groups = []tile.SheetGroup{{ID: 3, Name: "Idle", X: 2, Y: 1, Width: 1, Height: 1}}
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)
			w.tiles.RevealImportedSet(id)
			at := image.Pt(size.X-72, size.Y-126)
			send := func(in interaction.Input) {
				t.Helper()
				if err := w.dispatch(in); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k string) { send(interaction.Input{Keys: []string{k}}); send(interaction.Input{}) }
			open := func() {
				importClick(t, w, at)
				if !w.tiles.HasTextFocus() {
					t.Fatal("draft closed")
				}
			}
			replace := func(s string) {
				send(interaction.Input{Primary: true, Keys: []string{"A"}})
				send(interaction.Input{Text: []rune(s)})
			}
			before := w.tiles.CaptureHistory()
			rev := w.tiles.EditRevision()
			checkStatus := func(want string) {
				t.Helper()
				if got := w.Logs.Latest.Text; !strings.HasSuffix(got, want) {
					t.Fatalf("status %q, want suffix %q", got, want)
				}
			}
			open()
			open()
			replace("  SECOND ")
			key("Enter")
			checkStatus("already exists")
			if !w.tiles.HasTextFocus() || rev != w.tiles.EditRevision() || !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("duplicate accepted")
			}
			replace(" ")
			checkStatus("a tile set needs a name")
			key("Escape")
			checkStatus("Duplication cancelled.")
			if w.hasUnsavedChanges() || w.canRestore(false) {
				t.Fatal("cancel created an edit")
			}

			open()
			replace(" ")
			key("Enter")
			checkStatus("a tile set needs a name")
			replace("  Fox  ")
			checkStatus("Name available. Press Enter to confirm.")
			key("Enter")
			key("Enter")
			checkStatus("Tile set duplicated: Fox")
			after := w.tiles.CaptureHistory()
			sets := after.Project.Catalog.Sets
			if len(sets) != 3 || sets[2].Name != "Fox" || sets[2].ID == id || w.tiles.ActiveSheet() != sets[2].ID || w.tiles.EditRevision() != rev+1 {
				t.Fatal("unexpected copy")
			}
			copyID := sets[2].ID
			if len(after.Project.Tiles) != len(before.Project.Tiles) {
				t.Fatal("sheet-only copy allocated a hardware slot")
			}
			expected := before.Project.Clone()
			if err := expected.DuplicateSet(id, "Fox"); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(expected, after.Project) {
				t.Fatal("unexpected project delta")
			}

			w.restore(false)
			if w.tiles.ActiveSheet() != id || !reflect.DeepEqual(before.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("undo should return to the second set")
			}
			open()
			key("Escape")
			if !w.canRestore(true) {
				t.Fatal("draft cancellation lost redo")
			}
			w.restore(true)
			if w.tiles.ActiveSheet() != copyID || !reflect.DeepEqual(after.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("redo should select the copy")
			}

			pixel := image.Pt(315, 317)
			if size.X == 1160 {
				pixel = image.Pt(428, 416)
			}
			importClick(t, w, pixel)
			painted := w.tiles.CaptureHistory()
			if !reflect.DeepEqual(painted.Project.Catalog.Sheets[:2], before.Project.Catalog.Sheets) || !reflect.DeepEqual(painted.Project.Tiles, before.Project.Tiles) {
				t.Fatal("painting after redo changed existing artwork")
			}
			original, err := after.Project.SheetPixels(copyID)
			if err != nil {
				t.Fatal(err)
			}
			edited, err := painted.Project.SheetPixels(copyID)
			if err != nil {
				t.Fatal(err)
			}
			if len(original) != len(edited) {
				t.Fatal("paint resized the duplicate")
			}
			changed := 0
			for i, cell := range original {
				for j, ink := range cell {
					if edited[i][j] != ink {
						changed++
					}
				}
			}
			if changed != 1 {
				t.Fatalf("changed %d pixels on copy, want 1", changed)
			}
			w.restore(false)
			if w.tiles.ActiveSheet() != copyID || !reflect.DeepEqual(after.Project, w.tiles.CaptureHistory().Project) {
				t.Fatal("stroke undo should retain the copy")
			}
		})
	}
}

func TestSheetSinglePixelOccurrenceHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	state := w.tiles.CaptureHistory()
	p := &state.Project
	p.Tiles[0] = tile.Tile{2, 3, 4}
	s := &p.Catalog.Sheets[0]
	s.Columns, s.Rows = 2, 2
	id := s.Cells[0].TileID
	s.Cells = []tile.SheetCell{{TileID: id}, {TileID: id, Transform: tile.FlipHorizontal}, {TileID: id, Transform: tile.Rotate90}, {TileID: id}}
	commit, err := w.tiles.PrepareRestore(state)
	if err != nil {
		t.Fatal(err)
	}
	commit(true)
	before := w.tiles.CaptureHistory()
	want, err := before.Project.SheetPixels(s.Set)
	if err != nil {
		t.Fatal(err)
	}
	want[3][27] = 1
	_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 108)
	view := ui.EditorCanvas.Layout(cols.Center).Viewport.Add(w.ContentBounds().Min)
	// At 1× the lower right occurrence starts at the canvas center.
	target := view.Min.Add(view.Size().Div(2)).Add(image.Pt(3, 3))
	rev := w.tiles.EditRevision()
	importClick(t, w, target)
	after := w.tiles.CaptureHistory()
	got, err := after.Project.SheetPixels(s.Set)
	if err != nil || !reflect.DeepEqual(got, want) || w.tiles.EditRevision() != rev+1 {
		t.Fatal("unexpected occurrence or edit count", err, w.Logs.Latest.Text)
	}
	if !strings.HasSuffix(w.Logs.Latest.Text, "Painted pixel (11, 11) in tile (1, 1).") {
		t.Fatal(w.Logs.Latest.Text)
	}
	edited := after.Project.Catalog.Sheets[0]
	if len(edited.Stored) != 1 || !edited.Stored[0].SheetOnly || edited.Cells[3].TileID != edited.Stored[0].ID || edited.Cells[3].TileID == id ||
		!reflect.DeepEqual(edited.Cells[:3], s.Cells[:3]) || !reflect.DeepEqual(after.Project.Tiles, p.Tiles) || !reflect.DeepEqual(after.Project.Catalog.Slots, p.Catalog.Slots) {
		t.Fatal("expected one isolated occurrence and unchanged hardware slots")
	}
	w.restore(false)
	if w.canRestore(false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
		t.Fatal("Undo lost original sheet")
	}
	w.restore(true)
	if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
		t.Fatal("Redo lost painted occurrence")
	}
	status := w.Logs.Latest.Text
	rev = w.tiles.EditRevision()
	importClick(t, w, target)
	if w.Logs.Latest.Text != status || w.tiles.EditRevision() != rev {
		t.Fatal("retracing reported a new edit")
	}
}

func TestMapWholeSetAllocationHistoryAndReopen(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	id, err := state.Project.SizeSheet(0, "Full room", 32, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	w.tiles.RestoreHistory(state)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	r.PickerFilter.Set = id
	r.SyncPicker(w.tiles.Snapshot())
	click := func(at image.Point) { w.Map.UpdateRoom(at, true, true); w.Map.UpdateRoom(at, false, false) }
	click(w.Map.Layout().Picker.Min.Add(image.Pt(2, 2)))
	before := r.Snapshot().Layers
	original := w.tiles.Snapshot().Clone()
	click(r.ContentOrigin().Add(image.Pt(20, 20)))
	placed := w.tiles.Snapshot().Clone()
	painted := r.Snapshot().Layers
	if len(placed.Tiles) <= tile.MaxTiles || !w.hasUnsavedChanges() {
		t.Fatal("expected sheet-only identities on full room stamp", len(placed.Tiles))
	}
	if _, _, err := placed.Encode(); err == nil {
		t.Fatal("raw snapshot export exceeded its limit")
	}
	// Neither a dependent room nor newer artwork can be discarded by Map Undo.
	requireBlocked := func() {
		t.Helper()
		w.Map.RestoreMapHistory(false)
		if !reflect.DeepEqual(r.Layers, painted) || r.History.Len(true) != 0 || r.History.Len(false) != 1 {
			t.Fatal("conflict moved the Map history cursor")
		}
	}
	rooms := w.Map.Rooms
	w.Map.Rooms = maps.RoomList{Entries: []maps.MapRoom{{ID: "main"}, {ID: "other", Stored: maps.Room{Layers: r.Snapshot().Layers}}}}
	requireBlocked()
	w.Map.Rooms = rooms
	newer := w.tiles.CaptureHistory()
	newer.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(newer)
	requireBlocked()
	if !reflect.DeepEqual(w.tiles.Snapshot(), newer.Project) {
		t.Fatal("undo replaced a later tile edit")
	}
	newer.Project = placed
	w.tiles.RestoreHistory(newer)
	w.tiles.MarkSaved()
	w.Map.RestoreMapHistory(false)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(r.Layers, before) || !reflect.DeepEqual(w.tiles.Snapshot(), original) {
		t.Fatal("undo did not restore both layers and saved allocation")
	}
	w.Map.RestoreMapHistory(true)
	if !reflect.DeepEqual(r.Layers, painted) || !reflect.DeepEqual(w.tiles.Snapshot(), placed) {
		t.Fatal("redo lost allocated references")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.Map.Room.Visual, painted.Visual) || len(w.tiles.Snapshot().Tiles) != len(placed.Tiles) {
		t.Fatal("reopening changed whole set stamp")
	}
}

func TestNamedGroupStrokeSurvivesRegrouping(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	r.Search = "Ruins health"
	r.FilterPicker()
	pick := w.Map.Layout().Picker.Min.Add(image.Pt(2, 2))
	w.Map.UpdateRoom(pick, true, true)
	w.Map.UpdateRoom(pick, false, false)
	if r.BrushName() != "Ruins health · Default Tile Set" {
		t.Fatal("wrong brush", r.BrushName())
	}
	before := r.Snapshot().Layers
	count := len(w.tiles.Snapshot().Tiles)
	at := r.ContentOrigin().Add(image.Pt(4*r.CellSize()+2, 4*r.CellSize()+2))
	drag := func() {
		w.Map.UpdateRoom(at, true, true)
		w.Map.UpdateRoom(at.Add(image.Pt(5*r.CellSize(), 0)), false, true)
		if !strings.HasPrefix(r.BrushStatus(), "20 changed · ") {
			t.Fatal(r.BrushStatus())
		}
	}
	original := w.tiles.Snapshot().Clone()
	drag()
	if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil {
		t.Fatal(err)
	}
	if r.BrushName() != "" || r.BrushStatus() != "" || r.Placement.Active() || r.Dirty || !reflect.DeepEqual(before, r.Layers) || !reflect.DeepEqual(original, w.tiles.Snapshot()) || w.canRestore(false) || w.canRestore(true) {
		t.Fatal("Escape must discard both stamps and pending tile references")
	}
	w.Map.UpdateRoom(pick, true, true)
	w.Map.UpdateRoom(pick, false, false)
	drag()
	at.X += 5 * r.CellSize()
	w.Map.UpdateRoom(at, false, false)
	painted := r.Snapshot().Layers
	if reflect.DeepEqual(before, painted) || len(w.tiles.Snapshot().Tiles) != count+6 {
		t.Fatal("expected six shared source positions to receive independent identities once")
	}
	w.Map.RestoreMapHistory(false)
	if !reflect.DeepEqual(before, r.Layers) || len(w.tiles.Snapshot().Tiles) != count {
		t.Fatal("incomplete stroke undo")
	}
	w.Map.RestoreMapHistory(true)
	if !reflect.DeepEqual(painted, r.Layers) {
		t.Fatal("incomplete stroke redo")
	}
	state := w.tiles.CaptureHistory()
	sheet, _ := state.Project.SheetFor(1)
	var groups []tile.SheetGroup
	for _, g := range sheet.Groups {
		if g.Name != "Ruins health" {
			groups = append(groups, g)
			continue
		}
		a, b := g, g
		a.ID, b.ID = 55, 56
		a.Name, b.Name = "Health left", "Health right"
		a.Width, b.Width = 2, 3
		b.X += 2
		groups = append(groups, a, b)
	}
	next, err := state.Project.WithGroups(1, groups)
	if err != nil {
		t.Fatal(err)
	}
	state.Project = next
	w.tiles.RestoreHistory(state)
	r.SyncPicker(w.tiles.Snapshot())
	if r.BrushName() != "" || !reflect.DeepEqual(painted, r.Layers) {
		t.Fatal("regrouping retained stale brush or changed placements")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.Map.Room.Visual, painted.Visual) {
		t.Fatal("reopening changed named stamps")
	}
}
