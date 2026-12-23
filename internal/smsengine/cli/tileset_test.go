package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func saveFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func example(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smsengine.json")
	saveFile(t, path, readFile(t, filepath.Join("../../../romkit/examples", name, "smsengine.json")))
	return path
}

func project(t *testing.T, path string) rombuild.Manifest {
	t.Helper()
	m, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func savedSheet(t *testing.T, m rombuild.Manifest, id tile.SetID) *tile.Sheet {
	t.Helper()
	for i := range m.Tiles.Catalog.Sheets {
		sheet := &m.Tiles.Catalog.Sheets[i]
		if sheet.Set == id {
			return sheet
		}
	}
	t.Fatalf("missing sheet for set %d", id)
	return nil
}

func runSheet(t *testing.T, path, wantError string, args ...string) sheetReport {
	t.Helper()
	var out, stderr bytes.Buffer
	before := readFile(t, path)
	code := Run("smsengine-cli", append(args, path), &out, &stderr)
	if wantError != "" {
		if code == 0 || !strings.Contains(stderr.String(), wantError) || !bytes.Equal(before, readFile(t, path)) {
			t.Fatalf("wanted %q and unchanged project, got %d %s", wantError, code, &stderr)
		}
		return sheetReport{}
	}
	var report sheetReport
	if code != 0 || json.Unmarshal(out.Bytes(), &report) != nil || len(report.Token) != 64 {
		t.Fatalf("%v: %d %s %s", args, code, &stderr, &out)
	}
	if !report.Applied && !bytes.Equal(before, readFile(t, path)) {
		t.Fatal("preview wrote manifest")
	}
	return report
}

func reviewed(t *testing.T, path string, args ...string) sheetReport {
	t.Helper()
	out := filepath.Join(t.TempDir(), "review")
	preview := runSheet(t, path, "", append(args, "--out", out)...)
	applied := runSheet(t, path, "", append(args, "--apply", preview.Token)...)
	if !applied.Applied || applied.Token != preview.Token {
		t.Fatal(applied)
	}
	return preview
}

func testSheet(t *testing.T) string {
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for i := range 128 {
		img.SetRGBA(i%16, i/16, color.RGBA{A: 255})
	}
	img.Set(0, 0, color.White)
	img.Set(15, 0, color.White)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "mirrors.png")
	saveFile(t, path, b.Bytes())
	return path
}

func TestTileSetRoundTrip(t *testing.T) {
	t.Setenv("DISPLAY", "")
	path := example(t, "gotiles")
	src := testSheet(t)
	first := reviewed(t, path, "tilesets", "convert", "--source", src, "--name", "Mirrors", "--columns", "2", "--rows", "1")
	if first.Added != 1 || first.Reused != 1 || first.Usage.SavedBytes != 32 || *first.ColorRMSE != 0 || len(first.Changes) != 0 {
		t.Fatal(first)
	}
	before := readFile(t, path)
	repeat := reviewed(t, path, "tilesets", "convert", "--source", src, "--recipe", filepath.Join(first.Output, "recipe.json"))
	if repeat.Added != 0 || !bytes.Equal(before, readFile(t, path)) {
		t.Fatal("duplicate import")
	}
	lib := t.TempDir()
	published := reviewed(t, path, "library", "tilesets", "publish", "--set", "Mirrors", "--library", lib)
	if !bytes.Equal(before, readFile(t, path)) {
		t.Fatal("publication changed project")
	}
	second := example(t, "gotiles")
	m := project(t, second)
	m.Tiles.Catalog.NextID = 100
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	saveFile(t, second, data)
	imported := reviewed(t, second, "library", "tilesets", "import", "--set", "Mirrors", "--library", lib, "--layout", filepath.Join(published.Output, "layout.json"))
	if imported.Added != 1 || savedSheet(t, project(t, second), imported.SetID).Cells[1].TileID != 100 {
		t.Fatal(imported)
	}
	inspect := runSheet(t, second, "", "tilesets", "inspect", "--set", "Mirrors", "--out", filepath.Join(t.TempDir(), "check"))
	for _, f := range []string{"preview.png", "layout.json"} {
		if !bytes.Equal(readFile(t, filepath.Join(first.Output, f)), readFile(t, filepath.Join(inspect.Output, f))) {
			t.Fatal(f)
		}
	}
}

func TestPlacementAndStaleReview(t *testing.T) {
	path := example(t, "grimoires")
	// Leave room for the four-pattern study in this disposable project.
	m := project(t, path)
	m.Rooms[3].Scenery = nil
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	saveFile(t, path, data)
	art := "../../../docs/games/grimoires/art/objects/pillar-fragment/"
	// Import the original reduction as a separate study alongside the shipped set.
	recipe := filepath.Join(t.TempDir(), "study.json")
	saveFile(t, recipe, bytes.Replace(readFile(t, art+"import.json"), []byte("Broken pillar"), []byte("Pillar study"), 1))
	args := []string{"tilesets", "convert", "--source", art + "concept.webp", "--recipe", recipe}
	review := runSheet(t, path, "", append(args, "--out", filepath.Join(t.TempDir(), "cancel"))...)
	before := readFile(t, path)
	saveFile(t, path, append(before, '\n'))
	runSheet(t, path, "token mismatch", append(args, "--apply", review.Token)...)
	saveFile(t, path, before)
	placement := []string{"--room", "dungeon", "--layer", "base", "--x", "5", "--y", "10"}
	runSheet(t, path, "token mismatch", append(append(args, placement...), "--apply", review.Token)...)
	applied := runSheet(t, path, "", append(args, "--apply", review.Token)...)
	saved := project(t, path)
	if applied.Added != 4 || !reflect.DeepEqual(m.Rooms, saved.Rooms) || !reflect.DeepEqual(m.Tilemap, saved.Tilemap) {
		t.Fatal("set-only import changed map")
	}
	set := []string{"tilesets", "place", "--set", "Pillar study"}
	runSheet(t, path, "outside", append(set, "--room", "dungeon", "--layer", "base", "--x", "31", "--y", "0")...)
	r := reviewed(t, path, append(set, placement...)...)
	baseline, err := m.BackgroundUsage()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Changes) != 4 || r.Budget.Slots != baseline.Slots+4 || r.Added != 0 {
		t.Fatal(r)
	}
	placed := project(t, path)
	// A project with movable patterns stores new art until placement.
	// Only the four reviewed identities should move into the map's slots.
	sheet := savedSheet(t, saved, applied.SetID)
	if len(sheet.Stored) != 4 || r.Stored != 0 {
		t.Fatal("expected the four deferred pillar cells to be allocated")
	}
	for _, item := range sheet.Stored {
		saved.Tiles.Tiles = append(saved.Tiles.Tiles, item.Pixels)
		saved.Tiles.Catalog.Slots = append(saved.Tiles.Catalog.Slots, tile.TileSlot{ID: item.ID, Set: sheet.Set, SheetOnly: true})
	}
	sheet.Stored = nil
	for _, change := range r.Changes {
		saved.Rooms[1].Tilemap[change.Y][change.X] = change.After
	}
	if !reflect.DeepEqual(saved, placed) {
		t.Fatal("unrelated data changed")
	}
	r = reviewed(t, path, "tilesets", "place", "--set", "Pillar study", "--room", "dungeon", "--layer", "scenery", "--x", "5", "--y", "10")
	if len(r.Changes) != 4 || !reflect.DeepEqual(placed.Rooms[1].Tilemap, project(t, path).Rooms[1].Tilemap) {
		t.Fatal("scenery changed base")
	}
}

func TestTileSetLimitsAndConflicts(t *testing.T) {
	src := testSheet(t)
	args := []string{"tilesets", "convert", "--source", src, "--name", "Mirrors", "--columns", "2", "--rows", "1"}
	for _, count := range []int{447, 448} {
		path := example(t, "gotiles")
		m := project(t, path)
		p, _, err := m.Graphics()
		if err != nil {
			t.Fatal(err)
		}
		if err = p.AddTiles(1, make([]tile.Tile, count-len(p.Tiles))); err != nil {
			t.Fatal(err)
		}
		if err = m.SetGraphics(p); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		saveFile(t, path, data)
		if count == 448 {
			r := reviewed(t, path, args...)
			if r.Stored != 1 || r.Budget.Slots != 448 {
				t.Fatal(r)
			}
			runSheet(t, path, "", "tilesets", "inspect", "--set", "Mirrors")
			continue
		}
		r := reviewed(t, path, args...)
		if r.Budget.Slots != 448 {
			t.Fatal(r)
		}
		runSheet(t, path, "different artwork", append(args, "--optimize=false")...)
		recipe := filepath.Join(r.Output, "recipe.json")
		modified := bytes.Replace(readFile(t, recipe), []byte("\"slot\": 0"), []byte("\"slot\": 1"), 1)
		saveFile(t, recipe, modified)
		runSheet(t, example(t, "grimoires"), "palette conflict", "tilesets", "convert", "--source", src, "--recipe", recipe)
	}
}

func TestFailedSave(t *testing.T) {
	path := example(t, "gotiles")
	data := readFile(t, path)
	failed := errors.New("failed rename")
	err := replaceReviewed(path, data, []byte("new"), func(string, string) error { return failed })
	if !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if replaceReviewed(path, []byte("stale"), nil, os.Rename) == nil {
		t.Fatal("accepted concurrent edit")
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 1 || !bytes.Equal(data, readFile(t, path)) {
		t.Fatal("failed save left changes")
	}
}

func TestChangedInputAndScopedReplay(t *testing.T) {
	path := example(t, "gotiles")
	src := testSheet(t)
	args := []string{"tilesets", "convert", "--source", src, "--name", "Mirrors", "--columns", "2", "--rows", "1"}
	preview := runSheet(t, path, "", append(args, "--out", filepath.Join(t.TempDir(), "first"))...)
	raw := readFile(t, src)
	saveFile(t, src, append(raw, 0))
	runSheet(t, path, "token mismatch", append(args, "--apply", preview.Token)...)
	saveFile(t, src, raw)
	recipe := filepath.Join(preview.Output, "recipe.json")
	data := readFile(t, recipe)
	data = bytes.Replace(data, []byte("{"), []byte(`{"corrections":[{"scope":"shared","x":14,"y":0,"index":2},{"scope":"local","x":2,"y":0,"index":3}],`), 1)
	saveFile(t, recipe, data)
	runSheet(t, path, "token mismatch", "tilesets", "convert", "--source", src, "--recipe", recipe, "--apply", preview.Token)
	r := reviewed(t, path, "tilesets", "convert", "--source", src, "--recipe", recipe)
	if r.Added != 2 {
		t.Fatal(r)
	}
	p := project(t, path).Tiles.Tiles
	if p[1][1] != 2 || p[2][6] != 2 || p[1][2] != 3 || p[2][5] != 0 {
		t.Fatal("incorrect local or shared correction")
	}
}

func TestInspectCorrections(t *testing.T) {
	path := example(t, "gotiles")
	src := testSheet(t)
	args := []string{"tilesets", "convert", "--source", src, "--name", "Mirrors", "--columns", "2", "--rows", "1"}
	before := runSheet(t, path, "", append(args, "--out", filepath.Join(t.TempDir(), "before"))...)
	runSheet(t, path, "", append(args, "--apply", before.Token)...)
	m := project(t, path)
	g, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	set := before.SetID
	pixels, err := g.SheetPixels(set)
	if err != nil {
		t.Fatal(err)
	}
	pixels[1][2] = 3
	g, err = g.EditSheet(set, pixels)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	saveFile(t, path, data)
	inspectArgs := []string{"tilesets", "inspect", "--set", "Mirrors", "--source", src}
	runSheet(t, path, "together", inspectArgs...)
	review := runSheet(t, path, "", append(inspectArgs, "--recipe", filepath.Join(before.Output, "recipe.json"))...)
	replay := runSheet(t, example(t, "gotiles"), "", "tilesets", "convert", "--source", src, "--recipe", filepath.Join(review.Output, "recipe.json"))
	if !bytes.Equal(readFile(t, filepath.Join(review.Output, "preview.png")), readFile(t, filepath.Join(replay.Output, "preview.png"))) {
		t.Fatal("replay pixels")
	}
}

func TestGroupedLibraryRoundTrip(t *testing.T) {
	path := example(t, "gotiles")
	converted := reviewed(t, path, "tilesets", "convert", "--source", testSheet(t), "--name", "Mirrors", "--columns", "2", "--rows", "1")
	doc := project(t, path)
	groups := []tile.SheetGroup{{ID: 9, Name: "Both", Width: 2, Height: 1}, {ID: 3, Name: "Right", X: 1, Width: 1, Height: 1}}
	savedSheet(t, doc, converted.SetID).Groups = groups
	write := func(path string, m rombuild.Manifest) {
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		saveFile(t, path, data)
	}
	write(path, doc)
	before := readFile(t, path)
	lib := t.TempDir()
	published := reviewed(t, path, "library", "tilesets", "publish", "--set", "Mirrors", "--library", lib)
	if !bytes.Equal(before, readFile(t, path)) {
		t.Fatal("publishing changed the source")
	}
	layouts, err := filepath.Glob(filepath.Join(lib, "tile-sets", "*", "layout.json"))
	if err != nil || len(layouts) != 1 {
		t.Fatal(layouts, err)
	}
	dst := example(t, "gotiles")
	args := []string{"library", "tilesets", "import", "--set", "Mirrors", "--library", lib}
	applied := reviewed(t, dst, args...)
	imported := project(t, dst)
	if !reflect.DeepEqual(savedSheet(t, imported, applied.SetID).Groups, groups) {
		t.Fatal("lost groups on import")
	}
	reopened := runSheet(t, dst, "", "tilesets", "inspect", "--set", "Mirrors", "--out", filepath.Join(t.TempDir(), "opened"))
	if !bytes.Equal(readFile(t, filepath.Join(reopened.Output, "layout.json")), readFile(t, filepath.Join(published.Output, "layout.json"))) {
		t.Fatal("published and reopened layouts differ")
	}
	// A full project stores the sheet until placement can allocate patterns.
	full := example(t, "gotiles")
	m := project(t, full)
	p, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.AddTiles(1, make([]tile.Tile, 448-len(p.Tiles))); err != nil {
		t.Fatal(err)
	}
	if err := m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	write(full, m)
	report := reviewed(t, full, args...)
	if report.Stored != 1 || !reflect.DeepEqual(savedSheet(t, project(t, full), report.SetID).Groups, groups) {
		t.Fatal("lost groups while deferring pattern allocation")
	}
	// Reusing a set with the same artwork must never ignore incompatible groups.
	savedSheet(t, imported, applied.SetID).Groups[0].Name = "Changed"
	write(dst, imported)
	runSheet(t, dst, "different artwork or layout", args...)
	// Publications without companions can still use a separately saved layout.
	if err := os.Remove(layouts[0]); err != nil {
		t.Fatal(err)
	}
	legacy := example(t, "gotiles")
	automatic := example(t, "gotiles")
	auto := reviewed(t, automatic, args...)
	sheet := savedSheet(t, project(t, automatic), auto.SetID)
	if sheet.Columns != len(sheet.Cells) || sheet.Rows != 1 || len(sheet.Groups) != 0 {
		t.Fatal("expected a single row of published patterns without invented groups")
	}
	external := reviewed(t, legacy, append(args, "--layout", filepath.Join(published.Output, "layout.json"))...)
	if !reflect.DeepEqual(savedSheet(t, project(t, legacy), external.SetID).Groups, groups) {
		t.Fatal("external layout lost groups")
	}
}
