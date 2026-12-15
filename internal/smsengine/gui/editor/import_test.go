package editor

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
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

func TestImportReviewAndPlacement(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Map.SelectRoom(2)
	path := importFixture(t, w)
	before := w.History.Checkpoint(history.Tiles)
	w.startImport()
	a := w.importer
	a.fields["path"].value = path
	l := importLayoutFor(w.Size)
	click := func(id string) { importClick(t, w, l.controls[id].Min.Add(image.Pt(8, 8))) }
	click("palette1")
	click("base")
	importClick(t, w, l.scene.Min.Add(image.Pt(5*8, 10*8)))
	if a.review == nil {
		t.Fatal(a.message)
	}
	if a.review.plan.Placement.Room != "dungeon" || len(a.review.plan.Changes) != 4 || a.review.scene.Bounds().Size() != image.Pt(256, 192) {
		t.Fatal("unexpected placement", a.review.plan.Placement, len(a.review.plan.Changes), a.review.scene.Bounds())
	}
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	if a.review == nil || len(a.edits) != 1 || a.review.result.Patterns[0][0] != 2 {
		t.Fatal("pixel correction", a.message)
	}
	if w.hasUnsavedChanges() || !reflect.DeepEqual(before, w.History.Checkpoint(history.Tiles)) {
		t.Fatal("preview mutated project")
	}
	expected := tileset.Converted(a.review.result)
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

func TestImportCancelFailureAndSourceChange(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	path := importFixture(t, w)
	before := w.History.Checkpoint(history.Tiles)
	w.startImport()
	a := w.importer
	a.fields["path"].value = path
	a.layer = "base"
	w.previewImport()
	if a.canApply() || a.review == nil || a.message == "" {
		t.Fatal("accepted placement without map")
	}
	a.layer = ""
	w.previewImport()
	if a.review == nil {
		t.Fatal(a.message)
	}
	if err := os.WriteFile(path, []byte("bad"), 0644); err != nil {
		t.Fatal(err)
	}
	l := importLayoutFor(w.Size)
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
	w := openGraphicsFixture(t, "grimoires")
	path := importFixture(t, w)
	initial := projectState{w}.RoomSnapshots()
	for _, layer := range []string{"", "scenery"} {
		w.startImport()
		a := w.importer
		a.fields["path"].value = path
		a.layer = layer
		w.previewImport()
		if a.review == nil {
			t.Fatal(a.message)
		}
		if layer != "" && a.review.plan.Added != 0 {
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
	w := openGraphicsFixture(t, "grimoires")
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
	a.fields["path"].value = "images"
	a.fields["x"].value = "5"
	a.fields["y"].value = "10"
	a.layer = "base"
	a.slot = 1
	l := importLayoutFor(w.Size)
	importClick(t, w, l.controls["browse"].Min)
	if len(a.files) != 1 {
		t.Fatal(a.files)
	}
	importClick(t, w, l.files.Min.Add(image.Pt(4, 4)))
	if !a.canApply() || a.review.plan.Added != 4 || a.review.plan.Budget.Slots != 322 || a.review.plan.Name != "Fragment" {
		t.Fatal("expected pillar preview", a.message)
	}
	importClick(t, w, l.controls["browse"].Min)
	importClick(t, w, l.controls["back"].Min)
	if !a.canApply() {
		t.Fatal("lost review while browsing")
	}
	importClick(t, w, l.controls["cancel"].Min)
	if w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("review was committed")
	}
}

func TestImportDimensionSelection(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.startImport()
	defer w.closeImport()
	a := w.importer
	a.fields["path"].value = importFixture(t, w)
	w.previewImport()
	review := a.review
	if review == nil {
		t.Fatal(a.message)
	}
	l := importLayoutFor(w.Size)
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, l.swatches[2].Min)
	importClick(t, w, grid.Min)
	review = a.review
	columns := l.controls["columns"]
	importClick(t, w, columns.Max.Sub(image.Pt(5, 5)))
	w.updateImport(interaction.Input{Primary: true, Keys: []string{"A"}})
	if lo, hi := a.fields["columns"].Selection(); lo != 0 || hi != 1 || a.fields["columns"].value != "2" || a.review != review || len(a.edits) != 1 {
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
	w.startImport()
	defer w.closeImport()
	a := w.importer
	a.fields["path"].value = importFixture(t, w)
	w.previewImport()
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
		f := a.fields[want]
		if start, end := f.Selection(); start != 0 || end != len([]rune(f.value)) {
			t.Fatalf("%s selection %d..%d", want, start, end)
		}
	}
	for _, id := range []string{"name", "columns", "rows", "path"} {
		tab(false, id)
	}
	tab(true, "rows")
	tab(true, "columns")
	if a.review != review {
		t.Fatal("navigation invalidated preview")
	}
	l := importLayoutFor(w.Size)
	importClick(t, w, l.controls["base"].Min)
	tab(true, "y")
	tab(true, "x")
	tab(true, "rows")
	tab(false, "x")
	tab(false, "y")
	tab(false, "path")
	importClick(t, w, l.controls["none"].Min)
	tab(false, "path")
	tab(true, "rows")
	w.updateImport(interaction.Input{Text: []rune("7")})
	if got := a.fields["rows"].value; got != "7" {
		t.Fatal("expected replacement after tab", got)
	}
}

func TestImportFilenameAsEditableName(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.startImport()
	defer w.closeImport()
	a := w.importer
	path := importFixture(t, w)
	other := filepath.Join(w.project.Root, "Floor detail.v2.PNG")
	if err := os.Rename(path, other); err != nil {
		t.Fatal(err)
	}
	w.updateImport(interaction.Input{Text: []rune(filepath.Base(other))})
	name := a.fields["name"]
	if name.value != "Floor detail.v2" {
		t.Fatal("typed path", name.value)
	}
	w.selectArtwork(importFixture(t, w))
	if name.value != "Study" || a.review == nil || a.review.plan.Name != name.value {
		t.Fatal("selected file", name.value, a.message)
	}
	name.SelectAll(name.value)
	w.updateImport(interaction.Input{Text: []rune("Custom")})
	w.selectArtwork(other)
	if name.value != "Custom" || a.review == nil || a.review.plan.Name != name.value {
		t.Fatal("custom name", name.value, a.message)
	}
	name.value = ""
	w.previewImport()
	if name.value != "Floor detail.v2" || a.review == nil || a.review.plan.Name != name.value {
		t.Fatal("restored name", name.value, a.message)
	}
}
