package tiles

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestOpenSelectedArtworkPalette(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	l := e.layout()
	panel := l.inspector.Inset(8)
	e.cursor = image.Pt(panel.Max.X-ui.IconOnlyButtonSize*3/2-ui.ButtonMargin, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
	var opened []int
	v.OnOpenPalette(func(slot, ink int) { opened = append(opened, slot, ink) })
	e.selectedColor = 9
	e.colors.bank = true
	e.inspect(nil, l, true, false)
	e.colors.bank = false
	e.inspect(nil, l, true, false)
	if !reflect.DeepEqual(opened, []int{1, 9, 0, 9}) {
		t.Fatal(opened)
	}
}

func TestMixedSheetBrushAndFill(t *testing.T) {
	p := tile.NewProject()
	p.Palette = [16]byte{3: 3, 4: 48}
	id, err := p.SizeSheet(0, "Mixed", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithSheetPalette(id, []int{1, 2}, 1)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.EditSheet(id, []tile.Tile{{1}, {1}, {}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	catalog := projectassets.NewPalettes(p.Palette)
	alt := [16]byte{7: 3}
	catalog.Slots[1], _ = catalog.Add("Other", alt)
	v.SetPalettes(catalog)
	v.RevealImportedSet(id)
	v.locateCell(1)
	if v.inkSlot() != 0 || v.inkRows() != 2 {
		t.Fatal("moving to a different tile switched inks")
	}
	before := v.CaptureHistory()
	if v.sheet.usage != [2]int{1, 2} {
		t.Fatal(v.sheet.usage)
	}
	v.selectedColor = 3
	for i, want := range []string{"Ink 3 matches", "Ink 3 → 7", "Ink 3 uses slot 0"} {
		if got, color, ok := v.brushFeedback(image.Pt(i*8, 0)); !ok || got != want || color != 3 {
			t.Fatal(i, got, color, ok)
		}
	}
	v.selectedColor = 4
	if _, _, ok := v.brushFeedback(image.Pt(8, 0)); ok || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("hover accepted an unavailable ink or changed artwork")
	}
	v.brushSize = 2
	if _, _, ok := v.brushFeedback(image.Pt(7, 0)); ok {
		t.Fatal("wide tip crosses into incompatible tile")
	}
	v.art.selection = image.Rect(0, 0, 8, 8)
	if _, _, ok := v.brushFeedback(image.Pt(7, 0)); !ok {
		t.Fatal("excluded neighbor must not block the tip")
	}
	v.art.selection = image.Rectangle{}
	v.brushSize = 1
	v.startStroke(image.Pt(7, 0), false)
	v.dragStroke(image.Pt(10, 0))
	v.gesture.Release()
	if !v.failed || !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != 0 || v.sheet.pixels[0][7] != 0 {
		t.Fatal("conflicting stroke left partial changes")
	}
	v.selectedColor = 3
	v.startStroke(image.Pt(7, 0), false)
	v.dragStroke(image.Pt(16, 0))
	v.gesture.Release()
	if v.sheet.pixels[0][7] != 3 || v.sheet.pixels[1][0] != 7 || v.sheet.layout.Cells[1].Palette != 1 || v.sheet.pixels[2][0] != 3 || v.sheet.layout.Cells[2].Palette != 0 || v.EditRevision() != 1 {
		t.Fatal("wrong mixed-bank stroke", v.sheet.layout.Cells, v.sheet.pixels)
	}
	v.RestoreHistory(before)
	v.art.selection = image.Rect(7, 0, 17, 1)
	v.selectedColor = 4
	v.applyPixels("fill")
	if v.sheet.pixels[0][7] != 0 || v.sheet.pixels[1][0] != 1 {
		t.Fatal("partial fill after a conflict")
	}
	v.selectedColor = 3
	v.applyPixels("fill")
	if v.sheet.pixels[1][0] != 7 || v.sheet.layout.Cells[2].Palette != 0 {
		t.Fatal("fill did not follow brush rules")
	}
	v.previewPalette(0, catalog.Slots[1])
	if v.sheetPalette(0) != alt || v.activeSet().PaletteIDs[0] != 1 {
		t.Fatal("missing non-destructive preview")
	}
	v.CancelGesture()
	if v.sheetPalette(0) != p.Palette || v.confirmDialog.Open {
		t.Fatal("cancel")
	}
}

func TestSingleBankFollowsAssignmentAndUndo(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Single", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	v.tool = "select_tiles"
	v.dispatch("select_all", v.layout())
	before := v.CaptureHistory()
	v.applySlot(1)
	v.SetAlternatePalette([16]byte{1: 42})
	if v.inkRows() != 1 || v.inkSlot() != 1 || !v.colors.secondaryBank || v.sheet.usage != [2]int{0, 2} {
		t.Fatal("one occupied slot must drive both mouse inks", v.sheet.usage)
	}
	v.RestoreHistory(before)
	if v.inkRows() != 1 || v.inkSlot() != 0 || v.colors.secondaryBank || v.sheet.usage != [2]int{2, 0} {
		t.Fatal("undo left the wrong palette visible")
	}
}
