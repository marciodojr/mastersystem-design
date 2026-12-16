package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetStroke(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 2, Rows: 2, Optimize: true, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1, Transform: tile.FlipVertical}, {TileID: 1, Transform: tile.Rotate180}}}}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	if v.sheet == nil || v.art.bounds().Size() != image.Pt(16, 16) {
		t.Fatal("sheet not opened")
	}
	before := v.CaptureHistory()
	v.startStroke(image.Pt(6, 5), false)
	v.dragStroke(image.Pt(9, 5))
	v.cancelStroke()
	if !reflect.DeepEqual(before, v.CaptureHistory()) || v.HasUnsavedChanges() {
		t.Fatal("cancel changed project")
	}
	stroke := func() { v.startStroke(image.Pt(6, 5), false); v.dragStroke(image.Pt(9, 5)); v.gesture.Release() }
	v.tileLimit = func() int { return 0 }
	v.detachCell()
	if !v.failed || !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != 0 {
		t.Fatal("capacity rollback")
	}
	v.tileLimit = nil
	stroke()
	if v.sheet.pending == nil {
		t.Fatal("linked seam needs confirmation")
	}
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	after := v.CaptureHistory()
	if len(after.Project.Tiles) != 1 || v.EditRevision() != 1 || v.sheet.pixels[0][47] != 1 || v.sheet.pixels[1][40] != 1 || v.sheet.pixels[2][23] != 1 {
		t.Fatal("seam stroke")
	}
	v.RestoreHistory(before)
	if v.sheet == nil || v.sheet.pixels[0][47] != 0 {
		t.Fatal("undo")
	}
	v.RestoreHistory(after)
	if v.sheet == nil || v.sheet.pixels[0][47] != 1 {
		t.Fatal("redo")
	}
	v.tool = "select"
	v.Events.Shift = true
	v.startStroke(image.Pt(2, 2), false)
	v.dragStroke(image.Pt(9, 6))
	v.gesture.Release()
	if v.art.selection != image.Rect(0, 0, 16, 8) {
		t.Fatal("cell selection", v.art.selection)
	}
	v.locateCell(2)
	v.detachCell()
	v.locateCell(3)
	v.detachCell()
	v.applyPixels("copy")
	v.art.selection = image.Rect(0, 8, 16, 16)
	v.applyPixels("paste")
	if v.sheet.pixels[2] != v.sheet.pixels[0] || v.sheet.pixels[3] != v.sheet.pixels[1] {
		t.Fatal("oriented paste")
	}
	v.RestoreHistory(after)
	v.art.selection = image.Rectangle{}
	v.tool = "pencil"

	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	if !v.confirmDialog.Open || v.sheet.pending == nil {
		t.Fatal("missing impact review")
	}
	v.Events = interaction.Input{Keys: []string{"Escape"}}
	v.UpdateAt(-1, -1)
	if v.confirmDialog.Open || v.sheet.pixels[0][0] != 0 {
		t.Fatal("cancel shared")
	}
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	v.Events = interaction.Input{Keys: []string{"Enter"}}
	v.UpdateAt(-1, -1)
	if v.confirmDialog.Open || v.sheet.pixels[0][0] != 1 || v.sheet.pixels[2][56] != 1 || len(v.project.Tiles) != 1 {
		t.Fatal("shared commit")
	}
	v.locateCell(1)
	v.detachCell()
	v.startStroke(image.Pt(8, 0), false)
	v.gesture.Release()
	if v.confirmDialog.Open || len(v.project.Tiles) != 2 || v.sheet.pixels[1][0] != 1 || v.sheet.pixels[0][7] != 0 {
		t.Fatal("detach and paint")
	}
	v.startStroke(image.Pt(-1, 0), false)
	v.gesture.Release()
	if v.sheet.layout.Columns != 3 || v.sheet.pixels[0][7] != 1 {
		t.Fatal("growth")
	}
	v.RestoreHistory(after)
	if v.sheet == nil || v.sheet.layout.Columns != 2 {
		t.Fatal("restore sheet bounds")
	}
}

func TestArrangeSheetPartialRow(t *testing.T) {
	e := testArtwork(t)
	if err := e.project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	s := &e.project.Catalog.Sheets[0]
	s.Columns, s.Rows, s.Padding = 3, 2, 2
	e.openSheet(1)
	draft := *s
	e.arrangement = &draft
	e.Events = interaction.Input{Keys: []string{"Escape"}}
	e.arrangeInput()
	if e.arrangement != nil || e.editRevision != 0 {
		t.Fatal("cancelled arrange")
	}
	if e.sheet == nil || e.art.bounds().Size() != image.Pt(24, 16) || e.art.occupied(image.Pt(8, 8)) {
		t.Fatal("partial row")
	}
	e.startStroke(image.Pt(0, 8), false)
	e.dragStroke(image.Pt(23, 8))
	e.gesture.Release()
	if e.sheet.pixels[3][7] != 3 || len(e.sheet.pixels) != 6 || e.sheet.layout.Padding != 0 || e.sheet.pixels[5][7] != 3 {
		t.Fatal("stroke into padding")
	}
	e.tool = "fill"
	e.startStroke(image.Pt(7, 9), false)
	e.gesture.Release()
	if e.sheet.pixels[3][63] != 3 {
		t.Fatal("fill failed")
	}
}

func TestBlankResizeAndSparseSelection(t *testing.T) {
	e := testArtwork(t)
	enter := interaction.Input{Keys: []string{"Enter"}}
	e.Events = enter
	e.setName = &setNameEdit{name: "Sketch"}
	e.updateSetName()
	e.arrangeInput()
	if e.sheet == nil || e.art.bounds().Dx() != 64 {
		t.Fatal("blank sheet")
	}
	e.startStroke(image.Pt(0, 0), false)
	e.dragStroke(image.Pt(23, 0))
	e.gesture.Release()
	e.tool = "select_tiles"
	e.Events = interaction.Input{Primary: true}
	for _, x := range []int{1, 17} {
		e.startStroke(image.Pt(x, 1), false)
		e.gesture.Release()
	}
	if len(e.art.mask) != 2 || e.art.mask[image.Pt(1, 0)] {
		t.Fatal("selection", e.art.mask)
	}
	e.applyPixels("clear")
	if e.sheet.pixels[0][0] != 0 || e.sheet.pixels[1][0] != 3 || e.sheet.pixels[2][0] != 0 {
		t.Fatal("gap changed")
	}
	s := e.sheet.layout
	e.arrangement = &s
	s.Columns = 2
	s.Rows = 1
	e.Events = enter
	e.arrangeInput()
	if len(e.sheet.pixels) != 2 || e.sheet.pixels[1][0] != 3 || e.art.bounds().Size() != image.Pt(16, 8) {
		t.Fatal("trim")
	}
}

func TestSheetBrowserNavigation(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	second, err := p.SizeSheet(0, "Second", 4, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	p.Catalog.Sheets = append(p.Catalog.Sheets, tile.Sheet{Set: 1, Columns: 1, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}}})
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	if v.ActiveSheet() != 1 {
		t.Fatal("startup ignored catalog order")
	}
	before := v.CaptureHistory()
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		v.Layout(size.X, size.Y)
		l := v.layout()
		click := func(pt image.Point) {
			v.Events = interaction.Input{Left: interaction.Button{Down: true, Clicked: true}}
			if err := v.UpdateAt(pt.X, pt.Y); err != nil {
				t.Fatal(err)
			}
			v.Events = interaction.Input{}
			v.UpdateAt(-1, -1)
		}
		click(l.browser.Min.Add(image.Pt(245, 64)))
		if v.ActiveSheet() != second || v.art.columns != 4 {
			t.Fatal("stored sheet inaccessible", size)
		}
		click(l.viewButton(0).Min.Add(image.Pt(5, 5)))
		if v.ActiveSheet() != second {
			t.Fatal("unallocated set fell back to unrelated patterns")
		}
		click(l.setSearch().Min.Add(image.Pt(6, 8)))
		v.Events = interaction.Input{Text: []rune("def")}
		v.UpdateAt(-1, -1)
		v.Events = interaction.Input{Keys: []string{"Enter"}}
		v.UpdateAt(-1, -1)
		if v.ActiveSheet() != 1 || v.HasTextFocus() {
			t.Fatal("search did not open first match", v.browser.sheets.query)
		}
		click(l.setSearch().Min.Add(image.Pt(6, 8)))
		v.Events = interaction.Input{Keys: []string{"Escape"}}
		v.UpdateAt(-1, -1)
		if v.browser.sheets.query != "" {
			t.Fatal("search cancel")
		}

	}
	if v.EditRevision() != 0 || v.HasUnsavedChanges() || !reflect.DeepEqual(v.CaptureHistory().Project, before.Project) {
		t.Fatal("navigation edited assets")
	}
}

func TestEditorSelectionTools(t *testing.T) {
	e := testArtwork(t)
	e.tool = "select"
	e.startStroke(image.Pt(4, 4), false)
	e.dragStroke(image.Pt(2, 2))
	e.gesture.Release()
	e.Events = interaction.Input{Primary: true}
	e.startStroke(image.Pt(3, 3), false)
	e.gesture.Release()
	if len(e.art.mask) != 8 || e.selectedPixel(image.Pt(3, 3)) {
		t.Fatal("pixel toggle", e.art.mask)
	}
	e.startStroke(image.Pt(1, 1), false)
	e.cancelStroke()
	if len(e.art.mask) != 8 {
		t.Fatal("cancel lost prior selection")
	}
	e.Events = interaction.Input{}
	e.tool = "select_tiles"
	e.startStroke(image.Pt(15, 7), false)
	e.dragStroke(image.Pt(0, 0))
	e.gesture.Release()
	if e.art.mask != nil || e.art.selection != image.Rect(0, 0, 16, 8) || e.editRevision != 0 {
		t.Fatal("tile selection", e.art)
	}
}

func TestSheetSelectionReleaseCorner(t *testing.T) {
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Room", 8, 8, 0); err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.chooseSet(2)
	v.Layout(848, 620)
	l := v.layout()
	v.Events = interaction.Input{Keys: []string{"M"}, Shift: true}
	v.UpdateAt(-1, -1)
	if v.tool != "select_tiles" {
		t.Fatal(v.tool)
	}
	at := func(x, y int, down bool) {
		pt := l.content.Bounds.Min.Add(l.inset.Add(image.Pt(x, y)).Mul(l.pixelSize))
		v.Events = interaction.Input{Left: interaction.Button{Clicked: down, Down: down}}
		if err := v.UpdateAt(pt.X, pt.Y); err != nil {
			t.Fatal(err)
		}
	}
	at(27, 28, true)
	at(1, 1, false)
	if v.art.selection != image.Rect(0, 0, 32, 32) || v.EditRevision() != 0 {
		t.Fatal("missed release corner", v.art.selection)
	}
}

func TestSheetTitleGroups(t *testing.T) {
	e := editor{sheet: &sheetView{}}
	for _, name := range []string{"A", "B", "C", "D", "E", "F", "G"} {
		e.sheet.layout.Groups = append(e.sheet.layout.Groups, tile.SheetGroup{Name: name})
	}
	if got := e.sheetTitleHint("Furniture"); got != "Furniture · A, B, C, D, E, F and 1 more" {
		t.Fatal(got)
	}
}

func TestSetNameSelectAll(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	v.setName = &setNameEdit{name: "Café"}
	v.setName.field.Focus(v.setName.name)
	v.Events = interaction.Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")}
	v.updateSetName()
	if a, b := v.setName.field.Selection(); a != 0 || b != 4 || v.setName.name != "Café" {
		t.Fatal(a, b, v.setName.name)
	}
	v.Events = interaction.Input{Text: []rune("Gem")}
	v.updateSetName()
	if v.setName.name != "Gem" || v.EditRevision() != 0 {
		t.Fatal("expected draft replacement")
	}
}
