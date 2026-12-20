package tiles

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func commandView(t *testing.T) *editor {
	t.Helper()
	dir := t.TempDir()
	v, err := NewEmbedded(tile.NewProject(), dir, nil)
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
		want [2]int
	}{
		{"pixels", tileModeEditor, [2]int{0, 30}},
		{"generator", tileModeGenerator, [2]int{10, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := commandView(t)
			e.selectMode(tc.mode)
			for _, input := range []string{"click", "shortcut"} {
				e.zoomStep, e.generation.previewZoom = 10, 30
				offset := image.Pt(2, 3)
				e.pixelOffset, e.generation.previewOffset = offset, offset
				if input == "click" {
					clickFit(t, e)
				} else if !e.toolbarShortcut(e.layout(), pressed(interaction.Shortcut(e.mode().commandID("fit")))) {
					t.Fatal("F was not handled")
				}
				if got := [2]int{e.zoomStep, e.generation.previewZoom}; got != tc.want {
					t.Fatalf("%s zooms = %v, want %v", input, got, tc.want)
				}
				for i, got := range []image.Point{e.pixelOffset, e.generation.previewOffset} {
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
		e.zoomStep = pixelGridMinZoom
		e.art.selection = image.Rect(0, 0, 1, 1)
		for _, a := range tileActions[mode.Mode] {
			want := mode.Mode != tileModeLibrary && (mode.Mode != tileModeGenerator || a.id != "clear")
			if id := mode.Mode.commandID(a.id); a.command != id || e.commands.Enabled(id) != want {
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
		t.Fatal("empty Library received Fit")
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
	v, err := NewEmbedded(tile.NewProject(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tile.project.save", "tile.project.reopen", "tile.project.export", "tile.history.undo", "tile.history.redo"} {
		if v.commands.Has(id) {
			t.Fatalf("embedded view owns %s", id)
		}
	}
}

func TestSheetClipboardRightClickDismisses(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	e.startStroke(image.Point{}, false)
	e.gesture.Release()
	selection := image.Rect(0, 0, 1, 1)
	e.art.selection = selection
	e.clip = patch{size: image.Pt(1, 1), data: []byte{3}}
	before := e.editRevision
	e.Events.Right.Clicked = true
	for i, op := range browserOps {
		e.cursor = l.content.Bounds.Min.Add(l.inset.Mul(l.pixelSize)).Add(image.Pt(1, 1))
		e.pixelInput(l, false)
		if e.browser.menu != "clipboard" || !e.commands.Enabled("tile.browser."+op.id) {
			t.Fatalf("%s unavailable", op.id)
		}
		e.cursor = e.browser.popup.Min.Add(image.Pt(0, i*32))
		if !e.browserInput(l, false) || e.browser.menu != "" {
			t.Fatalf("right click on %s did not dismiss menu", op.id)
		}
		if e.editRevision != before || e.project.Tiles[0][0] != 1 || e.art.selection != selection || len(e.clip.data) != 1 || e.clip.data[0] != 3 {
			t.Fatalf("right click on %s changed editor state", op.id)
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
	e.notify = func(message string, failed bool) {
		if message == tileLabels["stroke_cancelled"] {
			t.Error("automatic cancellation reported an explicit Escape")
		}
	}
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

func TestSetButtonOpensWorkspaceImport(t *testing.T) {
	e := commandView(t)
	opened := false
	v := &View{e}
	v.OnImportArtwork(func() { opened = true }, nil)
	l := e.layout()
	e.cursor = l.setButton(setsOps.index("artwork")).Min.Add(image.Pt(2, 2))
	e.browserInput(l, true)
	if !opened || e.browser.menu != "" || e.dirty {
		t.Fatal("Set toolbar did not hand off to workspace cleanly")
	}
}

func TestPixelGridZoomThreshold(t *testing.T) {
	e := commandView(t)
	revision := e.editRevision
	const id = "tile.editor.grid"
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		e.Layout(size.X, size.Y)
		for _, edgesHidden := range []bool{false, true} {
			e.edgesHidden = edgesHidden
			e.gridHidden = false
			for _, tc := range []struct {
				zoom            int
				enabled, hidden bool
			}{
				{4, false, false}, {5, false, false}, {19, false, false}, {20, true, true}, {18, false, true}, {21, true, false},
			} {
				e.zoomStep = tc.zoom
				l := e.layout()
				if l.pixelGridAvailable() != tc.enabled || e.commands.Enabled(id) != tc.enabled {
					t.Fatal("grid availability", size, tc)
				}
				if !tc.enabled && !errors.Is(e.commands.Execute(id, &l), command.ErrDisabled) {
					t.Fatal("accepted unavailable grid")
				}
				var button image.Rectangle
				e.actions(l, func(a tileAction, r image.Rectangle) {
					if a.command == id {
						button = r
						if !strings.Contains(a.hint(), "20×") {
							t.Fatal(a.hint())
						}
					}
				})
				if button.Empty() {
					t.Fatal("missing grid")
				}
				e.cursor = button.Min.Add(button.Size().Div(2))
				if !e.toolbarInput(l, true) || e.gridHidden != tc.hidden || e.edgesHidden != edgesHidden || e.editRevision != revision || e.HasUnsavedChanges() {
					t.Fatal("grid toggle", size, tc)
				}
			}
		}
		for _, zoom := range []int{19, 20} {
			e.zoomStep = zoom
			l := e.layout()
			var edges image.Rectangle
			e.actions(l, func(a tileAction, r image.Rectangle) {
				if a.command == "tile.editor.edges" {
					edges = r
				}
			})
			if edges.Empty() {
				t.Fatal("missing tile boundaries", size, zoom)
			}
			e.cursor = edges.Min.Add(edges.Size().Div(2))
			for _, hidden := range []bool{false, true} {
				e.gridHidden = hidden
				before := e.edgesHidden
				if !e.toolbarInput(l, true) || e.edgesHidden == before || e.gridHidden != hidden || e.editRevision != revision || e.HasUnsavedChanges() {
					t.Fatal("tile boundaries toggle", size, zoom, "grid hidden", hidden)
				}
			}
		}
	}
}

func TestActiveColorsSwapShortcut(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	e.selectedColor, e.secondary = 3, 7
	l := e.layout()
	revision := e.editRevision
	e.actions(l, func(a tileAction, _ image.Rectangle) {
		if a.id == "swap" {
			t.Fatal("duplicate Swap in toolbar")
		}
	})
	swap := func() bool { return e.toolbarShortcut(l, pressed("tile.editor.swap")) }
	if !swap() || e.selectedColor != 7 || e.secondary != 3 {
		t.Fatal("shortcut did not exchange inks")
	}
	if !swap() || e.selectedColor != 3 || e.secondary != 7 || e.editRevision != revision || e.HasUnsavedChanges() {
		t.Fatal("second swap did not restore clean state")
	}
	// Click the icon in Colors on the one-tile sheet.
	panel := l.inspector.Inset(8)
	e.cursor = image.Pt(panel.Max.X-ui.IconOnlyButtonSize/2, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
	clickSwap := func() { e.inspect(nil, l, true, false) }
	clickSwap()
	if e.selectedColor != 7 || e.secondary != 3 || e.editRevision != revision || e.HasUnsavedChanges() {
		t.Fatal("pointer swap must exchange only the two inks")
	}
	if !swap() || e.selectedColor != 3 || e.secondary != 7 || e.editRevision != revision || e.HasUnsavedChanges() {
		t.Fatal("X must reverse the pointer swap without editing the sheet")
	}
	e.startStroke(image.Point{}, false)
	clickSwap()
	if swap() || e.selectedColor != 3 || e.secondary != 7 {
		t.Fatal("swap during a stroke")
	}
	v.CancelGesture()
	e.browser.sheets.search.Focus("")
	if swap() {
		t.Fatal("search lost X")
	}
}

func TestFillActionPreservesSelection(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	if e.commands.Enabled("tile.editor.fill") {
		t.Fatal("bucket enabled without selection")
	}
	e.execute("tile.editor.select", l)
	e.startStroke(image.Pt(1, 1), false)
	e.dragStroke(image.Pt(5, 5))
	e.gesture.Release()
	selection := e.art.selection
	v := &View{e}
	before := v.CaptureHistory()
	e.selectedColor = 3
	e.Events = interaction.Input{Shift: true}
	e.actions(l, func(a tileAction, r image.Rectangle) {
		if a.id == "fill" {
			e.cursor = r.Min.Add(image.Pt(4, 4))
		}
	})
	e.toolbarInput(l, true)
	if e.sheet.pixels[0][9] != 3 || e.sheet.pixels[0][18] != 0 || e.sheet.pixels[0][0] != 0 || e.art.selection != selection {
		t.Fatal("outline")
	}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if e.art.selection != selection || e.sheet.pixels[0][9] != 0 {
		t.Fatal("undo lost selection")
	}
	v.RestoreHistory(after)
	e.selectedColor = 5
	e.Events = interaction.Input{Keys: []string{"Enter"}}
	if !e.toolbarInput(l, false) || e.sheet.pixels[0][18] != 5 || e.art.selection != selection || e.tool != "select" {
		t.Fatal("reuse after redo")
	}
}

func TestEmptyFillKeepsWand(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	e.execute("tile.editor.wand", l)
	e.execute("tile.editor.fill", l)
	if e.toolbarShortcut(l, pressed("tile.editor.fill")) || e.toolbarShortcut(l, pressed("confirm")) || e.tool != "wand" {
		t.Fatal("empty fill must not activate a drawing tool")
	}
	e.startStroke(image.Point{}, false)
	e.gesture.Release()
	if e.dirty || e.art.selection.Empty() || !e.commands.Enabled("tile.editor.fill") {
		t.Fatal("wand must only select")
	}
}

func TestClipboardSelectionSnapshot(t *testing.T) {
	e := commandView(t)
	l := e.layout()
	e.paintTiles()[0] = tile.Tile{1, 2, 0, 4, 5, 6, 7, 8, 9, 9, 9, 9, 9, 9, 9, 9}
	before := e.editRevision
	e.art.selection = image.Rect(0, 0, 3, 1)
	e.art.step = 1
	e.art.mask = map[image.Point]bool{{0, 0}: true, {2, 0}: true}
	e.execute("tile.browser.copy", l)
	if e.status != "Copied 2 pixels" || e.editRevision != before {
		t.Fatalf("copy: %s", e.status)
	}
	e.execute("tile.editor.clear", l)
	e.art.selection = image.Rectangle{}
	e.art.mask = nil
	e.toolbarShortcut(l, pressed("tile.browser.copy"))
	if e.status != "Select pixels or tiles to copy" || e.failed || e.editRevision != before+1 {
		t.Fatalf("empty Copy should only report a selection hint, got %q", e.status)
	}
	e.art.selection = image.Rect(0, 1, 2, 2)
	e.execute("tile.browser.paste", l)
	if e.art.selection != image.Rect(0, 1, 3, 2) || e.failed {
		t.Fatal("paste did not expand the target")
	}
	e.toolbarShortcut(l, pressed("tile.browser.paste"))
	if e.status != "Pixels already match" {
		t.Fatal(e.status)
	}
	want := tile.Tile{0, 2, 0, 4, 5, 6, 7, 8, 1, 9, 0, 9, 9, 9, 9, 9}
	if e.paintTiles()[0] != want || e.editRevision != before+2 {
		t.Fatalf("snapshot lost or gaps overwritten: %v", e.paintTiles()[0])
	}
	e.art.selection = image.Rect(3, 0, 7, 1)
	e.art.step = 1
	e.art.mask = map[image.Point]bool{{3, 0}: true, {6, 0}: true}
	e.execute("tile.browser.paste", l)
	want[3], want[5] = 1, 0
	if e.paintTiles()[0] != want {
		t.Fatal("destination clipped the copied shape")
	}
	e.art.selection = image.Rect(0, 0, 1, 1)
	e.art.mask = nil
	e.toolbarShortcut(l, pressed("tile.browser.copy"))
	if e.status != "Copied 1 pixel" || e.clip.data[0] != 0 {
		t.Fatal("single zero copy", e.status)
	}
}

func TestClipboardSparsePixelsAndWand(t *testing.T) {
	for _, tc := range []struct {
		tool  string
		count string
		want  [4]byte
	}{
		{"select", "Copied 2 pixels", [4]byte{4, 9, 9, 0}},
		{"wand", "Copied 3 pixels", [4]byte{4, 4, 4, 9}},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			e := commandView(t)
			e.paintTiles()[0] = tile.Tile{0: 4, 1: 4, 8: 4, 4: 9, 5: 9, 12: 9, 13: 9}
			e.tool = tc.tool
			if tc.tool == "select" {
				e.art.selection = image.Rect(0, 0, 2, 2)
				e.art.step = 1
				e.art.mask = map[image.Point]bool{{}: true, {1, 1}: true}
			} else {
				e.selectShape(image.Pt(1, 1), e.region(), &stroke{step: 1})
			}
			e.execute("tile.browser.copy", e.layout())
			if e.status != tc.count {
				t.Fatal(e.status)
			}
			e.art.selection = image.Rect(4, 0, 6, 2)
			e.art.mask = nil
			e.execute("tile.browser.paste", e.layout())
			tile := e.paintTiles()[0]
			if got := [4]byte{tile[4], tile[5], tile[12], tile[13]}; got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestTileBoundaryZoomThreshold(t *testing.T) {
	v := newMirroredSheetView(t)
	v.Layout(848, 620)
	const id = "tile.editor.edges"
	for _, hidden := range []bool{false, true} {
		v.edgesHidden = hidden
		v.zoomStep = 1
		l := v.layout()
		if l.tileBoundariesAvailable() || !errors.Is(v.commands.Execute(id, &l), command.ErrDisabled) {
			t.Fatal("tile boundaries must be unavailable at 1×")
		}
		var hint string
		v.actions(l, func(a tileAction, r image.Rectangle) {
			if a.command == id {
				hint = v.toolbarHint(a, l)
			}
		})
		if !strings.Contains(hint, "2×") {
			t.Fatalf("missing boundary threshold in %q", hint)
		}
		v.zoomStep = 2
		if !v.layout().tileBoundariesAvailable() || !v.commands.Enabled(id) || v.edgesHidden != hidden {
			t.Fatal("zooming back to 2× should restore the boundary preference")
		}
	}
}

func TestEditorToolSwitchClearsSelection(t *testing.T) {
	for _, selector := range []string{"select", "select_tiles"} {
		for _, tool := range []string{"pencil", "erase", "pick", "wand", "line"} {
			t.Run(selector+"/"+tool, func(t *testing.T) {
				e := commandView(t)
				defer (&View{e}).Dispose()
				l := e.layout()
				e.dispatch(selector, l)
				e.dispatch("select_all", l)
				e.art.mask = map[image.Point]bool{{}: true}
				var button image.Rectangle
				e.actions(l, func(a tileAction, r image.Rectangle) {
					if a.id == tool {
						button = r
					}
				})
				e.cursor = button.Min.Add(button.Size().Div(2))
				if button.Empty() || !e.toolbarInput(l, true) || e.tool != tool || e.tileSelection || e.art.step != 0 || e.art.mask != nil || !e.art.selection.Empty() || e.art.selectionSource != (selectionSource{}) || e.commands.Enabled("tile.editor.fill") {
					t.Fatal("old selection survived toolbar click")
				}
				e.startStroke(image.Pt(4, 4), false)
				if tool == "wand" {
					e.gesture.Release()
					if e.art.selection.Empty() {
						t.Fatal("wand did not start a new selection")
					}
				}
				if !e.actionShortcut(l, pressed(interaction.Shortcut("tile.editor."+selector))) || e.tool != selector || e.tileSelection != (selector == "select_tiles") || e.gesture.Active() || !e.art.selection.Empty() || e.art.mask != nil || e.HasUnsavedChanges() || e.paintTiles()[0][36] != 0 {
					t.Fatal("switching back retained the previous tool, selection or unfinished stroke")
				}
			})
		}
	}
}
