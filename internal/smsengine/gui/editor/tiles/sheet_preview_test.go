package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetPreviewIsPerTabAndReadOnly(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Mixed", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithSheetPalette(id, []int{1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	alt := [16]byte{63, 14, 25}
	v.SetAlternatePalette(alt)
	before := v.CaptureHistory()
	v.tool = "select_tiles"
	v.dispatch("select_all", v.layout())
	selection := v.art.selection
	if v.sheetPalette(0) != p.Palette || v.sheetPalette(1) != alt || !v.showSlotControls() {
		t.Fatal("background must follow the two stored slots")
	}
	for _, size := range []image.Point{{X: 1160, Y: 820}, {X: 848, Y: 620}} {
		v.Layout(size.X, size.Y)
		l := v.layout()
		for _, room := range []bool{false, true} {
			buttons := l.previewButtons(room)
			if buttons[0].Overlaps(buttons[1]) || !buttons[0].In(l.panel.Header) || !buttons[1].In(l.panel.Header) || room && buttons[1].Overlaps(l.viewButton(0)) {
				t.Fatal("header overlap", size, buttons, l.panel.Header)
			}
		}
		click := func(i int) {
			pt := l.previewButtons(false)[i].Min.Add(image.Pt(4, 4))
			v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
			if err := v.UpdateAt(pt.X, pt.Y); err != nil {
				t.Fatal(err)
			}
			v.Events = interaction.Input{}
		}
		click(1)
		if !v.spritePreview() || v.sheetPalette(0) != alt || v.sheetPalette(1) != alt || v.inkSlot() != 1 || v.palette() != alt || v.showSlotControls() {
			t.Fatal("sprite must show palette 1 throughout")
		}
		v.applySlot(1)
		click(0)
		if v.spritePreview() || v.sheetPalette(0) != p.Palette || v.art.selection != selection || v.HasUnsavedChanges() || v.EditRevision() != 0 || !reflect.DeepEqual(before, v.CaptureHistory()) {
			t.Fatal("preview changed sheet, selection or history")
		}
	}
	v.SetSpritePreview(true)
	v.openSheet(p.Catalog.Sets[0].ID)
	if v.spritePreview() {
		t.Fatal("preview leaked into another tab")
	}
	v.openSheet(id)
	if !v.spritePreview() {
		t.Fatal("switching tabs lost preview")
	}
	v.tool = "pencil"
	v.selectedColor = 2
	v.startStroke(image.Pt(1, 1), false)
	v.gesture.Release()
	if v.sheet.pixels[0][9] != 2 || v.sheet.pixels[1][9] != 0 || v.sheet.layout.Cells[0].Palette != 0 {
		t.Fatal("sprite edit changed the background slot or neighbor")
	}
	v.RestoreHistory(before)
	if !v.spritePreview() || v.sheet.pixels[0][9] != 0 {
		t.Fatal("undo changed the preview")
	}
}

func TestSheetEraseShortcuts(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{2, 2, 1, 2, 0, 3, 4}
	v, err := NewEmbedded(p, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	key := func(name string, ctrl bool) {
		v.Events = interaction.Input{Keys: []string{name}, Primary: ctrl}
		if err := v.UpdateAt(-1, -1); err != nil {
			t.Fatal(err)
		}
		v.Events = interaction.Input{}
	}
	before := v.CaptureHistory()
	key("Delete", false)
	if v.EditRevision() != 0 || v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("unselected Delete changed the sheet")
	}
	key("W", false)
	v.startStroke(image.Point{}, false)
	v.gesture.Release()
	// A focused query owns Delete even when the sheet has erasable pixels selected.
	v.browser.sheets.query = "def"
	v.browser.sheets.search.Focus("def")
	key("A", true)
	key("Delete", false)
	if v.SheetQuery() != "" || v.art.selection.Empty() || v.EditRevision() != 0 || v.sheet.pixels[0] != p.Tiles[0] {
		t.Fatal("search Delete changed the active Wand selection or its pixels")
	}
	v.browser.sheets.search.Blur()
	key("Delete", false)
	if v.sheet.pixels[0] != (tile.Tile{0, 0, 1, 2, 0, 3, 4}) || v.EditRevision() != 1 {
		t.Fatal("wand selection", v.sheet.pixels[0])
	}
	v.RestoreHistory(before)
	key("Escape", false)
	key("E", false)
	v.startStroke(image.Point{}, false)
	v.dragStroke(image.Pt(3, 0))
	v.gesture.Release()
	if v.sheet.pixels[0] != (tile.Tile{0, 0, 0, 0, 0, 3, 4}) {
		t.Fatal("eraser", v.sheet.pixels[0])
	}
	v.browser.sheets.search.Focus("foo")
	key("A", true)
	key("Delete", false)
	if !v.art.selection.Empty() || v.sheet.pixels[0][5] != 3 {
		t.Fatal("search shortcuts leaked")
	}
	v.browser.sheets.search.Blur()
	key("A", true)
	if v.art.selection != v.art.bounds() || v.art.mask != nil {
		t.Fatal("select all")
	}
	key("Delete", false)
	if v.sheet.pixels[0] != (tile.Tile{}) {
		t.Fatal("clear full selection")
	}
}
