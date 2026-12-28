package editor

import (
	"image"
	"os"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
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
	w.selectTab(shell.MapTab)
	w.Map.Room.Layers = tilemap.NewLayers()
	return w
}

func TestEnvironmentStroke(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Visual[1][1].Priority = true
	r.Environment[1][1].Properties = tilemap.Hazard
	r.Placements = []tilemap.Placement{{Row: 1, Column: 2, Type: tilemap.Pickup, ID: "coin"}}
	r.Env.Shape = "rectangle"
	r.Env.Dragging = true
	r.Env.Start = image.Pt(1, 1)
	r.Footprint(image.Pt(3, 2), w.Map.ApplyEnvironment)
	if r.History.Len(false) != 1 || r.Environment[1][1].Properties != tilemap.Hazard|tilemap.Solid || r.Environment[1][2].Properties != 0 || !r.Visual[1][1].Priority {
		t.Fatal("stroke changed unrelated data")
	}
	r.RestoreHistory(false)
	if r.Environment[2][3].Properties != 0 {
		t.Fatal("partial undo")
	}
	r.RestoreHistory(true)
	r.Env.Operation = "erase"
	r.Env.Shape = "fill"
	r.History.StrokeRecorded = false
	r.Footprint(image.Pt(1, 1), w.Map.ApplyEnvironment)
	if r.Environment[1][1].Properties != tilemap.Hazard || r.Environment[2][3].Properties != 0 {
		t.Fatal("flood erase")
	}
}

func TestEntityBrowserPlacementAndDuplicate(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Entities.Filter = "pickup"
	r.Entities.Query = "GeM"
	r.Tool = mapeditor.PlaceSpawn
	l := w.Map.Layout()
	if len(w.Map.EntityChoices()) != 1 {
		t.Fatal("kind and name filter")
	}
	w.Map.PickEntity(l.EntityOption(0).Min, l)
	w.Map.EntityPointer(image.Pt(2, 1))
	id := r.SelectedEntity
	w.Map.EntityAction("instance", "duplicate")
	w.Map.EntityPointer(image.Pt(3, 1))
	if len(r.Placements) != 2 || id == r.SelectedEntity || r.Placements[0].DefinitionID != r.Placements[1].DefinitionID {
		t.Fatal("duplicate identity")
	}
	w.Map.EntityAction("instance", "remove")
	r.RestoreHistory(false)
	if len(r.Placements) != 2 {
		t.Fatal("undo remove")
	}
	r.RestoreHistory(false)
	if len(r.Placements) != 1 || r.Placements[0].ID != id {
		t.Fatal("undo duplicate")
	}
}

func TestRegionLayerIsolationClipboardAndConflicts(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	art := tilemap.Cell{Tile: 2, Transform: tilemap.FlipHorizontal, Palette: 1, Priority: true}
	r.Visual[2][1] = art
	r.Environment[2][1].Properties = tilemap.Solid
	r.Placements = []tilemap.Placement{{ID: "coin", Type: tilemap.Pickup, DefinitionID: "gold", Column: 2, Row: 2}}
	r.SelectionStart = image.Pt(1, 2)
	r.SelectRectangle(image.Pt(2, 2))
	if err := r.MoveSelectedTiles(image.Pt(0, 1)); err != nil {
		t.Fatal(err)
	}
	if r.Visual[3][1] != art || r.Environment[2][1].Properties != tilemap.Solid || r.Placements[0].Row != 2 {
		t.Fatal("visual move crossed layers")
	}
	r.RestoreHistory(false)
	w.Map.RegionAction("layers", "environment")
	w.Map.RegionAction("layers", "entities")
	w.Map.RegionAction("clipboard", "duplicate")
	if err := r.PasteRegion(image.Pt(31, 2)); err == nil {
		t.Fatal("outside map accepted")
	}
	if err := r.PasteRegion(image.Pt(1, 2)); err == nil || r.History.Len(false) != 0 {
		t.Fatal("occupied destination")
	}
	if err := r.PasteRegion(image.Pt(4, 4)); err != nil {
		t.Fatal(err)
	}
	if r.Visual[4][4] != art || r.Environment[4][4].Properties != tilemap.Solid || len(r.Placements) != 2 || r.Placements[1].ID == "coin" || r.Placements[1].DefinitionID != "gold" || r.Placements[1].Column != 5 {
		t.Fatal("incomplete duplicate")
	}
	r.RestoreHistory(false)
	if r.Visual[4][4] != (tilemap.Cell{}) || len(r.Placements) != 1 || r.Environment[4][4].Properties != 0 {
		t.Fatal("partial undo")
	}
	r.RestoreHistory(true)
	id := r.Placements[1].ID
	w.Map.RegionAction("clipboard", "cut")
	w.Map.RegionAction("clipboard", "paste")
	if err := r.PasteRegion(image.Pt(5, 5)); err != nil || r.Placements[1].ID != id {
		t.Fatalf("cut identity: %v", err)
	}
}

func TestToolInspectorGeometry(t *testing.T) {
	w := toolWorkspace(t)
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		w.Size = size
		for _, tool := range []mapeditor.RoomTool{mapeditor.PaintSolid, mapeditor.PlaceSpawn, mapeditor.SelectCells, mapeditor.InspectCells} {
			w.Map.Room.Tool = tool
			l := w.Map.Layout()
			if l.Clip.Empty() || len(l.Tools) == 0 {
				t.Fatal("missing inspector")
			}
			for _, s := range l.Tools {
				if s.Body.Empty() {
					continue
				}
				for i := range s.Controls {
					b := s.Control(i)
					if s.ID == "layers" {
						for j := range mapeditor.Inspector.PaintTargets {
							target := l.PaintTarget(j)
							if target.Empty() || !target.In(s.Body) || target.Overlaps(b) {
								t.Fatalf("artwork target %d overlaps layer %d or exceeds bounds at %v", j, i, size)
							}
						}
					}
					if !b.In(s.Body) {
						t.Fatalf("%s control %d exceeds body at %v", s.ID, i, size)
					}
				}
			}
			w.Map.Room.InspectorScroll[tool.Layer()] = l.ScrollLimit
			l = w.Map.Layout()
			if !l.Visibility.In(l.Clip) {
				t.Fatalf("unreachable visibility: %v in %v", l.Visibility, l.Clip)
			}
		}
	}
}

func TestRegionRotatePreservesInstanceAndBlocksConflicts(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Region.Environment = true
	r.Region.Entities = true
	r.SelectionStart = image.Pt(2, 2)
	r.SelectRectangle(image.Pt(3, 2))
	r.Environment[2][2].Properties = tilemap.Solid
	r.Visual[2][3] = tilemap.Cell{Tile: 1, Palette: 1}
	r.Placements = []tilemap.Placement{{ID: "gem", Type: tilemap.Pickup, Column: 3, Row: 2}}
	r.Environment[3][2].Properties = tilemap.Solid
	rotate := func() error { return r.Transfer(r.CaptureRegion(), image.Point{}, true, tilemap.Rotate90) }
	if err := rotate(); err == nil || r.History.Len(false) != 0 || r.Placements[0].Row != 2 {
		t.Fatal("invalid transform was committed")
	}
	r.Environment[3][2].Properties = 0
	if err := rotate(); err != nil {
		t.Fatal(err)
	}
	if p := r.Placements[0]; p.Column != 2 || p.Row != 3 || p.ID != "gem" || r.Visual[3][2].Transform != tilemap.Rotate90 || !r.Selection[image.Pt(2, 3)] {
		t.Fatal("inconsistent rotation")
	}
	r.RestoreHistory(false)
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
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	w.Map.UpdateRoom(mapToolPoint(t, w.Map.Layout(), mapeditor.PlaceSpawn), true, true)
	r.Overlays[mapeditor.GameplayOverlay] = true
	if !r.Overlays[mapeditor.EntityOverlay] || !r.Scenery[8][6].Priority {
		t.Fatal("missing editing marker or foreground")
	}
	at := r.ContentOrigin().Add(image.Pt(6, 8).Mul(r.CellSize())).Add(image.Pt(1, 1))
	g := w.tiles.Snapshot()
	r.RightClick(at, g)
	if r.SelectedEntity != "coin-a" {
		t.Fatalf("selected %q", r.SelectedEntity)
	}
	w.Map.EntityAction("instance", "move")
	w.Map.EntityPointer(image.Pt(7, 8))
	p, ok := r.Instance()
	if !ok || p.ID != "coin-a" || p.Column != 7 || p.DefinitionID != "gold-coin" || !r.Scenery[8][6].Priority {
		t.Fatalf("moved %+v", p)
	}
}

func TestCopyReservesRemovedPlacementID(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Region.Entities = true
	r.Region.NoVisual = true
	r.Placements = []tilemap.Placement{{Column: 1, Row: 1, Type: tilemap.Pickup, ID: "pickup-1-1"}}
	r.Selection = map[image.Point]bool{{1, 1}: true}
	w.Map.RegionAction("clipboard", "copy")
	w.Map.RegionAction("clipboard", "delete")
	if err := r.PasteRegion(image.Pt(1, 1)); err != nil {
		t.Fatal(err)
	}
	if r.Placements[0].ID == "pickup-1-1" {
		t.Fatal("copy reused original ID")
	}
}

func TestPaintingAndSelectionTargetsAreIndependent(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	click := func(p image.Point) { w.Map.UpdateRoom(p, true, true); w.Map.UpdateRoom(p, false, false) }

	click(mapPaintTargetBounds(t, w.Map.Layout(), mapeditor.PaintScenery).Min)
	click(mapToolPoint(t, w.Map.Layout(), mapeditor.SelectCells))
	if r.SelectionScenery || r.Tool != mapeditor.SelectCells {
		t.Fatal("Select inherited the painting target")
	}
	click(w.Map.Layout().ToolButton("layers", "environment").Min)
	for _, target := range []mapeditor.RoomTool{mapeditor.PaintScenery, mapeditor.PaintTiles} {
		click(mapPaintTargetBounds(t, w.Map.Layout(), target).Min)
		if r.Tool != mapeditor.SelectCells || r.SelectionScenery != (target == mapeditor.PaintScenery) || !r.Region.Environment || r.Region.NoVisual || r.Region.Entities {
			t.Fatal("artwork buttons changed the active tool or affected layers")
		}
	}
	click(mapToolPoint(t, w.Map.Layout(), mapeditor.SelectCells))
	if r.Tool != mapeditor.PaintScenery || r.Dirty {
		t.Fatal("Select changed the painting target or authored map")
	}
}

func TestVisualBrushCollapse(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Transform = tilemap.Rotate90
	r.Priority = true
	for _, size := range []image.Point{{initialWidth, initialHeight}, {minWidth, minHeight}} {
		w.Size = size
		open := w.Map.Layout()
		click := func(l mapeditor.Layout) {
			p := mapeditor.InspectorHeader(l.BrushSection).Min.Add(image.Pt(8, 8))
			w.Map.UpdateRoom(p, true, true)
			w.Map.UpdateRoom(p, false, false)
		}
		click(open)
		closed := w.Map.Layout()
		if closed.BrushSection.Dy() != mapeditor.InspectorControl || closed.Visibility.Min.Y >= open.Visibility.Min.Y {
			t.Fatalf("brush did not release its space at %v", size)
		}
		for _, box := range []image.Rectangle{
			closed.PickerPanel, closed.Picker, closed.Filter, closed.Search, closed.PickerOption(0),
			closed.PlacementColors().Trigger(), closed.PaletteShortcut(),
		} {
			if !box.Empty() {
				t.Fatalf("collapsed brush retained a hit area %v at %v", box, size)
			}
		}
		for _, box := range []image.Rectangle{closed.TransformButton(0), closed.PaintTarget(0), closed.PaintTarget(1), closed.PriorityButton(0)} {
			if box.Empty() || !box.In(closed.Toolbar.Bounds) {
				t.Fatal("collapsing Brush hid a toolbar action")
			}
		}
		click(closed)
		reopened := w.Map.Layout()
		if reopened.Picker != open.Picker || reopened.BrushSection != open.BrushSection ||
			r.Transform != tilemap.Rotate90 || !r.Priority || r.Dirty {
			t.Fatal("reopening changed the brush or map")
		}
	}
}

func TestMapPasteSelectedForestTile(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 2)
	r := &w.Map.Room
	r.Zoom = 3
	click := func(p image.Point) {
		w.Map.UpdateMap(p, true, true)
		w.Map.UpdateMap(p, false, false)
	}
	click(mapToolPoint(t, w.Map.Layout(), mapeditor.SelectCells).Add(image.Pt(3, 3)))
	cell := func(x int) image.Point {
		return r.ContentOrigin().Add(image.Pt(x, 10).Mul(r.CellSize())).Add(image.Pt(4, 4))
	}
	action := func(id string) { click(w.Map.Layout().ToolButton("clipboard", id).Min.Add(image.Pt(5, 5))) }
	source, target := r.Visual[10][26], r.Visual[10][30]
	if source == target || target == (tilemap.Cell{}) {
		t.Fatal("expected distinct occupied cells")
	}
	click(cell(26))
	action("copy")
	click(cell(30))
	if !r.Selection[image.Pt(30, 10)] || r.Region.Clipboard.Bounds.Min != image.Pt(26, 10) {
		t.Fatal("failed to select source and destination")
	}
	action("paste")
	if r.Region.Pending || r.Visual[10][30] != source || r.Visual[10][26] != source || !r.Dirty {
		t.Fatal("Paste must immediately replace the selected base tile")
	}
	w.Map.RestoreMapHistory(false)
	if r.Visual[10][30] != target || r.Dirty {
		t.Fatal("undo did not restore original destination")
	}
	w.Map.RestoreMapHistory(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 2)
	if w.Map.Room.Visual[10][30] != source {
		t.Fatal("paste lost on reopen")
	}
}

func TestMapPastePreviewProtectsHiddenArtwork(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Tool = mapeditor.SelectCells
	source := tilemap.Cell{Tile: 2, Palette: 1, Transform: tilemap.FlipVertical}
	target := tilemap.Cell{Tile: 3, Priority: true}
	r.Visual[1][1], r.Visual[1][2] = source, target
	r.Environment[1][2].Properties = tilemap.Solid
	r.SelectionStart = image.Pt(1, 1)
	r.SelectRectangle(r.SelectionStart)
	w.Map.RegionAction("clipboard", "copy")
	w.Map.RegionAction("clipboard", "paste")
	if !r.Region.Pending || r.History.Len(false) != 0 {
		t.Fatal("expected placement preview")
	}
	r.Overlays[mapeditor.HighArtwork] = false
	at := image.Pt(2, 1)
	if err := r.PasteRegion(at); err == nil || r.Visual[1][2] != target || !r.Region.Pending || r.History.Len(false) != 0 {
		t.Fatal("hidden tile not protected")
	}
	r.Overlays[mapeditor.HighArtwork] = true
	if err := r.PasteRegion(at); err != nil {
		t.Fatal(err)
	}
	if r.Visual[1][2] != source || r.Environment[1][2].Properties != tilemap.Solid || r.Region.Pending {
		t.Fatal("paste must replace only artwork")
	}
}

func TestMapMoveOntoOccupiedScenery(t *testing.T) {
	w := toolWorkspace(t)
	r := &w.Map.Room
	r.Tool = mapeditor.SelectCells
	r.SelectionScenery = true
	source := tilemap.Cell{Tile: 2, Palette: 1, Transform: tilemap.Rotate90}
	target := tilemap.Cell{Tile: 3, Priority: true}
	r.Scenery[1][1], r.Scenery[1][2] = &source, &target
	r.Visual[1][2] = tilemap.Cell{Tile: 4}
	r.SelectionStart = image.Pt(1, 1)
	r.SelectRectangle(r.SelectionStart)
	r.Overlays[mapeditor.HighArtwork] = false
	if err := r.MoveSelectedTiles(image.Pt(1, 0)); err == nil || r.History.Len(false) != 0 {
		t.Fatal("move into hidden scenery must be rejected")
	}
	r.Overlays[mapeditor.HighArtwork] = true
	if err := r.MoveSelectedTiles(image.Pt(1, 0)); err != nil {
		t.Fatal(err)
	}
	if r.Scenery[1][1] != nil || *r.Scenery[1][2] != source || r.Visual[1][2].Tile != 4 {
		t.Fatal("move must replace only scenery")
	}
	w.Map.RestoreMapHistory(false)
	if *r.Scenery[1][1] != source || *r.Scenery[1][2] != target {
		t.Fatal("undo lost original scenery")
	}
}

func TestMapPasteForestBlock(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 2)
	r := &w.Map.Room
	r.Zoom = 3
	r.Tool = mapeditor.SelectCells
	drag := func(from, to image.Point) {
		point := func(cell image.Point) image.Point {
			return r.ContentOrigin().Add(cell.Mul(r.CellSize())).Add(image.Pt(4, 4))
		}
		w.Map.UpdateRoom(point(from), true, true)
		w.Map.UpdateRoom(point(to), false, true)
		w.Map.UpdateRoom(point(to), false, false)
	}
	action := func(id string) {
		p := w.Map.Layout().ToolButton("clipboard", id).Min.Add(image.Pt(5, 5))
		w.Map.UpdateMap(p, true, true)
		w.Map.UpdateMap(p, false, false)
	}
	w.Map.RegionAction("region", "rectangle")
	source := image.Pt(26, 9)
	drag(source, source.Add(image.Pt(1, 1)))
	action("copy")
	before := r.Snapshot().Layers
	edge := image.Pt(31, 9)
	drag(edge, edge)
	action("paste")
	if r.Dirty || r.History.Len(false) != 0 || r.Visual[9][31] != before.Visual[9][31] {
		t.Fatal("out-of-bounds block paste must leave the map unchanged")
	}
	check := func(at image.Point) {
		t.Helper()
		if r.Region.Pending || len(r.Selection) != 4 || r.History.Len(false) != 1 {
			t.Fatalf("block not committed at %v: selection=%v pending=%v", at, r.Selection, r.Region.Pending)
		}
		for y, row := range before.Visual {
			for x, want := range row {
				p := image.Pt(x, y)
				if p.In(image.Rectangle{Min: at, Max: at.Add(image.Pt(2, 2))}) {
					q := p.Sub(at).Add(source)
					want = before.Visual[q.Y][q.X]
					if !r.Selection[p] {
						t.Fatalf("missing selected cell %v", p)
					}
				}
				if r.Visual[y][x] != want || r.Environment[y][x] != before.Environment[y][x] {
					t.Fatalf("unexpected edit at %v", p)
				}
			}
		}
		w.Map.RestoreMapHistory(false)
		if r.Dirty {
			t.Fatal("undo left a dirty map")
		}
	}
	// Pick a destination inside the still-selected source before Paste.
	r.ClearSelection()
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
	r.ClearSelection()
	drag(dest, dest.Add(image.Pt(1, 1)))
	action("paste")
	check(dest)
	r.ClearSelection()
	action("paste")
	if !r.Region.Pending {
		t.Fatal("expected placement preview")
	}
	overlap := source.Add(image.Pt(1, 0))
	drag(overlap, overlap)
	check(overlap)
}

func TestMapDragCopiedBlockWithinSelection(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 2)
	r := &w.Map.Room
	r.Zoom = 3
	r.Tool = mapeditor.SelectCells
	r.SelectionStart = image.Pt(26, 9)
	r.SelectRectangle(image.Pt(27, 10))
	w.Map.RegionAction("clipboard", "copy")
	before := r.Snapshot()
	// Grab the lower-right corner and drag onto the lower-left cell.
	point := func(x int) image.Point {
		return r.ContentOrigin().Add(image.Pt(x, 10).Mul(r.CellSize())).Add(image.Pt(4, 4))
	}
	drag := func(drop int) {
		w.Map.UpdateRoom(point(27), true, true)
		w.Map.UpdateRoom(point(26), false, true)
		w.Map.UpdateRoom(point(drop), false, false)
	}
	drag(26)
	if len(r.Selection) != 4 || r.History.Len(false) != 1 {
		t.Fatal("expected one move of the entire block")
	}
	for y := 9; y <= 10; y++ {
		for x := 25; x <= 27; x++ {
			want := tilemap.Cell{}
			if x < 27 {
				want = before.Layers.Visual[y][x+1]
			}
			if r.Visual[y][x] != want || r.Selection[image.Pt(x, y)] != (x < 27) || r.Environment[y][x] != before.Layers.Environment[y][x] {
				t.Fatalf("incorrect overlapping move at %d,%d", x, y)
			}
		}
	}
	w.Map.RestoreMapHistory(false)
	if r.Dirty || len(r.Selection) != 4 || r.Visual[10][27] != before.Layers.Visual[10][27] {
		t.Fatal("undo did not restore the block")
	}
	// Returning to the anchor is a cancelled drag, not a paste-target click.
	drag(27)
	if r.Dirty || len(r.Selection) != 4 {
		t.Fatal("dragging back to the anchor collapsed the selection")
	}
}

func TestBrushIconsOnMapToolbar(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w.Layout(size.X, size.Y)
		l := w.Map.Layout()
		art, info := l.BrushPreview, l.BrushInfo
		body := ui.LayoutExpansion(l.BrushSection).Content
		if art.Empty() || art.Max.X != info.Min.X || art.Min.Y != info.Min.Y || art.Max.Y != info.Max.Y || art.Min != body.Min || art.Dx() != body.Dx()/2 || info.Max.X != body.Max.X {
			t.Fatalf("%v: uneven brush preview %v %v", size, art, info)
		}
		grid, skip := l.PickerOption(0), l.PickerOption(1)
		if grid.Size() != ui.IconOnly.Size() || grid.Min.Y != l.Search.Min.Y || grid.Max.Y != l.Search.Max.Y ||
			grid.Min.X != l.Search.Max.X+ui.ToolbarButtonGap || !grid.In(l.Clip) || grid.Max.Y >= l.PickerPanel.Min.Y ||
			skip.Overlaps(l.Filter) || skip.Max.Y >= l.Search.Min.Y {
			t.Fatal("group search or grid button overlap", size, l.Search, grid, l.Filter, skip)
		}
		choices := []image.Rectangle{l.PaintTarget(0), l.PaintTarget(1), l.PriorityButton(0), l.PriorityButton(1)}
		var transforms []image.Rectangle
		for i := range mapeditor.Inspector.BrushControls {
			transforms = append(transforms, l.TransformButton(i))
		}
		if choices[0].Min.Y != transforms[0].Min.Y || transforms[0].Min.X <= choices[3].Max.X || choices[0].Min.X <= mapeditor.Toolbar.ControlBounds(l.Toolbar, "selection").Max.X {
			t.Fatal("brush rows overlap")
		}
		for _, row := range [][]image.Rectangle{choices, transforms} {
			for i, b := range row {
				if b.Size() != ui.IconOnly.Size() || !b.In(l.Toolbar.Bounds) || b.Min.Y != row[0].Min.Y || i > 0 && b.Min.X-row[i-1].Max.X < ui.ToolbarButtonGap {
					t.Fatalf("%v: nonstandard toolbar control %v in %v", size, b, row)
				}
			}
		}
		click := func(p image.Point) { w.Map.UpdateRoom(p, true, true); w.Map.UpdateRoom(p, false, false) }
		click(mapPaintTargetBounds(t, l, mapeditor.PaintScenery).Min)
		hidden, canvasHidden := r.Browser.HideGrid, r.HideGrid
		click(grid.Min.Add(image.Pt(3, 3)))
		if r.Browser.HideGrid == hidden || r.HideGrid != canvasHidden || r.Dirty {
			t.Fatal("group grid toggle changed canvas or project")
		}
		click(grid.Min.Add(image.Pt(3, 3)))
		previous := r.BrushName()
		w.Map.StepBrush(1, l)
		if r.BrushName() == previous || r.Tool != mapeditor.PaintScenery || r.Dirty {
			t.Fatal("group change lost brush layer or changed artwork")
		}
		click(mapPaintTargetBounds(t, l, mapeditor.PaintTiles).Min)
		if r.Tool != mapeditor.PaintTiles || r.Dirty {
			t.Fatal("base target")
		}
	}
}
