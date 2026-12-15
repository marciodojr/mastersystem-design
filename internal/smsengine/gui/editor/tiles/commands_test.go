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
	e.browser.sheets.search.Focus("")
	if e.toolbarShortcut(l, pressed(interaction.Shortcut(e.mode().commandID("fit")))) {
		t.Fatal("shortcut took text input")
	}
	e.browser.sheets.search.Blur()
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

func TestSheetClipboard(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	for _, id := range []string{"add", "duplicate", "remove", "left", "right", "cut", "paste", "copy"} {
		if e.commands.Enabled("tile.browser." + id) {
			t.Fatal("unexpected action", id)
		}
	}
	e.startStroke(image.Pt(0, 0), false)
	e.gesture.Release()
	e.art.selection = image.Rect(0, 0, 1, 1)
	before := e.editRevision
	e.cursor = l.content.Bounds.Min.Add(l.inset.Mul(l.pixelSize)).Add(image.Pt(1, 1))
	e.Events.Right.Clicked = true
	e.pixelInput(l, false)
	if e.browser.menu != "clipboard" {
		t.Fatal("missing context menu")
	}
	e.Events.Right.Clicked = false
	e.cursor = e.browser.popup.Min.Add(image.Pt(3, 35))
	e.browserInput(l, true)
	if e.browser.menu != "" || len(e.clip.data) != 1 || e.editRevision != before {
		t.Fatal("context copy")
	}
	if !e.toolbarShortcut(l, pressed("tile.browser.copy")) || e.editRevision != before || len(e.clip.data) != 1 {
		t.Fatal("copy changed artwork")
	}
	if !e.toolbarShortcut(l, pressed("tile.browser.cut")) || e.editRevision != before+1 || e.project.Tiles[0][0] != 0 {
		t.Fatal("cut")
	}
	e.art.selection = image.Rect(1, 0, 2, 1)
	e.execute("tile.browser.paste", l)
	if e.project.Tiles[0][1] != 1 || e.editRevision != before+2 || len(e.project.Tiles) != 1 {
		t.Fatal("paste")
	}
}

func TestPencilGestureSwitchAndModal(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	e.selectedColor = 3
	e.startStroke(image.Point{}, false)
	e.gesture.Route(true, true, image.Pt(3, 0), true)
	if e.paintTiles()[0][2] != 3 {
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
	e.cursor = l.setMenu().Min.Add(image.Pt(2, 2))
	e.browserInput(l, true)
	e.cursor = e.menuBounds(l).Row(setsOps.index("artwork")).Min.Add(image.Pt(2, 2))
	e.browserInput(l, true)
	if !opened || e.browser.menu != "" || e.dirty {
		t.Fatal("Set menu did not hand off to workspace cleanly")
	}
}
