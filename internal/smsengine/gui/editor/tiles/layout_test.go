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
