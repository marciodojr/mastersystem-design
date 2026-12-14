package editor

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
)

func mapToolPoint(t *testing.T, layout mapLayout, tool roomTool) image.Point {
	t.Helper()
	for index, control := range generatedMapWorkspace.ToolRail {
		if control.Tool == tool {
			bounds := layout.tool(index)
			if !bounds.Empty() {
				return bounds.Min
			}
		}
	}
	t.Fatalf("no visible Map rail button for tool %v", tool)
	return image.Point{}
}

func mapPriorityBounds(t *testing.T, layout mapLayout, normal, high bool) image.Rectangle {
	t.Helper()
	for i, filter := range generatedMapInspector.PriorityFilters {
		if filter.Normal == normal && filter.High == high {
			return layout.priorityFilter(i)
		}
	}
	t.Fatal("Map priority filter is missing")
	return image.Rectangle{}
}

func mapPaintTargetBounds(t *testing.T, layout mapLayout, tool roomTool) image.Rectangle {
	t.Helper()
	for i, target := range generatedMapInspector.PaintTargets {
		if target.Tool == tool {
			return layout.paintTarget(i)
		}
	}
	t.Fatalf("Map paint target for tool %v is missing", tool)
	return image.Rectangle{}
}

func mapSelectionPoint(t *testing.T, l mapLayout, action int) image.Point {
	t.Helper()
	for i, c := range generatedMapInspector.BrushControls {
		if c.Action == action {
			return l.section("tile_transforms").transform(i).Min
		}
	}
	t.Fatal("missing transform")
	return image.Point{}
}
func TestRoomViewportZoomScrollAndViewControls(t *testing.T) {
	w := workspace{size: image.Pt(initialWidth, initialHeight)}
	layout := w.mapLayout()
	definition := generatedMapWorkspace.Canvas.WithScrollbars(true)
	definition.ScrollbarGutter = image.Pt(12, 16)
	view := mapeditor.Viewport{Zoom: generatedMapWorkspace.DefaultZoom, Panel: definition.Layout(layout.canvas.Bounds)}
	if view.Zoom != 4 || view.CellSize() != 32 || view.ScrollLimit().X == 0 || view.ScrollLimit().Y == 0 {
		t.Fatal("the map should open at 4× with both scrollbars in the default window")
	}
	for range 4 {
		view.ZoomByWheel(layout.canvas.Viewport.Min, 1)
	}
	if view.Zoom != 8 {
		t.Fatalf("wheel zoom ended at %d×, want 8×", view.Zoom)
	}
	view.UpdateViewport(image.Point{}, false, false)
	for axis := range 2 {
		bar := view.Content().Bars[axis]
		if !view.UpdateViewport(bar.Thumb.Min, true, true) {
			t.Fatal("scrollbar did not capture the drag")
		}
		view.UpdateViewport(bar.Track.Max, false, true)
		view.UpdateViewport(image.Point{}, false, false)
	}
	if view.Offset != view.ScrollLimit() {
		t.Fatalf("scrollbars stopped at %v, want %v", view.Offset, view.ScrollLimit())
	}
	last := view.Panel.Viewport.Max.Sub(image.Pt(1, 1))
	if cell, ok := view.CellAt(last); !ok || cell != image.Pt(31, 23) {
		t.Fatalf("bottom-right click hit %v, want last map cell", cell)
	}
	for range 7 {
		view.ZoomByWheel(layout.canvas.Viewport.Min, -1)
	}
	if view.Zoom != 1 || view.Offset != (image.Point{}) {
		t.Fatalf("zooming out left zoom %d× and offset %v", view.Zoom, view.Offset)
	}
	if _, ok := view.CellAt(last); ok {
		t.Fatal("the area outside the map should not accept painting")
	}
}

func TestWorkspaceLayoutUsesWindowDimensions(t *testing.T) {
	w := workspace{room: roomEditor{Viewport: mapeditor.Viewport{Zoom: generatedMapWorkspace.DefaultZoom}}}
	for _, size := range []image.Point{image.Pt(minWidth, minHeight), image.Pt(1280, 720), image.Pt(1366, 768), image.Pt(1600, 900), image.Pt(1920, 1080)} {
		width, height := w.Layout(size.X, size.Y)
		if image.Pt(width, height) != size {
			t.Fatalf("layout returned %dx%d for window %v", width, height, size)
		}
		layout := w.mapLayout()
		w.tab = spritesTab
		actors := w.actorLayout()
		inspectorWidth := workspaceInspectorWidth(width)
		if layout.rail.Min.X != ui.WorkspaceMargin || layout.rail.Dx() != generatedMapBodyLayout.fixedSize("rail") ||
			layout.sidebar.Dx() != min(generatedMapInspector.MaxWidth, max(generatedMapInspector.MinWidth, generatedMapBodyLayout.fixedSize("inspector"))) || actors.Right.Dx() != inspectorWidth ||
			layout.tool(1).Min.Y-layout.tool(0).Max.Y != ui.ToolbarButtonGap {
			t.Fatalf("inconsistent workspace docks at %v: rail %v, Map %v, actors %v", size, layout.rail, layout.sidebar, actors.Right)
		}
		if layout.canvas.Bounds.Min.X-layout.rail.Max.X != generatedMapBodyLayout.Gap ||
			layout.sidebar.Min.X-layout.canvas.Bounds.Max.X != generatedMapBodyLayout.Gap {
			t.Fatalf("Map body regions do not follow generated order and gap at %v: rail %v, canvas %v, inspector %v",
				size, layout.rail, layout.canvas.Viewport, layout.sidebar)
		}
		if actors.List.Dx() != ui.AssetListWidth || actors.Canvas.Bounds.Min.X-actors.List.Max.X != ui.WorkspacePanelGap ||
			actors.Right.Min.X-actors.Canvas.Bounds.Max.X != ui.WorkspacePanelGap {
			t.Fatalf("generated workspace sizing should retain the actor asset list at %v: actors %v, Map %v", size, actors.List, layout.sidebar)
		}
		if layout.canvas.Viewport.Overlaps(layout.sidebar) || !layout.brushSection.In(layout.clip) ||
			!layout.picker.In(layout.pickerPanel) || layout.pickerRows < 1 ||
			!layout.pickerPanel.In(layout.brushSection) || layout.filter.Min.Y <= layout.transformButton(0).Max.Y ||
			layout.brushSection.Max.Y > layout.painting.Min.Y ||
			layout.painting.Max.Y > layout.visibility.Min.Y ||
			layout.visibility.Dy() != inspectorControl {
			t.Fatalf("inspector sections overlap or clip at %v", size)
		}
		frame := w.frame()
		if frame.Top.Max.Y != toolbarHeight || frame.Bottom.Min.Y != size.Y-statusHeight ||
			frame.Content.Min.Y != frame.Top.Max.Y || frame.Content.Max.Y != frame.Bottom.Min.Y {
			t.Fatalf("workspace regions do not meet at %v: %+v", size, frame)
		}
		actions := actionRects(width)
		navEnd := navRect(width, len(generatedNavigation)-1).Max.X
		if actions[0].Min.X-navEnd < ui.ToolbarButtonGap ||
			actions[len(actions)-1].Max.X != width-ui.PanelPadding {
			t.Fatalf("toolbar groups overlap or lose their padding at %v", size)
		}
		wantButton := image.Pt(ui.ToolbarButtonWidth, ui.ToolbarButtonHeight)
		for _, action := range []int{0, len(actions) - 1} {
			if actions[action].Size() != wantButton {
				t.Fatalf("application action has inconsistent size: %v", actions[action])
			}
		}
		for i, item := range emulatorToolbar.Items {
			if item.Type != "button" {
				continue
			}
			bounds := w.emulatorActionBounds(i)
			if bounds.Size() != ui.IconOnly.Size() || !bounds.In(w.secondaryToolbar().Bounds) {
				t.Fatalf("Emulator action is outside its secondary toolbar: %v", bounds)
			}
		}
		for index := range generatedNavigation {
			if navRect(width, index).Size() != wantButton {
				t.Fatalf("navigation button %d has inconsistent size", index)
			}
		}
		for index := range generatedActions {
			if actions[index].Size() != wantButton || !actions[index].In(applicationToolbar(width).Bounds) {
				t.Fatalf("application action %d has invalid bounds: %v", index, actions[index])
			}
		}
		if layout.tool(0).Size() != wantButton {
			t.Fatal("Map rail lost its labeled geometry")
		}
		for _, bounds := range []image.Rectangle{generatedMapToolbar.controlBounds(layout.toolbar, "grid"), animationSwitch(actors), spriteGridButton(actors)} {
			if bounds.Size() != ui.IconOnly.Size() {
				t.Fatalf("editor action has inconsistent size: %v", bounds)
			}
		}
		if w.room.Panel.Viewport != layout.canvas.Viewport {
			t.Fatal("map hit testing and drawing use different bounds")
		}
		if size.X == minWidth {
			w.room.SetOffset(w.room.ScrollLimit())
			if w.room.Offset.X == 0 {
				t.Fatal("the map should scroll horizontally in the narrower window")
			}
		} else if w.room.Offset != w.room.ScrollLimit() {
			t.Fatalf("map retained an out-of-range offset after expanding: %v", w.room.Offset)
		}
	}
}

func TestEmulatorToolbarLaysOutSeparatorsAndFlexibleSpacers(t *testing.T) {
	config := toolbarConfig{
		Alignment: "center", Spacing: 4, Padding: 10, ButtonWidth: 50, ButtonHeight: 30,
		Items: []toolbarItemConfig{
			{ID: "first", Type: "button"},
			{ID: "divider", Type: "separator", Width: 2},
			{ID: "flex", Type: "spacer", MinWidth: 8},
			{ID: "second", Type: "button"},
			{ID: "third", Type: "button"},
		},
	}
	bounds := emulatorToolbarLayout(config, ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: image.Rect(0, 0, 400, 70)}}).items
	if bounds[0] != image.Rect(118, 20, 168, 50) || bounds[1] != image.Rect(172, 25, 174, 45) ||
		bounds[2] != image.Rect(178, 0, 282, 70) || bounds[3] != image.Rect(286, 20, 336, 50) ||
		bounds[4] != image.Rect(340, 20, 390, 50) || emulatorToolbarButtonCount(config) != 3 {
		t.Fatalf("toolbar items did not preserve order and flexible allocation: %v", bounds)
	}
}

func TestEmulatorToolbarUsesConfiguredAlignmentAndDimensions(t *testing.T) {
	toolbar := ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: image.Rect(40, 100, 840, 170)}}
	toolbar.Format = ui.IconOnly
	centered := emulatorToolbarLayout(emulatorToolbar, toolbar)
	for i, b := range append(centered.history[:], centered.items...) {
		if b != toolbar.CenteredButton(i, 6) {
			t.Fatalf("button %d = %v, want %v", i, b, toolbar.CenteredButton(i, 6))
		}
	}
	config := emulatorToolbar
	config.Alignment = "start"
	started := emulatorToolbarLayout(config, toolbar).history
	if started[0].Min.X != toolbar.Bounds.Min.X+config.Padding || started[0].Size() != image.Pt(config.ButtonWidth, config.ButtonHeight) {
		t.Fatalf("start-aligned toolbar ignored configured padding or dimensions: %v", started[0])
	}
	config.Alignment = "end"
	ended := emulatorToolbarLayout(config, toolbar).items
	if ended[len(ended)-1].Max.X != toolbar.Bounds.Max.X-config.Padding {
		t.Fatalf("end-aligned toolbar ignored configured padding: %v", ended[len(ended)-1])
	}
}

func TestMapInspectorBindingsReadAndUpdateOverlayState(t *testing.T) {
	w := &workspace{}
	group, ok := mapOverlayCheckboxGroup()
	if !ok || group.Label != "Visibility" {
		t.Fatal("Visibility should be the title owned by the Map checkbox group")
	}
	layout := mapLayout{inspectorLayout: inspectorLayout{visibility: image.Rect(300, 100, 594, 300)}}
	if group.TitleFontSize != ui.HeadingFontSize || group.TitleBottomMargin != 6 || layout.overlayOption(0).Min.Y != layout.visibility.Min.Y+inspectorControl+22+group.TitleBottomMargin {
		t.Fatalf("checkbox group title styling did not drive its spacing: group=%+v row=%v", group, layout.overlayOption(0))
	}
	for _, child := range panelCheckboxChildren(generatedMapInspector.Children) {
		binding, ok := panelBindingByID(child.Binding)
		if !ok || child.Type != "checkbox" || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
			t.Fatalf("Map overlay child %q should use an editable boolean value binding", child.ID)
		}
		if value, ok := w.panelBoolean(child.Binding); !ok || value {
			t.Fatalf("binding %q did not read the initial false state", child.Binding)
		}
		if !w.setPanelBoolean(child.Binding, true) {
			t.Fatalf("binding %q did not update its overlay", child.Binding)
		}
		if value, ok := w.panelBoolean(child.Binding); !ok || !value {
			t.Fatalf("binding %q did not read back the updated state", child.Binding)
		}
	}
	for _, child := range panelCheckboxChildren(generatedMapInspector.Children) {
		binding, _ := panelBindingByID(child.Binding)
		index, _ := mapOverlayBindingIndex(binding)
		if !w.room.overlays[index] {
			t.Fatalf("binding %q did not update its corresponding overlay index %d", child.Binding, index)
		}
	}
}

func TestMapOverlayCheckboxTextRoutesToItsOwnBinding(t *testing.T) {
	w := &workspace{}
	layout := mapLayout{inspectorLayout: inspectorLayout{visibility: image.Rect(300, 100, 594, 300)}}
	entities := layout.overlayOption(1)
	textPoint := image.Pt(entities.Min.X+48, entities.Min.Y+entities.Dy()/2)
	if !w.toggleMapOverlayOption(textPoint, layout) {
		t.Fatal("clicking the Entities label was not captured")
	}
	if !w.room.overlays[entityOverlay] {
		t.Fatal("clicking the Entities label did not enable Entities")
	}
	if w.room.overlays[solidOverlay] {
		t.Fatal("clicking the Entities label incorrectly enabled Collision")
	}
}

func TestWorkspaceButtonStateUsesHoverUnlessSelected(t *testing.T) {
	if got := ui.SelectionState(false, false); got != ui.ButtonDefault {
		t.Fatalf("inactive button state = %v, want default", got)
	}
	if got := ui.SelectionState(false, true); got != ui.ButtonHovered {
		t.Fatalf("hovered button state = %v, want hovered", got)
	}
	if got := ui.SelectionState(true, true); got != ui.ButtonSelected {
		t.Fatalf("selected hovered button state = %v, want selected", got)
	}
}

func TestBrushPickerScrollsPastFirstPage(t *testing.T) {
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
	graphics, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	capacity := w.mapLayout().pickerColumns * w.mapLayout().pickerRows
	for len(graphics.Tiles) <= capacity {
		if err := graphics.AddTiles(1, graphics.Tiles[:1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := cfg.SetGraphics(graphics); err != nil {
		t.Fatal(err)
	}
	if err := w.project.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(mapTab)
	layout := w.mapLayout()
	w.updateRoom(w.mapLayout().createButton().Min, true, true)
	if bar := w.room.pickerScrollbar(layout, capacity); !bar.Thumb.Empty() {
		t.Fatal("one page of tiles should fit")
	}
	bar := w.room.pickerScrollbar(layout, capacity+1)
	if offset := bar.OffsetAt(bar.Track.Max, 0); offset != 1 {
		t.Fatalf("one extra tile should add a scrollable row, got %d", offset)
	}
	w.updateRoom(bar.Thumb.Min, true, true)
	w.updateRoom(bar.Track.Max, false, true)
	w.updateRoom(bar.Track.Max, false, false)
	w.updateRoom(layout.picker.Min.Add(image.Pt(2, (layout.pickerRows-1)*layout.pickerCell+2)), true, true)
	if w.room.pickerRow != 1 || w.room.selected != capacity {
		t.Fatalf("last tile was not reachable: row %d, tile %d", w.room.pickerRow, w.room.selected)
	}

}

func TestRoomWheelZoomAnchorsCursorAndClamps(t *testing.T) {
	view := mapeditor.Viewport{Zoom: generatedMapWorkspace.DefaultZoom, Panel: ui.CanvasPanel{Viewport: image.Rect(64, 48, 464, 448)}}
	view.SetOffset(image.Pt(100, 96))
	cursor := image.Pt(164, 176)
	cell, _ := view.CellAt(cursor)

	view.ZoomByWheel(cursor, 1)
	if at, ok := view.CellAt(cursor); view.Zoom != 5 || !ok || at != cell {
		t.Fatalf("zoom in moved cursor from %v to %v at %d×", cell, at, view.Zoom)
	}
	view.ZoomByWheel(cursor, -1)
	if at, ok := view.CellAt(cursor); view.Zoom != 4 || !ok || at != cell {
		t.Fatalf("zoom out moved cursor from %v to %v at %d×", cell, at, view.Zoom)
	}
	view.ZoomByWheel(view.Panel.Viewport.Max, 1)
	if view.Zoom != 4 {
		t.Fatal("a wheel event outside the canvas changed the zoom")
	}
	for range 10 {
		view.ZoomByWheel(cursor, 1)
	}
	if view.Zoom != maxRoomZoom {
		t.Fatalf("maximum zoom = %d×", view.Zoom)
	}
	for range 10 {
		view.ZoomByWheel(cursor, -1)
	}
	if view.Zoom != 1 || view.Offset != (image.Point{}) {
		t.Fatalf("minimum zoom = %d× with offset %v", view.Zoom, view.Offset)
	}
}

func TestMapTransformControlsRequireClick(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(mapTab)
	chooseRoom(t, w, 2)
	r := &w.room
	r.tool = selectCells
	r.selectionStart = image.Pt(26, 10)
	r.selectRectangle(r.selectionStart)
	layout := w.mapLayout()
	original := r.Visual[10][26]
	for _, c := range generatedMapInspector.BrushControls {
		point := mapSelectionPoint(t, layout, c.Action).Add(image.Pt(6, 6))
		w.updateMap(point, false, false)
		if r.Visual[10][26] != original || r.dirty || r.region.ghost != nil {
			t.Fatalf("hover on action %d changed selection or created a ghost", c.Action)
		}
	}
	click := func(action int) {
		point := mapSelectionPoint(t, layout, action).Add(image.Pt(6, 6))
		w.updateMap(point, true, true)
		w.updateMap(point, false, false)
	}
	click(3)
	rotated := r.Visual[10][26]
	if rotated.Transform != tilemap.Rotate90 {
		t.Fatal("click did not rotate selected tile")
	}
	reset := len(roomTransforms)
	w.updateMap(mapSelectionPoint(t, layout, reset), false, false)
	if r.Visual[10][26] != rotated {
		t.Fatal("Reset applied on hover")
	}
	click(reset)
	if r.Visual[10][26] != original {
		t.Fatal("Reset did not restore orientation")
	}
	w.restoreMapHistory(false)
	if r.Visual[10][26] != rotated {
		t.Fatal("undo did not restore rotation")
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
	w.selectTab(mapTab)
	w.updateRoom(w.mapLayout().createButton().Min, true, true)
	w.room.dirty = false
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return w.room.ContentOrigin().Add(image.Pt(x*w.room.CellSize()+2, y*w.room.CellSize()+2))
	}
	click(mapToolPoint(t, layout, selectCells))
	layout = w.mapLayout()
	click(at(1, 1))
	w.updateRoom(at(2, 2), false, true)
	w.updateRoom(at(2, 2), false, false)
	if len(w.room.selection) != 4 || w.room.dirty {
		t.Fatalf("selection should highlight four cells without editing: %v", w.room.selection)
	}
	click(mapSelectionPoint(t, layout, 3))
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
	click(mapPaintTargetBounds(t, layout, paintScenery).Min)
	w.room.Scenery[1][1] = &tilemap.Cell{Priority: true, Palette: 1}
	click(mapSelectionPoint(t, layout, 0))
	if cell := w.room.Scenery[1][1]; cell.Transform != tilemap.FlipHorizontal || !cell.Priority || cell.Palette != 1 {
		t.Fatalf("scenery transform changed unrelated attributes: %+v", cell)
	}
	if w.room.Scenery[1][2] != nil || w.room.Visual[1][1].Transform != tilemap.Rotate90 {
		t.Fatal("scenery transform changed base tiles or filled empty scenery")
	}
	click(layout.toolButton("region", "clear").Min)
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
	w.selectTab(mapTab)
	w.updateRoom(w.mapLayout().createButton().Min, true, true)
	room := &w.room
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return room.ContentOrigin().Add(image.Pt(x*room.CellSize()+2, y*room.CellSize()+2))
	}

	room.Visual[1][1] = tilemap.Cell{Tile: 1}
	room.Visual[1][2] = tilemap.Cell{Tile: 2}
	covered := tilemap.Cell{Tile: 4, Transform: tilemap.FlipHorizontal}
	room.Visual[1][3] = covered
	room.Environment[1][3].Properties = tilemap.Solid
	room.Scenery[1][1] = &tilemap.Cell{Tile: 3, Priority: true}
	room.Environment[1][1].Properties = tilemap.Solid

	click(mapToolPoint(t, layout, selectCells))
	layout = w.mapLayout()
	click(at(1, 1))
	w.updateRoom(at(2, 1), false, true)
	w.updateRoom(at(2, 1), false, false)
	room.inspectorScroll[3] = layout.scrollLimit
	layout = w.mapLayout()
	for row := range generatedMapInspector.BrushAttributes {
		click(layout.section("attributes").attribute(row, 1, 3).Min)
	}
	click(layout.toolButton("attributes", "apply").Min)
	if room.Visual[1][1].Palette != 1 || !room.Visual[1][2].Priority {
		t.Fatal("palette and priority changes did not apply to the selection")
	}
	for row := range generatedMapInspector.BrushAttributes {
		click(layout.section("attributes").attribute(row, 0, 3).Min)
	}
	click(layout.toolButton("attributes", "apply").Min)
	if room.Visual[1][1].Palette != 0 || room.Visual[1][2].Priority {
		t.Fatal("selection toggles did not switch back to zero")
	}
	for row := range generatedMapInspector.BrushAttributes {
		click(layout.section("attributes").attribute(row, 1, 3).Min)
	}
	click(layout.toolButton("attributes", "apply").Min)
	click(at(1, 1))
	w.updateRoom(at(2, 1), false, true)
	if room.Visual[1][1].Tile != 1 {
		t.Fatal("drag should update the preview before committing the move")
	}
	w.updateRoom(at(2, 1), false, false)
	_, moved := room.selection[image.Pt(3, 1)]
	if room.Visual[1][1] != (tilemap.Cell{}) || room.Visual[1][2].Tile != 1 || room.Visual[1][3].Tile != 2 ||
		!moved || room.Environment[1][3].Properties != tilemap.Solid || room.Scenery[1][1].Tile != 3 || room.Environment[1][1].Properties != tilemap.Solid {
		t.Fatal("overlapping move did not preserve the entries or changed another layer")
	}
	click(roomToolbarAction(w, false).Min)
	if room.Visual[1][1].Tile != 1 || room.Visual[1][2].Tile != 2 || room.Visual[1][3] != covered || !room.selection[image.Pt(1, 1)] {
		t.Fatal("Undo did not restore the overlapping move and its selection")
	}
	click(roomToolbarAction(w, true).Min)
	if room.Visual[1][3].Tile != 2 || !room.selection[image.Pt(3, 1)] {
		t.Fatal("Redo did not restore the move and its destination selection")
	}

	room.inspectorScroll[3] = layout.scrollLimit
	layout = w.mapLayout()
	click(inspectorHeader(layout.visibility).Min)
	room.inspectorScroll[3] = w.mapLayout().scrollLimit
	layout = w.mapLayout()
	click(mapPriorityBounds(t, layout, true, false).Min)
	if !room.overlays[normalArtwork] || room.overlays[highArtwork] {
		t.Fatal("P0 should show only priority zero")
	}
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

	click(mapPriorityBounds(t, layout, false, true).Min)
	if room.selectionCell(image.Pt(1, 1)) != nil || room.selectionCell(image.Pt(2, 1)) == nil {
		t.Fatal("priority 1 only should hide priority 0 artwork")
	}
	room.inspectorScroll[3] = 0
	layout = w.mapLayout()
	click(mapPaintTargetBounds(t, layout, paintScenery).Min)
	if room.selectionCell(image.Pt(1, 1)) == nil {
		t.Fatal("visible priority 1 scenery should be selectable over hidden priority 0 base artwork")
	}
}

func TestPickupRoomSceneryAndBaseTileEditingAreIsolated(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "..", "..", "romkit", "examples", "gopickuproom")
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
	w.selectTab(mapTab)
	room := &w.room
	layout := w.mapLayout()
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return room.ContentOrigin().Add(image.Pt(x*room.CellSize()+2, y*room.CellSize()+2))
	}
	base := room.Visual[8][6]
	tree := room.Scenery[8][6]
	if tree == nil || !tree.Priority || room.Scenery[11][10] != nil {
		t.Fatal("expected a high-priority tree and an open base tile in the sample")
	}

	click(mapToolPoint(t, layout, selectCells))
	layout = w.mapLayout()
	click(at(6, 8))
	click(mapSelectionPoint(t, layout, 3))
	if tree.Transform != tilemap.Identity || room.Visual[8][6].Transform != tilemap.Rotate90 {
		t.Fatal("base selection changed the scenery instead of the tile below it")
	}
	room.Visual[8][6] = base
	click(mapPaintTargetBounds(t, layout, paintScenery).Min)
	click(at(6, 8))
	w.updateRoom(at(6, 8), false, false)
	click(mapSelectionPoint(t, layout, 3))
	if tree.Transform != tilemap.Rotate90 || room.Visual[8][6] != base {
		t.Fatal("selecting a tree should transform its scenery entry")
	}
	click(mapToolPoint(t, layout, paintTiles))
	layout = w.mapLayout()
	click(inspectorHeader(layout.painting).Min)
	layout = w.mapLayout()
	click(mapPaintTargetBounds(t, layout, paintScenery).Min)
	room.selected, room.priority = 2, true
	click(at(6, 8))
	if room.Scenery[8][6].Tile != 2 || room.Visual[8][6] != base {
		t.Fatal("painting over a same-priority tree should replace its scenery")
	}
	click(mapPaintTargetBounds(t, layout, paintTiles).Min)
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
	w.selectTab(mapTab)
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	click(w.mapLayout().createButton().Min)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	room := &w.room
	room.priority = true
	at := func(column int) image.Point {
		return room.ContentOrigin().Add(image.Pt(column*room.CellSize()+2, 2))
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
	if !room.Visual[0][3].Priority || room.Visual[0][1].Priority || room.history.Len(true) != 0 {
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

func TestMapInspectorSearchNavigationAndFallback(t *testing.T) {
	w := &workspace{tab: mapTab, size: image.Pt(minWidth, minHeight)}
	room := &w.room
	room.Layers = tilemap.NewLayers()
	room.pickerSlots = []int{3, 12, 42, 99}
	room.selected = 3
	room.search = "0x2a"
	room.filterPicker()
	if slots := room.visibleSlots(); len(slots) != 1 || slots[0] != 42 {
		t.Fatalf("hexadecimal search returned %v", slots)
	}
	layout := w.mapLayout()
	w.updateRoom(layout.picker.Min, true, true)
	if room.selected != 42 || room.dirty {
		t.Fatal("picker search did not select slot 42 without editing the map")
	}
	room.search = ""
	room.filterPicker()
	w.stepBrush(1, layout)
	if room.selected != 99 || room.dirty {
		t.Fatal("navigation did not preserve original slot ordering")
	}
	room.toggleSection("painting")
	room.toggleSection("visibility")
	layout = w.mapLayout()
	if layout.scrollLimit == 0 {
		t.Fatal("expanded sections should enable inspector scrolling at the minimum size")
	}
	room.inspectorScroll[0] = layout.scrollLimit
	layout = w.mapLayout()
	if !mapPriorityBounds(t, layout, false, false).In(layout.clip) {
		t.Fatal("scrolling to the end did not reveal the last priority control")
	}
	w.updateRoom(mapPriorityBounds(t, layout, false, false).Min, true, true)
	if room.selected != 99 || room.dirty {
		t.Fatal("changing visibility changed brush state or authored data")
	}
}

func TestMapCanvasExcludesChromeFromPainting(t *testing.T) {
	w := workspace{room: roomEditor{Viewport: mapeditor.Viewport{Zoom: generatedMapWorkspace.DefaultZoom}, Layers: tilemap.NewLayers()}}
	w.Layout(minWidth, minHeight)
	panel := w.mapLayout().canvas
	if w.room.Panel.Viewport != panel.Viewport {
		t.Fatal("map input and drawing must share a viewport")
	}
	for _, point := range []image.Point{panel.Header.Min, panel.Status.Min, panel.Viewport.Max, w.room.Content().Bars[1].Track.Min, w.room.Content().Bars[0].Track.Min} {
		if _, ok := w.room.CellAt(point); ok {
			t.Fatalf("canvas chrome accepts painting at %v", point)
		}
	}
	cell, ok := w.room.CellAt(panel.Viewport.Min)
	if !ok || cell != (image.Point{}) {
		t.Fatal("top-left map cell shifted")
	}
	w.room.Visual[0][0].Tile = 7
	if status := w.room.canvasStatus(cell, true); status != "Base    Cell 0,0    Tile 7    P0" {
		t.Fatal(status)
	}
}

func TestRoomSingleCellAttributes(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(mapTab)
	r := &w.room
	r.tool = selectCells
	r.Visual[1][1] = tilemap.Cell{Palette: 1}
	r.Visual[1][2] = tilemap.Cell{Priority: true}
	r.Scenery[1][1] = &tilemap.Cell{Priority: true}
	r.selectionStart = image.Pt(1, 1)
	r.selectRectangle(r.selectionStart)
	check := func(palette, priority string, choices int) {
		t.Helper()
		_, p := r.attributeState(brushPalette)
		_, h := r.attributeState(brushPriority)
		if p != palette || h != priority || len(r.attributeChoices()) != choices {
			t.Fatalf("active palette %q, priority %q, choices %v", p, h, r.attributeChoices())
		}
	}
	choose := func(attr mapBrushAttribute, value int) {
		t.Helper()
		s := w.mapLayout().section("attributes")
		for row, c := range generatedMapInspector.BrushAttributes {
			if c.Attribute == attr && w.clickRegionField(s, s.attribute(row, value, len(r.attributeChoices())).Min) {
				return
			}
		}
		t.Fatal("attribute button did not accept click")
	}
	check("1", "0", 2)
	choose(brushPriority, 1)
	check("1", "1", 2)
	if r.Visual[1][1].Priority {
		t.Fatal("changed cell before Apply")
	}
	choose(brushPriority, 0)
	if r.region.attributes != [2]string{} {
		t.Fatal("returning to original value left a pending change")
	}
	choose(brushPriority, 1)
	w.regionAction("attributes", "apply")
	check("1", "1", 2)
	r.restoreHistory(false)
	check("1", "0", 2)
	r.restoreHistory(true)
	check("1", "1", 2)
	choose(brushPriority, 0)
	r.selectionStart = image.Pt(2, 1)
	r.selectRectangle(r.selectionStart)
	check("0", "1", 2)
	r.selectRectangle(image.Pt(1, 1))
	check("", "", 3)
	choose(brushPriority, 0)
	w.regionAction("attributes", "apply")
	if r.Visual[1][1].Palette != 1 || r.Visual[1][2].Palette != 0 || r.Visual[1][1].Priority || r.Visual[1][2].Priority {
		t.Fatal("multi-cell Keep changed mixed palettes or missed priority edit")
	}
	r.selectionStart = image.Pt(1, 1)
	r.selectRectangle(r.selectionStart)
	r.selectionScenery = true
	check("0", "1", 2)
	r.region.noVisual = true
	choose(brushPriority, 0)
	if r.region.attributes != [2]string{} {
		t.Fatal("disabled Visual layer accepted an edit")
	}
}
