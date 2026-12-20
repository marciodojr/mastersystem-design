package tiles

import (
	"bytes"
	"image"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func testArtwork(t *testing.T) *editor {
	t.Helper()
	project := tile.NewProject()
	if err := project.CreateSet("Other"); err != nil {
		t.Fatal(err)
	}
	if err := project.AddTiles(1, make([]tile.Tile, 3)); err != nil {
		t.Fatal(err)
	}
	e := &editor{project: project, tileSession: tileSession{selectedColor: 3, secondary: 7, tool: "pencil"}}
	e.art = artwork{columns: 2, slots: project.AppendSetSlots(nil, 1, tile.MaxTiles)}
	if !slices.Equal(e.art.slots, []int{0, 2, 3, 4}) {
		t.Fatal(e.art)
	}
	return e
}

func TestFilteredStrokeAndHistory(t *testing.T) {
	e := testArtwork(t)
	if err := e.project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	e.project.Catalog.Sheets[0].Columns = 2
	e.project.Catalog.Sheets[0].Rows = 2
	e.openSheet(1)
	before := (&View{e}).CaptureHistory()
	e.startStroke(image.Pt(6, 7), true)
	e.dragStroke(image.Pt(9, 7))
	e.dragStroke(image.Pt(9, 10))
	e.gesture.Release()
	if e.editRevision != 1 || e.project.Tiles[0][63] != 7 || e.project.Tiles[2][56] != 7 || e.project.Tiles[4][17] != 7 || e.project.Tiles[1] != (tile.Tile{}) {
		t.Fatal("stroke did not span mapped slots in one edit")
	}
	v := &View{e}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if !reflect.DeepEqual(e.project, before.Project) {
		t.Fatal("undo changed project")
	}
	v.RestoreHistory(after)
	if e.project.Tiles[4][17] != 7 || len(e.art.slots) != 4 {
		t.Fatal("redo lost pixels or mapping")
	}
	e.startStroke(image.Pt(0, 0), false)
	e.cancelStroke()
	if e.project.Tiles[0][0] != 0 {
		t.Fatal("cancel kept a stroke")
	}
}

func TestPixelToolsAndSelection(t *testing.T) {
	for _, tool := range []string{"select", "wand"} {
		e := testArtwork(t)
		e.tool = tool
		e.startStroke(image.Pt(6, 6), false)
		if tool != "wand" {
			e.dragStroke(image.Pt(9, 9))
		}
		e.gesture.Release()
		if e.dirty || e.art.selection.Empty() {
			t.Fatal(tool, "selection changed data")
		}
		e.applyPixels("fill")
		if e.project.Tiles[0][54] != 3 || e.project.Tiles[4][9] != 3 || e.project.Tiles[1] != (tile.Tile{}) {
			t.Fatal(tool, "cross-tile fill")
		}
		if e.project.Tiles[0][55] != 3 {
			t.Fatal(tool, "incorrect mask")
		}
	}
	e := testArtwork(t)
	e.project.Tiles[0][0] = 4
	e.applyPixels("rotate_right")
	if e.project.Tiles[2][7] != 4 {
		t.Fatal("rotation")
	}
	e.applyPixels("rotate_left")
	e.art.selection = e.art.bounds()
	e.applyPixels("copy")
	e.applyPixels("clear")
	if e.project.Tiles[0][0] != 0 {
		t.Fatal("clear before paste")
	}
	e.applyPixels("paste")
	if e.project.Tiles[0][0] != 4 {
		t.Fatal("copy/paste")
	}
	e.art.selection = image.Rect(0, 0, 16, 8)
	e.applyPixels("rotate_right")
	if !e.failed || e.project.Tiles[0][0] != 4 {
		t.Fatal("unsafe rotation")
	}
	e.applyPixels("flip_vertical")
	e.applyPixels("shift")
	if e.project.Tiles[0][57] != 4 {
		t.Fatal("flip and shift")
	}
}

func TestPreviewBanksAndSerialization(t *testing.T) {
	e := testArtwork(t)
	v := &View{e}
	before := v.CaptureHistory()
	alternate := e.project.Palette
	alternate[3] = 60
	v.SetAlternatePalette(alternate)
	e.colors.bank = true
	if e.palette() != alternate || e.dirty || !reflect.DeepEqual(e.project, before.Project) {
		t.Fatal("preview modified assets")
	}
	e.colors.bank = false
	primary := e.project.Palette
	primary[3] = 37
	v.SetMapPalettes(primary, &alternate)
	if e.project.Palette[3] != 37 {
		t.Fatal("palette edit")
	}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if e.palette()[3] == 37 {
		t.Fatal("palette undo")
	}
	v.RestoreHistory(after)
	path := filepath.Join(t.TempDir(), "project.json")
	if err := e.project.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := tile.Load(path)
	if err != nil || !reflect.DeepEqual(loaded, e.project) {
		t.Fatal("round trip", err)
	}
	a, b, err := loaded.Encode()
	c, d, _ := after.Project.Encode()
	if err != nil || !bytes.Equal(a, c) || !bytes.Equal(b, d) || len(a) != 32*len(loaded.Tiles) {
		t.Fatal("export")
	}
}

func TestCandidateStagingAndLibrary(t *testing.T) {
	e := testArtwork(t)
	e.tileSets = assetlibrary.Library{Dir: t.TempDir()}
	start := (&View{e}).CaptureHistory()
	e.openGeneration()
	original := e.generation.candidates
	e.generateVisual(0, 0, 0, 42)
	if !reflect.DeepEqual(original, e.generation.candidates) {
		t.Fatal("changed batch")
	}
	e.createGenerated()
	if !e.failed || !reflect.DeepEqual(e.project, start.Project) || e.dirty {
		t.Fatal("empty draft created a set")
	}
	e.generation.selectVariation(2, true)
	e.startStamp(image.Pt(3, 3))
	e.generation.stroke.Release()
	e.createGenerated()
	if e.failed || len(e.project.Tiles) != 5 || e.sheet.layout.Columns != 2 || e.sheet.layout.Rows != 1 {
		t.Fatal("variations should form one stored strip", e.status)
	}
	set := e.activeSet()
	colors := e.artworkPair(set)
	pixels, err := e.project.SheetPixels(set.ID)
	if err != nil {
		t.Fatal(err)
	}
	stamp, _, err := tilemap.SheetStamp(e.project, set.ID, image.Rect(0, 0, 2, 1), tile.Identity, nil, false, false)
	if err != nil || stamp.Size != image.Pt(2, 1) || len(stamp.Cells) != 2 {
		t.Fatal("cannot place generated set", err)
	}
	if err := e.tileSets.PublishTileSetWithPalettes("Sample", e.project.CopySetWithSheet(set.ID), colors); err != nil {
		t.Fatal(err)
	}
	e.selectMode(tileModeLibrary)
	e.selectLibraryTileSet(e.setLibrary.matches[0])
	before := len(e.project.Tiles)
	if err := e.importLibraryTileSet("Imported", e.setLibrary.entry, e.setLibrary.preview); err != nil {
		t.Fatal(err)
	}
	if e.selectedTile != before || e.mode() != tileModeEditor || e.sheet == nil || len(e.art.slots) == 0 || e.project.SetForSlot(before).LibraryID == "" {
		t.Fatal("import")
	}
	got, err := e.project.SheetPixels(e.activeSet().ID)
	if err != nil || !reflect.DeepEqual(got, pixels) || e.artworkPair(e.activeSet()) != colors {
		t.Fatal("library round trip lost generated artwork", err)
	}
}

func TestToolbarAndBrowserBounds(t *testing.T) {
	for _, size := range []image.Point{{780, 540}, {848, 520}, {980, 716}, {1280, 620}, {1366, 668}, {1600, 800}, {1920, 980}} {
		e := testArtwork(t)
		e.Layout(size.X, size.Y)
		for _, mode := range []tileMode{tileModeEditor, tileModeGenerator, tileModeLibrary} {
			e.generation.open = mode == tileModeGenerator
			e.setLibrary.open = mode == tileModeLibrary
			l := e.layout()
			if !l.browser.In(image.Rectangle{Max: e.size}) || l.browser.Overlaps(l.canvas) || l.inspector.Overlaps(l.browser) {
				t.Fatalf("dock at %v", size)
			}
			if mode == tileModeEditor {
				right := l.browser.Max.X - 10
				for i := len(setsOps) - 1; i >= 0; i-- {
					r := l.setButton(i)
					if r.Max.X != right || r.Size() != image.Pt(ui.IconOnlyButtonSize, ui.IconOnlyButtonSize) || !r.In(l.setActions()) || r.Overlaps(l.browserGrip()) || setIcons[setsOps[i].id] == "" {
						t.Fatalf("invalid %s button at %v: %v", setsOps[i].id, size, r)
					}
					right = r.Min.X - tileToolbar.Gap
				}
			}
			if l.setSearch().Overlaps(l.setActions()) || !l.setActions().In(l.browser) {
				t.Fatalf("browser controls at %v", size)
			}
			used := []image.Rectangle{(&View{e}).HistoryButton(0), (&View{e}).HistoryButton(1)}
			e.actions(l, func(a tileAction, b image.Rectangle) {
				if !b.In(image.Rectangle{Max: e.size}) {
					t.Fatalf("%s out of bounds at %v", a.id, size)
				}
				for _, other := range used {
					if b.Overlaps(other) {
						t.Fatalf("%s overlaps %v at %v", a.id, other, size)
					}
				}
				used = append(used, b)
			})
		}
	}
}

func TestCursorZoomAndClipping(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		mode := tileModeDefinition(tileModeEditor)
		mode.Canvas = mode.Canvas.WithScrollbars(enabled)
		checkCursorZoomAndClipping(t, mode)
	}
}

func checkCursorZoomAndClipping(t *testing.T, mode tileModeControl) {
	t.Helper()
	e := testArtwork(t)
	e.Layout(1280, 720)
	l := e.layoutForMode(mode)
	cursor := l.content.Bounds.Min.Add(image.Pt(9, 11).Mul(l.pixelSize)).Add(image.Pt(2, 2))
	e.zoomAt(l, cursor, 1)
	next := e.layoutForMode(mode)
	if p, ok := next.cell(cursor); !ok || p != image.Pt(9, 11) {
		t.Fatal("zoom moved hovered pixel", p)
	}
	if _, ok := next.cell(next.panel.Viewport.Max); ok {
		t.Fatal("accepted outside pixel")
	}
}

func TestTileCanvasScrollbarsReachLastPixel(t *testing.T) {
	mode := tileModeDefinition(tileModeEditor)
	mode.Canvas = mode.Canvas.WithScrollbars(true)
	mode.Canvas.ScrollbarGutter = image.Pt(12, 16)
	e := testArtwork(t)
	e.Layout(980, 716)
	fit := e.layoutForMode(mode)
	for _, bar := range fit.content.Bars {
		if !bar.Thumb.Empty() {
			t.Fatal("fitted artwork has a scrollbar")
		}
	}
	e.zoomStep = 80
	for axis := range 2 {
		l := e.layoutForMode(mode)
		bar := l.content.Bars[axis]
		if _, ok := l.cell(bar.Track.Min); ok {
			t.Fatal("scrollbar accepted a drawing click")
		}
		if !e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, bar.Thumb.Min, true, true) {
			t.Fatalf("axis %d did not capture", axis)
		}
		e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, bar.Track.Max, false, true)
		e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, bar.Track.Max, false, false)
	}
	l := e.layoutForMode(mode)
	last := l.panel.Viewport.Max.Sub(image.Pt(1, 1))
	if p, ok := l.cell(last); !ok || p != image.Pt(15, 15) || l.content.Offset != l.content.Limit {
		t.Fatalf("last pixel %v, scroll %v", p, l.content)
	}
	e.zoomAt(l, last, 0)
	if e.layoutForMode(mode).content.Bounds != fit.content.Bounds || e.dirty || e.editRevision != 0 {
		t.Fatal("fit did not restore the clean canvas")
	}
}

func TestConfiguredTileControlOrder(t *testing.T) {
	e := commandView(t)
	e.Layout(980, 716)
	l := e.layout()
	v := &View{e}
	for _, group := range []*tileControls{&historyOps, &browserOps} {
		original := *group
		*group = slices.Clone(original)
		slices.Reverse(*group)
		t.Cleanup(func() { *group = original })
	}
	for i, id := range []string{"undo", "redo"} {
		first := v.HistoryButton(i).Min.X < v.HistoryButton(1-i).Min.X
		if first != (historyOps.index(id) == 0) || v.HistoryLabel(i == 1, true, false) != historyOps[historyOps.index(id)].label {
			t.Fatalf("wrong history control %s", id)
		}
	}
	e.cursor = l.setButton(setsOps.index("rename")).Min.Add(image.Pt(5, 5))
	if !e.browserInput(l, true) || e.setName == nil {
		t.Fatal("rename action")
	}
}

func TestWorkspaceTileToolbarCentersHistoryAndVisibleTools(t *testing.T) {
	e := testArtwork(t)
	v := &View{e}
	for _, width := range []int{848, 981, 1160, 1920} {
		e.Layout(width, 620)
		for _, mode := range []tileMode{tileModeEditor, tileModeGenerator, tileModeLibrary} {
			e.generation.open = mode == tileModeGenerator
			e.setLibrary.open = mode == tileModeLibrary
			l := e.layout()
			undo, redo := v.HistoryButton(0), v.HistoryButton(1)
			group := undo.Union(redo)
			if group.Dx() != 2*undo.Dx()+tileToolbar.Gap || undo.Size() != l.toolbar.Format.Size() || redo.Size() != undo.Size() {
				t.Fatalf("history %v %v", undo, redo)
			}
			e.actions(l, func(a tileAction, b image.Rectangle) {
				if b.Min.Y != group.Min.Y {
					if margin := width - group.Max.X - group.Min.X; margin < 0 || margin > 1 {
						t.Fatal("uncentered first row", group)
					}
					if b.Min.Y != group.Max.Y+tileToolbar.Gap || a.id != "fit" || a.separator {
						t.Fatal("unexpected wrap", a.id, b)
					}
					group = b
					return
				}
				gap := tileToolbar.Gap
				if a.separator {
					gap += tileToolbar.Separator
				}
				if b.Min.X-group.Max.X != gap || b.Size() != undo.Size() {
					t.Fatalf("%s bounds %v following %v", a.id, b, group)
				}
				group = group.Union(b)
			})
			if margin := width - group.Max.X - group.Min.X; margin < 0 || margin > 1 {
				t.Fatalf("mode %d group %v not centered at width %d", mode, group, width)
			}
		}
	}
}
