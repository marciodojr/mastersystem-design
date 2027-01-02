package editor

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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
	path, err := w.project.GoSource()
	if err != nil || path != filepath.Join(w.project.Root, "cmd/game.go") {
		t.Fatal("wrong game file", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	route := strings.Replace(string(data), "visit(cinder)", "visit(cinder)\n\t\tvisit(shoal)\n\t\tvisit(shard)", 1)
	if err := os.WriteFile(path, []byte(route), 0644); err != nil {
		t.Fatal(err)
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
	file, err := os.ReadFile(filepath.Join(copy.Root, "cmd/game.go"))
	if err != nil || !strings.Contains(string(file), "visit(shard)") {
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
	w.selectTab(shell.TilesTab)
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
		for _, page := range []string{"red", "game", "patterns"} {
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

func TestDesktopOpenInVSCode(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a temporary Linux code launcher")
	}
	w := desktopCourse(t)
	w.selectTab(shell.PlayTab)
	w.showHub("red")
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	before := w.project
	if findVSCode() == "" {
		w.hubAction("vscode", 0)
		if w.hub == nil || !strings.Contains(w.hub.message, "VS Code not found") || !strings.Contains(w.hub.message, "cmd/main.go") || w.project != before {
			t.Fatal("missing VS Code did not leave the menu open")
		}
	}
	out := filepath.Join(dir, "args")
	t.Setenv("TEST_CODE_ARGS", out)
	launcher := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$TEST_CODE_ARGS\"\n"
	if err := os.WriteFile(filepath.Join(dir, "code"), []byte(launcher), 0755); err != nil {
		t.Fatal(err)
	}
	rows := w.hubRows()
	w.hub.focus = len(rows) - 1
	if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != nil {
		t.Fatal(err)
	}
	if w.hub != nil || w.project != before || w.Tab != shell.PlayTab || w.hasUnsavedChanges() {
		t.Fatal("VS Code handoff changed the project or left the menu open")
	}
	select {
	case err := <-w.codeExit:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("launcher did not exit")
	}
	want := "--new-window\n" + before.Root + "\n" + filepath.Join(before.Root, "cmd/main.go") + "\n"
	if got, err := os.ReadFile(out); err != nil || string(got) != want {
		t.Fatalf("arguments %q, want %q: %v", got, want, err)
	}
}

// Start both with the old, Red-Suns-only preferences and with a fresh desktop.
// Exercise the same Welcome hit targets as the reader, including relaunch.
func TestCourseIsolation(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		name := "fresh"
		if legacy {
			name = "upgrade"
		}
		t.Run(name, func(t *testing.T) {
			w := emptyDesktop(t)
			root := t.TempDir()
			prefs := w.desktop.Root
			click := func(key string) { t.Helper(); clickWelcome(t, w, key, 0) }
			home := func() { w.showHub("home") }
			openSetup := func(tide bool) {
				if tide {
					click("tideChoice")
				} else {
					click("redChoice")
				}
				click("setup")
				if w.hub.page != "setup" || w.hub.tide != tide {
					t.Fatal("wrong course setup")
				}
			}
			save := func() {
				t.Helper()
				if err := w.save(); err != nil {
					t.Fatal(err)
				}
				if _, err := w.project.Build(); err != nil {
					t.Fatal(err)
				}
			}
			relaunch := func() {
				t.Helper()
				next, err := newWorkspace()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { next.finish(nil) })
				if err = next.startDesktop(prefs); err != nil {
					t.Fatal(err)
				}
				w = next
			}
			create := func(tide bool) string {
				t.Helper()
				openSetup(tide)
				w.hub.parent = root
				w.hub.preview()
				click("create")
				if w.hub != nil {
					t.Fatalf("create failed: %s", w.hub.message)
				}
				save()
				dir := w.project.Root
				if err := os.WriteFile(filepath.Join(w.desktop.Catalog(dir), "private"), []byte(dir), 0644); err != nil {
					t.Fatal(err)
				}
				home()
				return dir
			}
			first := create(!legacy)
			if legacy {
				relaunch()
			}
			second := create(legacy)
			red, tide := first, second
			if !legacy {
				red, tide = second, first
			}
			tools := func(tide bool) {
				if tide {
					click("tideChoice")
				} else {
					click("redChoice")
				}
				click("tools")
			}
			for _, dir := range []string{tide, red} {
				relaunch()
				isTide := dir == tide
				if isTide {
					click("tideChoice")
				} else {
					click("redChoice")
				}
				click("practice")
				if w.project.Root != dir || w.palettes.Library.Dir != w.desktop.Catalog(dir) {
					t.Fatal("wrong practice or catalog after relaunch", dir)
				}
				home()
				tools(isTide)
				clickWelcome(t, w, "imports", 1)
				if w.project.Root != filepath.Join(filepath.Dir(dir), "Imports") || w.palettes.Library.Dir != w.desktop.Catalog(dir) {
					t.Fatal("wrong Imports")
				}
				home()
				tools(isTide)
				clickWelcome(t, w, "setup", 3)
				other := red
				if !isTide {
					other = tide
				}
				w.hub.name = filepath.Base(filepath.Dir(other))
				w.hub.preview()
				if w.hub.resume || w.createProject() == nil {
					t.Fatal("accepted the other course's root")
				}
				home()
				tools(isTide)
				clickWelcome(t, w, "recover", 2)
				click("lesson")
				click("create")
				if w.hub != nil || w.project.Root != filepath.Join(filepath.Dir(dir), "Practice 01") {
					t.Fatal("wrong recovery", w.project.Root)
				}
				save()
				if isTide {
					for index, title := range []string{"2 · Choose a tower", "3 · Read the next wave", "4 · Specialize a tower", "5 · Pack for a siege", "6 · Bring the fleet home", "7 · Design a wave in Go"} {
						home()
						tools(true)
						clickWelcome(t, w, "recover", 2)
						if got := w.hub.lessonTitle(index + 1); got != title {
							t.Fatal("wrong lesson", got)
						}
						clickWelcome(t, w, "lesson", index+1)
						click("create")
						if w.hub != nil || w.project.Root != filepath.Join(filepath.Dir(tide), fmt.Sprintf("Practice %02d", index+2)) {
							t.Fatal("wrong checkpoint", w.project.Root)
						}
						save()
					}
					home()
					tools(true)
					clickWelcome(t, w, "tidePlay", 4)
					if w.Tab != shell.PlayTab || w.project.Root != filepath.Join(filepath.Dir(dir), "Lantern Pier") {
						t.Fatal("wrong play copy")
					}
					if w.QueuedBuild != shell.BuildAndPlayROM {
						t.Fatal("fresh copy did not queue Build & Play")
					}
					w.BuildStatusDrawn = true
					w.runQueuedBuild()
					if w.play == nil || w.play.Paused() {
						t.Fatal("fresh copy did not start playback", w.Logs.Latest.Text)
					}
					for _, file := range []string{"build/game.sms", "cmd/opening.go"} {
						lesson, err := os.ReadFile(filepath.Join(filepath.Dir(tide), "Practice 07", file))
						if err != nil {
							t.Fatal(err)
						}
						play, err := os.ReadFile(filepath.Join(w.project.Root, file))
						if err != nil || string(play) != string(lesson) {
							t.Fatal("play copy differs from final checkpoint", file, err)
						}
					}
				}
			}
			relaunch()
			for _, dir := range []string{red, tide} {
				root := filepath.Dir(dir)
				want := "Practice 01"
				if dir == tide {
					want = "Practice 07"
				}
				if w.desktop.Practice[root] != filepath.Join(root, want) {
					t.Fatal("recovery shortcut lost")
				}
				data, err := os.ReadFile(filepath.Join(w.desktop.Catalog(dir), "private"))
				if err != nil || string(data) != dir {
					t.Fatal("publication lost", err)
				}
				if _, err = project.Existing(dir); err != nil {
					t.Fatal(err)
				}
			}
			if w.desktop.Course != filepath.Dir(red) || w.desktop.Tidewatch != filepath.Dir(tide) {
				t.Fatal("course shortcuts crossed")
			}
		})
	}
}
