package tileeditor

import (
	"bytes"
	"image"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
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
	e := &editor{project: project, selectedColor: 3, secondary: 7, tool: "pencil", tileFilter: TileSetFilter{Set: 1}}
	if !e.selectRectangle(e.browserSlots(), 2, 3, 0) || !slices.Equal(e.art.slots, []int{0, 2, 3, 4}) {
		t.Fatal(e.art)
	}
	return e
}

func TestFilteredStrokeAndHistory(t *testing.T) {
	e := testArtwork(t)
	before := (&View{e}).CaptureHistory()
	e.history.pending = &before
	e.startStroke(image.Pt(6, 7), true)
	e.dragStroke(image.Pt(9, 7))
	e.dragStroke(image.Pt(9, 10))
	e.painting = false
	e.finishHistory()
	if e.editRevision != 1 || len(e.history.undo) != 1 || e.project.Tiles[0][63] != 7 || e.project.Tiles[2][56] != 7 || e.project.Tiles[4][17] != 7 || e.project.Tiles[1] != (tile.Tile{}) {
		t.Fatal("stroke did not span mapped slots in one edit")
	}
	e.undoEdit(false)
	if !reflect.DeepEqual(e.project, before.Project) {
		t.Fatal("undo changed project")
	}
	e.undoEdit(true)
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
	for _, tool := range []string{"fill", "line", "rect", "solid", "select"} {
		t.Run(tool, func(t *testing.T) {
			e := testArtwork(t)
			e.tool = tool
			e.startStroke(image.Pt(6, 6), false)
			if tool != "fill" {
				e.dragStroke(image.Pt(9, 9))
			}
			e.painting = false
			if tool == "select" {
				if e.art.selection != image.Rect(6, 6, 10, 10) || e.dirty {
					t.Fatal("selection changed data")
				}
				e.tool = "fill"
				e.startStroke(image.Pt(7, 7), false)
				if e.project.Tiles[0][0] != 0 {
					t.Fatal("fill escaped selection")
				}
			}
			if e.project.Tiles[0][54] != 3 || e.project.Tiles[4][9] != 3 || e.project.Tiles[1] != (tile.Tile{}) {
				t.Fatal("incorrect cross-tile drawing")
			}
			if tool == "rect" && e.project.Tiles[0][63] != 0 {
				t.Fatal("outline was filled")
			}
		})
	}
	e := testArtwork(t)
	e.project.Tiles[0][0] = 4
	e.applyPixels("rotate_right")
	if e.project.Tiles[2][7] != 4 {
		t.Fatal("rotation")
	}
	e.applyPixels("rotate_left")
	e.applyPixels("copy")
	e.applyPixels("clear")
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
	e.setColor(37)
	if e.palette() != alternate || e.dirty || !reflect.DeepEqual(e.project, before.Project) {
		t.Fatal("preview modified assets")
	}
	e.colors.bank = false
	e.setColor(37)
	if !e.dirty || e.project.Palette[3] != 37 {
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

func TestBrowserIdentitiesAndPreviewReferences(t *testing.T) {
	e := testArtwork(t)
	e.previewLayout = [][]int{{0, 1, 2}}
	id := e.tileID(0)
	e.tileOp("right")
	if e.tileID(2) != id || !slices.Equal(e.previewLayout[0], []int{2, 1, 0}) || len(e.art.slots) != 0 {
		t.Fatal("slot remap")
	}
	e.tileOp("duplicate")
	if e.tileID(e.selectedTile) == id {
		t.Fatal("duplicate reused ID")
	}
	if e.selectRectangle([]int{0, 1, 2}, 2, 1, 2) {
		t.Fatal("incomplete rectangle")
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
	e.tileLimit = func() int { return 6 }
	e.addCandidates(true)
	if !reflect.DeepEqual(e.project, start.Project) || e.dirty {
		t.Fatal("partial addition")
	}
	e.tileLimit = nil
	e.generation.chosen[2] = true
	e.addCandidates(false)
	if len(e.project.Tiles) != 5+2*len(original[0].Tiles) {
		t.Fatal("multi-add")
	}
	if err := e.tileSets.PublishTileSet("Sample", e.project.CopySet(1)); err != nil {
		t.Fatal(err)
	}
	e.selectMode(tileModeLibrary)
	e.selectLibraryTileSet(e.setLibrary.matches[0])
	before := len(e.project.Tiles)
	if err := e.importLibraryTileSet("Imported", e.setLibrary.entry, e.setLibrary.preview); err != nil {
		t.Fatal(err)
	}
	if e.selectedTile != before || e.mode() != tileModeEditor || len(e.art.slots) > 0 || e.project.SetForSlot(before).LibraryID == "" {
		t.Fatal("import")
	}
}

func TestToolbarAndBrowserBounds(t *testing.T) {
	for _, size := range []image.Point{{780, 540}, {848, 520}, {980, 716}, {1280, 620}, {1366, 668}, {1600, 800}, {1920, 980}} {
		for _, embedded := range []bool{false, true} {
			e := testArtwork(t)
			e.embedded = embedded
			e.Layout(size.X, size.Y)
			for _, mode := range []tileMode{tileModeEditor, tileModeGenerator, tileModeLibrary} {
				e.generation.open = mode == tileModeGenerator
				e.setLibrary.open = mode == tileModeLibrary
				l := e.layout()
				if !l.browser.In(image.Rectangle{Max: e.size}) || l.browser.Overlaps(l.canvas) || l.inspector.Overlaps(l.browser) {
					t.Fatalf("dock at %v", size)
				}
				if l.find().Overlaps(l.op(0)) || !l.op(len(browserOps)-1).In(l.browser) {
					t.Fatalf("browser controls at %v", size)
				}
				e.overflow = true
				used := []image.Rectangle{(&View{e}).HistoryButton(0), (&View{e}).HistoryButton(1)}
				if !embedded {
					for i := range projectOps {
						used = append(used, l.projectAction(projectOps[i].id))
					}
				}
				e.actions(l, func(a tileAction, b image.Rectangle, menu bool) {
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
}

func TestCursorZoomAndClipping(t *testing.T) {
	original := generatedTileModes
	t.Cleanup(func() { generatedTileModes = original })
	for _, enabled := range []bool{true, false} {
		for i, mode := range generatedTileModes {
			generatedTileModes[i].Canvas = mode.Canvas.WithScrollbars(enabled)
		}
		checkCursorZoomAndClipping(t)
	}
}

func checkCursorZoomAndClipping(t *testing.T) {
	t.Helper()
	e := testArtwork(t)
	e.Layout(1280, 720)
	l := e.layout()
	cursor := l.content.Bounds.Min.Add(image.Pt(9, 11).Mul(l.pixelSize)).Add(image.Pt(2, 2))
	e.zoomAt(l, cursor, 1)
	next := e.layout()
	if p, ok := next.cell(cursor); !ok || p != image.Pt(9, 11) {
		t.Fatal("zoom moved hovered pixel", p)
	}
	if _, ok := next.cell(next.panel.Viewport.Max); ok {
		t.Fatal("accepted outside pixel")
	}
}

func TestTileCanvasScrollbarsReachLastPixel(t *testing.T) {
	original := generatedTileModes
	t.Cleanup(func() { generatedTileModes = original })
	for i, mode := range generatedTileModes {
		if mode.Mode == tileModeEditor {
			generatedTileModes[i].Canvas = mode.Canvas.WithScrollbars(true)
			generatedTileModes[i].Canvas.ScrollbarGutter = image.Pt(12, 16)
		}
	}
	for _, embedded := range []bool{true, false} {
		e := testArtwork(t)
		e.embedded = embedded
		e.Layout(980, 716)
		fit := e.layout()
		for _, bar := range fit.content.Bars {
			if !bar.Thumb.Empty() {
				t.Fatal("fitted artwork has a scrollbar")
			}
		}
		e.zoomStep = 80
		for axis := range 2 {
			l := e.layout()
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
		l := e.layout()
		last := l.panel.Viewport.Max.Sub(image.Pt(1, 1))
		if p, ok := l.cell(last); !ok || p != image.Pt(15, 15) || l.content.Offset != l.content.Limit {
			t.Fatalf("last pixel %v, scroll %v", p, l.content)
		}
		e.zoomAt(l, last, 0)
		if e.layout().content.Bounds != fit.content.Bounds || e.dirty || e.editRevision != 0 {
			t.Fatal("fit did not restore the clean canvas")
		}
	}
}

func TestConfiguredTileControlOrder(t *testing.T) {
	e := testArtwork(t)
	e.Layout(980, 716)
	l := e.layout()
	v := &View{e}
	for _, group := range []*tileControls{&projectOps, &historyOps, &browserOps, &viewsOps, &tilesOps} {
		original := *group
		*group = slices.Clone(original)
		slices.Reverse(*group)
		t.Cleanup(func() { *group = original })
	}
	for i, item := range projectOps {
		if l.projectAction(item.id) != l.toolbar.Right(len(projectOps)-1-i) {
			t.Fatalf("wrong bounds for %s", item.id)
		}
	}
	for i, id := range []string{"undo", "redo"} {
		first := v.HistoryButton(i).Min.X < v.HistoryButton(1-i).Min.X
		if first != (historyOps.index(id) == 0) || v.HistoryLabel(i == 1) != historyOps[historyOps.index(id)].label {
			t.Fatalf("wrong history control %s", id)
		}
	}
	e.browser.menu = "tiles"
	if !slices.Equal(e.menuControls(), tilesOps) {
		t.Fatal("context menu follows browser toolbar")
	}
	e.browser.menu = ""
	e.cursor = l.op(browserOps.index("grid")).Min
	before := e.browser.grid
	if !e.browserInput(l, true) || before == e.browser.grid {
		t.Fatal("reordered grid click did not toggle browser grid")
	}
}

func TestWorkspaceTileToolbarCentersHistoryAndVisibleTools(t *testing.T) {
	e := testArtwork(t)
	e.embedded = true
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
			e.actions(l, func(a tileAction, b image.Rectangle, menu bool) {
				if menu {
					return
				}
				gap := tileToolbar.Gap
				if a.separator {
					gap += tileToolbar.Separator
				}
				if b.Min.X-group.Max.X != gap || b.Size() != undo.Size() || b.Min.Y != undo.Min.Y {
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
