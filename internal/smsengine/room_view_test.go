package smsengine

import (
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestRoomViewportZoomScrollAndViewControls(t *testing.T) {
	w := workspace{size: image.Pt(initialWidth, initialHeight)}
	layout := w.mapLayout()
	zoomSlider := layout.toolbar.ZoomSlider()
	view := roomViewport{zoom: defaultRoomZoom, bounds: layout.viewport}
	if view.zoom != 4 || view.cellSize() != 32 || view.scrollLimit().X == 0 || view.scrollLimit().Y == 0 {
		t.Fatal("the map should open at 4× with both scrollbars in the default window")
	}
	view.updateViewport(zoomSlider.Bounds.Max.Sub(image.Pt(1, 1)), true, true, zoomSlider)
	if view.zoom != 8 {
		t.Fatalf("slider ended at %d×, want 8×", view.zoom)
	}
	view.updateViewport(image.Point{}, false, false, zoomSlider)
	for _, vertical := range []bool{false, true} {
		bar := view.scrollbar(vertical)
		if !view.updateViewport(bar.Thumb.Min, true, true, zoomSlider) {
			t.Fatal("scrollbar did not capture the drag")
		}
		view.updateViewport(bar.Track.Max, false, true, zoomSlider)
		view.updateViewport(image.Point{}, false, false, zoomSlider)
	}
	if view.offset != view.scrollLimit() {
		t.Fatalf("scrollbars stopped at %v, want %v", view.offset, view.scrollLimit())
	}
	last := view.bounds.Max.Sub(image.Pt(1, 1))
	if cell, ok := view.cellAt(last); !ok || cell != image.Pt(31, 23) {
		t.Fatalf("bottom-right click hit %v, want last map cell", cell)
	}
	view.updateViewport(zoomSlider.Bounds.Min, true, true, zoomSlider)
	if view.zoom != 1 || view.offset != (image.Point{}) {
		t.Fatalf("zooming out left zoom %d× and offset %v", view.zoom, view.offset)
	}
	if _, ok := view.cellAt(last); ok {
		t.Fatal("the area outside the map should not accept painting")
	}
}

func TestWorkspaceLayoutUsesWindowDimensions(t *testing.T) {
	w := workspace{room: roomEditor{roomViewport: roomViewport{zoom: defaultRoomZoom}}}
	for _, size := range []image.Point{image.Pt(minWidth, minHeight), image.Pt(1600, 960)} {
		width, height := w.Layout(size.X, size.Y)
		if image.Pt(width, height) != size {
			t.Fatalf("layout returned %dx%d for window %v", width, height, size)
		}
		layout := w.mapLayout()
		actors := w.actorLayout()
		inspectorWidth := ui.InspectorWidth(width)
		if layout.rail.Min.X != ui.WorkspaceMargin || layout.rail.Dx() != ui.ToolRailWidth ||
			layout.sidebar.Dx() != inspectorWidth || actors.right != layout.sidebar ||
			layout.tool(1).Min.Y-layout.tool(0).Max.Y != ui.ToolbarButtonGap {
			t.Fatalf("inconsistent workspace docks at %v: rail %v, Map %v, actors %v", size, layout.rail, layout.sidebar, actors.right)
		}
		if layout.viewport.Overlaps(layout.sidebar) || !layout.control(5).In(layout.sidebar) {
			t.Fatalf("map sidebar overlaps or clips its controls at %v", size)
		}
		for index := range overlayLabels {
			if !layout.overlayOption(index).In(layout.sidebar) {
				t.Fatalf("overlay control clipped at %v", size)
			}
		}
		priorityBox := layout.priorityDropdown()
		if priorityBox.Size() != layout.artworkDropdown(paintTiles).Size() ||
			priorityBox.Min.Y-layout.overlayOption(gameplayOverlay).Max.Y < 5 ||
			layout.artworkDropdown(paintTiles).Min.Y < priorityBox.Max.Y+4 ||
			layout.artworkDropdown(selectCells).Min.Y < priorityBox.Max.Y+4 {
			t.Fatal("priority art should match the paint dropdown size and have clear space above and below")
		}
		pickerPanel := layout.pickerPanel
		paintBox := layout.artworkDropdown(paintTiles)
		bar := w.room.pickerScrollbar(layout, pickerCount+1)
		if pickerPanel.Min.X != paintBox.Min.X || pickerPanel.Max.X != paintBox.Max.X ||
			pickerPanel.Min.Y-paintBox.Max.Y < 10 || !bar.Track.In(pickerPanel) ||
			layout.picker.Min.X-pickerPanel.Min.X < 4 ||
			bar.Track.Min.X-layout.picker.Max.X < 4 ||
			(pickerPanel.Max.X-16-layout.picker.Max.X)-(layout.picker.Min.X-pickerPanel.Min.X) > 1 {
			t.Fatal("tile grid, padding, and scrollbar do not align with the paint dropdown")
		}
		for index := range 6 {
			if layout.control(index).Size() != layout.selectionControl(index).Size() ||
				!layout.selectionControl(index).In(layout.sidebar) {
				t.Fatalf("selection control %d does not match Visual or fit the sidebar", index)
			}
		}
		frame := w.frame()
		if frame.Top.Max.Y != toolbarHeight || frame.Bottom.Min.Y != size.Y-statusHeight ||
			frame.Content.Min.Y != frame.Top.Max.Y || frame.Content.Max.Y != frame.Bottom.Min.Y {
			t.Fatalf("workspace regions do not meet at %v: %+v", size, frame)
		}
		actions := actionRects(width)
		navEnd := navRect(width, len(navLabels)-1).Max.X
		if actions[saveAction].Min.X-navEnd < ui.ToolbarButtonGap ||
			actions[openAction].Max.X != width-ui.PanelPadding {
			t.Fatalf("toolbar groups overlap or lose their padding at %v", size)
		}
		wantButton := image.Pt(ui.ToolbarButtonWidth, ui.ToolbarButtonHeight)
		for _, action := range []shellAction{saveAction, openAction} {
			if actions[action].Size() != wantButton {
				t.Fatalf("application action has inconsistent size: %v", actions[action])
			}
		}
		for i, action := range emulatorActions {
			bounds := w.emulatorActionBounds(i)
			if !actions[action].Empty() || bounds.Size() != wantButton || !bounds.In(w.secondaryToolbar().Bounds) {
				t.Fatalf("Emulator action is outside its secondary toolbar: %v", bounds)
			}
		}
		for index := range navLabels {
			if navRect(width, index).Size() != wantButton {
				t.Fatalf("navigation button %d has inconsistent size", index)
			}
		}
		for _, bounds := range []image.Rectangle{layout.tool(0), layout.control(0), layout.toolbar.GridButton(), animationSwitch(actors), spriteGridButton(actors)} {
			if bounds.Size() != wantButton {
				t.Fatalf("editor action has inconsistent size: %v", bounds)
			}
		}
		if w.room.bounds != layout.viewport {
			t.Fatal("map hit testing and drawing use different bounds")
		}
		if size.X == minWidth {
			w.room.setOffset(w.room.scrollLimit())
			if w.room.offset.X == 0 {
				t.Fatal("the map should scroll horizontally in the narrower window")
			}
		} else if w.room.offset != w.room.scrollLimit() || w.room.offset.X != 0 {
			t.Fatalf("map retained an out-of-range offset after expanding: %v", w.room.offset)
		}
	}
}

func TestTilesetScrollsAfterNineRows(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	cfg, err := w.project.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	first := cfg.Tiles.Tiles[0]
	for len(cfg.Tiles.Tiles) <= pickerCount {
		cfg.Tiles.Tiles = append(cfg.Tiles.Tiles, first)
	}
	if err := w.project.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	layout := w.mapLayout()
	w.updateRoom(createRoom.Min, true, true)
	if layout.picker.Size() != image.Pt(7*layout.pickerCell, 9*layout.pickerCell) {
		t.Fatalf("tile grid size = %v, want seven columns by nine rows", layout.picker.Size())
	}
	if bar := w.room.pickerScrollbar(layout, 63); !bar.Thumb.Empty() {
		t.Fatal("63 tiles should fit without scrolling")
	}
	bar := w.room.pickerScrollbar(layout, 64)
	if offset := bar.OffsetAt(bar.Track.Max, 0); offset != 1 {
		t.Fatalf("64 tiles should add one scrollable row, got %d", offset)
	}
	w.updateRoom(bar.Thumb.Min, true, true)
	w.updateRoom(bar.Track.Max, false, true)
	w.updateRoom(bar.Track.Max, false, false)
	w.updateRoom(layout.picker.Min.Add(image.Pt(2, 8*layout.pickerCell+2)), true, true)
	if w.room.pickerRow != 1 || w.room.selected != 63 {
		t.Fatalf("dragging to the end and selecting the final tile got row %d, tile %d", w.room.pickerRow, w.room.selected)
	}
}

func TestRoomWheelZoomAnchorsCursorAndClamps(t *testing.T) {
	view := roomViewport{zoom: defaultRoomZoom, bounds: image.Rect(64, 48, 464, 448)}
	view.setOffset(image.Pt(100, 96))
	cursor := image.Pt(164, 176)
	cell, _ := view.cellAt(cursor)

	view.zoomByWheel(cursor, 1)
	if at, ok := view.cellAt(cursor); view.zoom != 5 || !ok || at != cell {
		t.Fatalf("zoom in moved cursor from %v to %v at %d×", cell, at, view.zoom)
	}
	view.zoomByWheel(cursor, -1)
	if at, ok := view.cellAt(cursor); view.zoom != 4 || !ok || at != cell {
		t.Fatalf("zoom out moved cursor from %v to %v at %d×", cell, at, view.zoom)
	}
	view.zoomByWheel(view.bounds.Max, 1)
	if view.zoom != 4 {
		t.Fatal("a wheel event outside the canvas changed the zoom")
	}
	for range 10 {
		view.zoomByWheel(cursor, 1)
	}
	if view.zoom != maxRoomZoom {
		t.Fatalf("maximum zoom = %d×", view.zoom)
	}
	for range 10 {
		view.zoomByWheel(cursor, -1)
	}
	if view.zoom != 1 || view.offset != (image.Point{}) {
		t.Fatalf("minimum zoom = %d× with offset %v", view.zoom, view.offset)
	}
}

func TestRoomSelectionTransformsEntriesInPlace(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	w.updateRoom(createRoom.Min, true, true)
	w.room.dirty = false
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return w.room.contentOrigin().Add(image.Pt(x*w.room.cellSize()+2, y*w.room.cellSize()+2))
	}
	click(layout.tool(3).Min)
	click(at(1, 1))
	w.updateRoom(at(2, 2), false, true)
	w.updateRoom(at(2, 2), false, false)
	if len(w.room.selection) != 4 || w.room.dirty {
		t.Fatalf("selection should highlight four cells without editing: %v", w.room.selection)
	}
	click(layout.selectionControl(3).Min)
	for y := 0; y <= 3; y++ {
		for x := 0; x <= 3; x++ {
			want := tilemap.Identity
			if x >= 1 && x <= 2 && y >= 1 && y <= 2 {
				want = tilemap.Rotate90
			}
			if got := w.room.Visual[y][x].Transform; got != want {
				t.Fatalf("cell (%d,%d) has transform %q, want %q", x, y, got, want)
			}
		}
	}
	click(layout.artworkDropdown(selectCells).Min)
	click(mapDropdown(layout.artworkDropdown(selectCells)).Row(1).Min)
	w.room.Scenery[1][1] = &tilemap.Cell{Priority: true, Palette: 1}
	click(layout.selectionControl(0).Min)
	if cell := w.room.Scenery[1][1]; cell.Transform != tilemap.FlipHorizontal || !cell.Priority || cell.Palette != 1 {
		t.Fatalf("scenery transform changed unrelated attributes: %+v", cell)
	}
	if w.room.Scenery[1][2] != nil || w.room.Visual[1][1].Transform != tilemap.Rotate90 {
		t.Fatal("scenery transform changed base tiles or filled empty scenery")
	}
	click(layout.contextButton(1).Min)
	if len(w.room.selection) != 0 {
		t.Fatal("Clear selection left selected entries")
	}
}

func TestRoomSelectionAttributesMoveAndPriorityFilter(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	w.updateRoom(createRoom.Min, true, true)
	room := &w.room
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return room.contentOrigin().Add(image.Pt(x*room.cellSize()+2, y*room.cellSize()+2))
	}

	room.Visual[1][1] = tilemap.Cell{Tile: 1}
	room.Visual[1][2] = tilemap.Cell{Tile: 2}
	room.Scenery[1][1] = &tilemap.Cell{Tile: 3, Priority: true}
	room.Environment[1][1].Properties = tilemap.Solid

	click(layout.tool(3).Min)
	click(at(1, 1))
	w.updateRoom(at(2, 1), false, true)
	w.updateRoom(at(2, 1), false, false)
	click(layout.selectionAttribute(0).Min)
	click(layout.selectionAttribute(1).Min)
	if room.Visual[1][1].Palette != 1 || !room.Visual[1][2].Priority {
		t.Fatal("palette and priority changes did not apply to the selection")
	}
	click(layout.selectionAttribute(0).Min)
	click(layout.selectionAttribute(1).Min)
	if room.Visual[1][1].Palette != 0 || room.Visual[1][2].Priority {
		t.Fatal("selection toggles did not switch back to zero")
	}
	click(layout.selectionAttribute(0).Min)
	click(layout.selectionAttribute(1).Min)
	click(at(1, 1))
	w.updateRoom(at(2, 1), false, true)
	if room.Visual[1][1].Tile != 1 {
		t.Fatal("drag should update the preview before committing the move")
	}
	w.updateRoom(at(2, 1), false, false)
	_, moved := room.selection[image.Pt(3, 1)]
	if room.Visual[1][1] != (tilemap.Cell{}) || room.Visual[1][2].Tile != 1 || room.Visual[1][3].Tile != 2 ||
		!moved || room.Scenery[1][1].Tile != 3 || room.Environment[1][1].Properties != tilemap.Solid {
		t.Fatal("overlapping move did not preserve the entries or changed another layer")
	}
	click(roomToolbarAction(w, false).Min)
	if room.Visual[1][1].Tile != 1 || room.Visual[1][2].Tile != 2 || !room.selection[image.Pt(1, 1)] {
		t.Fatal("Undo did not restore the overlapping move and its selection")
	}
	click(roomToolbarAction(w, true).Min)
	if room.Visual[1][3].Tile != 2 || !room.selection[image.Pt(3, 1)] {
		t.Fatal("Redo did not restore the move and its destination selection")
	}

	priorityBox := layout.priorityDropdown()
	click(priorityBox.Min)
	click(mapDropdown(priorityBox).Row(1).Min)
	if room.menu != priorityArtworkMenu || !room.overlays[normalArtwork] || room.overlays[highArtwork] {
		t.Fatal("toggling one option should leave the multiselect open and preserve the other")
	}
	click(priorityBox.Min)
	room.dirty = false
	click(at(2, 1))
	if room.selectionCount() != 0 || room.dirty || room.selectionCell(image.Pt(2, 1)) != nil {
		t.Fatal("hidden priority 1 artwork remained selectable")
	}
	click(at(1, 1))
	if err := room.moveSelectedTiles(image.Pt(1, 0)); err == nil || room.Visual[1][2].Tile != 1 || room.dirty {
		t.Fatal("moving into hidden artwork should preserve the map")
	}
	if err := room.moveSelectedTiles(image.Pt(-2, 0)); err == nil || room.dirty {
		t.Fatal("out-of-bounds move should preserve the map")
	}

	click(priorityBox.Min)
	click(mapDropdown(priorityBox).Row(1).Min)
	click(mapDropdown(priorityBox).Row(0).Min)
	click(priorityBox.Min)
	if room.selectionCell(image.Pt(1, 1)) != nil || room.selectionCell(image.Pt(2, 1)) == nil {
		t.Fatal("priority 1 only should hide priority 0 artwork")
	}
	click(layout.artworkDropdown(selectCells).Min)
	click(mapDropdown(layout.artworkDropdown(selectCells)).Row(1).Min)
	if room.selectionCell(image.Pt(1, 1)) == nil {
		t.Fatal("visible priority 1 scenery should be selectable over hidden priority 0 base artwork")
	}
}

func TestPickupRoomSceneryAndBaseTileEditingAreIsolated(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "romkit", "examples", "gopickuproom")
	if err := os.CopyFS(root, os.DirFS(example)); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	room := &w.room
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return room.contentOrigin().Add(image.Pt(x*room.cellSize()+2, y*room.cellSize()+2))
	}
	base := room.Visual[8][6]
	tree := room.Scenery[8][6]
	if tree == nil || !tree.Priority || room.Scenery[11][10] != nil {
		t.Fatal("expected a high-priority tree and an open base tile in the sample")
	}

	click(layout.tool(3).Min)
	click(at(6, 8))
	click(layout.selectionControl(3).Min)
	if tree.Transform != tilemap.Identity || room.Visual[8][6].Transform != tilemap.Rotate90 {
		t.Fatal("base selection changed the scenery instead of the tile below it")
	}
	room.Visual[8][6] = base
	click(layout.artworkDropdown(selectCells).Min)
	click(mapDropdown(layout.artworkDropdown(selectCells)).Row(1).Min)
	click(at(6, 8))
	w.updateRoom(at(6, 8), false, false)
	click(layout.selectionControl(3).Min)
	if tree.Transform != tilemap.Rotate90 || room.Visual[8][6] != base {
		t.Fatal("selecting a tree should transform its scenery entry")
	}
	click(layout.tool(0).Min)
	paintMode := layout.artworkDropdown(paintTiles)
	click(paintMode.Min)
	click(mapDropdown(paintMode).Row(1).Min)
	room.selected, room.priority = 2, true
	click(at(6, 8))
	if room.Scenery[8][6].Tile != 2 || room.Visual[8][6] != base {
		t.Fatal("painting over a same-priority tree should replace its scenery")
	}
	click(paintMode.Min)
	click(mapDropdown(paintMode).Row(0).Min)
	room.priority = false
	click(at(10, 11))
	if room.Visual[11][10].Tile != 2 || room.Scenery[11][10] != nil {
		t.Fatal("painting an open cell should still edit the base")
	}
}

func TestRoomHistoryGroupsStrokesAndTracksSavedRevision(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	click(createRoom.Min)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	room := &w.room
	room.priority = true
	at := func(column int) image.Point {
		return room.contentOrigin().Add(image.Pt(column*room.cellSize()+2, 2))
	}

	click(at(1))
	// Draw consumes the invalidation while the left button is still held.
	room.redraw = false
	w.updateRoom(at(2), false, true)
	if !room.redraw {
		t.Fatal("the second painted cell must invalidate the preview during the same stroke")
	}
	w.updateRoom(at(2), false, false)
	if !room.Visual[0][1].Priority || !room.Visual[0][2].Priority || !room.dirty {
		t.Fatal("paint stroke did not edit both cells")
	}
	click(roomToolbarAction(w, false).Min)
	if room.Visual[0][1].Priority || room.Visual[0][2].Priority || room.dirty {
		t.Fatal("one undo should restore both cells and the saved revision")
	}
	click(roomToolbarAction(w, true).Min)
	if !room.Visual[0][1].Priority || !room.Visual[0][2].Priority || !room.dirty {
		t.Fatal("redo should restore the stroke")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	click(roomToolbarAction(w, false).Min)
	if !room.dirty {
		t.Fatal("undo away from the saved revision must mark the map dirty")
	}
	click(roomToolbarAction(w, true).Min)
	if room.dirty {
		t.Fatal("redo to the saved revision must clear the dirty flag")
	}
	click(roomToolbarAction(w, false).Min)
	click(at(3))
	click(roomToolbarAction(w, true).Min)
	if !room.Visual[0][3].Priority || room.Visual[0][1].Priority || len(room.history.redo) != 0 {
		t.Fatal("a new edit should discard the old redo branch")
	}
}

func roomToolbarAction(w *workspace, redo bool) image.Rectangle {
	undoButton, redoButton := w.room.historyButtons(w.mapLayout().toolbar)
	if redo {
		return redoButton
	}
	return undoButton
}
