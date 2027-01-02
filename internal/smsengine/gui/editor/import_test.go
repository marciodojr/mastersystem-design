package editor

import (
	"bytes"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func importFixture(t *testing.T, w *workspace) string {
	t.Helper()
	path := filepath.Join(w.project.Root, "Study.png")
	src := image.NewGray(image.Rect(0, 0, 16, 16))
	src.Pix[0] = 255
	var b bytes.Buffer
	if err := png.Encode(&b, src); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func importClick(t *testing.T, w *workspace, p image.Point) {
	t.Helper()
	if err := w.dispatch(interaction.Input{Cursor: p, Left: interaction.Button{Clicked: true, Down: true}}); err != nil {
		t.Fatal(err)
	}
	if err := w.dispatch(interaction.Input{Cursor: p}); err != nil {
		t.Fatal(err)
	}
}

func openGrimoiresImportFixture(t *testing.T) *workspace {
	t.Helper()
	w := openGraphicsFixture(t, "grimoires")
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	// Free composite slots for multi-pattern imports in this disposable copy.
	cfg.Rooms[3].Scenery = nil
	if err := w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.TilesTab)
	return w
}

func TestImportDestinationFeedback(t *testing.T) {
	w := openGrimoiresImportFixture(t)
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	if hint := a.destinationHint(image.Point{}); !strings.Contains(hint, "Set only") {
		t.Fatal(hint)
	}
	for _, layer := range []string{"base", "scenery"} {
		a.layer = layer
		a.setSize(image.Pt(2, 2))
		w.previewImport()
		w.updateImport(interaction.Input{Cursor: a.layout(w.Size).body.Min.Add(image.Pt(20, 20)), WheelY: -20})
		l := a.layout(w.Size)
		at := image.Pt(30, 22)
		importClick(t, w, l.scene.Min)
		for _, field := range []struct{ id, value string }{{"x", "30"}, {"y", "22"}} {
			importClick(t, w, l.controls[field.id].Min.Add(image.Pt(6, 6)))
			w.updateImport(interaction.Input{Primary: true, Keys: []string{"A"}})
			w.updateImport(interaction.Input{Text: []rune(field.value)})
			w.updateImport(interaction.Input{Keys: []string{"Enter"}})
		}
		if a.review == nil || a.review.Plan.Placement == nil || a.review.Plan.Placement.X != at.X || a.review.Plan.Placement.Y != at.Y {
			t.Fatal(layer, "typed placement", a.message, a.number("x"), a.number("y"))
		}
		typed := a.review.Plan
		importClick(t, w, l.scene.Min)
		if a.placement != image.ZP {
			t.Fatal("scene origin did not reset placement")
		}
		if hint := a.destinationHint(at); hint != "" {
			t.Fatal(hint)
		}
		importClick(t, w, l.scene.Min.Add(at.Mul(8)))
		if a.review == nil || !reflect.DeepEqual(typed, a.review.Plan) {
			t.Fatal(layer, "typed and Scene placements differ")
		}
		before := a.review
		for _, cell := range []image.Point{{31, 22}, {30, 23}} {
			if hint := a.destinationHint(cell); !strings.Contains(hint, "room edge") {
				t.Fatal(layer, cell, hint)
			}
			importClick(t, w, l.scene.Min.Add(cell.Mul(8)))
			if a.review != before || a.placement != at || a.number("x") != at.X || a.number("y") != at.Y || !a.canApply() {
				t.Fatal(layer, "blocked click changed the valid placement", a.message)
			}
		}
	}
	a.setSize(image.Pt(32, 11))
	w.previewImport()
	if hint := a.destinationHint(image.Pt(1, 0)); !strings.Contains(hint, "column 0 and rows 0–13") {
		t.Fatal(hint)
	}
	a.setSize(roomSize)
	w.previewImport()
	if hint := a.destinationHint(image.Pt(1, 0)); !strings.Contains(hint, "top-left") {
		t.Fatal(hint)
	}
	if hint := a.destinationHint(image.Point{}); hint != "" {
		t.Fatal(hint)
	}
}

func TestImportReviewAndPlacement(t *testing.T) {
	w := openGrimoiresImportFixture(t)
	w.Map.SelectRoom(2)
	path := importFixture(t, w)
	before := w.History.Checkpoint(history.Tiles)
	w.selectArtwork(path)
	a := w.importer
	l := w.importer.layout(w.Size)
	click := func(id string) { importClick(t, w, l.controls[id].Min.Add(image.Pt(8, 8))) }
	a.setSize(image.Pt(2, 2))
	click("palette1")
	click("base")
	w.updateImport(interaction.Input{Cursor: l.body.Min.Add(image.Pt(20, 20)), WheelY: -20})
	l = a.layout(w.Size)
	if !l.scene.In(l.body) {
		t.Fatal("scene should be visible after scrolling")
	}
	importClick(t, w, l.scene.Min.Add(image.Pt(5*8, 10*8)))
	if a.review == nil {
		t.Fatal(a.message)
	}
	if a.review.Plan.Placement == nil || a.review.Plan.Placement.X != 5 || a.review.Plan.Placement.Y != 10 || a.review.Plan.Placement.Room != "dungeon" || len(a.review.Plan.Changes) != 4 || a.review.scene.Bounds().Size() != image.Pt(256, 192) {
		t.Fatal("unexpected placement", a.review.Plan.Placement, len(a.review.Plan.Changes), a.review.scene.Bounds())
	}
	w.updateImport(interaction.Input{Cursor: l.body.Min.Add(image.Pt(20, 20)), WheelY: 20})
	l = a.layout(w.Size)
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	if a.review == nil || len(a.edits) != 1 || a.review.Result.Patterns[0][0] != 2 {
		t.Fatal("pixel correction", a.message)
	}
	if w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.History.Checkpoint(history.Tiles)) {
		t.Fatal("preview mutated project")
	}
	expected := tileset.Converted(a.review.Result)
	other := artwork.LayoutPalette(a.review.Palettes[1-a.review.Result.Recipe.Slot])
	expected.OtherPalette = &other
	click("original")
	if !a.showOriginal || !a.canApply() {
		t.Fatal("Original must still allow applying the indexed edit")
	}
	click("apply")
	if w.importer != nil || !w.hasUnsavedChanges() || !w.Map.Room.Dirty || !w.tiles.HasUnsavedChanges() {
		t.Fatal("apply", a.message)
	}
	after := w.History.Checkpoint(history.Tiles)
	if reflect.DeepEqual(before.Rooms[2], after.Rooms[2]) || !reflect.DeepEqual(before.Rooms[:2], after.Rooms[:2]) || !reflect.DeepEqual(before.Rooms[3:], after.Rooms[3:]) {
		t.Fatal("incorrect room edit")
	}
	w.restore(false)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), before.Tiles) || !history.MatchesRooms(projectState{w}.RoomSnapshots(), before.Rooms) {
		t.Fatal("incomplete undo")
	}
	w.restore(true)
	if !w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), after.Tiles) || !history.MatchesRooms(projectState{w}.RoomSnapshots(), after.Rooms) {
		t.Fatal("incomplete redo")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save left dirty editors")
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, pair, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := tileset.Inspect(g, pair, "Study")
	if err != nil || !reflect.DeepEqual(saved.Layout, expected.Layout) {
		t.Fatal("layout mismatch", err)
	}
	w.selectTab(shell.MapTab)
	w.Map.SelectRoom(2)
	if w.hasUnsavedChanges() || !history.MatchesRooms(projectState{w}.RoomSnapshots(), after.Rooms) {
		t.Fatal("map changed on reload")
	}
}

func TestImportRechecksUnsavedPalette(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	if !a.canApply() {
		t.Fatal(a.message)
	}
	color := a.review.Result.Recipe.Palette[0] ^ 1
	w.palettes.Apply("color", int(color))
	before := w.History.Checkpoint(history.Tiles)
	if err := w.applyImport(); err == nil || !strings.Contains(err.Error(), "Inputs changed") {
		t.Fatal("accepted stale palette", err)
	}
	if w.importer != a || !reflect.DeepEqual(before, w.History.Checkpoint(history.Tiles)) {
		t.Fatal("stale review changed the project or discarded the draft")
	}
	w.previewImport()
	if !a.canApply() || a.review.Result.Recipe.Palette[0] != color {
		t.Fatal("preview missed unsaved palette", a.message)
	}
}

func TestImportCancelFailureAndSourceChange(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	path := importFixture(t, w)
	before := w.History.Checkpoint(history.Tiles)
	w.selectArtwork(path)
	a := w.importer
	a.layer = "base"
	w.previewImport()
	if a.canApply() || a.review == nil || a.message == "" {
		t.Fatal("accepted placement without map")
	}
	if hint := a.destinationHint(image.Point{}); !strings.Contains(hint, "Create a map") {
		t.Fatal(hint)
	}
	a.layer = ""
	w.previewImport()
	if a.review == nil {
		t.Fatal(a.message)
	}
	if err := os.WriteFile(path, []byte("bad"), 0644); err != nil {
		t.Fatal(err)
	}
	l := w.importer.layout(w.Size)
	importClick(t, w, l.controls["apply"].Min)
	if a.review != nil || a.message == "" {
		t.Fatal("missing source error")
	}
	importClick(t, w, l.controls["cancel"].Min)
	if w.importer != nil || w.hasUnsavedChanges() || w.canRestore(false) || !reflect.DeepEqual(before, w.History.Checkpoint(history.Tiles)) {
		t.Fatal("cancel mutated project")
	}
}

func TestImportSetThenPlaceSamePatterns(t *testing.T) {
	w := openGrimoiresImportFixture(t)
	path := importFixture(t, w)
	initial := projectState{w}.RoomSnapshots()
	for _, layer := range []string{"", "scenery"} {
		w.selectArtwork(path)
		a := w.importer
		a.layer = layer
		w.previewImport()
		if a.review == nil {
			t.Fatal(a.message)
		}
		if layer != "" && a.review.Plan.Added != 0 {
			t.Fatal("duplicated set")
		}
		if err := w.applyImport(); err != nil {
			t.Fatal(err)
		}
		if layer == "" {
			if !history.MatchesRooms(initial, projectState{w}.RoomSnapshots()) || w.Map.RoomsDirty() {
				t.Fatal("set-only import changed map")
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if w.Map.Room.Scenery[0][0] == nil {
		t.Fatal("missing overlay")
	}
	w.restore(false)
	if w.hasUnsavedChanges() || !history.MatchesRooms(initial, projectState{w}.RoomSnapshots()) {
		t.Fatal("undo of reused sheet failed")
	}
	w.restore(true)
	if !w.hasUnsavedChanges() || w.Map.Room.Scenery[0][0] == nil {
		t.Fatal("redo of reused sheet failed")
	}
}

func TestImportBrowseWebP(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // Exercise the built-in browser even on desktops with Zenity.
	w := openGrimoiresImportFixture(t)
	w.Map.SelectRoom(2)
	source, err := os.ReadFile("../../../../docs/games/grimoires/art/objects/pillar-fragment/concept.webp")
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(w.project.Root, "images")
	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "Fragment.webp"), source, 0644); err != nil {
		t.Fatal(err)
	}
	w.startImport()
	a := w.importer
	l := w.importer.layout(w.Size)
	if a.folder != w.project.Root {
		t.Fatal("expected project chooser")
	}
	for i, file := range a.files {
		if file.Name() == "images" {
			importClick(t, w, layoutBrowser(w.Size).row(i).Min)
			break
		}
	}
	if a.folder != folder || len(a.files) != 1 {
		t.Fatal(a.folder, a.files)
	}
	importClick(t, w, layoutBrowser(w.Size).row(0).Min)
	a = w.importer
	if a.review == nil || a.path != filepath.Join(folder, "Fragment.webp") {
		t.Fatal("no automatic preview", a.message)
	}
	a.setSize(image.Pt(2, 2))
	a.fields["x"].value = "5"
	a.fields["y"].value = "10"
	a.layer = "base"
	a.slot = 1
	w.previewImport()
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := cfg.BackgroundUsage()
	if err != nil {
		t.Fatal(err)
	}
	if !a.canApply() || a.review.Plan.Added != 4 || a.review.Plan.Budget.Slots != baseline.Slots+4 || a.review.Plan.Name != "Fragment" {
		t.Fatal("expected pillar preview", a.message)
	}
	importClick(t, w, l.controls["cancel"].Min)
	if w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("review was committed")
	}
}

func TestImportDimensionSelection(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	review := a.review
	if review == nil {
		t.Fatal(a.message)
	}
	l := w.importer.layout(w.Size)
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	review = a.review
	columns := l.controls["columns"]
	importClick(t, w, columns.Max.Sub(image.Pt(5, 5)))
	w.updateImport(interaction.Input{Primary: true, Keys: []string{"A"}})
	if lo, hi := a.fields["columns"].Selection(); lo != 0 || hi != 2 || a.fields["columns"].value != "24" || a.review != review || len(a.edits) != 1 {
		t.Fatal("select all disturbed preview", lo, hi, a.message)
	}
	w.updateImport(interaction.Input{Text: []rune("128")})
	if a.fields["columns"].value != "128" || a.review != nil || len(a.edits) != 0 {
		t.Fatal("replacement did not reset grid")
	}
	w.updateImport(interaction.Input{Cursor: columns.Min.Add(image.Pt(40, 15)), Left: interaction.Button{Clicked: true, Down: true}})
	w.updateImport(interaction.Input{Cursor: columns.Min.Add(image.Pt(14, 15)), Left: interaction.Button{Down: true}})
	w.updateImport(interaction.Input{Text: []rune("6")})
	if got := a.fields["columns"].value; got != "16" {
		t.Fatal("partial replacement", got)
	}
	rows := l.controls["rows"]
	importClick(t, w, rows.Min)
	importClick(t, w, rows.Min)
	w.updateImport(interaction.Input{Text: []rune("4")})
	if got := a.fields["rows"].value; got != "4" {
		t.Fatal("double-click replacement", got)
	}
}

func TestImportTabNavigation(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	review := a.review
	if review == nil {
		t.Fatal(a.message)
	}
	tab := func(reverse bool, want string) {
		t.Helper()
		if err := w.dispatch(interaction.Input{Keys: []string{"Tab"}, Shift: reverse, Text: []rune{'\t'}}); err != nil {
			t.Fatal(err)
		}
		for id, f := range a.fields {
			if f.Focused() != (id == want) {
				t.Fatalf("expected focus on %s, %s focused=%v", want, id, f.Focused())
			}
		}
		if a.focus != want {
			t.Fatalf("focus %q, want %q", a.focus, want)
		}
		if f := a.fields[want]; f != nil {
			if start, end := f.Selection(); start != end || end != len([]rune(f.value)) {
				t.Fatalf("%s selection %d..%d", want, start, end)
			}
		}
	}
	for _, id := range []string{"columns", "rows", "columnsSlider", "rowsSlider", "native", "ratio", "colors", "palette0", "palette1"} {
		tab(false, id)
	}
	for i := range 16 {
		tab(false, swatchIDs[i])
	}
	for _, id := range []string{"sprite", "destination", "none", "base", "scenery", "original", "indexed", "grid", "preview"} {
		tab(false, id)
	}
	tab(false, "cancel")
	tab(false, "apply")
	for _, id := range []string{"pencil", "pick", "erase", "selectPixels", "selectTiles", "line", "wand", "crop", "lines", "origins", "smaller", "fit", "larger", "info", "settings", "name"} {
		tab(false, id)
	}
	tab(true, "settings")
	if a.review != review || w.hasUnsavedChanges() {
		t.Fatal("focus changed preview or applied it")
	}
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	l := w.importer.layout(w.Size)
	importClick(t, w, l.controls["original"].Min)
	tab(false, "indexed")
	tab(false, "preview") // Original has no editable grid.
	tab(true, "indexed")
	key("Space")
	tab(false, "grid")
	if a.showOriginal || a.review != review || len(a.edits) != 0 {
		t.Fatal("keyboard comparison changed the draft")
	}
	importClick(t, w, l.controls["base"].Min)
	tab(false, "scenery")
	tab(false, "x")
	tab(false, "y")
	tab(true, "x")
	tab(true, "scenery")
	key("Space")
	if a.layer != "scenery" {
		t.Fatal("space did not activate scenery")
	}
	l = a.layout(w.Size)
	importClick(t, w, l.controls["palette0"].Min)
	tab(true, "colors")
	tab(true, "ratio")
	locked := a.lockRatio
	key("Enter")
	if a.lockRatio == locked {
		t.Fatal("enter did not toggle checkbox")
	}
	l = a.layout(w.Size)
	importClick(t, w, l.controls["columns"].Min)
	tab(false, "rows")
	w.updateImport(interaction.Input{Text: []rune("7")})
	if got := a.fields["rows"].value; got != "247" {
		t.Fatal("expected typing at end after tab", got)
	}
	importClick(t, w, l.controls["preview"].Min)
	tab(false, "cancel")
	key("Enter")
	confirmImportDiscard(t, w)
	if w.importer != nil {
		t.Fatal("cancel did not close importer")
	}
}

func TestImportKeyboardCanvas(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Map.SelectRoom(2)
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	a.setSize(image.Pt(2, 2))
	l := w.importer.layout(w.Size)
	importClick(t, w, l.controls["base"].Min)
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	key("Tab")
	key("Tab")
	key("Tab")
	key("Tab")
	key("ArrowDown")
	key("Enter")
	if a.focus != "scene" || a.number("y") != 1 || !a.layout(w.Size).scene.In(l.body) {
		t.Fatal("scene placement", a.focus, a.message)
	}
	key("Tab") // Original
	key("Tab") // Indexed
	key("Tab") // Pixel grid
	key("ArrowRight")
	key("Space")
	if len(a.edits) != 1 || a.edits[0].X != 1 {
		t.Fatal("grid edit", a.focus, a.edits, a.message)
	}
	l = a.layout(w.Size)
	importClick(t, w, l.controls["erase"].Min)
	key("Tab")
	if a.focus != "reset" {
		t.Fatal("reset skipped")
	}
	key("Enter")
	if len(a.edits) != 0 {
		t.Fatal("reset failed")
	}
	importClick(t, w, l.controls["palette1"].Min)
	key("Tab")
	key("Space")
	if a.ink != 0 {
		t.Fatal("swatch activation failed", a.focus)
	}
	key("ArrowDown")
	if a.focus != "ink8" || a.ink != 0 {
		t.Fatal("swatch focus changed ink", a.focus, a.ink)
	}

}

func TestImportKeyboardFileBrowser(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	path := importFixture(t, w)
	w.startImport()
	defer w.closeImport()
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	key("Tab")
	key("Enter")
	if w.importer != nil || w.hasUnsavedChanges() {
		t.Fatal("picker cancel did not return to Tiles")
	}
	w.startImport()
	for i, file := range w.importer.files {
		if file.Name() == filepath.Base(path) {
			for range i + 2 {
				key("Tab")
			}
			key("Space")
			break
		}
	}
	a := w.importer
	if a.folder != "" || a.review == nil || a.focus != "name" || a.path != path {
		t.Fatal(a.folder, a.focus, a.message)
	}
}

func TestImportFilenameAsEditableName(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	defer w.closeImport()
	path := filepath.Join(w.project.Root, "Floor detail.v2.PNG")
	if err := os.Rename(importFixture(t, w), path); err != nil {
		t.Fatal(err)
	}
	w.selectArtwork(path)
	a := w.importer
	name := a.fields["name"]
	if name.value != "Floor detail.v2" || !name.Focused() || name.Caret() != len(name.value) {
		t.Fatal("initial name", name.value)
	}
	name.SelectAll(name.value)
	w.updateImport(interaction.Input{Text: []rune("Custom")})
	w.previewImport()
	if name.value != "Custom" || a.review == nil || a.review.Plan.Name != name.value {
		t.Fatal("custom name", name.value, a.message)
	}
	name.value = ""
	w.previewImport()
	if name.value != "Floor detail.v2" || a.review == nil || a.review.Plan.Name != name.value {
		t.Fatal("restored name", name.value, a.message)
	}
}

func TestImportFitArtwork(t *testing.T) {
	for _, tc := range []struct{ source, want image.Point }{
		{image.Pt(256, 192), image.Pt(32, 24)},
		{image.Pt(16, 16), image.Pt(24, 24)},
		{image.Pt(1600, 900), image.Pt(32, 18)},
		{image.Pt(600, 900), image.Pt(16, 24)},
		{image.Pt(900, 600), image.Pt(32, 21)},
		{image.Pt(1, 500), image.Pt(1, 24)},
		{image.Pt(500, 1), image.Pt(32, 1)},
	} {
		if got := fitArtwork(tc.source, roomSize); got != tc.want {
			t.Errorf("fit %v got %v want %v", tc.source, got, tc.want)
		}
	}
}

func TestImportSizeSliders(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	path := filepath.Join(w.project.Root, "Wide.png")
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 160, 90))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	w.selectArtwork(path)
	defer w.closeImport()
	a := w.importer
	l := w.importer.layout(w.Size)
	check := func(cols, rows int) {
		t.Helper()
		if a.number("columns") != cols || a.number("rows") != rows || a.review == nil || a.review.Result.Recipe.Columns != cols || a.review.Result.Recipe.Rows != rows {
			t.Fatalf("wanted %d × %d, got %d × %d, %s", cols, rows, a.number("columns"), a.number("rows"), a.message)
		}
	}
	check(32, 18)
	if !a.lockRatio {
		t.Fatal("expected linked dimensions")
	}
	slider := a.sizeSlider(l, "columns")
	point := slider.Bounds.Min
	w.updateImport(interaction.Input{Cursor: point, Left: interaction.Button{Clicked: true, Down: true}})
	point.X += (slider.Bounds.Dx() - 1) * 15 / 31
	w.updateImport(interaction.Input{Cursor: point, Left: interaction.Button{Down: true}})
	if a.number("columns") != 16 || a.number("rows") != 9 || a.canApply() {
		t.Fatal("drag should update both dimensions and invalidate the old plan")
	}
	w.updateImport(interaction.Input{Cursor: point})
	check(16, 9)
	w.updateImport(interaction.Input{Keys: []string{"ArrowRight"}})
	check(17, 10)
	importClick(t, w, l.controls["ratio"].Min)
	importClick(t, w, l.controls["rowsSlider"].Max.Sub(image.Pt(1, 1)))
	check(17, 24)
	w.updateImport(interaction.Input{Keys: []string{"ArrowLeft"}})
	check(17, 23)
	importClick(t, w, l.controls["ratio"].Min)
	check(17, 10)
	importClick(t, w, l.controls["rows"].Min)
	w.updateImport(interaction.Input{Primary: true, Keys: []string{"A"}})
	w.updateImport(interaction.Input{Text: []rune("9")})
	w.updateImport(interaction.Input{Keys: []string{"Enter"}})
	check(16, 9)
	if w.hasUnsavedChanges() {
		t.Fatal("sizing modified the project")
	}
}

func clickTilesRail(t *testing.T, w *workspace, i int) {
	t.Helper()
	_, cols, _ := w.tiles.ArtworkLayout(w.ContentBounds().Size(), 0)
	rail := cols.Left.Add(w.ContentBounds().Min)
	if w.importVisible() {
		rail = w.importer.layout(w.Size).rail
	}
	importClick(t, w, ui.ToolButtonBounds(rail, i).Min.Add(image.Pt(10, 10)))
}

func TestImportRailAndWorkspaceNavigation(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(minWidth, minHeight)
	path := importFixture(t, w)
	_, cols, _ := ui.LayoutArtworkEditor(w.ContentBounds().Size(), 0)
	rail := cols.Left.Add(w.ContentBounds().Min)
	clickRail := func(i int) { clickTilesRail(t, w, i) }
	clickRail(3)
	if !w.importVisible() || w.importer.folder != w.project.Root {
		t.Fatal("Import did not open the file picker")
	}
	defer w.closeImport()
	w.selectArtwork(path)
	a := w.importer
	l := a.layout(w.Size)
	if l.rail != rail || l.panel.Bounds.Overlaps(l.inspector) || l.grid.Overlaps(l.rail) {
		t.Fatal("review does not share workspace columns")
	}
	if b, _ := a.gridBounds(l.grid); !b.In(l.grid) {
		t.Fatal("cropped initial grid", b, l.grid)
	}
	a.fields["name"].value = "Custom"
	for _, i := range []int{0, 1, 2} {
		clickRail(i)
		if w.importVisible() {
			t.Fatal("could not leave Import", i)
		}
		clickRail(3)
		if !w.importVisible() || w.importer != a || a.review == nil || a.review.Plan.Name != "Custom" {
			t.Fatal("lost import draft", i, a.message)
		}
	}
	w.selectTab(shell.MapTab)
	if w.importVisible() {
		t.Fatal("import blocked Map")
	}
	w.selectTab(shell.TilesTab)
	if !w.importVisible() || w.importer != a {
		t.Fatal("lost review switching tabs")
	}
	for range len(importOrder) {
		w.updateImport(interaction.Input{Keys: []string{"Tab"}})
		l = a.layout(w.Size)
		if inInspector(a.focus) && !l.controls[a.focus].In(l.body) {
			t.Fatalf("%s focus outside inspector", a.focus)
		}
		for _, id := range []string{"preview", "cancel", "apply"} {
			if !l.controls[id].In(l.inspector) || l.controls[id].Overlaps(l.body) {
				t.Fatal("footer moved", id)
			}
		}
	}
	importClick(t, w, l.controls["cancel"].Min)
	confirmImportDiscard(t, w)
	if w.importer != nil || w.hasUnsavedChanges() {
		t.Fatal("cancel changed project")
	}
}

func TestEditorRailResumesCorrectedImport(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			// A non-default sheet makes an accidental reset to the first set visible.
			state := w.tiles.CaptureHistory()
			set, err := state.Project.SizeSheet(0, "Second", 1, 1, 0)
			if err != nil {
				t.Fatal(err)
			}
			commit, err := w.tiles.PrepareRestore(state)
			if err != nil {
				t.Fatal(err)
			}
			commit(true)
			w.tiles.RevealImportedSet(set)
			w.selectArtwork(importFixture(t, w))
			defer w.closeImport()
			a := w.importer
			w.usePixelTool(image.Pt(2, 2))
			if len(a.edits) != 1 || a.draftHistory.Len(false) != 1 {
				t.Fatal("missing draft correction")
			}
			correction := a.edits[0]
			revision := w.tiles.EditRevision()
			for i, mode := range []int{0, 3} {
				clickTilesRail(t, w, mode)
				if w.importer != a || w.importVisible() != (i == 1) || a.hidden != (i == 0) {
					t.Fatalf("rail button %d lost the draft or its visibility", mode)
				}
				if w.tiles.ActiveSheet() != set || w.tiles.EditRevision() != revision ||
					w.History.CanRestore(history.Tiles, false) || w.History.CanRestore(history.Tiles, true) || w.hasUnsavedChanges() {
					t.Fatalf("rail button %d changed the tileset or project history", mode)
				}
				if len(a.edits) != 1 || a.edits[0] != correction || a.draftHistory.Len(false) != 1 {
					t.Fatalf("rail button %d lost the correction or draft history", mode)
				}
			}
			w.restoreDraft(false)
			if len(a.edits) != 0 || !a.enabled("redo") {
				t.Fatal("resumed correction could not be undone")
			}
		})
	}
}

func TestImportArtworkAcrossEntryPoints(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			path := importFixture(t, w)
			before := w.tiles.CaptureHistory()
			// The first icon in the right-aligned Project tile sets action row.
			dock := func() { importClick(t, w, image.Pt(size.X-240, size.Y-126)) }
			rail := func() { clickTilesRail(t, w, 3) }
			dock()
			if !w.importVisible() || w.importer.folder != w.project.Root {
				t.Fatal("Import artwork did not open the project folder")
			}
			defer w.closeImport()
			w.selectArtwork(path)
			a := w.importer
			w.usePixelTool(image.Pt(2, 2))
			if len(a.edits) != 1 {
				t.Fatal("missing correction")
			}
			correction := a.edits[0]

			// Cross from the bottom row to the rail and back with the same draft.
			for _, resume := range []func(){rail, dock} {
				clickTilesRail(t, w, 0)
				if w.importVisible() || !a.hidden {
					t.Fatal("Editor did not hide the review")
				}
				resume()
				if w.importer != a || !w.importVisible() || len(a.edits) != 1 || a.edits[0] != correction || a.draftHistory.Len(false) != 1 {
					t.Fatal("switching entry points lost the corrected draft")
				}
				if w.hasUnsavedChanges() || w.History.CanRestore(history.Tiles, false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
					t.Fatal("resuming a draft edited the project")
				}
			}
			w.restoreDraft(false)
			if len(a.edits) != 0 {
				t.Fatal("draft Undo retained the correction")
			}
			w.restoreDraft(true)
			if len(a.edits) != 1 || a.edits[0] != correction || !a.canApply() {
				t.Fatal("draft Redo did not restore the correction")
			}
			id, expected := a.review.Plan.SetID, a.review.Graphics.Clone()
			importClick(t, w, a.layout(size).controls["apply"].Min.Add(image.Pt(10, 10)))
			after := w.tiles.CaptureHistory()
			if w.importer != nil || w.tiles.ActiveSheet() != id || !reflect.DeepEqual(after.Project, expected) {
				t.Fatal("Apply did not commit the resumed preview")
			}
			w.restore(false)
			if w.History.CanRestore(history.Tiles, false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("one Undo should revert the entire import")
			}
			w.restore(true)
			if !reflect.DeepEqual(after, w.tiles.CaptureHistory()) {
				t.Fatal("Redo lost the applied correction")
			}
		})
	}
}

func TestImportReplaceDraft(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := openGraphicsFixture(t, "gotiles")
	path := importFixture(t, w)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string][]byte{"Next.png": data, "Broken.png": []byte("bad")} {
		if err := os.WriteFile(filepath.Join(w.project.Root, name), content, 0644); err != nil {
			t.Fatal(err)
		}
	}
	w.selectArtwork(path)
	defer w.closeImport()
	a := w.importer
	l := a.layout(w.Size)
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	importClick(t, w, l.controls["original"].Min)
	review := a.review
	if review == nil || len(a.edits) != 1 {
		t.Fatal("fixture missing pixel edit", a.message)
	}
	prompt := func() {
		t.Helper()
		importClick(t, w, ui.ToolButtonBounds(l.rail, 3).Min)
		if !a.replace.Open || a.picking() {
			t.Fatal("expected confirmation before opening chooser")
		}
	}
	checkDraft := func() {
		t.Helper()
		if w.importer != a || a.review != review || !a.showOriginal || len(a.edits) != 1 || a.ink != 2 || a.picking() || a.replace.Open || w.hasUnsavedChanges() {
			t.Fatal("lost original draft")
		}
	}
	pick := func(name string) {
		t.Helper()
		prompt()
		importClick(t, w, a.replace.Dialog.Confirm.Min)
		if a.folder != w.project.Root {
			t.Fatal("missing replacement chooser", a.folder)
		}
		for i, file := range a.files {
			if file.Name() == name {
				importClick(t, w, layoutBrowser(w.Size).row(i).Min)
				return
			}
		}
		t.Fatal("missing file", name)
	}
	prompt()
	importClick(t, w, l.controls["apply"].Min)
	importClick(t, w, shell.NavRect(w.Size.X, 0).Min)
	if !a.replace.Open || !w.importVisible() {
		t.Fatal("modal allowed background input")
	}
	importClick(t, w, a.replace.Dialog.Cancel.Min)
	checkDraft()
	prompt()
	w.updateImport(interaction.Input{Keys: []string{"Tab"}})
	w.updateImport(interaction.Input{Keys: []string{"Enter"}})
	checkDraft()
	prompt()
	w.updateImport(interaction.Input{Keys: []string{"Enter"}})
	if !a.picking() {
		t.Fatal("Enter did not open the picker")
	}
	w.updateImport(interaction.Input{Keys: []string{"Escape"}})
	checkDraft()
	prompt()
	importClick(t, w, a.replace.Dialog.Confirm.Min)
	importClick(t, w, layoutBrowser(w.Size).cancel.Min)
	checkDraft()
	pick("Broken.png")
	checkDraft()
	pick("Next.png")
	next := w.importer
	if next == nil || next == a || next.review == nil || next.showOriginal || next.fields["name"].value != "Next" || len(next.edits) != 0 || a.review != nil || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("replacement must start a fresh review without applying")
	}
}

func TestNativePickerKeepsCurrentTilesView(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	defer w.closeImport()
	done := make(chan desktopChoice, 1)
	picker := &desktopPicker{cancel: func() {}, done: done}
	w.importer = &artImport{picker: picker}
	if w.importVisible() {
		t.Fatal("empty import covered Tiles behind the picker")
	}
	importClick(t, w, shell.NavRect(w.Size.X, 0).Min)
	if w.Tab != shell.TilesTab {
		t.Fatal("picker passed input to workspace")
	}
	done <- desktopChoice{path: importFixture(t, w)}
	if err := w.dispatch(interaction.Input{}); err != nil {
		t.Fatal(err)
	}
	a := w.importer
	if !w.importVisible() || a.review == nil {
		t.Fatal("missing preview after file selection")
	}
	review := a.review
	a.picker = picker
	if !w.importVisible() {
		t.Fatal("replacement picker hid the draft")
	}
	importClick(t, w, a.layout(w.Size).controls["cancel"].Min)
	if w.importer != a || a.picker == nil {
		t.Fatal("background click cancelled chooser or draft")
	}
	done <- desktopChoice{}
	if err := w.dispatch(interaction.Input{}); err != nil {
		t.Fatal(err)
	}
	if w.importer != a || a.review != review || a.picking() {
		t.Fatal("cancel lost the draft")
	}
}

func TestImportDungeonReplacement(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer w.tiles.Dispose()
	defer w.closeImport()
	w.selectTab(shell.TilesTab)
	w.selectArtwork(importFixture(t, w))
	before := len(w.Logs.Lines)
	path := "../../../../docs/games/grimoires/art/environments/dungeon/concept.webp"
	w.selectArtwork(path)
	a := w.importer
	if a.path != path || !a.canApply() || a.sampledSource == nil {
		t.Fatal(a.path, a.message, w.Logs.Latest.Text)
	}
	if len(w.Logs.Lines) != before+1 || !strings.Contains(w.Logs.Latest.Text, "Opened concept.webp") || strings.Contains(w.Logs.Latest.Text, "reduced") {
		t.Fatal(w.Logs.Latest.Text)
	}
	if a.number("columns") != 32 || a.number("rows") != 24 || a.review.Plan.Stored <= 512 {
		t.Fatal("unexpected reduction")
	}
	l := a.layout(w.Size)
	importClick(t, w, l.controls["native"].Min.Add(image.Pt(5, 5)))
	if !a.native || a.number("columns") != 91 || a.number("rows") != 68 || a.enabled("ratio") || !a.canApply() {
		t.Fatal("original size", a.message)
	}
	w.previewImport()
	if len(w.Logs.Lines) != before+1 {
		t.Fatal("repeat preview logged")
	}
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Logs.Lines[len(w.Logs.Lines)-1].Text, "Imported concept") || w.Logs.Latest.Kind != ui.StatusSuccess {
		t.Fatal(w.Logs.Latest)
	}
}

func TestImportBasePreservesMissingAssets(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	rows := tilemap.NewLayers().Visual
	for _, row := range rows {
		for x := range row {
			row[x].TileID = 1
		}
	}
	cfg.Tilemap = &rows
	if err = w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err = w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.TilesTab)
	w.selectArtwork(importFixture(t, w))
	w.importer.setSize(image.Pt(2, 2))
	w.importer.layer = "base"
	w.previewImport()
	if !w.importer.canApply() {
		t.Fatal(w.importer.message)
	}
	planned := w.importer.review.Plan.Manifest
	if err = w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if err = w.save(); err != nil {
		t.Fatal(err)
	}
	saved, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if saved.Sound != nil || saved.ActorLibrary != nil || saved.Environment != nil || saved.Scenery != nil {
		t.Fatal("unrelated assets added")
	}
	if !reflect.DeepEqual(saved.Tiles, planned.Tiles) || !reflect.DeepEqual(saved.Tilemap, planned.Tilemap) {
		t.Fatal("sheet or map differs from preview")
	}
}

func TestImportSpriteConversion(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	l := a.layout(w.Size)
	click := func(id string) { t.Helper(); importClick(t, w, l.controls[id].Min.Add(image.Pt(5, 5))) }
	click("native")
	click("ink4")
	original := a.review.Result
	click("sprite")
	if a.review == nil || !a.sprite || a.enabled("palette0") || a.ink != 4 {
		t.Fatal("sprite conversion", a.message)
	}
	recipe := a.review.Result.Recipe
	if !recipe.Sprite || recipe.Slot != 1 || recipe.Background == nil || *recipe.Background != 0 {
		t.Fatal("wrong sprite palette")
	}
	for y := range 16 {
		for x := range 16 {
			if a.pixelIndex(image.Pt(x, y)) == 0 {
				t.Fatalf("opaque pixel lost at %d,%d", x, y)
			}
		}
	}
	click("sprite")
	if !reflect.DeepEqual(original, a.review.Result) || a.ink != 4 || w.hasUnsavedChanges() {
		t.Fatal("background conversion changed")
	}
	click("sprite")
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	sheet, ok := w.tiles.CaptureHistory().Project.SheetFor(w.tiles.ActiveSheet())
	if !ok || sheet.Cells[0].Palette != 1 {
		t.Fatal("sprite palette lost on apply")
	}
}

func TestImportEraseGestureAndShortcuts(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	key := func(k string, primary bool) {
		t.Helper()
		if err := w.dispatch(interaction.Input{Primary: primary, Keys: []string{k}}); err != nil {
			t.Fatal(err)
		}
	}
	key("A", true)
	if len(a.selection) != 0 {
		t.Fatal("field select-all leaked into sheet")
	}
	l := a.layout(w.Size)
	importClick(t, w, l.controls["native"].Min)
	importClick(t, w, l.controls["sprite"].Min)
	key("Delete", false)
	if len(a.edits) != 0 || a.enabled("clear") {
		t.Fatal("delete without selection")
	}
	key("E", false)
	b, z := a.gridBounds(l.grid)
	point := func(x int) image.Point { return b.Min.Add(image.Pt(x, 1).Mul(z)) }
	start := func() {
		w.updateImport(interaction.Input{Cursor: point(2), Left: interaction.Button{Clicked: true, Down: true}})
	}
	start()
	key("Escape", false)
	if len(a.edits) != 0 || a.erasing != nil || w.importer != a {
		t.Fatal("cancel stroke")
	}
	start()
	w.updateImport(interaction.Input{Cursor: point(9)})
	if len(a.edits) != 8 || a.draftHistory.Len(false) != 1 || a.ink != 1 {
		t.Fatal("drag did not form one erasure", len(a.edits))
	}
	for x := range 16 {
		if (a.pixelIndex(image.Pt(x, 1)) == 0) != (x >= 2 && x <= 9) {
			t.Fatal("stroke", x)
		}
	}
	key("Z", true)
	if len(a.edits) != 0 {
		t.Fatal("undo eraser")
	}
	key("Y", true)
	if len(a.edits) != 8 {
		t.Fatal("redo eraser")
	}
	key("A", true)
	key("Delete", false)
	if len(a.edits) != 256 || w.hasUnsavedChanges() {
		t.Fatal("clear draft only")
	}
	key("Z", true)
	if len(a.edits) != 8 {
		t.Fatal("undo full erase")
	}
	importClick(t, w, l.controls["original"].Min)
	key("Delete", false)
	if len(a.edits) != 8 {
		t.Fatal("edited original")
	}
}

func TestImportSelectionHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	l := a.layout(w.Size)
	click := func(id string) { t.Helper(); importClick(t, w, l.controls[id].Min.Add(image.Pt(4, 4))) }
	click("native")
	b, z := a.gridBounds(l.grid)
	drag := func(path ...image.Point) {
		for i, p := range path {
			w.updateImport(interaction.Input{Cursor: b.Min.Add(p.Mul(z)), Left: interaction.Button{Clicked: i == 0, Down: true}})
		}
		w.updateImport(interaction.Input{})
	}
	key := func(key string) { w.updateImport(interaction.Input{Primary: true, Keys: []string{key}}) }
	a.ink = 11
	click("selectTiles")
	before := a.review
	drag(image.Pt(0, 0), image.Pt(9, 0), image.Pt(9, 9), image.Pt(9, 0))
	if len(a.selection) != 2 || a.review != before || a.draftHistory.Len(false) != 0 {
		t.Fatal("selection changed draft")
	}
	w.updateImport(interaction.Input{Keys: []string{"Delete"}})
	if len(a.edits) != 128 || a.draftHistory.Len(false) != 1 || w.hasUnsavedChanges() {
		t.Fatal("batch fill must be one draft edit", len(a.edits), a.message)
	}
	for y := range 16 {
		for x := range 16 {
			p := image.Pt(x, y)
			if y < 8 && a.pixelIndex(p) != 0 || y >= 8 && a.review.Grid.RGBAAt(x, y) != before.Grid.RGBAAt(x, y) {
				t.Fatal("incorrect local fill", p)
			}
		}
	}
	key("Z")
	if len(a.edits) != 0 || !bytes.Equal(a.review.Grid.Pix, before.Grid.Pix) {
		t.Fatal("undo batch")
	}
	key("Y")
	if len(a.edits) != 128 {
		t.Fatal("redo batch")
	}
	click("undo")
	click("selectPixels")
	drag(image.Pt(10, 3), image.Pt(6, 1))
	if len(a.selection) != 15 {
		t.Fatal("reverse drag should select an inclusive 5 × 3 rectangle")
	}
	w.updateImport(interaction.Input{Keys: []string{"Escape"}})
	if len(a.selection) != 0 || w.importer != a || !a.enabled("redo") {
		t.Fatal("cancel selection")
	}
	drag(image.Pt(10, 3), image.Pt(6, 1))
	for y := 1; y <= 3; y++ {
		for x := 6; x <= 10; x++ {
			if !a.selection[image.Pt(x, y)] {
				t.Fatal("missing rectangle interior", x, y)
			}
		}
	}
	click("fillSelection")
	for _, edit := range a.edits {
		if edit.Index != 11 {
			t.Fatal("fill must use the selected ink", edit)
		}
	}
	if a.ink != 11 || !a.enabled("clear") || !a.enabled("fillSelection") {
		t.Fatal("fill changed colors or lost the selection")
	}
	if len(a.edits) != 15 || a.enabled("redo") || w.canRestore(false) {
		t.Fatal("branch leaked to project history")
	}
	click("reset")
	click("undo")
	if len(a.edits) != 15 {
		t.Fatal("undo reset")
	}
	drag(image.Pt(6, 1), image.Pt(10, 3))
	w.updateImport(interaction.Input{Keys: []string{"Delete"}})
	if len(a.edits) != 15 || !a.enabled("clear") || !a.enabled("fillSelection") {
		t.Fatal("erase must replace corrections and keep the selection")
	}
	for _, edit := range a.edits {
		if edit.Index != 0 {
			t.Fatal("erase must use zero", edit)
		}
	}
	click("undo")
	if a.pixelIndex(image.Pt(7, 2)) != 11 {
		t.Fatal("undo erase should restore ink")
	}
	click("apply")
	if w.importer != nil || !w.hasUnsavedChanges() {
		t.Fatal("apply", a.message)
	}
	w.restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("import should undo in one project edit")
	}
	w.restore(true)
	if !w.hasUnsavedChanges() {
		t.Fatal("project redo")
	}
}

func TestCleanWorkspaceSaveIgnored(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	before := w.Logs.Latest
	w.click(shell.ActionRects(w.Size.X)[0].Min)
	if w.Logs.Latest != before {
		t.Fatal("clean Save produced a new log entry")
	}
}

func TestImportRedoRevealsSheetOnlyForImport(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	original := w.tiles.ActiveSheet()
	w.tiles.RestoreSheetQuery("before import")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	importClick(t, w, a.layout(w.Size).controls["native"].Min)
	id := a.review.Plan.SetID
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	state := w.tiles.CaptureHistory()
	if sheet, ok := state.Project.SheetFor(id); !ok || sheet.Columns != 2 || sheet.Rows != 2 || w.tiles.ActiveSheet() != id {
		t.Fatal("Apply should open the 2 × 2 sheet")
	}
	w.restore(false)
	if w.tiles.SheetQuery() != "before import" || w.tiles.ActiveSheet() != original || w.hasUnsavedChanges() {
		t.Fatal("Undo retained the imported sheet")
	}
	w.restore(true)
	if w.tiles.SheetQuery() != "" || w.tiles.ActiveSheet() != id || !w.hasUnsavedChanges() || !reflect.DeepEqual(state, w.tiles.CaptureHistory()) {
		t.Fatal("Redo did not restore the sheet and its contents")
	}
	w.restore(false)
	w.History.Begin(history.Tiles)
	pattern := w.tiles.CaptureHistory()
	pattern.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(pattern)
	w.History.Finish(history.Tiles)
	w.restore(false)
	w.restore(true)
	if w.tiles.ActiveSheet() != original || !reflect.DeepEqual(pattern, w.tiles.CaptureHistory()) {
		t.Fatal("ordinary pattern Redo changed the view or contents")
	}
}

func TestImportSelectionScope(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	l := a.layout(w.Size)
	importClick(t, w, l.controls["native"].Min.Add(image.Pt(4, 4)))
	b, z := a.gridBounds(l.grid)
	press := func(x int, ctrl bool) {
		w.updateImport(interaction.Input{Cursor: b.Min.Add(image.Pt(x, 2).Mul(z)), Primary: ctrl, Left: interaction.Button{Clicked: true, Down: true}})
	}
	before := w.tiles.CaptureHistory()
	w.updateImport(interaction.Input{Keys: []string{"M"}, Shift: true})
	if a.tool != "selectTiles" {
		t.Fatal("tile shortcut", a.tool)
	}
	press(1, false)
	w.updateImport(interaction.Input{})
	press(10, false)
	w.updateImport(interaction.Input{})
	if len(a.selection) != 1 || !a.selection[image.Pt(1, 0)] {
		t.Fatal("replacement", a.selection)
	}
	press(1, true)
	w.updateImport(interaction.Input{})
	if len(a.selection) != 2 {
		t.Fatal("toggle", a.selection)
	}
	press(1, false)
	w.updateImport(interaction.Input{Keys: []string{"Escape"}})
	if len(a.selection) != 2 {
		t.Fatal("cancel lost selection")
	}
	w.updateImport(interaction.Input{Keys: []string{"M"}})
	if a.tool != "selectPixels" || len(a.selection) != 0 {
		t.Fatal("pixel shortcut")
	}
	press(2, false)
	w.updateImport(interaction.Input{})
	if !a.selection[image.Pt(2, 2)] || len(a.selection) != 1 || len(a.edits) > 0 || w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
		t.Fatal("selection escaped the draft")
	}
}

func TestImportSelectionShapes(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	l := a.layout(w.Size)
	click := func(id string) { importClick(t, w, l.controls[id].Min.Add(image.Pt(4, 4))) }
	click("native")
	b, z := a.gridBounds(l.grid)
	drag := func(p, q image.Point) {
		w.updateImport(interaction.Input{Cursor: b.Min.Add(p.Mul(z)), Left: interaction.Button{Clicked: true, Down: true}})
		w.updateImport(interaction.Input{Cursor: b.Min.Add(q.Mul(z))})
	}
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	key("L")
	drag(image.Pt(2, 2), image.Pt(8, 8))
	if len(a.selection) != 7 || len(a.edits) != 0 {
		t.Fatal("line", a.tool, a.selection)
	}
	a.ink = 11
	key("Enter")
	if len(a.edits) != 7 || len(a.selection) != 7 {
		t.Fatal("enter", a.focus, len(a.edits))
	}
	click("undo")
	if len(a.edits) != 0 || len(a.selection) != 7 {
		t.Fatal("undo")
	}
	click("selectPixels")
	drag(image.Pt(1, 1), image.Pt(5, 5))
	w.updateImport(interaction.Input{Shift: true, Cursor: l.controls["fillSelection"].Min.Add(image.Pt(4, 4)), Left: interaction.Button{Clicked: true}})
	if len(a.edits) != 16 || len(a.selection) != 25 {
		t.Fatal("outline", len(a.edits), len(a.selection))
	}
	click("selectTiles")
	drag(image.Pt(1, 1), image.Pt(1, 1))
	if a.selectionStep() != 8 || len(a.selection) != 1 {
		t.Fatal("expected one selected tile")
	}
	key("W")
	if a.selectionStep() != 1 || len(a.selection) != 0 || a.enabled("fillSelection") {
		t.Fatal("wand kept a tile selection")
	}
	drag(image.Pt(1, 1), image.Pt(2, 2))
	if !a.selection[image.Pt(5, 5)] || a.selection[image.Pt(2, 2)] {
		t.Fatal("wand did not isolate outline", a.selection)
	}
	key("G")
	if len(a.selection) != 16 {
		t.Fatal("reuse wand selection", len(a.selection))
	}
	key("L")
	if a.selectionStep() != 8 || len(a.selection) != 0 {
		t.Fatal("wand changed the import line unit")
	}
}

func TestImportFillRequiresSelection(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectArtwork(importFixture(t, w))
	a := w.importer
	l := a.layout(w.Size)
	click := func(id string) { importClick(t, w, l.controls[id].Min.Add(image.Pt(4, 4))) }
	click("native")
	click("wand")
	click("fillSelection")
	w.updateImport(interaction.Input{Keys: []string{"G"}})
	if a.enabled("fillSelection") || a.tool != "wand" || len(a.edits) != 0 {
		t.Fatal("empty fill changed tool or draft")
	}
	b, z := a.gridBounds(l.grid)
	importClick(t, w, b.Min.Add(image.Pt(2*z, 2*z)))
	if !a.enabled("fillSelection") || len(a.edits) != 0 || !a.selection[image.Pt(15, 15)] || a.selection[image.Point{}] {
		t.Fatal("wand must select without painting")
	}
	click("fillSelection")
	if len(a.edits) != len(a.selection) || a.draftHistory.Len(false) != 1 {
		t.Fatal("selection fill")
	}
	click("undo")
	if len(a.edits) != 0 || len(a.selection) == 0 {
		t.Fatal("undo")
	}
	click("redo")
	if len(a.edits) != len(a.selection) || w.hasUnsavedChanges() {
		t.Fatal("redo or project isolation")
	}
}

func TestImportTransparentAndPaddedPixels(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	path := filepath.Join(w.project.Root, "mask.png")
	src := image.NewNRGBA(image.Rect(0, 0, 9, 1))
	src.Pix[3] = 255 // Fully opaque black, potentially identical to ink 0.
	src.Pix[8*4+3] = 128
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	w.selectArtwork(path)
	a := w.importer
	l := a.layout(w.Size)
	importClick(t, w, l.controls["native"].Min)
	a.ink = 12
	transparent, padding := image.Pt(1, 0), image.Pt(9, 0)
	if a.pixelIndex(transparent) != 0 || a.pixelIndex(padding) != 0 {
		t.Fatal("background did not map transparent and padded pixels to zero")
	}
	if got := a.pixelStatus(transparent, 0); !strings.HasSuffix(got, "Index 0 · Ink C") {
		t.Fatal("status must match the hexadecimal swatch labels", got)
	}
	importClick(t, w, l.controls["sprite"].Min)
	if a.pixelIndex(transparent) != 0 || a.pixelIndex(padding) != 0 || a.pixelIndex(image.Point{}) == 0 || a.pixelIndex(image.Pt(8, 0)) == 0 {
		t.Fatal("sprite mapping lost coverage")
	}
	region := a.review.Grid.Bounds()
	plain := a.originPreview(region, 4)
	if plain.RGBAAt(4, 0) == plain.RGBAAt(6, 0) || plain.RGBAAt(4, 0) != plain.RGBAAt(36, 0) {
		t.Fatal("missing transparency")
	}
	importClick(t, w, l.controls["origins"].Min)
	marked := a.originPreview(region, 4)
	if marked.RGBAAt(4, 0) != plain.RGBAAt(4, 0) || marked.RGBAAt(36, 0) == plain.RGBAAt(36, 0) {
		t.Fatal("missing padding overlay")
	}
	w.usePixelTool(transparent)
	if got := a.pixelStatus(transparent, a.pixelIndex(transparent)); !strings.HasSuffix(got, "Edited C · Ink C") {
		t.Fatal("painted index must match the selected ink", got)
	}
	id := a.review.Plan.SetID
	if err := w.applyImport(); err != nil {
		t.Fatal(err)
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	graphics, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	pixels, err := graphics.SheetPixels(id)
	if err != nil || len(pixels) != 2 || pixels[0][0] == 0 || pixels[0][1] != 12 || pixels[1][1] != 0 {
		t.Fatal("save and reopen", pixels, err)
	}
}

func TestImportCancelTileToggleDrag(t *testing.T) {
	for _, tc := range []struct {
		name string
		held bool
	}{{"Ctrl held", true}, {"Ctrl released", false}} {
		t.Run(tc.name, func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.selectArtwork(importFixture(t, w))
			a := w.importer
			l := a.layout(w.Size)
			importClick(t, w, l.controls["native"].Min.Add(image.Pt(4, 4)))
			b, z := a.gridBounds(l.grid)
			w.updateImport(interaction.Input{Shift: true, Keys: []string{"M"}})
			if a.tool != "selectTiles" {
				t.Fatal(a.tool)
			}
			before := w.tiles.CaptureHistory()
			origin := b.Min.Add(image.Pt(z, z))
			importClick(t, w, origin)
			press := interaction.Input{Primary: true, Cursor: origin, Left: interaction.Button{Down: true, Clicked: true}}
			end := b.Min.Add(image.Pt(10*z, z))
			drag := interaction.Input{Primary: true, Cursor: end, Left: interaction.Button{Down: true}}
			release := interaction.Input{Cursor: end, Primary: tc.held}
			w.updateImport(press)
			w.updateImport(drag)
			if len(a.previewCells) != 1 || !a.previewCells[image.Pt(1, 0)] {
				t.Fatal("expected toggle preview", a.previewCells)
			}
			w.updateImport(interaction.Input{Primary: tc.held, Cursor: end, Keys: []string{"Escape"}, Left: interaction.Button{Down: true}})
			if !a.selectionPreview.Empty() || a.previewCells != nil || a.selectionToggle {
				t.Fatal("pending toggle survived Escape")
			}
			w.updateImport(release)
			if len(a.selection) != 1 || !a.selection[image.Point{}] {
				t.Fatal("release changed the original selection", a.selection)
			}
			w.updateImport(press)
			w.updateImport(drag)
			w.updateImport(release)
			if len(a.selection) != 1 || !a.selection[image.Pt(1, 0)] {
				t.Fatal("retry should toggle once", a.selection)
			}
			if len(a.edits) != 0 || a.draftHistory.Len(false) != 0 || a.draftHistory.Len(true) != 0 || w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("selection changed draft history or project")
			}
		})
	}
}

func TestImportCancelShiftRange(t *testing.T) {
	for _, tc := range []struct {
		name string
		held bool
	}{{"Shift held", true}, {"Shift released", false}} {
		t.Run(tc.name, func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.selectArtwork(importFixture(t, w))
			a := w.importer
			l := a.layout(w.Size)
			importClick(t, w, l.controls["native"].Min.Add(image.Pt(4, 4)))
			b, z := a.gridBounds(l.grid)
			point := func(x int) image.Point { return b.Min.Add(image.Pt(x*z, z)) }
			w.updateImport(interaction.Input{Keys: []string{"M"}})
			importClick(t, w, point(2))
			press := interaction.Input{Cursor: point(4), Shift: true, Left: interaction.Button{Clicked: true, Down: true}}
			drag := interaction.Input{Cursor: point(10), Shift: true, Left: interaction.Button{Down: true}}
			release := interaction.Input{Cursor: point(10)}
			w.updateImport(press)
			w.updateImport(drag)
			if len(a.previewCells) != 2 || a.selectionStep() != 8 {
				t.Fatal("expected two-tile preview", a.previewCells)
			}
			w.updateImport(interaction.Input{Cursor: point(10), Shift: tc.held, Keys: []string{"Escape"}, Left: drag.Left})
			w.updateImport(release)
			if a.tool != "selectPixels" || a.tileSelection || a.selectionStep() != 1 || !a.selectionPreview.Empty() || len(a.selection) != 1 || !a.selection[image.Pt(2, 1)] {
				t.Fatalf("lost pixel selection after Escape: %s %v", a.tool, a.selection)
			}
			importClick(t, w, point(5))
			if len(a.selection) != 1 || !a.selection[image.Pt(5, 1)] || a.draftHistory.Len(false) != 0 || w.hasUnsavedChanges() {
				t.Fatal("next click must select only one pixel")
			}
			w.updateImport(interaction.Input{Keys: []string{"Delete"}})
			for _, key := range []string{"Z", "Y"} {
				w.updateImport(interaction.Input{Primary: true, Keys: []string{key}})
				if len(a.selection) != 1 || !a.selection[image.Pt(5, 1)] || (len(a.edits) == 0) != (key == "Z") {
					t.Fatalf("Ctrl+%s lost the selected pixel or draft edit", key)
				}
			}
			w.updateImport(press)
			w.updateImport(drag)
			w.updateImport(release)
			if a.tool != "selectTiles" || !a.tileSelection || len(a.selection) != 2 || !a.selection[image.Pt(1, 0)] {
				t.Fatal("normal release must commit the tile range", a.selection)
			}
		})
	}
}

func TestImportRailDoubleClickWaitsForFile(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gotiles")
			w.Layout(size.X, size.Y)
			defer w.closeImport()
			data, err := os.ReadFile(importFixture(t, w))
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"} {
				if err := os.WriteFile(filepath.Join(w.project.Root, name+".png"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := w.tiles.CaptureHistory()
			rail := image.Pt(54, 350)
			browser := layoutBrowser(size)
			open := func() {
				t.Helper()
				importClick(t, w, rail)
				a := w.importer
				if a == nil || a.folder != w.project.Root || len(a.files) < 8 || a.files[7].IsDir() || !rail.In(browser.row(7)) {
					t.Fatal("expected a file under the Import button")
				}
			}
			open()
			picker := w.importer
			importClick(t, w, rail)
			if w.importer != picker || !picker.picking() || picker.path != "" || picker.review != nil {
				t.Fatal("second press opened artwork without a file choice")
			}
			if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil {
				t.Fatal(err)
			}
			if w.importer != nil {
				t.Fatal("Escape did not close the picker")
			}
			open()
			// A different row must accept an immediate click.
			path := filepath.Join(w.project.Root, w.importer.files[0].Name())
			importClick(t, w, browser.row(0).Min.Add(image.Pt(8, 8)))
			if w.importer == nil || w.importer.path != path || w.importer.review == nil {
				t.Fatal("deliberate file selection was lost")
			}
			if w.hasUnsavedChanges() || w.History.CanRestore(history.Tiles, false) || !reflect.DeepEqual(before, w.tiles.CaptureHistory()) {
				t.Fatal("opening the review changed the project or its history")
			}
		})
	}
}
