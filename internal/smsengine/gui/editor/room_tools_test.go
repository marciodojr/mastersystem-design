package editor

import (
	"image"
	"os"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func toolWorkspace(t *testing.T) *workspace {
	t.Helper()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err = w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	w.selectTab(mapTab)
	w.room.Layers = tilemap.NewLayers()
	return w
}

func TestEnvironmentStroke(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.Visual[1][1].Priority = true
	r.Environment[1][1].Properties = tilemap.Hazard
	r.Placements = []tilemap.Placement{{Row: 1, Column: 2, Type: tilemap.Pickup, ID: "coin"}}
	r.env.shape = "rectangle"
	r.env.dragging = true
	r.env.start = image.Pt(1, 1)
	r.footprint(image.Pt(3, 2), w.applyEnvironment)
	if r.history.Len(false) != 1 || r.Environment[1][1].Properties != tilemap.Hazard|tilemap.Solid || r.Environment[1][2].Properties != 0 || !r.Visual[1][1].Priority {
		t.Fatal("stroke changed unrelated data")
	}
	r.restoreHistory(false)
	if r.Environment[2][3].Properties != 0 {
		t.Fatal("partial undo")
	}
	r.restoreHistory(true)
	r.env.operation = "erase"
	r.env.shape = "fill"
	r.history.strokeRecorded = false
	r.footprint(image.Pt(1, 1), w.applyEnvironment)
	if r.Environment[1][1].Properties != tilemap.Hazard || r.Environment[2][3].Properties != 0 {
		t.Fatal("flood erase")
	}
}

func TestEntityBrowserPlacementAndDuplicate(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.entities.filter = "pickup"
	r.entities.query = "GeM"
	r.tool = placeSpawn
	l := w.mapLayout()
	if len(w.entityChoices()) != 1 {
		t.Fatal("kind and name filter")
	}
	w.pickEntity(l.entityOption(0).Min, l)
	w.entityPointer(image.Pt(2, 1))
	id := r.selectedEntity
	w.entityAction("instance", "duplicate")
	w.entityPointer(image.Pt(3, 1))
	if len(r.Placements) != 2 || id == r.selectedEntity || r.Placements[0].DefinitionID != r.Placements[1].DefinitionID {
		t.Fatal("duplicate identity")
	}
	w.entityAction("instance", "remove")
	r.restoreHistory(false)
	if len(r.Placements) != 2 {
		t.Fatal("undo remove")
	}
	r.restoreHistory(false)
	if len(r.Placements) != 1 || r.Placements[0].ID != id {
		t.Fatal("undo duplicate")
	}
}

func TestRegionLayerIsolationClipboardAndConflicts(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	art := tilemap.Cell{Tile: 2, Transform: tilemap.FlipHorizontal, Palette: 1, Priority: true}
	r.Visual[2][1] = art
	r.Environment[2][1].Properties = tilemap.Solid
	r.Placements = []tilemap.Placement{{ID: "coin", Type: tilemap.Pickup, DefinitionID: "gold", Column: 2, Row: 2}}
	r.selectionStart = image.Pt(1, 2)
	r.selectRectangle(image.Pt(2, 2))
	if err := r.moveSelectedTiles(image.Pt(0, 1)); err != nil {
		t.Fatal(err)
	}
	if r.Visual[3][1] != art || r.Environment[2][1].Properties != tilemap.Solid || r.Placements[0].Row != 2 {
		t.Fatal("visual move crossed layers")
	}
	r.restoreHistory(false)
	w.regionAction("layers", "environment")
	w.regionAction("layers", "entities")
	w.regionAction("clipboard", "duplicate")
	if err := r.pasteRegion(image.Pt(31, 2)); err == nil {
		t.Fatal("outside map accepted")
	}
	if err := r.pasteRegion(image.Pt(1, 2)); err == nil || r.history.Len(false) != 0 {
		t.Fatal("occupied destination")
	}
	if err := r.pasteRegion(image.Pt(4, 4)); err != nil {
		t.Fatal(err)
	}
	if r.Visual[4][4] != art || r.Environment[4][4].Properties != tilemap.Solid || len(r.Placements) != 2 || r.Placements[1].ID == "coin" || r.Placements[1].DefinitionID != "gold" || r.Placements[1].Column != 5 {
		t.Fatal("incomplete duplicate")
	}
	r.restoreHistory(false)
	if r.Visual[4][4] != (tilemap.Cell{}) || len(r.Placements) != 1 || r.Environment[4][4].Properties != 0 {
		t.Fatal("partial undo")
	}
	r.restoreHistory(true)
	id := r.Placements[1].ID
	w.regionAction("clipboard", "cut")
	w.regionAction("clipboard", "paste")
	if err := r.pasteRegion(image.Pt(5, 5)); err != nil || r.Placements[1].ID != id {
		t.Fatalf("cut identity: %v", err)
	}
}

func TestToolInspectorGeometry(t *testing.T) {
	w := toolWorkspace(t)
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		w.size = size
		for _, tool := range []roomTool{paintSolid, placeSpawn, selectCells} {
			w.room.tool = tool
			l := w.mapLayout()
			if l.clip.Empty() || len(l.tools) == 0 {
				t.Fatal("missing inspector")
			}
			for _, s := range l.tools {
				if s.body.Empty() {
					continue
				}
				for i := range s.Controls {
					b := s.control(i)
					if s.ID == "layers" {
						for j := range generatedMapInspector.PaintTargets {
							target := l.paintTarget(j)
							if target.Empty() || !target.In(s.body) || target.Overlaps(b) {
								t.Fatalf("artwork target %d overlaps layer %d or exceeds bounds at %v", j, i, size)
							}
						}
					}
					if !b.In(s.body) {
						t.Fatalf("%s control %d exceeds body at %v", s.ID, i, size)
					}
				}
			}
			w.room.inspectorScroll[tool.layer()] = l.scrollLimit
			l = w.mapLayout()
			if !l.visibility.In(l.clip) {
				t.Fatalf("unreachable visibility: %v in %v", l.visibility, l.clip)
			}
		}
	}
}

func TestRegionRotatePreservesInstanceAndBlocksConflicts(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.region.environment = true
	r.region.entities = true
	r.selectionStart = image.Pt(2, 2)
	r.selectRectangle(image.Pt(3, 2))
	r.Environment[2][2].Properties = tilemap.Solid
	r.Visual[2][3] = tilemap.Cell{Tile: 1, Palette: 1}
	r.Placements = []tilemap.Placement{{ID: "gem", Type: tilemap.Pickup, Column: 3, Row: 2}}
	r.Environment[3][2].Properties = tilemap.Solid
	rotate := func() error { return r.transfer(r.captureRegion(), image.Point{}, true, tilemap.Rotate90) }
	if err := rotate(); err == nil || r.history.Len(false) != 0 || r.Placements[0].Row != 2 {
		t.Fatal("invalid transform was committed")
	}
	r.Environment[3][2].Properties = 0
	if err := rotate(); err != nil {
		t.Fatal(err)
	}
	if p := r.Placements[0]; p.Column != 2 || p.Row != 3 || p.ID != "gem" || r.Visual[3][2].Transform != tilemap.Rotate90 || !r.selection[image.Pt(2, 3)] {
		t.Fatal("inconsistent rotation")
	}
	r.restoreHistory(false)
	if r.Placements[0].Row != 2 || r.Visual[2][3].Tile != 1 {
		t.Fatal("undo rotation")
	}
}

func TestHiddenPickupCanMoveWithSpritePreview(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../../../../romkit/examples/gopickuproom")); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err = w.open(root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(mapTab)
	r := &w.room
	w.updateRoom(mapToolPoint(t, w.mapLayout(), placeSpawn), true, true)
	r.overlays[gameplayOverlay] = true
	if !r.overlays[entityOverlay] || !r.Scenery[8][6].Priority {
		t.Fatal("missing editing marker or foreground")
	}
	at := r.contentOrigin().Add(image.Pt(6, 8).Mul(r.cellSize())).Add(image.Pt(1, 1))
	g, _ := w.tiles.Snapshot()
	r.rightClick(at, g)
	if r.selectedEntity != "coin-a" {
		t.Fatalf("selected %q", r.selectedEntity)
	}
	w.entityAction("instance", "move")
	w.entityPointer(image.Pt(7, 8))
	p, ok := r.instance()
	if !ok || p.ID != "coin-a" || p.Column != 7 || p.DefinitionID != "gold-coin" || !r.Scenery[8][6].Priority {
		t.Fatalf("moved %+v", p)
	}
}

func TestCopyReservesRemovedPlacementID(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.region.entities = true
	r.region.noVisual = true
	r.Placements = []tilemap.Placement{{Column: 1, Row: 1, Type: tilemap.Pickup, ID: "pickup-1-1"}}
	r.selection = map[image.Point]bool{{1, 1}: true}
	w.regionAction("clipboard", "copy")
	w.regionAction("clipboard", "delete")
	if err := r.pasteRegion(image.Pt(1, 1)); err != nil {
		t.Fatal(err)
	}
	if r.Placements[0].ID == "pickup-1-1" {
		t.Fatal("copy reused original ID")
	}
}

func TestPaintingAndSelectionTargetsAreIndependent(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	click := func(p image.Point) { w.updateRoom(p, true, true); w.updateRoom(p, false, false) }
	click(inspectorHeader(w.mapLayout().painting).Min)
	click(mapPaintTargetBounds(t, w.mapLayout(), paintScenery).Min)
	click(mapToolPoint(t, w.mapLayout(), selectCells))
	if r.selectionScenery || r.tool != selectCells {
		t.Fatal("Select inherited the painting target")
	}
	click(w.mapLayout().toolButton("layers", "environment").Min)
	for _, target := range []roomTool{paintScenery, paintTiles} {
		click(mapPaintTargetBounds(t, w.mapLayout(), target).Min)
		if r.tool != selectCells || r.selectionScenery != (target == paintScenery) || !r.region.environment || r.region.noVisual || r.region.entities {
			t.Fatal("artwork buttons changed the active tool or affected layers")
		}
	}
	click(mapToolPoint(t, w.mapLayout(), paintTiles))
	if r.tool != paintScenery || r.dirty {
		t.Fatal("Select changed the painting target or authored map")
	}
}

func TestVisualBrushCollapse(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.transform = tilemap.Rotate90
	r.priority = true
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		w.size = size
		open := w.mapLayout()
		click := func(l mapLayout) {
			p := inspectorHeader(l.brushSection).Min.Add(image.Pt(8, 8))
			w.updateRoom(p, true, true)
			w.updateRoom(p, false, false)
		}
		click(open)
		closed := w.mapLayout()
		if closed.brushSection.Dy() != inspectorControl || closed.painting.Min.Y >= open.painting.Min.Y {
			t.Fatalf("brush did not release its space at %v", size)
		}
		for _, box := range []image.Rectangle{
			closed.pickerPanel, closed.picker, closed.filter, closed.search, closed.pickerOption(0),
			closed.transformButton(0), closed.brushNavigation(0), closed.brushField(0, 0),
		} {
			if !box.Empty() {
				t.Fatalf("collapsed brush retained a hit area %v at %v", box, size)
			}
		}
		click(closed)
		reopened := w.mapLayout()
		if reopened.picker != open.picker || reopened.brushSection != open.brushSection ||
			r.transform != tilemap.Rotate90 || !r.priority || r.dirty {
			t.Fatal("reopening changed the brush or map")
		}
	}
}

func TestMapPasteSelectedForestTile(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(mapTab)
	chooseRoom(t, w, 2)
	r := &w.room
	r.zoom = 3
	click := func(p image.Point) {
		w.updateMap(p, true, true)
		w.updateMap(p, false, false)
	}
	click(mapToolPoint(t, w.mapLayout(), selectCells).Add(image.Pt(3, 3)))
	cell := func(x int) image.Point {
		return r.contentOrigin().Add(image.Pt(x, 10).Mul(r.cellSize())).Add(image.Pt(4, 4))
	}
	action := func(id string) { click(w.mapLayout().toolButton("clipboard", id).Min.Add(image.Pt(5, 5))) }
	source, target := r.Visual[10][26], r.Visual[10][30]
	if source == target || target == (tilemap.Cell{}) {
		t.Fatal("expected distinct occupied cells")
	}
	click(cell(26))
	action("copy")
	click(cell(30))
	if !r.selection[image.Pt(30, 10)] || r.region.clipboard.bounds.Min != image.Pt(26, 10) {
		t.Fatal("failed to select source and destination")
	}
	action("paste")
	if r.region.pending || r.Visual[10][30] != source || r.Visual[10][26] != source || !r.dirty {
		t.Fatal("Paste must immediately replace the selected base tile")
	}
	w.restoreMapHistory(false)
	if r.Visual[10][30] != target || r.dirty {
		t.Fatal("undo did not restore original destination")
	}
	w.restoreMapHistory(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(mapTab)
	chooseRoom(t, w, 2)
	if w.room.Visual[10][30] != source {
		t.Fatal("paste lost on reopen")
	}
}

func TestMapPastePreviewProtectsHiddenArtwork(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.tool = selectCells
	source := tilemap.Cell{Tile: 2, Palette: 1, Transform: tilemap.FlipVertical}
	target := tilemap.Cell{Tile: 3, Priority: true}
	r.Visual[1][1], r.Visual[1][2] = source, target
	r.Environment[1][2].Properties = tilemap.Solid
	r.selectionStart = image.Pt(1, 1)
	r.selectRectangle(r.selectionStart)
	w.regionAction("clipboard", "copy")
	w.regionAction("clipboard", "paste")
	if !r.region.pending || r.history.Len(false) != 0 {
		t.Fatal("expected placement preview")
	}
	r.overlays[highArtwork] = false
	at := image.Pt(2, 1)
	if err := r.pasteRegion(at); err == nil || r.Visual[1][2] != target || !r.region.pending || r.history.Len(false) != 0 {
		t.Fatal("hidden tile not protected")
	}
	r.overlays[highArtwork] = true
	if err := r.pasteRegion(at); err != nil {
		t.Fatal(err)
	}
	if r.Visual[1][2] != source || r.Environment[1][2].Properties != tilemap.Solid || r.region.pending {
		t.Fatal("paste must replace only artwork")
	}
}

func TestMapMoveOntoOccupiedScenery(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.room
	r.tool = selectCells
	r.selectionScenery = true
	source := tilemap.Cell{Tile: 2, Palette: 1, Transform: tilemap.Rotate90}
	target := tilemap.Cell{Tile: 3, Priority: true}
	r.Scenery[1][1], r.Scenery[1][2] = &source, &target
	r.Visual[1][2] = tilemap.Cell{Tile: 4}
	r.selectionStart = image.Pt(1, 1)
	r.selectRectangle(r.selectionStart)
	r.overlays[highArtwork] = false
	if err := r.moveSelectedTiles(image.Pt(1, 0)); err == nil || r.history.Len(false) != 0 {
		t.Fatal("move into hidden scenery must be rejected")
	}
	r.overlays[highArtwork] = true
	if err := r.moveSelectedTiles(image.Pt(1, 0)); err != nil {
		t.Fatal(err)
	}
	if r.Scenery[1][1] != nil || *r.Scenery[1][2] != source || r.Visual[1][2].Tile != 4 {
		t.Fatal("move must replace only scenery")
	}
	w.restoreMapHistory(false)
	if *r.Scenery[1][1] != source || *r.Scenery[1][2] != target {
		t.Fatal("undo lost original scenery")
	}
}

func TestMapPasteForestBlock(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(mapTab)
	chooseRoom(t, w, 2)
	r := &w.room
	r.zoom = 3
	r.tool = selectCells
	drag := func(from, to image.Point) {
		point := func(cell image.Point) image.Point {
			return r.contentOrigin().Add(cell.Mul(r.cellSize())).Add(image.Pt(4, 4))
		}
		w.updateRoom(point(from), true, true)
		w.updateRoom(point(to), false, true)
		w.updateRoom(point(to), false, false)
	}
	action := func(id string) {
		p := w.mapLayout().toolButton("clipboard", id).Min.Add(image.Pt(5, 5))
		w.updateMap(p, true, true)
		w.updateMap(p, false, false)
	}
	w.regionAction("region", "rectangle")
	source := image.Pt(26, 9)
	drag(source, source.Add(image.Pt(1, 1)))
	action("copy")
	before := r.snapshot().layers
	edge := image.Pt(31, 9)
	drag(edge, edge)
	action("paste")
	if r.dirty || r.history.Len(false) != 0 || r.Visual[9][31] != before.Visual[9][31] {
		t.Fatal("out-of-bounds block paste must leave the map unchanged")
	}
	check := func(at image.Point) {
		t.Helper()
		if r.region.pending || len(r.selection) != 4 || r.history.Len(false) != 1 {
			t.Fatalf("block not committed at %v: selection=%v pending=%v", at, r.selection, r.region.pending)
		}
		for y, row := range before.Visual {
			for x, want := range row {
				p := image.Pt(x, y)
				if p.In(image.Rectangle{Min: at, Max: at.Add(image.Pt(2, 2))}) {
					q := p.Sub(at).Add(source)
					want = before.Visual[q.Y][q.X]
					if !r.selection[p] {
						t.Fatalf("missing selected cell %v", p)
					}
				}
				if r.Visual[y][x] != want || r.Environment[y][x] != before.Environment[y][x] {
					t.Fatalf("unexpected edit at %v", p)
				}
			}
		}
		w.restoreMapHistory(false)
		if r.dirty {
			t.Fatal("undo left a dirty map")
		}
	}
	// Pick a destination inside the still-selected source before Paste.
	r.clearSelection()
	drag(source, source.Add(image.Pt(1, 1)))
	action("copy")
	inside := source.Add(image.Pt(1, 0))
	drag(inside, inside)
	action("paste")
	check(inside)
	dest := image.Pt(30, 9)
	drag(dest, dest)
	action("paste")
	check(dest)
	r.clearSelection()
	drag(dest, dest.Add(image.Pt(1, 1)))
	action("paste")
	check(dest)
	r.clearSelection()
	action("paste")
	if !r.region.pending {
		t.Fatal("expected placement preview")
	}
	overlap := source.Add(image.Pt(1, 0))
	drag(overlap, overlap)
	check(overlap)
}

func TestMapDragCopiedBlockWithinSelection(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(mapTab)
	chooseRoom(t, w, 2)
	r := &w.room
	r.zoom = 3
	r.tool = selectCells
	r.selectionStart = image.Pt(26, 9)
	r.selectRectangle(image.Pt(27, 10))
	w.regionAction("clipboard", "copy")
	before := r.snapshot()
	// Grab the lower-right corner and drag onto the lower-left cell.
	point := func(x int) image.Point {
		return r.contentOrigin().Add(image.Pt(x, 10).Mul(r.cellSize())).Add(image.Pt(4, 4))
	}
	drag := func(drop int) {
		w.updateRoom(point(27), true, true)
		w.updateRoom(point(26), false, true)
		w.updateRoom(point(drop), false, false)
	}
	drag(26)
	if len(r.selection) != 4 || r.history.Len(false) != 1 {
		t.Fatal("expected one move of the entire block")
	}
	for y := 9; y <= 10; y++ {
		for x := 25; x <= 27; x++ {
			want := tilemap.Cell{}
			if x < 27 {
				want = before.layers.Visual[y][x+1]
			}
			if r.Visual[y][x] != want || r.selection[image.Pt(x, y)] != (x < 27) || r.Environment[y][x] != before.layers.Environment[y][x] {
				t.Fatalf("incorrect overlapping move at %d,%d", x, y)
			}
		}
	}
	w.restoreMapHistory(false)
	if r.dirty || len(r.selection) != 4 || r.Visual[10][27] != before.layers.Visual[10][27] {
		t.Fatal("undo did not restore the block")
	}
	// Returning to the anchor is a cancelled drag, not a paste-target click.
	drag(27)
	if r.dirty || len(r.selection) != 4 {
		t.Fatal("dragging back to the anchor collapsed the selection")
	}
}
