package editor

import (
	"image"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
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
	g, _ := w.tiles.Snapshot()
	if r.Dirty || r.BrushStatus() != "" || !reflect.DeepEqual(before, r.Layers) || !reflect.DeepEqual(g.Catalog, state.Project.Catalog) {
		t.Fatal("rejected stroke changed room or allocated patterns")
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
	at := r.ContentOrigin().Add(image.Pt(2, 2))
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
