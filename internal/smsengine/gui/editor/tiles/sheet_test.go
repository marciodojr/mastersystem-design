package tiles

import (
	"image"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetStroke(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 2, Rows: 2, Optimize: true, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1, Transform: tile.FlipVertical}, {TileID: 1, Transform: tile.Rotate180}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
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
	stroke()
	if v.confirmDialog.Open || v.sheet.pending != nil {
		t.Fatal("painting must not prompt")
	}
	after := v.CaptureHistory()
	stroke()
	if v.EditRevision() != 1 || !reflect.DeepEqual(after, v.CaptureHistory()) {
		t.Fatal("retracing a sheet stroke changed revision or history")
	}
	if len(after.Project.Tiles) != 1 || v.EditRevision() != 1 || v.sheet.pixels[0][47] != 1 || v.sheet.pixels[1][40] != 1 || v.sheet.pixels[2][23] != 0 || len(v.sheet.layout.Stored) != 2 {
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
	if v.confirmDialog.Open || v.sheet.pixels[0][0] != 1 || v.sheet.pixels[2][56] != 0 || len(v.project.Tiles) != 1 || len(v.sheet.layout.Stored) != 2 {
		t.Fatal("subsequent stroke changed another occurrence or allocated another pattern")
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
	e.tool = "wand"
	e.startStroke(image.Pt(7, 9), false)
	e.gesture.Release()
	e.applyPixels("fill")
	e.gesture.Release()
	if e.sheet.pixels[3][63] != 3 {
		t.Fatal("fill failed")
	}
}

func TestNewTileSetOneClick(t *testing.T) {
	e := testArtwork(t)
	e.Layout(848, 520)
	l := e.layout()
	click := func(name string) {
		t.Helper()
		e.cursor = l.setButton(setsOps.index("new_sheet")).Min.Add(image.Pt(8, 8))
		rev := e.editRevision
		if !e.browserInput(l, true) || e.setName != nil || e.arrangement != nil || e.activeSet().Name != name || e.editRevision != rev+1 || len(e.sheet.pixels) != 768 {
			t.Fatalf("expected one-click creation of %s", name)
		}
		if e.failed || e.status != "Created "+name+" · 32 × 24 tiles." {
			t.Fatalf("creation feedback for %s: %q", name, e.status)
		}
	}
	click("Tile set 01")
	click("Tile set 02")
	if err := e.project.RenameSet(e.activeSet().ID, "TILE SET 03"); err != nil {
		t.Fatal(err)
	}
	click("Tile set 02")
	click("Tile set 04")
}

func TestBlankResizeAndSparseSelection(t *testing.T) {
	e := testArtwork(t)
	enter := interaction.Input{Keys: []string{"Enter"}}
	e.Events = enter
	e.setAction("new_sheet")
	if e.sheet == nil || e.art.bounds().Size() != image.Pt(256, 192) || len(e.sheet.pixels) != 32*24 {
		t.Fatal("expected a blank 32 × 24 tile set")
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
	v, err := NewEmbedded(p, t.TempDir(), nil)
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
		card := l.browser.Min.Add(image.Pt(245, 64))
		click(card)
		if v.ActiveSheet() != second || v.art.columns != 4 {
			t.Fatal("stored sheet inaccessible", size)
		}
		l = v.layout()
		center := l.panel.Viewport.Min.Add(l.panel.Viewport.Size().Div(2))
		v.Events = interaction.Input{Primary: true, WheelY: 1}
		if err := v.UpdateAt(center.X, center.Y); err != nil {
			t.Fatal(err)
		}
		zoom, revision := v.layout().pixelSize, v.EditRevision()
		if zoom <= l.pixelSize {
			t.Fatalf("%v: wheel did not zoom in from %d", size, l.pixelSize)
		}
		for i := 1; i <= 2; i++ {
			click(card)
			if v.ActiveSheet() != second || v.layout().pixelSize != zoom || v.EditRevision() != revision {
				t.Fatalf("%v: active card click %d gave sheet %d, zoom %d, revision %d; want %d, %d, %d",
					size, i, v.ActiveSheet(), v.layout().pixelSize, v.EditRevision(), second, zoom, revision)
			}
		}
		click(l.setSearch().Min.Add(image.Pt(6, 8)))
		v.Events = interaction.Input{Text: []rune("def")}
		v.UpdateAt(-1, -1)
		b := &v.browser.sheets
		checkEnter := func(query string) {
			t.Helper()
			for _, key := range []string{"Enter", "NumpadEnter"} {
				v.Events = interaction.Input{Keys: []string{key}}
				if err := v.UpdateAt(-1, -1); err != nil {
					t.Fatal(err)
				}
				if v.ActiveSheet() != second || !v.SearchFocused() || b.query != query || v.EditRevision() != revision {
					t.Fatalf("%s changed search or sheet for %q", key, query)
				}
			}
		}
		checkEnter("def")
		b.delay.Schedule(time.Now(), 0)
		checkEnter("def")
		if len(b.results(v.project.Catalog.Sets, revision)) != 1 {
			t.Fatal("expected one match")
		}
		v.Events = interaction.Input{Text: []rune("z")}
		v.UpdateAt(-1, -1)
		b.delay.Schedule(time.Now(), 0)
		checkEnter("defz")
		if len(b.results(v.project.Catalog.Sets, revision)) != 0 {
			t.Fatal("expected no matches")
		}
		v.Events = interaction.Input{Keys: []string{"Backspace"}}
		v.UpdateAt(-1, -1)
		b.delay.Schedule(time.Now(), 0)
		checkEnter("def")
		click(l.browser.Min.Add(image.Pt(60, 64)))
		if v.ActiveSheet() != 1 {
			t.Fatal("explicit card pick did not open sheet")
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
	v, err := NewEmbedded(p, t.TempDir(), nil)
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
	e := editor{sheet: &sheetView{layout: tile.Sheet{Columns: 1, Rows: 1, Cells: make([]tile.SheetCell, 1)}}}
	if got := e.sheetTitleHint("Furniture"); got != "Save includes 1 tile, even if blank · Furniture" {
		t.Fatal(got)
	}
	e.sheet.layout = tile.Sheet{Columns: 3, Rows: 2, Cells: make([]tile.SheetCell, 6)}
	if got := e.sheetTitleHint("Furniture"); got != "Save includes all 6 tiles, even blank ones · Furniture" {
		t.Fatal(got)
	}
	e.sheet.layout = tile.Sheet{Columns: 3, Rows: 2, Padding: 1, Cells: make([]tile.SheetCell, 5)}
	if got := e.sheetTitleHint("Furniture"); got != "5 saved tiles, including blanks · 1 padding position · Furniture" {
		t.Fatal(got)
	}
	e.sheet.layout = tile.Sheet{Columns: 4, Rows: 2, Padding: 2, Cells: make([]tile.SheetCell, 6)}
	for _, name := range []string{"A", "B", "C", "D", "E", "F", "G"} {
		e.sheet.layout.Groups = append(e.sheet.layout.Groups, tile.SheetGroup{Name: name})
	}
	if got := e.sheetTitleHint("Furniture"); got != "6 saved tiles, including blanks · 2 padding positions · Furniture · A, B, C, D, E, F and 1 more" {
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

func TestSheetFitAndMapWheelGestures(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			p := tile.NewProject()
			id, err := p.SizeSheet(0, "Gem", 1, 1, 0)
			if err != nil {
				t.Fatal(err)
			}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.Layout(size.X, size.Y)
			v.RevealImportedSet(id)
			revision := v.EditRevision()
			check := func() int {
				t.Helper()
				l := v.layout()
				view := l.panel.Viewport
				gem := image.Rect(0, 0, 8*l.pixelSize, 8*l.pixelSize).Add(l.content.Bounds.Min.Add(l.inset.Mul(l.pixelSize)))
				if !gem.In(view) || gem.Min.Add(gem.Size().Div(2)) != view.Min.Add(view.Size().Div(2)) {
					t.Fatalf("gem %v not centered in %v at %dx", gem, view, l.pixelSize)
				}
				return l.pixelSize
			}
			wheel := func(in interaction.Input) {
				t.Helper()
				area := v.layout().panel.Viewport
				center := area.Min.Add(area.Size().Div(2))
				v.Events = in
				if err := v.UpdateAt(center.X, center.Y); err != nil {
					t.Fatal(err)
				}
			}
			fit := check()
			for scale := fit + 1; scale <= 6; scale++ {
				wheel(interaction.Input{WheelY: 1, Primary: true})
				if check() != scale {
					t.Fatal("Ctrl+wheel scale", scale)
				}
			}
			before := v.layout().content.Offset
			wheel(interaction.Input{WheelY: -1})
			if got := v.layout().content.Offset; got != before.Add(image.Pt(0, 24)) {
				t.Fatal("vertical scroll", got, before)
			}
			wheel(interaction.Input{WheelY: -1, Shift: true})
			if got := v.layout(); got.content.Offset != before.Add(image.Pt(24, 24)) || got.pixelSize != 6 {
				t.Fatal("horizontal scroll", got.content.Offset)
			}
			v.dispatch("fit", v.layout())
			if check() != fit {
				t.Fatal("Fit did not reset scale")
			}
			if size.X == 848 {
				wheel(interaction.Input{WheelY: 1})
				if v.layout().content.Offset.Y != 0 {
					t.Fatal("Fit prevented manual scrolling")
				}
				v.dispatch("fit", v.layout())
				check()
			}
			if v.EditRevision() != revision || v.HasUnsavedChanges() {
				t.Fatal("navigation changed project")
			}
		})
	}
}

func TestSelectedTileSlots(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Leaves", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithSheetPalette(id, []int{2}, 1)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	v.tool = "select_tiles"
	v.Events = interaction.Input{Primary: true}
	for _, x := range []int{1, 17} {
		v.startStroke(image.Pt(x, 1), false)
		v.gesture.Release()
	}
	if count, mask := v.selectedSlots(nil); count != 2 || mask != 3 {
		t.Fatal("expected a mixed selection", count, mask)
	}
	before := v.CaptureHistory()
	if v.inkRows() != 2 {
		t.Fatal("mixed assignments need two rows even with identical palettes")
	}
	v.applySlot(1)
	after := v.CaptureHistory()
	if v.sheet.usage != [2]int{1, 2} {
		t.Fatal("slot counts", v.sheet.usage)
	}
	s, _ := after.Project.SheetFor(id)
	if s.Cells[0].Palette != 1 || s.Cells[1].Palette != 0 || s.Cells[2].Palette != 1 || len(p.Tiles) != len(after.Project.Tiles) || v.EditRevision() != 1 {
		t.Fatal("change across selection gap", s.Cells)
	}
	v.applySlot(1)
	if v.EditRevision() != 1 {
		t.Fatal("reapplying a slot is not an edit")
	}
	v.RestoreHistory(before)
	if v.sheet.layout.Cells[0].Palette != 0 || v.sheet.usage != [2]int{2, 1} {
		t.Fatal("undo")
	}
	v.RestoreHistory(after)
	if v.sheet.layout.Cells[0].Palette != 1 {
		t.Fatal("redo")
	}
}

func TestSheetGrowthAndNewSheetSlots(t *testing.T) {
	e := testArtwork(t)
	if err := e.project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	s, _ := e.project.SheetFor(1)
	s.Cells[0].Palette = 1
	e.openSheet(1)
	e.zoomStep, e.colors.scroll = 5, 90
	e.pixelOffset, e.zoomShift, e.panned = image.Pt(7, 3), image.Pt(2, 4), true
	e.arrangement = &tile.Sheet{Set: 1, Columns: s.Columns + 1, Rows: s.Rows}
	e.Events = interaction.Input{Keys: []string{"Enter"}}
	e.arrangeInput()
	if e.zoomStep != 5 || e.colors.scroll != 90 || e.pixelOffset != image.Pt(7, 3) || e.zoomShift != image.Pt(2, 4) || !e.panned {
		t.Fatal("resize reset the drawing view")
	}
	if e.arrangement != nil || e.sheet.layout.Cells[s.Columns].Palette != 1 || e.sheet.layout.Cells[1].Palette != 0 {
		t.Fatal("growth must use the active slot and preserve existing cells")
	}
	e.setAction("new_sheet")
	if e.arrangement != nil || e.sheet.layout.Set == 1 || e.sheet.layout.Cells[0].Palette != 0 {
		t.Fatal("empty sheet inherited the previous set's slot")
	}
}

func TestSetNameDraftDoesNotEnableSave(t *testing.T) {
	e := testArtwork(t)
	e.setName = &setNameEdit{name: "Draft"}
	if e.HasProjectEdits() || !e.HasUnsavedChanges() {
		t.Fatal("draft must only affect discard protection")
	}
}

func TestSheetBrowserThumbnail(t *testing.T) {
	p := tile.NewProject()
	p.Tiles = append(p.Tiles, tile.Tile{})
	p.EnsureCatalog()
	p.Palette[0], p.Palette[1] = 0, 3
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 2, Transform: tile.FlipHorizontal, Palette: 1}}}}
	p.Tiles[0][0] = 1
	p.Tiles[1][0] = 1
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	alt := p.Palette
	alt[1] = 12
	v.colors.alternate = &alt
	set := v.activeSet()
	check := func(painted bool) {
		t.Helper()
		img := v.sheetThumbnail(set)
		if img == nil || img != v.sheetThumbnail(set) {
			t.Fatal("unchanged card should reuse texture")
		}
		entry := v.browser.sheets.previews[set.ID]
		if entry.palettes != (tile.PalettePair{p.Palette, alt}) {
			t.Fatal("stale palettes")
		}
		pixels := v.sheetRaster(set, entry.palettes)
		colors := tilepreview.Colors(entry.palettes)
		for y := range 8 {
			for x := range 16 {
				ink := 0
				if y == 0 && (x == 0 || x == 15 || painted && x == 2) {
					ink = 1
				}
				if got, want := pixels.RGBAAt(x, y), colors[x/8][ink]; got != want {
					t.Fatalf("(%d,%d) got %v want %v", x, y, got, want)
				}
			}
		}
	}
	check(false)
	first, rev := v.sheetThumbnail(set), v.EditRevision()
	alt[1] = 48
	check(false)
	if v.EditRevision() != rev || first == v.sheetThumbnail(set) {
		t.Fatal("palette-only change should replace texture without editing sheet")
	}
	before := v.CaptureHistory()
	original := v.sheetThumbnail(set)
	v.startStroke(image.Pt(2, 0), false)
	v.gesture.Release()
	check(true)
	edited := v.sheetThumbnail(set)
	if edited == original {
		t.Fatal("paint reused stale texture")
	}
	v.RestoreHistory(before)
	check(false)
	if v.sheetThumbnail(set) == edited {
		t.Fatal("undo reused stale texture")
	}
}

func TestSheetInspectorActions(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Furniture", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{
		{ID: 1, Name: "Chair", Width: 1, Height: 1},
		{ID: 2, Name: "Pose", X: 1, Width: 1, Height: 1, PoseOnly: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	before := v.CaptureHistory()
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		v.Layout(size.X, size.Y)
		r := v.layout().inspector.Inset(8)
		click := func(x, y int) {
			t.Helper()
			v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
			if err := v.UpdateAt(r.Min.X+x, r.Min.Y+y); err != nil {
				t.Fatal(err)
			}
			v.Events = interaction.Input{}
		}
		groupPanel := func() ui.Expansion { return v.inspectorLayout(r).section("groups") }
		click(8, groupPanel().Header.Min.Y-r.Min.Y+10)
		if groupPanel().Content.Empty() {
			t.Fatal("Groups did not expand", size)
		}
		body := groupPanel().Content
		grid := v.groups.layout(body)
		for i := range 2 {
			pt := grid.Picture(i + 1).Min.Add(grid.Bounds.Min).Sub(r.Min)
			click(pt.X+10, pt.Y+10)
			if v.selectedRegion() != image.Rect(i, 0, i+1, 1) {
				t.Fatal("wrong thumbnail", size, i, v.selectedRegion())
			}
		}
		v.art.selection = image.Rect(16, 0, 24, 8)
		click(10, body.Min.Y-r.Min.Y+groupActionTop+10)
		if v.setName == nil || v.setName.groupAction != "newGroup" {
			t.Fatal("missing Create group dialog")
		}
		v.setName = nil
		click(8, groupPanel().Header.Min.Y-r.Min.Y+10)
		if !groupPanel().Content.Empty() || !reflect.DeepEqual(v.project, before.Project) {
			t.Fatal("collapse or browse changed the project")
		}
	}
	v.groupAction("newGroup", -1)
	v.setName.name = "Lamp"
	v.acceptGroupName(v.setName)
	groups := v.sheet.layout.Groups
	if len(groups) != 3 || groups[2].Name != "Lamp" || groups[2].Bounds() != image.Rect(2, 0, 3, 1) {
		t.Fatal("group did not use the selected tiles", groups)
	}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if len(v.sheet.layout.Groups) != 2 {
		t.Fatal("undo did not restore the group list")
	}
	v.RestoreHistory(after)
	if !reflect.DeepEqual(v.sheet.layout.Groups, groups) {
		t.Fatal("redo did not restore the new group")
	}
}

func TestPixelRectangleAcrossSheetSeam(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		start, end image.Point
		area       image.Rectangle
	}{
		{"select", image.Pt(6, 2), image.Pt(9, 5), image.Rect(6, 2, 10, 6)},
		{"select_tiles", image.Pt(2, 2), image.Pt(13, 5), image.Rect(0, 0, 16, 8)},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			checkRectangleAcrossSheetSeam(t, tc.tool, tc.start, tc.end, tc.area)
		})
	}
}

func checkRectangleAcrossSheetSeam(t *testing.T, tool string, start, end image.Point, area image.Rectangle) {
	for _, reverse := range []bool{false, true} {
		p := tile.NewProject()
		p.Tiles[0] = tile.Tile{3, 4, 5}
		p.EnsureCatalog()
		p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
		v, err := NewEmbedded(p, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Dispose()
		v.RevealImportedSet(1)
		v.Layout(848, 620)
		v.dispatch(tool, v.layout())
		before := v.CaptureHistory()
		original := [3]tile.Tile(v.sheet.pixels)
		from, to := start, end
		if reverse {
			from, to = to, from
		}
		l := v.layout()
		for i, pt := range []image.Point{from, to} {
			pos := l.content.Bounds.Min.Add(l.inset.Add(pt).Mul(l.pixelSize))
			v.Events = interaction.Input{Left: interaction.Button{Clicked: i == 0, Down: i == 0}}
			if err := v.UpdateAt(pos.X, pos.Y); err != nil {
				t.Fatal(err)
			}
		}
		v.Events = interaction.Input{}

		check := func(stage string, want [3]tile.Tile) {
			t.Helper()
			if v.art.selection != area || !reflect.DeepEqual(v.sheet.pixels, want[:]) {
				t.Fatalf("%s reverse=%t: selection %v pixels %v", stage, reverse, v.art.selection, v.sheet.pixels)
			}
		}
		check("release", original)
		want := original
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				want[x/8][8*y+x%8] = 1
			}
		}
		v.selectedColor = 1
		rev := v.EditRevision()
		v.Events = interaction.Input{Keys: []string{"Enter"}}
		if !v.toolbarInput(l, false) {
			t.Fatal("Enter did not fill")
		}
		check("fill", want)
		after := v.CaptureHistory()
		v.Events = interaction.Input{Keys: []string{"G"}}
		if !v.toolbarInput(l, false) {
			t.Fatal("G was not handled")
		}
		v.Events = interaction.Input{}
		if v.EditRevision() != rev+1 || len(v.sheet.layout.Stored) != 2 || !reflect.DeepEqual(after, v.CaptureHistory()) {
			t.Fatalf("repeat fill changed history or patterns, reverse=%t", reverse)
		}
		v.RestoreHistory(before)
		check("undo", original)
		v.RestoreHistory(after)
		check("redo", want)
	}
}

func TestCancelTileToggleDrag(t *testing.T) {
	for _, tc := range []struct {
		name string
		held bool
	}{{"Ctrl held", true}, {"Ctrl released", false}} {
		t.Run(tc.name, func(t *testing.T) {
			p := tile.NewProject()
			if _, err := p.SizeSheet(0, "Gems", 3, 1, 0); err != nil {
				t.Fatal(err)
			}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.chooseSet(2)
			v.Layout(848, 620)
			l := v.layout()
			input := func(col int, in interaction.Input) {
				t.Helper()
				pt := l.content.Bounds.Min.Add(l.inset.Add(image.Pt(col*8+3, 3)).Mul(l.pixelSize))
				v.Events = in
				if err := v.UpdateAt(pt.X, pt.Y); err != nil {
					t.Fatal(err)
				}
			}
			input(0, interaction.Input{Shift: true, Keys: []string{"M"}})
			press := interaction.Button{Clicked: true, Down: true}
			held := interaction.Button{Down: true}
			input(0, interaction.Input{Left: press})
			input(0, interaction.Input{})
			input(2, interaction.Input{Left: press, Primary: true})
			input(2, interaction.Input{Primary: true})
			input(1, interaction.Input{Left: press, Primary: true})
			input(2, interaction.Input{Left: held, Primary: true})
			if v.art.selection != image.Rect(0, 0, 16, 8) {
				t.Fatalf("preview %v", v.art.selection)
			}
			input(2, interaction.Input{Left: held, Primary: tc.held, Keys: []string{"Escape"}})
			input(2, interaction.Input{Primary: tc.held})
			if v.gesture.Active() || v.EditRevision() != 0 || v.HasUnsavedChanges() || len(v.art.mask) != 2 || !v.art.mask[image.Pt(0, 0)] || !v.art.mask[image.Pt(2, 0)] {
				t.Fatalf("cancel lost original selection %v", v.art.mask)
			}
			v.selectedColor = 3
			input(2, interaction.Input{Keys: []string{"Enter"}})
			for x := 0; x < 24; x++ {
				want := byte(3)
				if x/8 == 1 {
					want = 0
				}
				for y := 0; y < 8; y++ {
					if got := *v.region().pixel(v.paintTiles(), image.Pt(x, y)); got != want {
						t.Fatalf("pixel (%d,%d) = %d, want %d", x, y, got, want)
					}
				}
			}
		})
	}
}

func TestSheetClipboardRepeatCutAcrossSeam(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{6: 3, 7: 0}
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	v.Layout(848, 620)
	l := v.layout()
	before := v.editRevision
	want := [3]tile.Tile(v.sheet.pixels)
	source := image.Rect(6, 0, 10, 1)
	v.art.selection = source
	v.execute("tile.browser.cut", l)
	want[0][6], want[1][1] = 0, 0
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) || v.editRevision != before+1 {
		t.Fatal("cut did not clear only the selected seam")
	}
	v.toolbarShortcut(l, pressed("tile.browser.cut"))
	if v.editRevision != before+1 || v.clip.size != source.Size() || !reflect.DeepEqual(v.clip.data, []byte{3, 0, 0, 3}) {
		t.Fatalf("repeat changed clipboard or history: %+v", v.clip)
	}
	v.art.selection = image.Rect(1, 1, 5, 2)
	v.execute("tile.browser.paste", l)
	want[0][9], want[0][12] = 3, 3
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) || v.editRevision != before+2 {
		t.Fatal("paste failed or changed a neighbor")
	}
	v.art.selection = source
	v.execute("tile.browser.copy", l)
	if v.editRevision != before+2 || !reflect.DeepEqual(v.clip.data, []byte{0, 0, 0, 0}) {
		t.Fatal("explicit Copy must capture zeros without editing")
	}
}

func TestClipboardDisconnectedTiles(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{1, 2, 3}
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	v.Layout(848, 620)
	l := v.layout()
	before := v.editRevision
	original := [3]tile.Tile(v.sheet.pixels)
	v.art.selection = image.Rect(0, 0, 24, 8)
	v.art.step = 8
	v.art.mask = map[image.Point]bool{{0, 0}: true, {2, 0}: true}
	v.execute("tile.browser.copy", l)
	if v.status != "Copied 128 pixels" || v.editRevision != before {
		t.Fatal(v.status)
	}
	v.execute("tile.browser.cut", l)
	v.execute("tile.browser.cut", l)
	if [3]tile.Tile(v.sheet.pixels) != [3]tile.Tile{{}, original[1], {}} || v.editRevision != before+1 {
		t.Fatal("cut changed unselected tile or extra revision")
	}
	v.art.mask = nil
	v.execute("tile.browser.paste", l)
	if [3]tile.Tile(v.sheet.pixels) != original || v.editRevision != before+2 {
		t.Fatal("paste lost gap or flipped pixels")
	}
}

func TestPasteShapeGrowth(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	l := v.layout()
	v.paintTiles()[0] = tile.Tile{0: 1, 1: 2, 2: 3, 3: 4, 8: 5, 9: 6, 10: 7, 11: 8, 63: 9}
	v.finishPixels()
	v.art.selection = image.Rect(0, 0, 3, 2)
	v.art.step = 1
	v.art.mask = map[image.Point]bool{{0, 0}: true, {1, 0}: true, {2, 1}: true}
	v.execute("tile.browser.copy", l)
	before := v.CaptureHistory()
	// The copied pixels overlap the source. An in-place read would repeat index 1.
	v.art.selection = image.Rect(1, 0, 2, 1)
	v.art.mask = nil
	v.execute("tile.browser.paste", l)
	if got := v.paintTiles()[0]; got != (tile.Tile{0: 1, 1: 1, 2: 2, 3: 4, 8: 5, 9: 6, 10: 7, 11: 7, 63: 9}) {
		t.Fatalf("overlap or gap: %v", got)
	}
	v.RestoreHistory(before)
	v.art.selection = image.Rect(7, 7, 8, 8)
	v.art.mask = nil
	rev := v.editRevision
	v.zoomStep = 6
	v.browser.menu = "clipboard"
	v.browser.popup = image.Rect(10, 10, 176, 42)
	v.cursor = image.Pt(21, 85)
	if !v.browserInput(l, true) || v.browser.menu != "" {
		t.Fatal("menu paste")
	}
	if v.sheet.layout.Columns != 2 || v.sheet.layout.Rows != 2 || v.editRevision != rev+1 {
		t.Fatal("growth was not one edit")
	}
	if v.art.selection != image.Rect(7, 7, 10, 9) || len(v.art.mask) != 3 || !v.selectedPixel(image.Pt(9, 8)) || v.selectedPixel(image.Pt(8, 8)) {
		t.Fatal("selection lost pasted shape")
	}
	got := v.paintTiles()
	if got[0][63] != 1 || got[1][56] != 2 || got[2] != (tile.Tile{}) || got[3][1] != 7 {
		t.Fatal("wrong pasted offsets", got)
	}
	v.toolbarShortcut(v.layout(), pressed("tile.browser.paste"))
	if v.editRevision != rev+1 || v.status != "Pixels already match" {
		t.Fatal("repeat changed artwork")
	}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if len(v.paintTiles()) != 1 || v.paintTiles()[0][63] != 9 {
		t.Fatal("undo growth")
	}
	v.RestoreHistory(after)
	if v.zoomStep != 6 || len(v.paintTiles()) != 4 || v.paintTiles()[3][1] != 7 {
		t.Fatal("redo growth")
	}
}

func TestPasteTilesUsesOnlyDestinationOrigin(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{1, 2}
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	v.Layout(848, 620)
	v.art.step = 8
	v.art.selection = image.Rect(0, 0, 24, 8)
	v.art.mask = map[image.Point]bool{{0, 0}: true, {2, 0}: true}
	v.execute("tile.browser.copy", v.layout())
	// A single selected tile supplies the start of a three-tile span.
	v.art.selection = image.Rect(8, 0, 16, 8)
	v.art.mask = nil
	v.execute("tile.browser.paste", v.layout())
	if v.sheet.layout.Columns != 4 || v.sheet.layout.Rows != 1 || v.art.step != 8 ||
		!reflect.DeepEqual(v.art.mask, map[image.Point]bool{{1, 0}: true, {3, 0}: true}) {
		t.Fatal("tile selection did not follow the pasted shape")
	}
	for _, pixels := range v.paintTiles() {
		if pixels != p.Tiles[0] {
			t.Fatal("overlap, gap or growth changed a tile", pixels)
		}
	}
}

func newMirroredSheetView(t *testing.T) *View {
	t.Helper()
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Dispose)
	v.RevealImportedSet(1)
	return v
}

func TestPencilThickness(t *testing.T) {
	v := newMirroredSheetView(t)
	v.tool = "pencil"
	v.selectedColor = 3
	v.secondary = 4
	v.brushSize = 3
	before := v.CaptureHistory()
	check := func(area image.Rectangle, ink byte) {
		t.Helper()
		for y := 0; y < 8; y++ {
			for x := 0; x < 24; x++ {
				want := byte(0)
				if image.Pt(x, y).In(area) {
					want = ink
				}
				if got := v.sheet.pixels[x/8][8*y+x%8]; got != want {
					t.Fatalf("pixel %d,%d = %d, want %d", x, y, got, want)
				}
			}
		}
	}
	v.startStroke(image.Pt(7, 3), false)
	v.gesture.Release()
	check(image.Rect(6, 2, 9, 5), 3)
	after := v.CaptureHistory()
	if v.EditRevision() != 1 || len(v.sheet.layout.Stored) != 2 {
		t.Fatal("expected one edit across two cells")
	}
	v.RestoreHistory(before)
	check(image.Rectangle{}, 0)
	v.RestoreHistory(after)
	check(image.Rect(6, 2, 9, 5), 3)
	v.RestoreHistory(before)
	v.brushSize = 8
	v.startStroke(image.Pt(23, 3), false)
	v.gesture.Release()
	if v.sheet.layout.Columns != 4 || v.sheet.layout.Rows != 1 || v.sheet.pixels[3][59] != 3 || v.sheet.pixels[3][60] != 0 {
		t.Fatal("8 px tip did not grow into the adjacent tile")
	}
	v.tool = "erase"
	v.startStroke(image.Pt(22, 3), false)
	v.gesture.Release()
	if v.sheet.pixels[2] != (tile.Tile{}) || v.sheet.pixels[3][58] != 0 || v.sheet.pixels[3][59] != 3 {
		t.Fatal("Eraser did not use the same 8 px square as Pencil")
	}
	v.RestoreHistory(before)
	v.tool = "pencil"
	v.brushSize = 4
	v.startStroke(image.Pt(4, 3), true)
	v.dragStroke(image.Pt(10, 3))
	check(image.Rect(3, 2, 13, 6), 4)
	v.cancelStroke()
	check(image.Rectangle{}, 0)
	v.art.selection = image.Rect(7, 3, 10, 4)
	v.art.step = 1
	v.art.mask = map[image.Point]bool{{7, 3}: true, {9, 3}: true}
	v.startStroke(image.Pt(8, 3), false)
	v.gesture.Release()
	var want [3]tile.Tile
	want[0][31], want[1][25] = 3, 3
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) {
		t.Fatal("wide tip did not respect the selection mask")
	}
}

func TestEraserRetraceAcrossMirroredSeam(t *testing.T) {
	p := tile.NewProject()
	for i := range p.Tiles[0] {
		p.Tiles[0][i] = 1
	}
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	v.brushSize = 3
	v.dispatch("erase", v.layout())
	before := v.CaptureHistory()
	original := [3]tile.Tile(v.sheet.pixels)
	stroke := func() {
		v.startStroke(image.Pt(2, 6), false)
		v.dragStroke(image.Pt(11, 6))
	}
	stroke()
	v.cancelStroke()
	if v.HasUnsavedChanges() || !reflect.DeepEqual(original[:], v.sheet.pixels) || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("cancelled erasure changed the sheet")
	}
	stroke()
	v.gesture.Release()
	want := original
	for y := 5; y < 8; y++ {
		for x := 1; x <= 12; x++ {
			want[x/8][y*8+x%8] = 0
		}
	}
	if !reflect.DeepEqual(want[:], v.sheet.pixels) || v.EditRevision() != 1 || len(v.sheet.layout.Stored) != 2 {
		t.Fatal("expected one 3 px erasure across two occurrences")
	}
	after := v.CaptureHistory()
	stroke()
	v.gesture.Release()
	if v.EditRevision() != 1 || !reflect.DeepEqual(after, v.CaptureHistory()) {
		t.Fatal("retracing erased pixels changed history")
	}
	v.RestoreHistory(before)
	if !reflect.DeepEqual(original[:], v.sheet.pixels) {
		t.Fatal("undo left erased pixels")
	}
	v.RestoreHistory(after)
	if !reflect.DeepEqual(want[:], v.sheet.pixels) {
		t.Fatal("redo changed the erased footprint")
	}
}

func TestPickMirroredInk(t *testing.T) {
	for _, tc := range []struct {
		name               string
		right              bool
		primary, secondary byte
	}{
		{"primary", false, 4, 0},
		{"secondary", true, 1, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tile.NewProject()
			// At displayed x=2, the flipped cell reads stored x=5.
			p.Tiles[0][2*8+2] = 1
			p.Tiles[0][2*8+5] = 4
			p.EnsureCatalog()
			p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}}}}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.RevealImportedSet(1)
			v.Layout(848, 620)
			l := v.layout()
			click := func(x, y int) {
				t.Helper()
				pos := l.content.Bounds.Min.Add(l.inset.Add(image.Pt(x, y)).Mul(l.pixelSize))
				button := interaction.Button{Clicked: true, Down: true}
				if tc.right {
					v.Events.Right = button
				} else {
					v.Events.Left = button
				}
				if err := v.UpdateAt(pos.X, pos.Y); err != nil {
					t.Fatal(err)
				}
				v.Events = interaction.Input{}
				if err := v.UpdateAt(pos.X, pos.Y); err != nil {
					t.Fatal(err)
				}
			}
			v.selectedColor, v.secondary = 1, 0
			before := v.CaptureHistory()
			want := [2]tile.Tile(v.sheet.pixels)
			v.dispatch("pick", l)
			click(-2, 2)
			if v.selectedColor != 1 || v.secondary != 0 {
				t.Fatal("empty margin changed ink")
			}
			click(10, 2)
			click(10, 2)
			if v.selectedColor != tc.primary || v.secondary != tc.secondary {
				t.Fatalf("got inks %d and %d", v.selectedColor, v.secondary)
			}
			if v.EditRevision() != 0 || v.HasUnsavedChanges() || v.gesture.Active() || !reflect.DeepEqual(before, v.CaptureHistory()) {
				t.Fatal("sampling started an edit or changed history")
			}
			v.dispatch("pencil", l)
			click(3, 7)
			want[0][7*8+3] = 4
			if v.EditRevision() != 1 || !reflect.DeepEqual(v.sheet.pixels, want[:]) {
				t.Fatal("Pencil did not apply the sampled index to just the destination")
			}
		})
	}
}

func TestOutlineAroundHoleAcrossMirroredSeam(t *testing.T) {
	v := newMirroredSheetView(t)
	v.Layout(1160, 820)
	l := v.layout()
	v.dispatch("select", l)
	selectArea := func(r image.Rectangle, toggle bool) {
		v.Events = interaction.Input{Primary: toggle}
		v.startStroke(r.Min, false)
		v.dragStroke(r.Max.Sub(image.Pt(1, 1)))
		v.gesture.Release()
	}
	area := image.Rect(1, 0, 15, 8)
	selectArea(area, false)
	selectArea(image.Rect(7, 3, 9, 5), true)
	mask := maps.Clone(v.art.mask)
	if len(mask) != 108 {
		t.Fatalf("selected %d pixels, want 108", len(mask))
	}
	before := v.CaptureHistory()
	rev := v.EditRevision()
	v.selectedColor = 5
	v.Events = interaction.Input{Shift: true}
	v.actions(l, func(a tileAction, r image.Rectangle) {
		if a.id == "fill" {
			v.cursor = r.Min.Add(image.Pt(4, 4))
		}
	})
	for range 2 {
		if !v.toolbarInput(l, true) || v.EditRevision() != rev+1 {
			t.Fatal("expected a single outline edit across both clicks")
		}
		// The outer frame has 40 pixels. Only the eight direct neighbors of
		// the hole belong to the inner frame, even across the flipped seam.
		for y := 0; y < 8; y++ {
			for x := 0; x < 24; x++ {
				outer := (x == 1 || x == 14) || (x > 1 && x < 14 && (y == 0 || y == 7))
				inner := (x == 6 || x == 9) && (y == 3 || y == 4) || (x == 7 || x == 8) && (y == 2 || y == 5)
				var want byte
				if outer || inner {
					want = 5
				}
				if got := v.sheet.pixels[x/8][y*8+x%8]; got != want {
					t.Fatalf("pixel (%d,%d) = %d, want %d", x, y, got, want)
				}
			}
		}
	}
	v.Events = interaction.Input{}
	v.RestoreHistory(before)
	if !reflect.DeepEqual(before, v.CaptureHistory()) || v.art.selection != area || v.art.step != 1 || !maps.Equal(v.art.mask, mask) {
		t.Fatal("undo must restore artwork and retain the perforated selection")
	}
}

func TestDisconnectedFill(t *testing.T) {
	for _, selection := range []struct {
		tool  string
		inset int
	}{{"select", 2}, {"select_tiles", 0}} {
		for _, route := range []struct {
			name, key string
			outline   bool
		}{{"bucket", "", false}, {"G", "G", false}, {"Enter", "Enter", false}, {"Shift+click", "", true}} {
			t.Run(selection.tool+"/"+route.name, func(t *testing.T) {
				v := newMirroredSheetView(t)
				v.Layout(848, 620)
				l := v.layout()
				v.dispatch(selection.tool, l)
				for _, x := range []int{2, 18} {
					v.Events = interaction.Input{Primary: x == 18}
					v.startStroke(image.Pt(x, 2), false)
					v.dragStroke(image.Pt(x+3, 5))
					v.gesture.Release()
				}
				area, step, mask := v.art.selection, v.art.step, maps.Clone(v.art.mask)
				if mask == nil {
					t.Fatal("expected disconnected regions")
				}
				before := v.CaptureHistory()
				rev := v.EditRevision()
				v.selectedColor = 5
				v.Events = interaction.Input{Shift: route.outline}
				if route.key != "" {
					v.Events.Keys = []string{route.key}
				} else {
					v.actions(l, func(a tileAction, r image.Rectangle) {
						if a.id == "fill" {
							v.cursor = r.Min.Add(image.Pt(4, 4))
						}
					})
				}
				if !v.toolbarInput(l, route.key == "") {
					t.Fatal("Fill not handled")
				}
				// Both outer cells have the same painted square. The middle stays blank.
				var want [3]tile.Tile
				square := image.Rect(0, 0, 8, 8).Inset(selection.inset)
				for i := range want[0] {
					pt := image.Pt(i%8, i/8)
					if pt.In(square) && (!route.outline || !pt.In(square.Inset(1))) {
						want[0][i], want[2][i] = 5, 5
					}
				}
				if !reflect.DeepEqual(v.sheet.pixels, want[:]) {
					t.Fatalf("unexpected fill: %v", v.sheet.pixels)
				}
				after := v.CaptureHistory()
				if !v.toolbarInput(l, route.key == "") || v.EditRevision() != rev+1 || !reflect.DeepEqual(after, v.CaptureHistory()) {
					t.Fatal("repeat changed history")
				}
				v.Events = interaction.Input{}
				v.RestoreHistory(before)
				if v.art.selection != area || v.art.step != step || !maps.Equal(v.art.mask, mask) {
					t.Fatal("undo lost selection")
				}
				v.RestoreHistory(after)
				if v.art.selection != area || v.art.step != step || !maps.Equal(v.art.mask, mask) || !reflect.DeepEqual(v.sheet.pixels, want[:]) {
					t.Fatal("redo lost selection or filled pixels")
				}
			})
		}
	}
}

func TestLineBrush(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size       int
		right      bool
		start, end image.Point
	}{
		{"straight", 1, false, image.Pt(3, 3), image.Pt(14, 3)},
		{"reverse diagonal", 3, true, image.Pt(10, 5), image.Pt(7, 2)},
		{"single click", 2, false, image.Pt(7, 2), image.Pt(7, 2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tile.NewProject()
			p.EnsureCatalog()
			p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.RevealImportedSet(1)
			v.tileSelection = true
			v.brushSize, v.selectedColor, v.secondary = tc.size, 3, 5
			v.execute("tile.editor.line", v.layout())
			before := v.CaptureHistory()
			v.startStroke(tc.start, tc.right)
			v.dragStroke(image.Pt(28, 3))
			v.cancelStroke()
			if !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != 0 {
				t.Fatal("cancel")
			}
			v.startStroke(tc.start, tc.right)
			v.dragStroke(image.Pt(28, 3))
			v.dragStroke(tc.end)
			want := make([]tile.Tile, 3)
			ink := byte(3)
			if tc.right {
				ink = 5
			}
			for x := min(tc.start.X, tc.end.X); x <= max(tc.start.X, tc.end.X); x++ {
				y := tc.start.Y
				if tc.start.Y != tc.end.Y {
					y = x - 5
				}
				for dx := range tc.size {
					for dy := range tc.size {
						px, py := x+dx-(tc.size-1)/2, y+dy-(tc.size-1)/2
						want[px/8][py*8+px%8] = ink
					}
				}
			}
			if !reflect.DeepEqual(want, v.sheet.pixels) || v.EditRevision() != 0 {
				t.Fatal("preview")
			}
			v.gesture.Release()
			if !reflect.DeepEqual(want, v.sheet.pixels) || v.EditRevision() != 1 || !v.art.selection.Empty() || v.project.Tiles[0] != (tile.Tile{}) {
				t.Fatal("commit")
			}
			after := v.CaptureHistory()
			v.RestoreHistory(before)
			if !reflect.DeepEqual(before, v.CaptureHistory()) {
				t.Fatal("undo")
			}
			v.RestoreHistory(after)
			if !reflect.DeepEqual(want, v.sheet.pixels) {
				t.Fatal("redo")
			}
		})
	}
}

func TestWandAfterTileSelection(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{2, 2, 0, 0, 0, 0, 0, 0, 0, 0, 2}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	l := v.layout()
	v.execute("tile.editor.select_tiles", l)
	v.startStroke(image.Point{}, false)
	v.gesture.Release()
	if v.art.step != 8 || v.art.selection.Empty() {
		t.Fatal("expected a tile")
	}
	v.execute("tile.editor.wand", l)
	if v.tileSelection || !v.art.selection.Empty() || v.commands.Enabled("tile.editor.fill") {
		t.Fatal("stale tile selection")
	}
	v.startStroke(image.Point{}, false)
	v.gesture.Release()
	if v.art.step != 1 || v.art.selection != image.Rect(0, 0, 2, 1) {
		t.Fatal(v.art.selection)
	}
	v.Events = interaction.Input{Primary: true}
	v.startStroke(image.Pt(2, 1), false)
	v.gesture.Release()
	if len(v.art.mask) != 3 || v.EditRevision() != 0 {
		t.Fatal(v.art.mask)
	}
	v.startStroke(image.Pt(2, 1), false)
	v.gesture.Release()
	v.selectedColor = 5
	v.applyPixels("fill")
	if v.sheet.pixels[0] != (tile.Tile{5, 5, 0, 0, 0, 0, 0, 0, 0, 0, 2}) || v.EditRevision() != 1 {
		t.Fatal(v.sheet.pixels)
	}
}

func TestSparsePixelMoveAcrossMirroredSeam(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0] = tile.Tile{5: 1, 6: 2, 7: 3, 8: 4, 9: 4, 10: 4, 11: 4, 12: 4, 13: 4}
	p.EnsureCatalog()
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal}, {TileID: 1}}}}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(1)
	v.Layout(848, 620)
	l := v.layout()
	before := v.editRevision
	want := [3]tile.Tile(v.sheet.pixels)
	v.execute("tile.editor.select", l)
	v.startStroke(image.Pt(10, 0), false)
	v.dragStroke(image.Pt(5, 0))
	v.gesture.Release()
	v.Events = interaction.Input{Primary: true}
	v.startStroke(image.Pt(7, 0), false)
	v.gesture.Release()
	v.Events = interaction.Input{}
	v.execute("tile.browser.copy", l)
	if v.status != "Copied 5 pixels" || v.editRevision != before {
		t.Fatalf("copy: %q, revision %d", v.status, v.editRevision)
	}
	v.execute("tile.editor.clear", l)
	want[0][5], want[0][6] = 0, 0
	want[1][0], want[1][1], want[1][2] = 0, 0, 0
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) || v.editRevision != before+1 {
		t.Fatal("clear must retain the excluded pixel and commit once")
	}
	v.startStroke(image.Pt(16, 1), false)
	v.gesture.Release()
	v.execute("tile.browser.paste", l)
	copy(want[2][8:14], []byte{1, 2, 4, 3, 2, 1})
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) || v.editRevision != before+2 || v.selectedPixel(image.Pt(18, 1)) {
		t.Fatal("paste must preserve displayed order and the gap in one revision")
	}
}

func TestFlipHorizontalAcrossMirroredSeam(t *testing.T) {
	v := newMirroredSheetView(t)
	v.project.Tiles[0] = tile.Tile{2: 1, 22: 3, 63: 2}
	v.reloadSheet()
	// Across x=5…12, x=6 and its mirrored occurrence at x=9 move to x=11 and x=8.
	want := [3]tile.Tile(v.sheet.pixels)
	want[0][22], want[1][17] = 0, 0
	want[1][16], want[1][19] = 3, 3
	checkFlipAcrossSeam(t, v, "tile.editor.flip_horizontal", image.Pt(5, 1), image.Pt(12, 3), want)
}

func TestFlipVerticalAcrossMirroredSeam(t *testing.T) {
	v := newMirroredSheetView(t)
	sheet := &v.project.Catalog.Sheets[0]
	sheet.Columns, sheet.Rows = 1, 3
	sheet.Cells[1].Transform = tile.FlipVertical
	v.project.Tiles[0] = tile.Tile{16: 1, 50: 3, 63: 2}
	v.reloadSheet()
	// Across y=5…12, y=6 and its mirrored occurrence at y=9 move to y=11 and y=8.
	want := [3]tile.Tile(v.sheet.pixels)
	want[0][50], want[1][10] = 0, 0
	want[1][2], want[1][26] = 3, 3
	checkFlipAcrossSeam(t, v, "tile.editor.flip_vertical", image.Pt(1, 5), image.Pt(3, 12), want)
}

func checkFlipAcrossSeam(t *testing.T, v *View, command string, start, end image.Point, want [3]tile.Tile) {
	t.Helper()
	v.Layout(848, 620)
	l := v.layout()
	flip := func() { v.execute(command, l) }
	before := [3]tile.Tile(v.sheet.pixels)
	revision := v.editRevision
	v.tool = "select"
	v.startStroke(start, false)
	v.dragStroke(end)
	flip()
	if v.editRevision != revision {
		t.Fatal("flip committed during selection drag")
	}
	v.gesture.Release()

	flip()
	if !reflect.DeepEqual(v.sheet.pixels, want[:]) || v.editRevision != revision+1 {
		t.Fatalf("first flip changed the wrong displayed pixels or revision: %v, revision %d", v.sheet.pixels, v.editRevision)
	}
	flip()
	if !reflect.DeepEqual(v.sheet.pixels, before[:]) || v.editRevision != revision+2 {
		t.Fatal("second flip must restore all displayed pixels in one more revision")
	}
}

func TestRotateLeftDirectionAndHistory(t *testing.T) {
	checkRotationDirectionAndHistory(t, "tile.editor.rotate_left",
		tile.Tile{48: 2, 9: 3, 61: 5}, tile.Tile{8: 2, 49: 3, 5: 5})
}

func TestRotateRightDirectionAndHistory(t *testing.T) {
	checkRotationDirectionAndHistory(t, "tile.editor.rotate_right",
		tile.Tile{15: 2, 54: 3, 2: 5}, tile.Tile{55: 2, 14: 3, 58: 5})
}

func checkRotationDirectionAndHistory(t *testing.T, command string, whole, mirrored tile.Tile) {
	t.Helper()
	for _, tc := range []struct {
		name  string
		cell  int
		first tile.Tile
	}{
		{"whole tile set", 0, whole},
		{"mirrored selection", 1, mirrored},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newMirroredSheetView(t)
			if tc.cell == 0 {
				s := &v.project.Catalog.Sheets[0]
				s.Columns = 1
				s.Cells = s.Cells[:1]
			}
			v.project.Tiles[0] = tile.Tile{1: 2, 14: 3, 40: 5}
			v.reloadSheet()
			v.Layout(848, 620)
			l := v.layout()
			rotate := func() { v.execute(command, l) }
			rev := v.editRevision
			before := slices.Clone(v.sheet.pixels)
			if tc.cell == 1 {
				v.tool = "select"
				v.startStroke(image.Pt(8, 0), false)
				v.dragStroke(image.Pt(15, 7))
				rotate()
				if v.editRevision != rev {
					t.Fatal("rotation committed during selection drag")
				}
				v.gesture.Release()
			}
			want := slices.Clone(before)
			want[tc.cell] = tc.first
			for turn := 1; turn <= 4; turn++ {
				rotate()
				if v.editRevision != rev+uint64(turn) {
					t.Fatalf("turn %d must commit exactly once", turn)
				}
				if turn == 1 && !slices.Equal(v.sheet.pixels, want) {
					t.Fatalf("%s first turn: got %v, want %v", command, v.sheet.pixels, want)
				}
			}
			if !slices.Equal(v.sheet.pixels, before) {
				t.Fatal("four turns must restore the displayed pixels")
			}
		})
	}
}

func TestShiftWrapAcrossMirroredSeam(t *testing.T) {
	v := newMirroredSheetView(t)
	v.project.Tiles[0] = tile.Tile{5: 1, 6: 2, 7: 3, 13: 4, 14: 5, 15: 6, 60: 7}
	v.reloadSheet()
	v.Layout(848, 620)
	l := v.layout()
	shift := func() { v.execute("tile.editor.shift", l) }
	rev := v.editRevision
	before := slices.Clone(v.sheet.pixels)
	v.tool = "select"
	v.startStroke(image.Pt(5, 0), false)
	v.dragStroke(image.Pt(9, 1))
	shift()
	if v.editRevision != rev || !slices.Equal(before, v.sheet.pixels) {
		t.Fatal("shift committed during selection drag")
	}
	v.gesture.Release()

	// The reflected second cell completes rows 1 2 3 3 2 and 4 5 6 6 5.
	want := slices.Clone(before)
	copy(want[0][5:8], []byte{2, 1, 2})
	copy(want[0][13:16], []byte{5, 4, 5})
	copy(want[1][0:2], []byte{3, 3})
	copy(want[1][8:10], []byte{6, 6})
	for i := 1; i <= 5; i++ {
		shift()
		if i == 1 && !slices.Equal(want, v.sheet.pixels) {
			t.Fatalf("rows must wrap independently: got %v, want %v", v.sheet.pixels, want)
		}
		if v.editRevision != rev+uint64(i) {
			t.Fatalf("shift %d must commit exactly once", i)
		}
	}
	if !slices.Equal(before, v.sheet.pixels) {
		t.Fatal("five shifts must restore every displayed pixel")
	}
	v.startStroke(image.Pt(5, 0), false)
	v.dragStroke(image.Pt(5, 1))
	v.gesture.Release()
	shift()
	if v.editRevision != rev+5 || !slices.Equal(before, v.sheet.pixels) {
		t.Fatal("a one-column shift must leave pixels and history unchanged")
	}
}

func TestSelectAllAfterSearchEscape(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		step       int
		dimensions string
	}{{"select", 1, "24 × 8 pixels"}, {"select_tiles", tile.Side, "3 × 1 tiles"}} {
		t.Run(tc.tool, func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(848, 620)
			l := v.layout()
			v.tool = tc.tool
			rev := v.editRevision
			v.startStroke(image.Pt(1, 1), false)
			if v.commands.Enabled("tile.editor.select_all") {
				t.Fatal("enabled during drag")
			}
			v.gesture.Release()
			search := l.setSearch().Min.Add(image.Pt(10, 10))
			card := l.browser.Min.Add(image.Pt(30, 60))
			update := func(pt image.Point, in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(pt.X, pt.Y); err != nil {
					t.Fatal(err)
				}
			}
			all := interaction.Input{Primary: true, Keys: []string{"A"}}
			for _, pt := range []image.Point{search, card} {
				v.art.selection = image.Rect(0, 0, 3*tc.step, tc.step)
				v.art.step = tc.step
				v.art.mask = map[image.Point]bool{{0, 0}: true, {2, 0}: true}
				update(search, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				update(search, interaction.Input{Text: []rune("def")})
				update(search, all)
				b := &v.browser.sheets
				if a, z := b.search.Selection(); a != 0 || z != 3 || v.commands.Enabled("tile.editor.select_all") || len(v.art.mask) != 2 {
					t.Fatal("focused shortcut must select only the query")
				}
				update(search, interaction.Input{Keys: []string{"Escape"}})
				if v.HasTextFocus() || b.query != "" {
					t.Fatal("Escape did not clear and blur Search")
				}
				want := interaction.Shortcut("tile.editor.select_all").Hint("Select all " + tc.dimensions)
				if got := v.selectAllHint(); got != want {
					t.Fatalf("hint %q, want %q", got, want)
				}
				update(pt, all)
				if v.art.selection != image.Rect(0, 0, 24, 8) || v.art.step != tc.step || v.art.mask != nil || v.editRevision != rev || v.HasUnsavedChanges() {
					t.Fatalf("select all over %v: selection %v step %d mask %v revision %d", pt, v.art.selection, v.art.step, v.art.mask, v.editRevision)
				}
			}
		})
	}
}

func newSheetZoomView(t *testing.T, size image.Point) (*View, func(image.Point, interaction.Input)) {
	t.Helper()
	v := newMirroredSheetView(t)
	v.Layout(size.X, size.Y)
	v.tool, v.selectedColor = "pencil", 3
	update := func(p image.Point, in interaction.Input) {
		t.Helper()
		v.Events = in
		if err := v.UpdateAt(p.X, p.Y); err != nil {
			t.Fatal(err)
		}
	}

	l := v.layout()
	center := l.panel.Viewport.Min.Add(l.panel.Viewport.Size().Div(2))
	for i := 0; i < 5; i++ {
		update(center, interaction.Input{Primary: true, WheelY: 1})
	}
	return v, update
}

func TestSheetZoomOutShortcut(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			v, update := newSheetZoomView(t, size)
			minus := interaction.Input{Keys: []string{"Minus"}}
			l := v.layout()
			center := l.panel.Viewport.Min.Add(l.panel.Viewport.Size().Div(2))

			rev := v.EditRevision()
			v.browser.sheets.search.Focus("")
			update(center, minus)
			v.browser.sheets.search.Blur()
			if v.layout().pixelSize != l.pixelSize {
				t.Fatal("Minus escaped focused Search")
			}
			update(l.browser.Min.Add(image.Pt(40, 60)), minus)
			if v.browser.sheets.zoom != -1 || v.layout().pixelSize != l.pixelSize {
				t.Fatal("Minus over a card should shrink only the browser previews")
			}

			zoom := func(cell image.Point, key string) image.Point {
				t.Helper()
				before := v.layout()
				p := before.content.Bounds.Min.Add(before.inset.Add(cell).Mul(before.pixelSize)).Add(image.Pt(1, 1))
				update(p, interaction.Input{Keys: []string{key}})
				after := v.layout()
				if got, ok := after.cell(p); !ok || got != cell || after.pixelSize != before.pixelSize-1 {
					t.Fatalf("%s at %v landed on %v at scale %d", key, cell, got, after.pixelSize)
				}
				return p
			}
			zoom(image.Pt(20, 5), "Minus")
			p := zoom(image.Pt(9, 2), "NumpadSubtract")
			if v.EditRevision() != rev || v.HasUnsavedChanges() {
				t.Fatal("zoom changed the drawing")
			}
			update(p, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			if v.commands.Enabled("tile.editor.minus") {
				t.Fatal("zoom enabled during a stroke")
			}
			update(p, interaction.Input{})
			var want [3]tile.Tile
			want[1][2*tile.Side+1] = 3
			if !slices.Equal(v.sheet.pixels, want[:]) || v.EditRevision() != rev+1 {
				t.Fatal("painting after zoom must change only the targeted mirrored pixel")
			}
			before := v.layout()
			cell, _ := before.cell(center)
			update(image.Pt(-1, -1), minus)
			if got, ok := v.layout().cell(center); !ok || got != cell || v.layout().pixelSize != before.pixelSize-1 {
				t.Fatal("outside the canvas Minus should keep the center fixed")
			}
			for i := 0; i < 8; i++ {
				update(center, minus)
			}
			if v.layout().pixelSize != 1 || v.EditRevision() != rev+1 {
				t.Fatal("repeated Minus should stop at 1× without adding edits")
			}
		})
	}
}

func TestSheetZoomInShortcuts(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		for name, input := range map[string]interaction.Input{
			"Equal":       {Keys: []string{"Equal"}},
			"Shift+Equal": {Keys: []string{"Equal"}, Shift: true},
			"NumpadAdd":   {Keys: []string{"NumpadAdd"}},
		} {
			t.Run(size.String()+"/"+name, func(t *testing.T) {
				v, update := newSheetZoomView(t, size)
				rev := v.EditRevision()
				l := v.layout()
				target := image.Pt(20, 5)
				p := l.content.Bounds.Min.Add(l.inset.Add(target).Mul(l.pixelSize)).Add(image.Pt(l.pixelSize/2, l.pixelSize/2))
				v.browser.sheets.search.Focus("")
				update(p, input)
				v.browser.sheets.search.Blur()
				if v.layout().pixelSize != l.pixelSize {
					t.Fatal("zoom escaped focused Search")
				}
				update(l.browser.Min.Add(image.Pt(40, 60)), input)
				if v.browser.sheets.zoom != 1 || v.layout().pixelSize != l.pixelSize {
					t.Fatal("zoom over a card should enlarge only the previews")
				}

				update(p, input)
				if cell, ok := v.layout().cell(p); !ok || cell != target || v.layout().pixelSize != l.pixelSize+1 {
					t.Fatalf("zoom moved the target from %v to %v or missed a step", target, cell)
				}
				update(p, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				update(p, interaction.Input{})
				var want [3]tile.Tile
				want[2][5*tile.Side+4] = 3
				if !slices.Equal(v.sheet.pixels, want[:]) || v.EditRevision() != rev+1 {
					t.Fatal("stationary click must paint only (20,5) in the third cell")
				}

				for i := 0; i < 40; i++ {
					before := v.layout().pixelSize
					update(p, input)
					if got, want := v.layout().pixelSize, min(160, before+max(1, before/8)); got != want {
						t.Fatalf("press %d changed %d× to %d×, want %d×", i+1, before, got, want)
					}
				}
				if v.layout().pixelSize != 160 || v.EditRevision() != rev+1 {
					t.Fatal("zoom must stop at 160× without adding edits")
				}
			})
		}
	}
}

func TestSheetPixelGridEdgeStroke(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		for _, grid := range []string{"visible", "hidden"} {
			t.Run(size.String()+"/"+grid, func(t *testing.T) {
				area := size.Sub(image.Pt(0, ui.ApplicationToolbarHeight+ui.StatusBarHeight))
				v, update := newSheetZoomView(t, area)
				viewport := v.layout().panel.Viewport
				center := viewport.Min.Add(viewport.Size().Div(2))
				for i := 0; i < 20 && v.layout().pixelSize < 20; i++ {
					update(center, interaction.Input{Primary: true, WheelY: 1})
				}
				l := v.layout()
				if l.pixelSize != 20 || !l.pixelGridAvailable() {
					t.Fatal("expected the pixel grid at 20×")
				}
				rev := v.EditRevision()
				if grid == "hidden" {
					v.dispatch("grid", l)
				}
				if v.gridHidden != (grid == "hidden") {
					t.Fatal("unexpected grid visibility")
				}

				// The guide is the first screen pixel of column 10 in the mirrored cell.
				guide := l.content.Bounds.Min.Add(l.inset.Add(image.Pt(10, 2)).Mul(l.pixelSize))
				guide.Y += l.pixelSize / 2
				left := guide.Sub(image.Pt(1, 0))
				if cell, ok := l.cell(left); !ok || cell != image.Pt(9, 2) {
					t.Fatalf("just left of the guide mapped to %v", cell)
				}
				down := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
				drag := interaction.Input{Left: interaction.Button{Down: true}}
				delta := image.Pt(0, 3*l.pixelSize)
				before := slices.Clone(v.sheet.pixels)
				update(left, down)
				update(left.Add(delta), drag)
				if v.sheet.pixels[1][2*tile.Side+1] != v.selectedColor {
					t.Fatal("stroke just left of the guide must preview in column 9")
				}
				if v.commands.Enabled("tile.editor.grid") {
					t.Fatal("grid toggle enabled during a stroke")
				}
				update(left.Add(delta), interaction.Input{Keys: []string{"Escape"}})
				if !slices.Equal(v.sheet.pixels, before) || v.EditRevision() != rev || v.HasUnsavedChanges() {
					t.Fatal("Escape must restore the pixels without committing the stroke")
				}

				update(guide, down)
				update(guide.Add(delta), drag)
				update(guide.Add(delta), interaction.Input{})
				want := before
				for y := 2; y <= 5; y++ {
					want[1][y*tile.Side+2] = v.selectedColor
				}
				if !slices.Equal(v.sheet.pixels, want) || v.EditRevision() != rev+1 {
					t.Fatal("guide stroke must change only column 10, rows 2–5, in one revision")
				}
			})
		}
	}
}

func TestSheetPencilAcrossMirroredBoundary(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		for _, boundaries := range []string{"visible", "hidden"} {
			t.Run(size.String()+"/"+boundaries, func(t *testing.T) {
				area := size.Sub(image.Pt(0, ui.ApplicationToolbarHeight+ui.StatusBarHeight))
				v, update := newSheetZoomView(t, area)
				l := v.layout()
				rev := v.EditRevision()
				if boundaries == "hidden" {
					v.dispatch("edges", l)
				}
				if !l.tileBoundariesAvailable() || v.edgesHidden != (boundaries == "hidden") {
					t.Fatal("unexpected tile boundary visibility")
				}

				// The middle cell is a flipped copy of the first. The third shares its source.
				seam := l.content.Bounds.Min.Add(l.inset.Add(image.Pt(8, 2)).Mul(l.pixelSize))
				seam.Y += l.pixelSize / 2
				if cell, ok := l.cell(seam.Sub(image.Pt(1, 0))); !ok || cell != image.Pt(7, 2) {
					t.Fatalf("just left of the seam mapped to %v", cell)
				}
				start := seam.Sub(image.Pt(2*l.pixelSize, 0))
				end := seam.Add(image.Pt(l.pixelSize, 0))
				down := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
				drag := interaction.Input{Left: interaction.Button{Down: true}}
				before := slices.Clone(v.sheet.pixels)
				update(start, down)
				update(seam, drag)
				if v.sheet.pixels[1][2*tile.Side] != v.selectedColor || v.commands.Enabled("tile.editor.edges") {
					t.Fatal("drag must reach the mirrored cell and block boundary toggles")
				}
				update(seam, interaction.Input{Keys: []string{"Escape"}})
				if !slices.Equal(v.sheet.pixels, before) || v.EditRevision() != rev || v.HasUnsavedChanges() {
					t.Fatal("Escape must restore both sides of the seam without an edit")
				}

				update(start, down)
				update(end, drag)
				update(end, interaction.Input{})
				want := before
				for x := 6; x <= 9; x++ {
					want[x/tile.Side][2*tile.Side+x%tile.Side] = v.selectedColor
				}
				if !slices.Equal(v.sheet.pixels, want) || v.EditRevision() != rev+1 {
					t.Fatal("one stroke must change only columns 6–9 of row 2 in one revision")
				}
				v.reloadSheet()
				if !slices.Equal(v.sheet.pixels, want) {
					t.Fatal("reloading must preserve both halves and the untouched third copy")
				}
			})
		}
	}
}

func TestPasteShortcutDetachedZeroGrowsRow(t *testing.T) {
	v := newMirroredSheetView(t)
	v.project.Tiles[0] = tile.Tile{29: 2, 30: 3, 31: 5, 63: 4}
	v.reloadSheet()
	v.Layout(848, 620)
	shortcut := func(key string) {
		v.Events = interaction.Input{Primary: true, Keys: []string{key}}
		v.UpdateAt(-1, -1)
	}
	rev := v.editRevision
	v.art.step = 1
	v.art.selection = image.Rect(5, 3, 11, 6)
	v.art.mask = map[image.Point]bool{
		{5, 3}: true, {6, 3}: true, {8, 3}: true, {9, 3}: true, {10, 3}: true,
		{5, 5}: true, // Only this zero reaches the new row.
	}
	shortcut("V")
	if v.status != "Copy pixels or tiles first" || v.failed {
		t.Fatal(v.status)
	}
	shortcut("C")
	v.art.selection = image.Rectangle{}
	v.art.mask = nil
	shortcut("V")
	if v.status != "Select where to paste" || v.failed || v.editRevision != rev {
		t.Fatalf("missing destination: %q, revision %d", v.status, v.editRevision)
	}
	v.art.selection = image.Rect(21, 7, 22, 8)
	before := v.CaptureHistory()
	shortcut("V")
	shortcut("V")
	if v.sheet.layout.Columns != 4 || v.sheet.layout.Rows != 2 || v.editRevision != rev+1 || v.status != "Pixels already match" {
		t.Fatalf("expected one growth edit and a no-op, got %q", v.status)
	}
	got := v.paintTiles()
	if got[2][61] != 2 || got[2][62] != 3 || got[2][63] != 4 || got[3] != (tile.Tile{56: 5, 57: 3, 58: 2}) {
		t.Fatal("paste lost the gap or changed the mirrored snapshot", got)
	}
	for _, cell := range got[4:] {
		if cell != (tile.Tile{}) {
			t.Fatal("expected a blank second row")
		}
	}
	if len(v.art.mask) != 6 || v.selectedPixel(image.Pt(23, 7)) || !v.selectedPixel(image.Pt(21, 9)) {
		t.Fatal("selection lost the gap or detached zero")
	}
	v.RestoreHistory(before)
	if v.sheet.layout.Columns != 3 || v.sheet.layout.Rows != 1 || v.paintTiles()[2] != v.project.Tiles[0] {
		t.Fatal("undo did not restore original sheet and pixels")
	}
}

func TestSheetWheelZoomRoundTrip(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			v, update := newSheetZoomView(t, size)
			rev := v.EditRevision()
			for _, target := range []image.Point{{20, 4}, {3, 5}} {
				start := v.layout()
				z := start.pixelSize
				cursor := start.content.Bounds.Min.Add(start.inset.Add(target).Mul(z)).Add(image.Pt(z/2, z/2))
				for cycle := 0; cycle < 10; cycle++ {
					for _, delta := range []float64{1, 1, -1, -1} {
						before := v.layout().pixelSize
						update(cursor, interaction.Input{Primary: true, WheelY: delta})
						if after := v.layout().pixelSize; (after-before)*int(delta) <= 0 {
							t.Fatalf("wheel %v: zoom changed from %d to %d", delta, before, after)
						}
						if p, ok := v.layout().cell(cursor); !ok || p != target {
							t.Fatalf("cycle %d: pointer moved from %v to %v", cycle, target, p)
						}
					}
					if got := v.layout().content.Bounds; got != start.content.Bounds {
						t.Fatalf("cycle %d: bounds moved from %v to %v", cycle, start.content.Bounds, got)
					}
				}
			}
			if v.EditRevision() != rev {
				t.Fatal("wheel zoom edited the sheet")
			}
		})
	}
}

func TestCancelShiftRangeSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		held bool
	}{{"Shift held", true}, {"Shift released", false}} {
		t.Run(tc.name, func(t *testing.T) {
			v, send := newSheetZoomView(t, image.Pt(848, 620))
			l := v.layout()
			point := func(x int) image.Point {
				return l.content.Bounds.Min.Add(l.inset.Add(image.Pt(x, 3)).Mul(l.pixelSize))
			}
			press := interaction.Button{Clicked: true, Down: true}
			hold := interaction.Button{Down: true}
			send(point(2), interaction.Input{Keys: []string{"M"}})
			send(point(2), interaction.Input{Left: press})
			send(point(2), interaction.Input{})
			send(point(10), interaction.Input{Left: press, Shift: true})
			send(point(19), interaction.Input{Left: hold, Shift: true})
			if v.art.selection != image.Rect(8, 0, 24, 8) || v.tool != "select_tiles" {
				t.Fatalf("expected two-tile preview, got %v with %s", v.art.selection, v.tool)
			}
			send(point(19), interaction.Input{Left: hold, Shift: tc.held, Keys: []string{"Escape"}})
			if v.gesture.Active() || v.tool != "select" || v.tileSelection || v.art.step != 1 || v.art.selection != image.Rect(2, 3, 3, 4) {
				t.Fatalf("Escape left tool %s, step %d, selection %v", v.tool, v.art.step, v.art.selection)
			}
			send(point(14), interaction.Input{Left: hold})
			send(point(14), interaction.Input{})
			if v.art.selection != image.Rect(2, 3, 3, 4) {
				t.Fatal("release replaced the restored selection")
			}
			send(point(17), interaction.Input{Left: press})
			send(point(17), interaction.Input{})
			if v.art.selection != image.Rect(17, 3, 18, 4) || v.HasUnsavedChanges() || v.EditRevision() != 0 {
				t.Fatal("next click must select a single pixel without editing artwork")
			}
		})
	}
}

func TestSheetClipboardRoutes(t *testing.T) {
	for _, tool := range []string{"select", "select_tiles"} {
		for _, route := range []string{"menu", "shortcut"} {
			t.Run(tool+"/"+route, func(t *testing.T) {
				v, send := newSheetZoomView(t, image.Pt(848, 620))
				v.project.Tiles[0] = tile.Tile{0: 1, 1: 2, 8: 3, 9: 4, 63: 5}
				v.reloadSheet()
				v.dispatch(tool, v.layout())
				original := [3]tile.Tile(v.paintTiles())
				run := func(op, key string) {
					t.Helper()
					if route == "shortcut" {
						send(image.Point{}, interaction.Input{Primary: true, Keys: []string{key}})
						return
					}
					l := v.layout()
					p := l.content.Bounds.Min.Add(l.inset.Add(v.art.selection.Min).Mul(l.pixelSize))
					send(p, interaction.Input{Right: interaction.Button{Clicked: true, Down: true}})
					if v.browser.menu != "clipboard" {
						t.Fatal("no menu for", op)
					}
					item := v.browser.popup.Min.Add(image.Pt(5, 32*browserOps.index(op)+5))
					send(item, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
					send(item, interaction.Input{})
				}
				step, side := 1, 2
				if tool == "select_tiles" {
					step, side = 8, 8
				}
				v.art.step = step
				v.art.selection = image.Rect(0, 0, side, side)
				rev := v.EditRevision()
				run("copy", "C")
				if v.clip.size != v.art.selection.Size() || v.EditRevision() != rev {
					t.Fatal("copy lost shape or modified sheet")
				}
				run("cut", "X")
				want := original
				for y := 0; y < side; y++ {
					for x := 0; x < side; x++ {
						want[0][y*8+x] = 0
					}
				}
				if [3]tile.Tile(v.paintTiles()) != want || v.EditRevision() != rev+1 {
					t.Fatal("cut changed the wrong pixels")
				}
				v.art.selection = image.Rect(8, 0, 8+step, step)
				run("paste", "V")
				for y := 0; y < side; y++ {
					for x := 0; x < side; x++ {
						want[1][y*8+x] = original[0][y*8+x]
					}
				}
				if [3]tile.Tile(v.paintTiles()) != want || v.EditRevision() != rev+2 {
					t.Fatal("paste changed the wrong pixels")
				}
			})
		}
	}
}

func TestSlotPreviewCounts(t *testing.T) {
	v := newTwoBankSwatchView(t, image.Pt(848, 520))
	v.tool = "select_tiles"
	v.Events = interaction.Input{Primary: true}
	v.startStroke(image.Pt(9, 1), false)
	v.gesture.Release()
	before := v.CaptureHistory()
	check := func(slot int, title string) {
		t.Helper()
		v.applySlot(slot)
		if !v.confirmDialog.Open || v.confirmDialog.Title != title || v.confirmDialog.Message != "Palette "+v.slotLabel(slot) {
			t.Fatalf("slot %d: got %q, %q, want %q and destination", slot, v.confirmDialog.Title, v.confirmDialog.Message, title)
		}
		pair := v.artworkPair(v.activeSet())
		if c := v.sheet.palettePreview; c == nil || c.before != pair[1-slot] || c.after != pair[slot] {
			t.Fatalf("comparison should show the changed tiles moving to slot %d", slot)
		}
		v.CancelGesture()
	}
	check(0, "1 tile will change")
	for _, x := range []int{1, 17} {
		v.startStroke(image.Pt(x, 1), false)
		v.gesture.Release()
	}
	check(0, "1 of 3 tiles will change")
	check(1, "2 of 3 tiles will change")
	v.startStroke(image.Pt(9, 1), false)
	v.gesture.Release()
	check(1, "2 of 2 tiles will change")
	if !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) {
		t.Fatal("cancel changed sheet")
	}
}

func TestSlotAssignmentIdenticalColors(t *testing.T) {
	for _, tc := range []struct {
		slot    int
		usage   [2]int
		message string
	}{
		{0, [2]int{3, 0}, "Slot 0 applied to 1 tile · Colors unchanged"},
		{1, [2]int{0, 3}, "Slot 1 applied to 2 tiles · Colors unchanged"},
	} {
		t.Run(tc.message, func(t *testing.T) {
			v := newTwoBankSwatchView(t, image.Pt(848, 520))
			catalog := v.palettes.Clone()
			catalog.Assets[1].Colors = catalog.Assets[0].Colors
			v.SetPalettes(&catalog)
			if v.ArtworkPalette(0) == v.ArtworkPalette(1) || v.bank(false) != v.bank(true) {
				t.Fatal("expected two distinct artwork palettes with the same colors")
			}
			v.tool = "select_tiles"
			if !v.toolbarShortcut(v.layout(), pressed("tile.editor.select_all")) {
				t.Fatal("Select all unavailable")
			}
			before, rev := v.CaptureHistory(), v.EditRevision()
			var messages []string
			v.notify = func(msg string, failed bool) {
				if failed {
					t.Fatal(msg)
				}
				messages = append(messages, msg)
			}
			for range 5 {
				v.applySlot(tc.slot)
			}
			if v.confirmDialog.Open || v.sheet.pending != nil || v.EditRevision() != rev+1 || v.sheet.usage != tc.usage {
				t.Fatalf("expected one immediate assignment, revision %d, usage %v", v.EditRevision(), v.sheet.usage)
			}
			if !slices.Equal(messages, []string{tc.message}) {
				t.Fatalf("notifications: %q", messages)
			}
			after := v.CaptureHistory()
			if !reflect.DeepEqual(before.Project.Tiles, after.Project.Tiles) {
				t.Fatal("assignment changed pixels")
			}
			v.RestoreHistory(before)
			if v.sheet.usage != [2]int{2, 1} {
				t.Fatalf("undo usage %v", v.sheet.usage)
			}
			v.RestoreHistory(after)
			if v.sheet.usage != tc.usage {
				t.Fatalf("redo usage %v", v.sheet.usage)
			}
		})
	}
}

func TestSheetPencilStatusAfterGrowth(t *testing.T) {
	v := navigationView(t, 848, 620, 2)
	v.chooseSet(2)
	v.selectedColor = 1
	v.startStroke(image.Pt(-1, -2), false)
	v.gesture.Release()
	if v.status != "Painted pixel (7, 6) in tile (0, 0)." || v.sheet.pixels[0][55] != 1 {
		t.Fatal("expected coordinates relative to the expanded sheet", v.status)
	}
	v.startStroke(image.Pt(1, 1), false)
	v.dragStroke(image.Pt(3, 1))
	v.gesture.Release()
	if v.status != "Sheet updated." {
		t.Fatal("reported a single pixel for a drag", v.status)
	}
}

func TestSheetRepeatedGrowthAtPointer(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		for _, mode := range []string{"fit", "zoom"} {
			for _, edge := range []image.Point{{-1, 3}, {24, 3}, {11, -1}, {11, 8}} {
				t.Run(size.String()+"/"+mode+"/"+edge.String(), func(t *testing.T) {
					checkRepeatedGrowth(t, size, mode, edge)
				})
			}
		}
	}
}

func checkRepeatedGrowth(t *testing.T, size image.Point, mode string, edge image.Point) {
	t.Helper()
	v, update := newSheetZoomView(t, size)
	if mode == "fit" {
		v.zoomAt(v.layout(), image.Point{}, 0)
	}
	click := func(p image.Point) {
		update(p, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		update(p, interaction.Input{})
	}
	initial := v.layout()
	point := func(q image.Point) image.Point {
		z := initial.pixelSize
		return initial.content.Bounds.Min.Add(initial.inset.Add(q).Mul(z)).Add(image.Pt(z/2, z/2))
	}
	click(point(image.Pt(11, 3)))
	private := v.sheet.layout.Cells[1]
	click(point(image.Pt(12, 3)))
	before := v.CaptureHistory()
	if private.TileID == 1 || private.Transform != tile.FlipHorizontal ||
		v.sheet.layout.Cells[1] != private || len(v.sheet.layout.Stored) != 1 {
		t.Fatal("second mark lost the private reference")
	}
	cursor := point(edge)
	rev := v.EditRevision()
	click(cursor)
	after := v.CaptureHistory()
	shift := image.Pt(0, 0)
	if edge.X < 0 {
		shift.X = 8
	}
	if edge.Y < 0 {
		shift.Y = 8
	}
	check := func(want image.Point) {
		t.Helper()
		l := v.layout()
		if got, ok := l.cell(cursor); !ok || got != want || l.pixelSize != initial.pixelSize {
			t.Fatalf("cursor mapped to %v at %dx, want %v at %dx", got, l.pixelSize, want, initial.pixelSize)
		}
	}
	painted := edge.Add(shift)
	check(painted)
	if *v.region().pixel(v.sheet.pixels, painted) != v.selectedColor {
		t.Fatal("mark is not under the pointer")
	}
	click(cursor)
	if v.EditRevision() != rev+1 || !reflect.DeepEqual(after, v.CaptureHistory()) {
		t.Fatal("repeat created an edit")
	}
	s := v.sheet.layout
	offset := shift.Y/8*s.Columns + shift.X/8
	if !slices.Equal(s.Cells[offset:offset+3], before.Project.Catalog.Sheets[0].Cells) ||
		!reflect.DeepEqual(after.Project.Catalog.Slots, before.Project.Catalog.Slots) ||
		!reflect.DeepEqual(after.Project.Tiles, before.Project.Tiles) {
		t.Fatal("growth changed original cells or hardware slots")
	}
	original, err := before.Project.SheetPixels(v.ActiveSheet())
	if err != nil || !slices.Equal(v.sheet.pixels[offset:offset+3], original) {
		t.Fatal("neighbor pixels changed", err)
	}
	v.RestoreHistory(before)
	check(edge)
	if !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("Undo retained growth")
	}
	v.RestoreHistory(after)
	check(painted)
	if !reflect.DeepEqual(after, v.CaptureHistory()) {
		t.Fatal("Redo lost growth")
	}
}
