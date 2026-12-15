package editor

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

func TestImportCropSource(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	path := importFixture(t, w)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w.selectArtwork(path)
	defer w.closeImport()
	a := w.importer
	click := func(id string) {
		t.Helper()
		l := a.layout(w.Size)
		b := l.controls[id]
		if b.Empty() {
			t.Fatalf("missing %s", id)
		}
		importClick(t, w, b.Min.Add(b.Size().Div(2)))
	}
	l := a.layout(w.Size)
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, grid.Min)
	before := a.review
	if len(a.edits) != 1 || before == nil {
		t.Fatal("fixture missing edit")
	}
	click("crop")
	key := func(k string, shift bool) { w.updateImport(interaction.Input{Keys: []string{k}, Shift: shift}) }
	key("ArrowLeft", true)
	key("Escape", false)
	if a.cropping != nil || a.review != before || len(a.edits) != 1 {
		t.Fatal("cancel changed preview")
	}
	selectHalf := func() {
		t.Helper()
		click("crop")
		b := sourceBounds(l.grid, a.sourceSize)
		start := b.Min.Add(b.Size().Div(2))
		end := b.Max
		w.updateImport(interaction.Input{Cursor: start, Left: interaction.Button{Clicked: true, Down: true}})
		w.updateImport(interaction.Input{Cursor: end, Left: interaction.Button{Down: true}})
		w.updateImport(interaction.Input{Cursor: end})
		if got := a.cropping.rect; got != image.Rect(8, 8, 16, 16) {
			t.Fatal("new selection", got)
		}
		click("useCrop")
		if !a.canApply() || a.review.result.Recipe.Crop != image.Rect(8, 8, 16, 16) || a.number("columns") != 12 || a.number("rows") != 12 || len(a.edits) != 0 {
			t.Fatal("crop did not reach conversion", a.crop, a.message)
		}
		if a.pixelIndex(image.Point{}) != a.pixelIndex(image.Pt(95, 95)) {
			t.Fatal("cropped corner leaked into uniform area")
		}
	}
	selectHalf()
	click("uncrop")
	if a.crop != image.Rect(0, 0, 16, 16) || a.number("columns") != 24 || a.number("rows") != 24 {
		t.Fatal("full image not restored")
	}
	selectHalf()
	if w.hasUnsavedChanges() {
		t.Fatal("preview changed project")
	}
	click("apply")
	if w.importer != nil || !w.hasUnsavedChanges() {
		t.Fatal("crop not applied", a.message)
	}
	g, _ := w.tiles.Snapshot()
	sheet := g.Catalog.Sheets[len(g.Catalog.Sheets)-1]
	if sheet.Columns != 12 || sheet.Rows != 12 {
		t.Fatal("wrong imported dimensions")
	}
	w.restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("undo failed")
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, original) {
		t.Fatal("source changed", err)
	}
}

func TestImportInspectorAndTools(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(minWidth, minHeight)
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	click := func(id string) {
		l := a.layout(w.Size)
		r := l.controls[id]
		if r.Empty() {
			t.Fatalf("missing %s", id)
		}
		importClick(t, w, r.Min.Add(image.Pt(5, 5)))
	}
	l := a.layout(w.Size)
	for _, id := range importTools {
		if !l.controls[id].In(l.toolbar) {
			t.Fatal("toolbar overflow", id)
		}
	}
	click("settings")
	l = a.layout(w.Size)
	if !l.controls["name"].Empty() {
		t.Fatal("field still visible")
	}
	w.updateImport(interaction.Input{Keys: []string{"Tab"}})
	if a.focus != "colors" {
		t.Fatal("tab entered collapsed section", a.focus)
	}
	click("info")
	if a.layout(w.Size).summary.Empty() {
		t.Fatal("missing stats")
	}
	click("info")
	click("colors")
	if !a.layout(w.Size).swatches[0].Empty() {
		t.Fatal("swatches still visible")
	}
	click("destination")
	if !a.layout(w.Size).scene.Empty() {
		t.Fatal("scene still visible")
	}
	grid, z := a.gridBounds(l.grid)
	p := grid.Min
	old := a.pixelIndex(image.Point{})
	a.ink = (old + 1) % 16
	importClick(t, w, p)
	if len(a.edits) != 1 || a.pixelIndex(image.Point{}) != a.ink {
		t.Fatal("pencil")
	}
	click("pick")
	a.ink = old
	importClick(t, w, p)
	if a.ink == old || len(a.edits) != 1 {
		t.Fatal("pick")
	}
	click("erase")
	importClick(t, w, p)
	if len(a.edits) != 0 || a.pixelIndex(image.Point{}) != old {
		t.Fatal("erase")
	}
	click("lines")
	click("larger")
	if !a.hideGrid || a.zoom != z+1 {
		t.Fatal("grid or zoom")
	}
	click("fit")
	if a.zoom != 0 || w.hasUnsavedChanges() {
		t.Fatal("fit changed the project")
	}
}

func TestImportCropHandles(t *testing.T) {
	full := image.Rect(0, 0, 100, 100)
	l := importLayout{grid: image.Rect(0, 0, 200, 200)}
	w := &workspace{importer: &artImport{original: image.NewGray(full)}}
	for _, tt := range []struct {
		point  image.Point
		cursor ebiten.CursorShapeType
		want   image.Rectangle
	}{
		{image.Pt(40, 100), ebiten.CursorShapeEWResize, image.Rect(30, 20, 80, 80)},
		{image.Pt(160, 100), ebiten.CursorShapeEWResize, image.Rect(20, 20, 90, 80)},
		{image.Pt(100, 40), ebiten.CursorShapeNSResize, image.Rect(20, 25, 80, 80)},
		{image.Pt(100, 160), ebiten.CursorShapeNSResize, image.Rect(20, 20, 80, 85)},
		{image.Pt(40, 40), ebiten.CursorShapeNWSEResize, image.Rect(30, 25, 80, 80)},
		{image.Pt(160, 160), ebiten.CursorShapeNWSEResize, image.Rect(20, 20, 90, 85)},
		{image.Pt(40, 160), ebiten.CursorShapeNESWResize, image.Rect(30, 20, 80, 85)},
		{image.Pt(160, 40), ebiten.CursorShapeNESWResize, image.Rect(20, 25, 90, 80)},
		{image.Pt(100, 100), ebiten.CursorShapeCrosshair, image.Rect(50, 50, 60, 55)},
	} {
		c := &cropSelection{rect: image.Rect(20, 20, 80, 80)}
		w.importer.cropping = c
		p := tt.point
		w.updateCrop(interaction.Input{Cursor: p, Left: interaction.Button{Clicked: true, Down: true}}, l)
		if !c.dragging || cropCursor(c.edge) != tt.cursor {
			t.Errorf("cursor at %v: %v", p, c.edge)
		}
		w.updateCrop(interaction.Input{Cursor: p.Add(image.Pt(20, 10))}, l)
		if c.dragging || c.rect != tt.want {
			t.Errorf("drag from %v got %v want %v", p, c.rect, tt.want)
		}
	}
	c := &cropSelection{rect: image.Rect(20, 20, 80, 80)}
	w.importer.cropping = c
	w.updateCrop(interaction.Input{Cursor: image.Pt(43, 38), Left: interaction.Button{Clicked: true, Down: true}}, l)
	w.updateCrop(interaction.Input{Cursor: image.Pt(243, 238), Left: interaction.Button{Down: true}}, l)
	if c.rect != image.Rect(79, 79, 80, 80) {
		t.Fatal("crossed opposite corner", c.rect)
	}
	w.updateCrop(interaction.Input{Cursor: image.Pt(-50, -50)}, l)
	if c.rect != image.Rect(0, 0, 80, 80) {
		t.Fatal("outside image", c.rect)
	}
}
