package tiles

import (
	"image"
	"testing"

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
	for _, size := range []image.Point{{1, 1}, {2, 2}, {32, 24}, {40, 3}, {4, 30}} {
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
			e.Layout(window.X, window.Y)
			l := e.layout()
			canvas := l.content.Bounds.Size().Div(l.pixelSize * tile.Side)
			if canvas.X < max(32, size.X) || canvas.Y < max(24, size.Y) {
				t.Fatalf("window %v, sheet %v, canvas %v", window, size, canvas)
			}
			stored, ok := e.project.SheetFor(s.Set)
			if !ok || stored.Columns != size.X || stored.Rows != size.Y || len(stored.Cells) != size.X*size.Y {
				t.Fatalf("layout changed saved bounds for %v", size)
			}
		}
	}
}
