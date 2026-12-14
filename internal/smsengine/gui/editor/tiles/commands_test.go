package tiles

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func commandView(t *testing.T) *editor {
	t.Helper()
	dir := t.TempDir()
	v, err := NewEmbedded(tile.NewProject(), nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	v.Layout(1280, 720)
	return v.editor
}

func pressed(want interaction.Shortcut) func(interaction.Shortcut) bool {
	return func(action interaction.Shortcut) bool { return action == want }
}

func TestFitButtonAndShortcut(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode tileMode
		room bool
		want [3]int
	}{
		{"pixels", tileModeEditor, false, [3]int{0, 20, 30}},
		{"room", tileModeEditor, true, [3]int{10, 0, 30}},
		{"generator", tileModeGenerator, false, [3]int{10, 20, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := commandView(t)
			e.previewLayout = [][]int{{0}}
			e.showRoom = tc.room
			e.selectMode(tc.mode)
			for _, input := range []string{"click", "shortcut"} {
				e.zoomStep, e.roomZoom, e.generation.previewZoom = 10, 20, 30
				offset := image.Pt(2, 3)
				e.pixelOffset, e.previewOffset, e.generation.previewOffset = offset, offset, offset
				if input == "click" {
					clickFit(t, e)
				} else if !e.toolbarShortcut(e.layout(), pressed(interaction.Shortcut(e.mode().commandID("fit")))) {
					t.Fatal("F was not handled")
				}
				if got := [3]int{e.zoomStep, e.roomZoom, e.generation.previewZoom}; got != tc.want {
					t.Fatalf("%s zooms = %v, want %v", input, got, tc.want)
				}
				for i, got := range []image.Point{e.pixelOffset, e.previewOffset, e.generation.previewOffset} {
					want := offset
					if tc.want[i] == 0 {
						want = image.Point{}
					}
					if got != want {
						t.Fatalf("%s offset %d = %v, want %v", input, i, got, want)
					}
				}
			}
		})
	}
}

func TestModeCommandsAndFocus(t *testing.T) {
	e := commandView(t)
	for _, mode := range generatedTileModes {
		e.selectMode(mode.Mode)
		for _, a := range tileActions[mode.Mode] {
			if id := mode.Mode.commandID(a.id); a.command != id || !e.commands.Enabled(id) {
				t.Fatalf("unavailable toolbar command %q", id)
			}
		}
	}
	e.selectMode(tileModeLibrary)
	e.zoomStep, e.generation.previewZoom = 42, 12
	l := e.layout()
	for _, id := range []string{"tile.editor.fit", "tile.generator.fit"} {
		if err := e.commands.Execute(id, &l); !errors.Is(err, command.ErrDisabled) {
			t.Fatalf("inactive %q: %v", id, err)
		}
	}
	if e.toolbarShortcut(l, pressed(interaction.Shortcut(e.mode().commandID("fit")))) || e.generation.previewZoom != 12 || e.zoomStep != 42 {
		t.Fatal("Library received Fit")
	}
	e.selectMode(tileModeEditor)
	l = e.layout()
	e.browser.focus = true
	if e.toolbarShortcut(l, pressed(interaction.Shortcut(e.mode().commandID("fit")))) {
		t.Fatal("shortcut took text input")
	}
	e.browser.focus = false
	e.confirmDialog.Open = true
	if e.toolbarShortcut(l, pressed(interaction.Shortcut(e.mode().commandID("fit")))) || e.commands.Enabled("tile.editor.fit") {
		t.Fatal("modal allowed Fit")
	}
	clickFit(t, e)
	if e.zoomStep != 42 {
		t.Fatal("blocked Fit mutated zoom")
	}
	e.confirmDialog.Open = false
	e.dispatch("missing", l)
	if !e.failed || !strings.Contains(e.status, "tile.editor.missing") || e.zoomStep != 42 {
		t.Fatal("missing command was not reported safely")
	}
}

func TestWorkspaceOwnsProjectAndHistoryCommands(t *testing.T) {
	v, err := NewEmbedded(tile.NewProject(), nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tile.project.save", "tile.project.reopen", "tile.project.export", "tile.history.undo", "tile.history.redo"} {
		if v.commands.Has(id) {
			t.Fatalf("embedded view owns %s", id)
		}
	}
}

func TestBrowserCommandScope(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	for _, controls := range []tileControls{browserOps, tilesOps} {
		for _, op := range controls {
			if !e.commands.Enabled("tile.browser." + op.id) {
				t.Fatalf("missing browser command %s", op.id)
			}
		}
	}
	grid := e.browser.grid
	e.execute("tile.browser.grid", l)
	if e.browser.grid == grid || e.gridHidden {
		t.Fatal("browser grid changed the wrong view")
	}
	e.dispatch("grid", l)
	if !e.gridHidden || e.browser.grid == grid {
		t.Fatal("canvas grid changed the wrong view")
	}
	e.cursor = l.op(browserOps.index("duplicate")).Min.Add(image.Pt(2, 2))
	if !e.browserInput(l, true) || len(e.project.Tiles) != 2 {
		t.Fatal("duplicate button failed")
	}
	if !e.toolbarShortcut(e.layout(), pressed("tile.browser.duplicate")) || len(e.project.Tiles) != 3 {
		t.Fatal("duplicate shortcut failed")
	}
}

func TestPencilGestureSwitchAndModal(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	e.selectedColor = 3
	e.startStroke(image.Point{}, false)
	e.gesture.Route(true, true, image.Pt(3, 0), true)
	if e.project.Tiles[0][2] != 3 {
		t.Fatal("pencil skipped intermediate pixels")
	}
	if !e.actionShortcut(e.layout(), pressed("tile.editor.erase")) || e.tool != "erase" || e.gesture.Active() || e.dirty || e.project.Tiles[0][2] != 0 {
		t.Fatal("tool change retained the unfinished stroke")
	}
	e.dispatch("pencil", e.layout())
	e.startStroke(image.Point{}, false)
	v.CancelGesture()
	e.gesture.Route(true, true, image.Pt(3, 0), true)
	if e.dirty || e.project.Tiles[0][0] != 0 || e.project.Tiles[0][2] != 0 {
		t.Fatal("canceled gesture resumed")
	}
	e.startStroke(image.Point{}, false)
	e.gesture.Route(true, false, image.Point{}, false)
	v.CancelGesture()
	if !e.dirty || e.project.Tiles[0][0] != 3 {
		t.Fatal("released edit lost on modal capture")
	}
}

func TestSetMenuOpensWorkspaceImport(t *testing.T) {
	e := commandView(t)
	opened := false
	v := &View{e}
	v.OnImportArtwork(func() { opened = true })
	l := e.layout()
	e.cursor = l.op(browserOps.index("sets")).Min.Add(image.Pt(2, 2))
	e.browserInput(l, true)
	e.cursor = e.menuBounds(l).Row(setsOps.index("artwork")).Min.Add(image.Pt(2, 2))
	e.browserInput(l, true)
	if !opened || e.browser.menu != "" || e.dirty {
		t.Fatal("Set menu did not hand off to workspace cleanly")
	}
}
