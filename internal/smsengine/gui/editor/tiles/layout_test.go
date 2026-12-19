package tiles

import (
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestEditorUsesAvailableCanvas(t *testing.T) {
	editor := editor{project: tile.NewProject()}
	editor.Layout(minWidth, minHeight)
	small := editor.layout()
	editor.Layout(1440, 960)
	large := editor.layout()
	if !large.toolbar.ZoomSlider().Bounds.Empty() {
		t.Fatal("tile toolbars should leave zoom to the shortcut")
	}
	editor.zoomStep = 1
	if editor.layout().pixelSize != 1 {
		t.Fatal("the minimum zoom step should use native pixels")
	}
	if large.pixelSize <= small.pixelSize || editor.thumbs(large, 1).cols <= editor.thumbs(small, 1).cols {
		t.Fatal("the canvas and browser should grow with the window")
	}
	for _, layout := range []editorLayout{small, large} {
		if !layout.content.Bounds.In(layout.panel.Viewport) || layout.content.Bounds.Dx() != tile.Side*layout.pixelSize {
			t.Fatalf("invalid pixel canvas: %v", layout.content.Bounds)
		}
		if !layout.candidate(terrainCount-1, terrainCount).In(layout.browser) {
			t.Fatal("generator controls must fit at supported window sizes")
		}
	}
}

func TestSheetCanvasFitsSetWithoutGrowingSavedBounds(t *testing.T) {
	for _, size := range []image.Point{{1, 1}, {2, 2}, {32, 24}, {40, 3}, {4, 30}, {40, 30}} {
		p := tile.NewProject()
		p.EnsureCatalog()
		s := tile.Sheet{Set: 1, Columns: size.X, Rows: size.Y, Cells: make([]tile.SheetCell, size.X*size.Y)}
		for i := range s.Cells {
			s.Cells[i].TileID = 1
		}
		p.Catalog.Sheets = []tile.Sheet{s}
		e := editor{project: p}
		if !e.openSheet(s.Set) {
			t.Fatal("cannot open sheet", size)
		}
		for _, window := range []image.Point{{1160, 820}, {848, 620}} {
			e.Layout(window.X, window.Y-ui.ApplicationToolbarHeight-ui.StatusBarHeight)
			e.zoomCanvas(e.layout(), 0)
			l := e.layout()
			canvas := l.content.Bounds.Size().Div(l.pixelSize * tile.Side)
			if canvas.X < max(32, size.X) || canvas.Y < max(24, size.Y) {
				t.Fatalf("window %v, sheet %v, canvas %v", window, size, canvas)
			}
			if size == image.Pt(40, 30) {
				e.zoomStep = 4
				e.pixelOffset = e.layout().content.Limit
				zoomed := e.layout()
				last := image.Pt(319, 239)
				pos := zoomed.content.Bounds.Min.Add(zoomed.inset.Add(last).Mul(4)).Add(image.Pt(2, 2))
				if got, ok := zoomed.cell(pos); !ok || got != last || e.editRevision != 0 || e.dirty {
					t.Fatalf("window %v: far corner %v, inside %v, revision %d", window, got, ok, e.editRevision)
				}
			}
			stored, ok := e.project.SheetFor(s.Set)
			if !ok || stored.Columns != size.X || stored.Rows != size.Y || len(stored.Cells) != size.X*size.Y {
				t.Fatalf("layout changed saved bounds for %v", size)
			}
		}
	}
}

func TestFitPanHint(t *testing.T) {
	e := commandView(t)
	fit := tileAction{id: "fit", command: tileModeEditor.commandID("fit"), label: "Fit canvas"}
	l := e.layout()
	for _, size := range []image.Point{{8, 8}, {8, 7}, {7, 8}} {
		l.panel.Viewport = image.Rectangle{Max: size}
		got := e.toolbarHint(fit, l)
		if strings.Contains(got, "Space+drag") != (size != image.Pt(8, 8)) || !strings.Contains(got, "[F]") {
			t.Errorf("viewport %v: %q", size, got)
		}
	}
	e.showRoom = true
	if e.toolbarHint(fit, l) != fit.hint() {
		t.Fatal("sheet hint shown on room preview")
	}
}

func TestFillToolbarHint(t *testing.T) {
	e := testArtwork(t)
	var fill tileAction
	for _, a := range tileActions[tileModeEditor] {
		if a.id == "fill" {
			fill = a
			break
		}
	}
	check := func(want string) {
		t.Helper()
		want = interaction.Shortcut("tile.editor.fill").Hint(want)
		if got := e.toolbarHint(fill, editorLayout{}); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	e.art.selection = image.Rectangle{}
	e.Events.Shift = true
	check("Select pixels or tiles to fill")
	e.Events.Shift = false
	checkOutline := func() {
		t.Helper()
		e.Events.Shift = true
		if got := e.toolbarHint(fill, editorLayout{}); got != "Outline · 1 px inside selection and holes" {
			t.Fatalf("unexpected Shift hint %q", got)
		}
		e.Events.Shift = false
	}
	e.art.step = 1
	e.art.selection = image.Rect(0, 0, 8, 8)
	check("Fill 64 pixels · Enter · Shift+click for outline")
	e.art.selection = image.Rect(2, 2, 3, 3)
	check("Fill 1 pixel · Enter · Shift+click for outline")
	e.art.selection = image.Rect(2, 2, 22, 6)
	e.art.mask = map[image.Point]bool{{2, 2}: true, {21, 5}: true}
	check("Fill 2 pixels · Enter · Shift+click for outline")
	checkOutline()
	check("Fill 2 pixels · Enter · Shift+click for outline")
	e.art.mask = nil
	e.art.selection = image.Rect(0, 0, 8, 8)
	e.art.step = tile.Side
	check("Fill 1 tile · Enter · Shift+click for outline")
	e.art.selection = image.Rect(8, 8, 32, 24)
	check("Fill 6 tiles · Enter · Shift+click for outline")
	e.art.mask = map[image.Point]bool{{1, 1}: true, {3, 2}: true}
	check("Fill 2 tiles · Enter · Shift+click for outline")
	checkOutline()
	check("Fill 2 tiles · Enter · Shift+click for outline")
}

func TestPickToolbarHint(t *testing.T) {
	e := testArtwork(t)
	for _, a := range tileActions[tileModeEditor] {
		if a.id != "pick" {
			continue
		}
		check := func(label string) {
			t.Helper()
			want := interaction.Shortcut("tile.editor.pick").Hint(label)
			if got := e.toolbarHint(a, editorLayout{}); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		}
		const normal = "Pick color · Left for primary · Right for secondary"
		check(normal)
		e.art.selection = image.Rect(0, 0, 1, 1)
		check("Pick color · Left for primary · Right opens the clipboard menu")
		e.art.selection = image.Rectangle{}
		check(normal)
		return
	}
	t.Fatal("missing Pick color action")
}

func TestSelectionHints(t *testing.T) {
	for id, unit := range map[string]string{"select": "pixels", "select_tiles": "tiles"} {
		label := "Select " + unit + " · " + interaction.Gesture("tile.toggle_selection").Label() + "+click to add or remove " + unit
		for _, prefix := range []string{"tile.editor.", "tile.import."} {
			cmd := interaction.Shortcut(prefix + id)
			if got, want := selectionHint(id, cmd), cmd.Hint(label); got != want || cmd.Primary() == "" {
				t.Fatalf("%s: got %q, want %q", cmd, got, want)
			}
		}
	}
}

func TestFlipHorizontalHint(t *testing.T) {
	checkFlipHint(t, "flip_horizontal", "horizontally")
}

func TestFlipVerticalHint(t *testing.T) {
	checkFlipHint(t, "flip_vertical", "vertically")
}

func TestShiftHint(t *testing.T) {
	checkRectangleHints(t, "shift",
		"Shift entire tile set right 1 px · Wrap to left edge",
		"Shift selection right 1 px · Wrap to left edge",
		"Shift right · Select a rectangle without gaps")
}

func checkFlipHint(t *testing.T, id, direction string) {
	t.Helper()
	checkRectangleHints(t, id, "Flip entire tile set "+direction, "Flip selection "+direction, "Flip "+direction+" · Select a rectangle without gaps")
}

func checkRectangleHints(t *testing.T, id, whole, selection, gap string) {
	t.Helper()
	v := newMirroredSheetView(t)
	v.Layout(848, 620)
	l := v.layout()
	for _, a := range tileActions[tileModeEditor] {
		if a.id != id {
			continue
		}
		check := func(label string) {
			t.Helper()
			if got, want := v.toolbarHint(a, l), interaction.Shortcut(a.command).Hint(label); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		}
		check(whole)
		v.art.selection = image.Rect(0, 0, 3, 1)
		v.art.step = 1
		check(selection)
		v.art.mask = map[image.Point]bool{{0, 0}: true, {2, 0}: true}
		check(gap)
		return
	}
	t.Fatalf("missing %s action", id)
}

func TestRotateLeftHints(t *testing.T) {
	checkRotationHints(t, "rotate_left", "left")
}

func TestRotateRightHints(t *testing.T) {
	checkRotationHints(t, "rotate_right", "right")
}

func checkRotationHints(t *testing.T, id, direction string) {
	t.Helper()
	v := newMirroredSheetView(t)
	v.Layout(848, 620)
	l := v.layout()
	for _, a := range tileActions[tileModeEditor] {
		if a.id != id {
			continue
		}
		check := func(label string) {
			t.Helper()
			if got, want := v.toolbarHint(a, l), interaction.Shortcut(a.command).Hint(label); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		}
		reject := func() {
			t.Helper()
			const label = "Select a square without gaps to rotate"
			check("Rotate " + direction + " · Select a square without gaps")
			before := v.editRevision
			v.status = ""
			v.execute(a.command, l)
			if v.status != label || v.editRevision != before {
				t.Fatalf("%s rejection: %q, revision %d", a.command, v.status, v.editRevision)
			}
		}
		reject()
		v.art.step = 1
		v.art.selection = image.Rect(0, 0, 3, 2)
		reject()
		v.art.selection = image.Rect(0, 0, 3, 3)
		v.art.mask = map[image.Point]bool{{0, 0}: true, {2, 2}: true}
		reject()
		v.art.mask = nil
		check("Rotate selection 90° " + direction)
		v.art.selection = image.Rectangle{}
		s := &v.project.Catalog.Sheets[0]
		s.Columns = 1
		s.Cells = s.Cells[:1]
		v.reloadSheet()
		check("Rotate entire tile set 90° " + direction)
		return
	}
	t.Fatalf("missing %s action", id)
}

func TestFitSheetAfterZoomAndPan(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y-ui.ApplicationToolbarHeight-ui.StatusBarHeight)
			initial := v.layout()
			rev := v.EditRevision()
			center := initial.panel.Viewport.Min.Add(initial.panel.Viewport.Size().Div(2))
			send := func(in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(center.X, center.Y); err != nil {
					t.Fatal(err)
				}
			}
			for i := 0; i < 5; i++ {
				send(interaction.Input{Primary: true, WheelY: 1})
			}
			send(interaction.Input{WheelY: -1})
			zoomed := v.layout()
			if !v.panned || zoomed.pixelSize <= initial.pixelSize {
				t.Fatal("expected a zoomed and panned sheet before Fit")
			}
			v.startStroke(image.Pt(1, 1), false)
			if v.commands.Enabled("tile.editor.fit") {
				t.Fatal("Fit enabled during a stroke")
			}
			v.cancelStroke()
			selection := image.Rect(12, 3, 13, 4)
			v.art.selection = selection
			fit := interaction.Input{Keys: []string{"F"}}
			v.browser.sheets.search.Focus("")
			send(fit)
			if v.layout().content.Bounds != zoomed.content.Bounds {
				t.Fatal("F escaped focused Search")
			}
			v.browser.sheets.search.Blur()
			for i := 0; i < 3; i++ {
				send(fit)
				got := v.layout()
				if got.content.Bounds != initial.content.Bounds || got.pixelSize != initial.pixelSize || v.panned {
					t.Fatal("Fit did not restore the centered view")
				}
				if v.art.selection != selection || v.EditRevision() != rev || v.HasUnsavedChanges() {
					t.Fatal("Fit changed selection or recorded an edit")
				}
				for _, corner := range []image.Point{{0, 0}, {23, 0}, {0, 7}, {23, 7}} {
					pos := got.content.Bounds.Min.Add(got.inset.Add(corner).Mul(got.pixelSize))
					if cell, ok := got.cell(pos); !ok || cell != corner {
						t.Fatalf("corner %v mapped to %v, visible %v", corner, cell, ok)
					}
				}
			}
		})
	}
}

func TestCanvasScrollStatus(t *testing.T) {
	l := editorLayout{pixelSize: 4, inset: image.Pt(8, 8)}
	l.content.Bounds = image.Rect(0, 0, 42*32, 32*32)
	sheet := image.Pt(40*8, 30*8)
	for _, tc := range []struct {
		viewport      image.Rectangle
		columns, rows string
	}{
		{image.Rect(0, 0, 32, 32), "No columns in view", "No rows in view"},
		{image.Rect(0, 0, 64, 64), "Column 0", "Row 0"},
		{image.Rect(63, 95, 65, 97), "Columns 0–1", "Rows 1–2"},
		{image.Rect(64, 96, 128, 160), "Columns 1–2", "Rows 2–3"},
		{image.Rect(39*32, 29*32, 42*32, 32*32), "Columns 38–39", "Rows 28–29"},
		{image.Rect(41*32, 31*32, 42*32, 32*32), "No columns in view", "No rows in view"},
		{image.Rect(0, 64, 32, 96), "No columns in view", "Row 1"},
		{image.Rect(64, 0, 96, 32), "Column 1", "No rows in view"},
	} {
		l.panel.Viewport = tc.viewport
		if got := l.scrollStatus(sheet, true); got != tc.columns {
			t.Errorf("viewport %v: %q, want %q", tc.viewport, got, tc.columns)
		}
		if got := l.scrollStatus(sheet, false); got != tc.rows {
			t.Errorf("viewport %v: %q, want %q", tc.viewport, got, tc.rows)
		}
	}
}

func TestPencilHoverCoordinates(t *testing.T) {
	face, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	e := editor{face: face}
	for _, width := range []int{600, 380} {
		status := e.pencilStatus(image.Pt(319, 239), 2, "Ink 1 matches", "0 · Primary", width)
		for _, part := range []string{"39,29", "319,239", "Ink 1 matches", "0 · Primary"} {
			if !strings.Contains(status, part) {
				t.Errorf("width %d: missing %q in %q", width, part, status)
			}
		}
	}
}
