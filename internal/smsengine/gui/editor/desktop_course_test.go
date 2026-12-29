package editor

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func desktopCourse(t *testing.T) *workspace {
	t.Helper()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.finish(nil) })
	if err = w.startDesktop(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if w.project.Root != "" || w.hub.page != "home" {
		t.Fatal("startup touched project")
	}
	w.showHub("setup")
	w.hub.parent = t.TempDir()
	if err = w.createProject(); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestCourseSwitchRecoveryAndCopies(t *testing.T) {
	w := desktopCourse(t)
	dir := w.project.Root
	if w.name != "Practice" || w.desktop.Catalog(dir) != w.palettes.Library.Dir {
		t.Fatal("wrong practice catalog")
	}
	w.selectTab(shell.PalettesTab)
	for _, i := range []int{1, 0} {
		if !w.desktopAction(w.desktopRect(i).Min.Add(image.Pt(3, 3))) {
			t.Fatal("missed library")
		}
		if (w.palettes.Library.Dir == w.desktop.Library()) != (i == 1) {
			t.Fatal("wrong catalog")
		}
	}
	w.showHub("home")
	w.actors.Dirty = true
	w.hubAction("imports", 0)
	if !w.hub.discard.Open {
		t.Fatal("bypassed discard confirmation")
	}
	w.dispatch(interaction.Input{Keys: []string{"Escape"}})
	if w.project.Root != dir || !w.actors.Dirty {
		t.Fatal("lost dirty project")
	}
	w.actors.Dirty = false
	w.hubAction("imports", 0)
	if w.name != "Imports" {
		t.Fatal("switch failed")
	}
	w.showHub("recover")
	w.hubAction("lesson", 5)
	w.hub.name = "Practice"
	if w.createProject() == nil || w.name != "Imports" || w.desktop.Practice[w.desktop.Course] != dir {
		t.Fatal("bad recovery changed shortcuts")
	}
	w.hubAction("lesson", 5)
	if err := w.createProject(); err != nil {
		t.Fatal(err)
	}
	practice := w.project.Root
	if practice == dir || w.desktop.Practice[w.desktop.Course] != practice {
		t.Fatal("shortcut didn't follow successful recovery")
	}
	w.showHub("game")
	if got := strings.Join(w.hub.included, " "); !strings.Contains(got, "Cinder   /   Shoal   /   Shard") || !strings.Contains(got, "9 placements") || !strings.Contains(got, "Launch") {
		t.Fatal(got)
	}
	if err := w.createProject(); err != nil {
		t.Fatal(err)
	}
	if w.Tab != shell.PlayTab || w.name != "My game" {
		t.Fatal(w.name)
	}
	w.showHub("red")
	if err := w.beginSource(); err != nil {
		t.Fatal(err)
	}
	if !w.source.buf.Find("visit(cinder)") {
		t.Fatal("missing Cinder")
	}
	for _, key := range []string{"End", "Enter"} {
		w.dispatch(interaction.Input{Keys: []string{key}})
	}
	w.dispatch(interaction.Input{Text: []rune("visit(shoal)\n\t\tvisit(shard)")})
	w.dispatch(interaction.Input{Keys: []string{"Escape"}})
	if !w.source.discard.Open {
		t.Fatal("unsaved Go edit discarded")
	}
	w.dispatch(interaction.Input{Keys: []string{"Escape"}})
	w.dispatch(interaction.Input{Primary: true, Keys: []string{"S"}})
	if w.source != nil {
		t.Fatal("failed to save", w.source.message)
	}
	w.showHub("copy")
	original := w.project.Root
	if err := w.createProject(); err != nil {
		t.Fatal(err)
	}
	if w.project.Root != original {
		t.Fatal("sharing switched project")
	}
	copy, err := project.Existing(w.desktop.Recent[0])
	if err != nil {
		t.Fatal(err)
	}
	file, err := copy.Source("cmd/game.go")
	if err != nil || !strings.Contains(file.Text, "visit(shard)") {
		t.Fatal("copy lost route", err)
	}
	w.showHub("home")
	w.hubAction("practice", 0)
	if w.project.Root != practice {
		t.Fatal("wrong practice after sharing")
	}
}

func TestDesktopPatternReview(t *testing.T) {
	w := desktopCourse(t)
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := g.StoreSet(tile.TileSet{Name: "Crew"}, make([]tile.Tile, 20))
	if err != nil {
		t.Fatal(err)
	}
	sheet.Columns, sheet.Rows = 4, 5
	for _, p := range sheet.Stored {
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: p.ID})
	}
	g.Catalog.Sheets = append(g.Catalog.Sheets, sheet)
	if err = cfg.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	if err = w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err = w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	w.tiles.RevealImportedSet(sheet.Set)
	w.showHub("patterns")
	if r := w.hub.review; r == nil || len(r.plan.Before) != 17 || r.added() != 20 {
		t.Fatal("review slots", w.hub.message)
	}
	w.hubAction("back", 0)
	if w.hasProjectEdits() {
		t.Fatal("cancel changed project")
	}
	w.showHub("patterns")
	original := cfg.Tiles.Tiles[2][0]
	cfg.Tiles.Tiles[2][0] = 7
	if err = w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if w.applyPatterns() == nil {
		t.Fatal("accepted stale review")
	}
	cfg.Tiles.Tiles[2][0] = original
	if err = w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	w.showHub("patterns")
	if w.hub.review == nil {
		t.Fatal(w.hub.message)
	}
	if err = w.applyPatterns(); err != nil {
		t.Fatal(err)
	}
	if len(w.tiles.Snapshot().Tiles) != 37 {
		t.Fatal("allocation")
	}
	w.restore(false)
	if len(w.tiles.Snapshot().Tiles) != 17 {
		t.Fatal("undo")
	}
	w.restore(true)
	if err = w.save(); err != nil {
		t.Fatal(err)
	}
	r, err := w.planPatterns()
	if err != nil || r.added() != 0 || len(r.plan.After) != 37 {
		t.Fatal("repeat review", err)
	}
}

func TestDesktopNoImplicitCreation(t *testing.T) {
	w := desktopCourse(t)
	before := w.project
	empty := t.TempDir()
	w.showHub("open")
	w.useFolder(empty)
	files, err := os.ReadDir(empty)
	if err != nil || len(files) != 0 || w.project != before || w.hub.page != "new" {
		t.Fatal("implicitly opened an empty folder")
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		for _, page := range []string{"home", "setup", "recover", "copy", "red", "game", "patterns"} {
			w.showHub(page)
			l := w.hubLayout()
			if l.count < 1 || !l.panel.In(image.Rectangle{Max: size}) || l.field.Overlaps(l.list) || !l.row(l.count-1).In(l.list) {
				t.Fatal(size, page, l)
			}
		}
	}
	w.showHub("new")
	w.hub.parent = empty
	if err := w.createProject(); err != nil {
		t.Fatal(err)
	}
	if w.name != "My project" || w.palettes.Library.Dir != w.desktop.Library() {
		t.Fatal("new project missing library")
	}
	if _, err = os.Stat(filepath.Join(w.project.Root, "cmd/main.go")); err != nil {
		t.Fatal(err)
	}
}

func TestCoursePatternLimitAndRepeat(t *testing.T) {
	w := desktopCourse(t)
	w.showHub("recover")
	w.hubAction("lesson", 1)
	if err := w.createProject(); err != nil {
		t.Fatal(err)
	}
	w.tiles.RevealImportedSet(2) // World would overflow sprite capacity.
	w.showHub("patterns")
	if w.hub.review != nil || w.hub.message == "" || w.hasProjectEdits() {
		t.Fatal("accepted an oversized sheet")
	}
	w.tiles.RevealImportedSet(3)
	w.showHub("patterns")
	if w.hub.review == nil || w.hub.review.added() != 0 {
		t.Fatal(w.hub.message)
	}
}
