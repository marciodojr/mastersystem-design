package editor

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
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
		if !a.canApply() || a.review.Result.Recipe.Crop != image.Rect(8, 8, 16, 16) || a.number("columns") != 12 || a.number("rows") != 12 || len(a.edits) != 0 {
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
	g := w.tiles.Snapshot()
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

func TestImportToolbarAndSectionGeometry(t *testing.T) {
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		a := artImport{collapsed: make(map[string]bool)}
		checkTools := func(l importLayout, tools []string) {
			t.Helper()
			for i, id := range tools {
				r := l.controls[id]
				if l.toolbar.Format != ui.IconOnly || r.Size() != ui.IconOnly.Size() ||
					!r.In(l.toolbar.Bounds) || r != l.toolbar.CenteredButton(i, len(tools)) {
					t.Fatalf("%v: %s has incorrect toolbar bounds %v", size, id, r)
				}
			}
		}
		l := a.layout(size)
		checkTools(l, importTools)
		for _, id := range importViews {
			r := l.controls[id]
			if r.Empty() || !r.In(l.panel.Bounds) || r.Overlaps(l.grid) || r.Overlaps(l.panel.Header) ||
				l.controls["original"].Overlaps(l.controls["indexed"]) {
				t.Fatalf("%v: %s overlaps the canvas or another control", size, id)
			}
		}
		// The usual first view collapses Import info. Leave the first destination row
		// visible at default size and the complete Palette heading at minimum size.
		a.collapsed["info"] = true
		initial := a.layout(size)
		if !initial.controls["colors"].In(initial.body) || size.X == initialWidth && !initial.controls["base"].In(initial.body) {
			t.Fatalf("%v: initial inspector clips a control at the footer", size)
		}
		a.collapsed["info"] = false
		first := [...]image.Rectangle{l.summary, l.controls["name"].Sub(image.Pt(0, 23)), l.controls["palette0"], l.controls["none"]}
		last := [...]image.Rectangle{l.source, l.controls["ratio"], l.controls["sprite"], l.scene}
		for i, s := range importSections {
			header, body := l.controls[s.id], l.sections[i].Body
			if body.Min.Y != header.Max.Y || first[i].Min.Y-body.Min.Y < ui.PanelButtonGap ||
				!first[i].In(body) || !last[i].In(body) || body.Max.Y-last[i].Max.Y < ui.PanelPadding {
				t.Fatalf("%v: %s header %v and body %v do not frame %v through %v", size, s.id, header, body, first[i], last[i])
			}
			if i+1 < len(importSections) && body.Max.Y+ui.PanelButtonGap != l.controls[importSections[i+1].id].Min.Y {
				t.Fatalf("%v: %s reaches next section", size, s.id)
			}
			a.collapsed[s.id] = true
			if !a.layout(size).sections[i].Body.Empty() {
				t.Fatalf("%v: collapsed %s still has a body", size, s.id)
			}
			a.collapsed[s.id] = false
		}
		a.panel.Scroll = l.options.ContentExtent
		if end := a.layout(size); !end.scene.In(end.body) || end.scene.Overlaps(end.controls["apply"]) {
			t.Fatalf("%v: scene inaccessible above footer", size)
		}
		a.cropping = &cropSelection{}
		checkTools(a.layout(size), cropTools)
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
	click("settings")
	l := a.layout(w.Size)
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
	if len(a.edits) != 1 || a.pixelIndex(image.Point{}) != 0 {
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
	l.panel.Viewport = l.grid
	w := &workspace{importer: &artImport{sampledSource: image.NewGray(full)}}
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

func TestImportComparison(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(minWidth, minHeight)
	path := importFixture(t, w)
	w.selectArtwork(path)
	defer w.closeImport()
	a := w.importer
	l := a.layout(w.Size)
	click := func(id string) { importClick(t, w, l.controls[id].Min) }
	key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
	if a.showOriginal || !a.canApply() {
		t.Fatal("should start in Indexed", a.message)
	}
	grid, _ := a.gridBounds(l.grid)
	importClick(t, w, grid.Min)
	click("lines")
	center := l.grid.Min.Add(l.grid.Size().Div(2))
	w.updateImport(interaction.Input{Cursor: center, Primary: true, WheelY: 1})
	grid, zoom := a.gridBounds(l.grid)
	pan := a.pan
	review := a.review
	pixels := bytes.Clone(review.Grid.Pix)
	click("origins")
	if !a.showOrigins || a.review != review {
		t.Fatal("overlay must reuse the active review")
	}
	key("Space")
	if a.showOrigins {
		t.Fatal("keyboard toggle failed")
	}
	click("origins")
	if len(a.edits) != 1 || !a.hideGrid || pan == (image.Point{}) {
		t.Fatal("expected a corrected, zoomed sheet")
	}
	// Navigation must still work with the reviewed bytes after the file disappears.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	click("original")
	if !a.showOriginal || a.originalBounds(l.grid) != grid {
		t.Fatal("source does not align with the reviewed grid")
	}
	for _, id := range []string{"pencil", "pick", "erase", "reset", "lines", "origins", "grid"} {
		if a.enabled(id) {
			t.Fatal("Original enabled", id)
		}
		click(id)
	}
	click("original")
	key("Tab")
	key("Space")
	if a.showOriginal || a.focus != "indexed" || !a.enabled("grid") {
		t.Fatal("keyboard did not restore Indexed")
	}
	if a.review != review || !bytes.Equal(pixels, a.review.Grid.Pix) || len(a.edits) != 1 ||
		a.zoom != zoom || a.pan != pan || !a.showOrigins || !a.hideGrid || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("comparison changed the draft, review, viewport or project")
	}
	w.updateImport(interaction.Input{Keys: []string{"Tab"}, Shift: true})
	key("Enter")
	w.updateImport(interaction.Input{Cursor: center, Primary: true, WheelY: 1})
	if !a.showOriginal || a.zoom != zoom+2 {
		t.Fatal("zoom unavailable on Original")
	}
	w.updateImport(interaction.Input{Cursor: center, Right: interaction.Button{Clicked: true, Down: true}})
	w.updateImport(interaction.Input{Cursor: center.Add(image.Pt(8, 8)), Right: interaction.Button{Down: true}})
	w.updateImport(interaction.Input{})
	moved := a.originalBounds(l.grid)
	click("indexed")
	if b, _ := a.gridBounds(l.grid); b != moved || b == grid {
		t.Fatal("pan and zoom must follow the view")
	}
	click("cancel")
	confirmImportDiscard(t, w)
	if w.importer != nil || w.canRestore(false) || w.hasUnsavedChanges() {
		t.Fatal("cancel changed history")
	}
}

func TestImportOriginalCropAndPadding(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	l := a.layout(w.Size)
	importClick(t, w, l.controls["original"].Min)
	importClick(t, w, l.controls["native"].Min)
	w.commitCrop(image.Rect(0, 0, 9, 10))
	b, z := a.gridBounds(l.grid)
	src := a.originalBounds(l.grid)
	if src.Min != b.Min || src.Size() != image.Pt(9, 10).Mul(z) || b.Size() != image.Pt(16, 16).Mul(z) {
		t.Fatal("source stretched into padding", src, b)
	}
	clip := image.Rectangle{Min: src.Min, Max: src.Min.Add(image.Pt(z+1, 1))}
	pixels := a.originalPixels(src, clip)
	if pixels.RGBAAt(src.Min.X+z-1, src.Min.Y).R != 255 || pixels.RGBAAt(src.Min.X+z, src.Min.Y).R != 0 {
		t.Fatal("magnification blurred original pixels")
	}
	w.commitCrop(image.Rect(1, 1, 10, 11))
	if a.focus != "original" || a.originalPixels(src, clip).RGBAAt(src.Min.X, src.Min.Y).R != 0 {
		t.Fatal("source outside the crop is visible")
	}
}

func TestImportCanvasWheel(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	l := a.layout(w.Size)
	center := l.grid.Min.Add(l.grid.Size().Div(2))
	wheel := func(delta float64, shift, ctrl bool) {
		w.updateImport(interaction.Input{Cursor: center, WheelY: delta, Shift: shift, Primary: ctrl})
	}
	review := a.review
	for _, original := range []bool{false, true} {
		a.showOriginal = original
		a.zoom = 40
		a.pan = image.Pt(-30, -30)
		wheel(-1, false, false)
		if a.zoom != 40 || a.pan != image.Pt(-30, -54) {
			t.Fatal("vertical", original, a.pan, a.zoom)
		}
		wheel(-1, true, false)
		if a.zoom != 40 || a.pan != image.Pt(-54, -54) {
			t.Fatal("horizontal", original, a.pan, a.zoom)
		}
		before, z := a.gridBounds(l.grid)
		wheel(1, false, true)
		after, next := a.gridBounds(l.grid)
		if next != z+2 || center.Sub(before.Min).Div(z) != center.Sub(after.Min).Div(next) {
			t.Fatal("zoom anchor", original, before, after)
		}
	}
	importClick(t, w, l.controls["crop"].Min)
	c := a.cropping
	if c == nil {
		t.Fatal("crop unavailable")
	}
	rect := c.rect
	wheel(1, false, true)
	wheel(1, false, true)
	before := c.offset
	wheel(-1, false, false)
	wheel(-1, true, false)
	if c.zoom != 3 || c.offset != before.Add(image.Pt(24, 24)) || c.rect != rect {
		t.Fatal("crop navigation", before, c.offset, c.zoom, c.rect)
	}
	w.updateImport(interaction.Input{Keys: []string{"Escape"}})
	if a.cropping != nil || a.review != review || w.hasUnsavedChanges() || w.canRestore(false) {
		t.Fatal("view navigation changed the draft or project")
	}
}

func TestImportSwatchArrowsRevealFocus(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gotiles")
		w.Layout(size.X, size.Y)
		w.selectArtwork(importFixture(t, w))
		a := w.importer
		// Expanding the summary puts the second row below the fold.
		a.collapsed["info"] = false
		a.focus = "palette1"
		key := func(k string) { w.updateImport(interaction.Input{Keys: []string{k}}) }
		key("Tab")
		l := a.layout(size)
		if !l.controls["ink0"].In(l.body) {
			t.Fatal("Tab skipped the first visible swatch", size)
		}
		for _, step := range []struct{ key, want string }{
			{"ArrowDown", "ink8"}, {"ArrowRight", "ink9"},
			{"ArrowUp", "ink1"}, {"ArrowRight", "ink2"},
		} {
			key(step.key)
			l := a.layout(size)
			if a.focus != step.want || !l.controls[step.want].In(l.body) {
				t.Fatalf("%v: %s focused %s at %v outside %v", size, step.key, a.focus, l.controls[step.want], l.body)
			}
		}
		key("Space")
		if a.ink != 2 || a.changed() || w.hasUnsavedChanges() {
			t.Fatal("choosing ink should not edit the draft or project")
		}
		w.closeImport()
	}
}

func TestImportOutlinePreservesHoleAndInterior(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.selectArtwork(importFixture(t, w))
	defer w.closeImport()
	a := w.importer
	l := a.layout(w.Size)
	importClick(t, w, l.controls["native"].Min)
	importClick(t, w, l.controls["selectPixels"].Min)
	grid, z := a.gridBounds(l.grid)
	point := func(x, y int) image.Point { return grid.Min.Add(image.Pt(x, y).Mul(z)) }
	// A seven-pixel square straddles four tiles. Toggle its center out.
	w.updateImport(interaction.Input{Cursor: point(5, 5), Left: interaction.Button{Clicked: true, Down: true}})
	w.updateImport(interaction.Input{Cursor: point(11, 11)})
	w.updateImport(interaction.Input{Cursor: point(8, 8), Primary: true, Left: interaction.Button{Clicked: true, Down: true}})
	w.updateImport(interaction.Input{Cursor: point(8, 8), Primary: true})
	if len(a.selection) != 48 || a.selection[image.Pt(8, 8)] {
		t.Fatal("missing hole")
	}
	before := a.review
	a.ink = 7
	w.updateImport(interaction.Input{Cursor: l.controls["fillSelection"].Min, Shift: true, Left: interaction.Button{Clicked: true}})
	if len(a.edits) != 28 {
		t.Fatalf("expected 24 outer and 4 inner pixels, got %d", len(a.edits))
	}
	for _, edit := range a.edits {
		x, y := edit.X, edit.Y
		outer := x == 5 || x == 11 || y == 5 || y == 11
		inner := x == 8 && (y == 7 || y == 9) || y == 8 && (x == 7 || x == 9)
		if !a.selection[image.Pt(x, y)] || !outer && !inner || edit.Index != 7 {
			t.Fatalf("unexpected correction at %d,%d", x, y)
		}
	}
	w.restoreDraft(false)
	if !bytes.Equal(before.Grid.Pix, a.review.Grid.Pix) || len(a.selection) != 48 || w.hasUnsavedChanges() {
		t.Fatal("Undo should restore the image and keep the mask")
	}
}
