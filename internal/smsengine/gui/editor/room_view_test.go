package editor

import (
	"fmt"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func mapToolPoint(t *testing.T, layout mapeditor.Layout, tool mapeditor.RoomTool) image.Point {
	t.Helper()
	if tool == mapeditor.SelectCells {
		return mapeditor.Toolbar.ControlBounds(layout.Toolbar, "selection").Min
	}
	for index, control := range mapeditor.Workspace.ToolRail {
		if control.Tool == tool {
			bounds := layout.Tool(index)
			if !bounds.Empty() {
				return bounds.Min
			}
		}
	}
	t.Fatalf("no visible Map rail button for tool %v", tool)
	return image.Point{}
}

func mapPriorityBounds(t *testing.T, layout mapeditor.Layout, normal, high bool) image.Rectangle {
	t.Helper()
	for i, filter := range mapeditor.Inspector.PriorityFilters {
		if filter.Normal == normal && filter.High == high {
			return layout.PriorityFilter(i)
		}
	}
	t.Fatal("Map priority filter is missing")
	return image.Rectangle{}
}

func mapPaintTargetBounds(t *testing.T, layout mapeditor.Layout, tool mapeditor.RoomTool) image.Rectangle {
	t.Helper()
	for i, target := range mapeditor.Inspector.PaintTargets {
		if target.Tool == tool {
			return layout.PaintTarget(i)
		}
	}
	t.Fatalf("Map paint target for tool %v is missing", tool)
	return image.Rectangle{}
}

func mapSelectionPoint(t *testing.T, l mapeditor.Layout, action int) image.Point {
	t.Helper()
	for i, c := range mapeditor.Inspector.BrushControls {
		if c.Action == action {
			return l.Section("tile_transforms").Transform(i).Min
		}
	}
	t.Fatal("missing transform")
	return image.Point{}
}

func TestRoomViewportZoomScrollAndViewControls(t *testing.T) {
	w := workspace{}
	w.Size = image.Pt(initialWidth, initialHeight)
	w.bindEditors()
	layout := w.Map.Layout()
	definition := mapeditor.Workspace.Canvas.WithScrollbars(true)
	definition.ScrollbarGutter = image.Pt(12, 16)
	view := mapeditor.Viewport{Zoom: mapeditor.Workspace.DefaultZoom, Panel: definition.Layout(layout.Canvas.Bounds)}
	if view.Zoom != 4 || view.CellSize() != 32 || view.ScrollLimit().X == 0 || view.ScrollLimit().Y == 0 {
		t.Fatal("the map should open at 4× with both scrollbars in the default window")
	}
	for range 4 {
		view.ZoomByWheel(layout.Canvas.Viewport.Min, 1)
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
		view.ZoomByWheel(layout.Canvas.Viewport.Min, -1)
	}
	if view.Zoom != 1 || view.Offset != (image.Point{}) {
		t.Fatalf("zooming out left zoom %d× and offset %v", view.Zoom, view.Offset)
	}
	if _, ok := view.CellAt(last); ok {
		t.Fatal("the area outside the map should not accept painting")
	}
}

func TestWorkspaceLayoutUsesWindowDimensions(t *testing.T) {
	w := workspace{}
	w.Map.Room = mapeditor.Room{Viewport: mapeditor.Viewport{Zoom: mapeditor.Workspace.DefaultZoom}}
	w.bindEditors()
	for _, size := range []image.Point{image.Pt(minWidth, minHeight), image.Pt(1280, 720), image.Pt(1366, 768), image.Pt(1600, 900), image.Pt(1920, 1080)} {
		width, height := w.Layout(size.X, size.Y)
		if image.Pt(width, height) != size {
			t.Fatalf("layout returned %dx%d for window %v", width, height, size)
		}
		layout := w.Map.Layout()
		w.Tab = shell.SpritesTab
		actors := w.actorLayout()
		inspectorWidth := mapeditor.InspectorWidth(width)
		if layout.Rail.Min.X != ui.WorkspaceMargin || layout.Rail.Dx() != mapeditor.BodyLayout.FixedSize("rail") ||
			layout.Sidebar.Dx() != min(mapeditor.Inspector.MaxWidth, max(mapeditor.Inspector.MinWidth, mapeditor.BodyLayout.FixedSize("inspector"))) || actors.Right.Dx() != inspectorWidth ||
			layout.Tool(1).Min.Y-layout.Tool(0).Max.Y != ui.ToolbarButtonGap {
			t.Fatalf("inconsistent workspace docks at %v: rail %v, Map %v, actors %v", size, layout.Rail, layout.Sidebar, actors.Right)
		}
		if layout.Canvas.Bounds.Min.X-layout.Rail.Max.X != mapeditor.BodyLayout.Gap ||
			layout.Sidebar.Min.X-layout.Canvas.Bounds.Max.X != mapeditor.BodyLayout.Gap {
			t.Fatalf("Map body regions do not follow generated order and gap at %v: rail %v, canvas %v, inspector %v",
				size, layout.Rail, layout.Canvas.Viewport, layout.Sidebar)
		}
		if actors.List.Dx() != ui.ToolRailWidth || actors.Canvas.Bounds.Min.X-actors.List.Max.X != ui.WorkspacePanelGap ||
			actors.Right.Min.X-actors.Canvas.Bounds.Max.X != ui.WorkspacePanelGap {
			t.Fatalf("generated workspace sizing should align the sprite rail at %v: actors %v, Map %v", size, actors.List, layout.Sidebar)
		}
		if layout.Canvas.Viewport.Overlaps(layout.Sidebar) || layout.BrushSection.Min != layout.Clip.Min || layout.BrushSection.Max.Y > layout.Clip.Max.Y+layout.ScrollLimit ||
			!layout.Picker.In(layout.PickerPanel) || layout.PickerRows != min(ui.GroupGridRows, layout.PickerPanel.Dy()/layout.PickerCell) || layout.PickerColumns != ui.GroupGridColumns ||
			!layout.PickerPanel.In(layout.BrushSection) || layout.Filter.Min.Y <= layout.TransformButton(0).Max.Y ||
			layout.BrushSection.Max.Y > layout.Visibility.Min.Y ||
			layout.Visibility.Dy() != mapeditor.InspectorControl {
			t.Fatalf("inspector sections overlap or clip at %v", size)
		}
		frame := w.Frame()
		if frame.Top.Max.Y != shell.ToolbarHeight || frame.Bottom.Min.Y != size.Y-shell.StatusHeight ||
			frame.Content.Min.Y != frame.Top.Max.Y || frame.Content.Max.Y != frame.Bottom.Min.Y {
			t.Fatalf("workspace regions do not meet at %v: %+v", size, frame)
		}
		actions := shell.ActionRects(width)
		navEnd := shell.NavRect(width, len(shell.Navigation)-1).Max.X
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
		for i, item := range shell.EmulatorToolbar.Items {
			if item.Type != "button" {
				continue
			}
			bounds := w.EmulatorActionBounds(i)
			if bounds.Size() != ui.IconOnly.Size() || !bounds.In(w.SecondaryToolbar().Bounds) {
				t.Fatalf("Emulator action is outside its secondary toolbar: %v", bounds)
			}
		}
		for index := range shell.Navigation {
			if shell.NavRect(width, index).Size() != wantButton {
				t.Fatalf("navigation button %d has inconsistent size", index)
			}
		}
		for index := range shell.Actions {
			if actions[index].Size() != wantButton || !actions[index].In(shell.ApplicationToolbar(width).Bounds) {
				t.Fatalf("application action %d has invalid bounds: %v", index, actions[index])
			}
		}
		for i, control := range mapeditor.Workspace.ToolRail {
			button := layout.Tool(i)
			if button != ui.ToolButtonBounds(layout.Rail, i) || button.Size() != ui.IconName.Size() || !button.In(layout.Rail) {
				t.Fatalf("Map layer %q at %v has invalid labeled bounds %v", control.Label, size, button)
			}
		}
		for _, bounds := range []image.Rectangle{mapeditor.Toolbar.ControlBounds(layout.Toolbar, "grid"), actors.GridButton()} {
			if bounds.Size() != ui.IconOnly.Size() {
				t.Fatalf("editor action has inconsistent size: %v", bounds)
			}
		}
		if w.Map.Room.Panel.Viewport != layout.Canvas.Viewport {
			t.Fatal("map hit testing and drawing use different bounds")
		}
		if size.X == minWidth {
			w.Map.Room.SetOffset(w.Map.Room.ScrollLimit())
			if w.Map.Room.Offset.X == 0 {
				t.Fatal("the map should scroll horizontally in the narrower window")
			}
		} else if w.Map.Room.Offset != w.Map.Room.ScrollLimit() {
			t.Fatalf("map retained an out-of-range offset after expanding: %v", w.Map.Room.Offset)
		}
	}
}

func TestMapInspectorBindingsReadAndUpdateOverlayState(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	group, ok := mapeditor.MapOverlayCheckboxGroup()
	if !ok || group.Label != "Visibility" {
		t.Fatal("Visibility should be the title owned by the Map checkbox group")
	}
	layout := mapeditor.Layout{InspectorLayout: mapeditor.InspectorLayout{Visibility: image.Rect(300, 100, 594, 300)}}
	if group.TitleFontSize != ui.HeadingFontSize || group.TitleBottomMargin != 6 || layout.OverlayOption(0).Min.Y != layout.Visibility.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+22+group.TitleBottomMargin {
		t.Fatalf("checkbox group title styling did not drive its spacing: group=%+v row=%v", group, layout.OverlayOption(0))
	}
	for _, child := range mapeditor.PanelCheckboxChildren(mapeditor.Inspector.Children) {
		binding, ok := mapeditor.PanelBindingByID(child.Binding)
		if !ok || child.Type != "checkbox" || binding.Kind != "value" || binding.ValueType != "boolean" || binding.Access != "editable" {
			t.Fatalf("Map overlay child %q should use an editable boolean value binding", child.ID)
		}
		if value, ok := w.Map.PanelBoolean(child.Binding); !ok || value {
			t.Fatalf("binding %q did not read the initial false state", child.Binding)
		}
		if !w.Map.SetPanelBoolean(child.Binding, true) {
			t.Fatalf("binding %q did not update its overlay", child.Binding)
		}
		if value, ok := w.Map.PanelBoolean(child.Binding); !ok || !value {
			t.Fatalf("binding %q did not read back the updated state", child.Binding)
		}
	}
	for _, child := range mapeditor.PanelCheckboxChildren(mapeditor.Inspector.Children) {
		binding, _ := mapeditor.PanelBindingByID(child.Binding)
		index, _ := mapeditor.MapOverlayBindingIndex(binding)
		if !w.Map.Room.Overlays[index] {
			t.Fatalf("binding %q did not update its corresponding overlay index %d", child.Binding, index)
		}
	}
}

func TestMapOverlayCheckboxTextRoutesToItsOwnBinding(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	layout := mapeditor.Layout{InspectorLayout: mapeditor.InspectorLayout{Visibility: image.Rect(300, 100, 594, 300)}}
	entities := layout.OverlayOption(1)
	textPoint := image.Pt(entities.Min.X+48, entities.Min.Y+entities.Dy()/2)
	if !w.Map.ToggleMapOverlayOption(textPoint, layout) {
		t.Fatal("clicking the Entities label was not captured")
	}
	if !w.Map.Room.Overlays[mapeditor.EntityOverlay] {
		t.Fatal("clicking the Entities label did not enable Entities")
	}
	if w.Map.Room.Overlays[mapeditor.SolidOverlay] {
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
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	graphics, _, err := cfg.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	w.Layout(848, 620)
	capacity := w.Map.Layout().PickerColumns * w.Map.Layout().PickerRows
	id, err := graphics.SizeSheet(0, "Objects", capacity, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	groups := make([]tile.SheetGroup, capacity)
	for i := range groups {
		groups[i] = tile.SheetGroup{ID: uint64(i + 1), Name: fmt.Sprintf("Item %d", i), X: i, Width: 1, Height: 1}
	}
	graphics, err = graphics.WithGroups(id, groups)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.SetGraphics(graphics); err != nil {
		t.Fatal(err)
	}
	if err := w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.MapTab)
	layout := w.Map.Layout()
	createPrimary(t, w)
	w.Map.Room.PickerFilter.Set = id
	w.Map.Room.SyncPicker(graphics)
	if bar := w.Map.Room.PickerScrollbar(layout, capacity); !bar.Thumb.Empty() {
		t.Fatal("one page of groups should fit")
	}
	at := layout.Picker.Min.Add(image.Pt(4, 4))
	for _, delta := range []float64{-0.25, 0.25} {
		w.Events.WheelY = delta
		for range 4 {
			w.Map.UpdateMap(at, false, false)
		}
		if (delta < 0 && w.Map.Room.PickerRow != 1) || (delta > 0 && w.Map.Room.PickerRow != 0) {
			t.Fatalf("fractional Map wheel %v left picker at %d", delta, w.Map.Room.PickerRow)
		}
	}
	w.Events.WheelY = 0
	bar := w.Map.Room.PickerScrollbar(layout, capacity+1)
	if offset := bar.OffsetAt(bar.Track.Max, 0); offset != 1 {
		t.Fatalf("one extra group should add a scrollable row, got %d", offset)
	}
	w.Map.UpdateRoom(bar.Thumb.Min, true, true)
	w.Map.UpdateRoom(bar.Track.Max, false, true)
	w.Map.UpdateRoom(bar.Track.Max, false, false)
	w.Map.UpdateRoom(layout.Picker.Min.Add(image.Pt(2, (layout.PickerRows-1)*layout.PickerCell+2)), true, true)
	if w.Map.Room.PickerRow != 1 || w.Map.Room.BrushName() != fmt.Sprintf("Item %d", capacity-1) {
		t.Fatalf("last group was not reachable: row %d, group %s", w.Map.Room.PickerRow, w.Map.Room.BrushName())
	}

}

func TestMapTransformControlsRequireClick(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(1500, 950)
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 2)
	r := &w.Map.Room
	r.Tool = mapeditor.SelectCells
	r.SelectionStart = image.Pt(26, 10)
	r.SelectRectangle(r.SelectionStart)
	layout := w.Map.Layout()
	original := r.Visual[10][26]
	for _, c := range mapeditor.Inspector.BrushControls {
		point := mapSelectionPoint(t, layout, c.Action).Add(image.Pt(6, 6))
		w.Map.UpdateMap(point, false, false)
		if r.Visual[10][26] != original || r.Dirty || r.Region.Ghost != nil {
			t.Fatalf("hover on action %d changed selection or created a ghost", c.Action)
		}
	}
	click := func(action int) {
		point := mapSelectionPoint(t, layout, action).Add(image.Pt(6, 6))
		w.Map.UpdateMap(point, true, true)
		w.Map.UpdateMap(point, false, false)
	}
	click(3)
	rotated := r.Visual[10][26]
	if rotated.Transform != tilemap.Rotate90 {
		t.Fatal("click did not rotate selected tile")
	}
	reset := len(mapeditor.RoomTransforms)
	w.Map.UpdateMap(mapSelectionPoint(t, layout, reset), false, false)
	if r.Visual[10][26] != rotated {
		t.Fatal("Reset applied on hover")
	}
	click(reset)
	if r.Visual[10][26] != original {
		t.Fatal("Reset did not restore orientation")
	}
	w.Map.RestoreMapHistory(false)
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
	w.selectTab(shell.MapTab)
	createPrimary(t, w)
	w.Map.Room.Dirty = false
	layout := w.Map.Layout()
	click := func(point image.Point) { w.Map.UpdateRoom(point, true, true) }
	at := func(x, y int) image.Point {
		return w.Map.Room.ContentOrigin().Add(image.Pt(x*w.Map.Room.CellSize()+2, y*w.Map.Room.CellSize()+2))
	}
	click(mapToolPoint(t, layout, mapeditor.SelectCells))
	layout = w.Map.Layout()
	click(at(1, 1))
	w.Map.UpdateRoom(at(2, 2), false, true)
	w.Map.UpdateRoom(at(2, 2), false, false)
	if len(w.Map.Room.Selection) != 4 || w.Map.Room.Dirty {
		t.Fatalf("selection should highlight four cells without editing: %v", w.Map.Room.Selection)
	}
	click(mapSelectionPoint(t, layout, 3))
	for y := 0; y <= 3; y++ {
		for x := 0; x <= 3; x++ {
			want := tilemap.Identity
			if x >= 1 && x <= 2 && y >= 1 && y <= 2 {
				want = tilemap.Rotate90
			}
			if got := w.Map.Room.Visual[y][x].Transform; got != want {
				t.Fatalf("cell (%d,%d) has transform %q, want %q", x, y, got, want)
			}
		}
	}
	click(mapPaintTargetBounds(t, layout, mapeditor.PaintScenery).Min)
	w.Map.Room.Scenery[1][1] = &tilemap.Cell{Priority: true, Palette: 1}
	click(mapSelectionPoint(t, layout, 0))
	if cell := w.Map.Room.Scenery[1][1]; cell.Transform != tilemap.FlipHorizontal || !cell.Priority || cell.Palette != 1 {
		t.Fatalf("scenery transform changed unrelated attributes: %+v", cell)
	}
	if w.Map.Room.Scenery[1][2] != nil || w.Map.Room.Visual[1][1].Transform != tilemap.Rotate90 {
		t.Fatal("scenery transform changed base tiles or filled empty scenery")
	}
	click(layout.ToolButton("region", "clear").Min)
	if len(w.Map.Room.Selection) != 0 {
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
	w.selectTab(shell.MapTab)
	createPrimary(t, w)
	room := &w.Map.Room
	layout := w.Map.Layout()
	click := func(point image.Point) { w.Map.UpdateRoom(point, true, true) }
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

	click(mapToolPoint(t, layout, mapeditor.SelectCells))
	layout = w.Map.Layout()
	click(at(1, 1))
	w.Map.UpdateRoom(at(2, 1), false, true)
	w.Map.UpdateRoom(at(2, 1), false, false)
	room.InspectorScroll[3] = layout.ScrollLimit
	layout = w.Map.Layout()
	for row := range mapeditor.Inspector.BrushAttributes {
		click(layout.Section("attributes").Attribute(row, 1, 3).Min)
	}
	click(layout.ToolButton("attributes", "apply").Min)
	if room.Visual[1][1].Palette != 1 || !room.Visual[1][2].Priority {
		t.Fatal("palette and priority changes did not apply to the selection")
	}
	for row := range mapeditor.Inspector.BrushAttributes {
		click(layout.Section("attributes").Attribute(row, 0, 3).Min)
	}
	click(layout.ToolButton("attributes", "apply").Min)
	if room.Visual[1][1].Palette != 0 || room.Visual[1][2].Priority {
		t.Fatal("selection toggles did not switch back to zero")
	}
	for row := range mapeditor.Inspector.BrushAttributes {
		click(layout.Section("attributes").Attribute(row, 1, 3).Min)
	}
	click(layout.ToolButton("attributes", "apply").Min)
	click(at(1, 1))
	w.Map.UpdateRoom(at(2, 1), false, true)
	if room.Visual[1][1].Tile != 1 {
		t.Fatal("drag should update the preview before committing the move")
	}
	w.Map.UpdateRoom(at(2, 1), false, false)
	_, moved := room.Selection[image.Pt(3, 1)]
	if room.Visual[1][1] != (tilemap.Cell{}) || room.Visual[1][2].Tile != 1 || room.Visual[1][3].Tile != 2 ||
		!moved || room.Environment[1][3].Properties != tilemap.Solid || room.Scenery[1][1].Tile != 3 || room.Environment[1][1].Properties != tilemap.Solid {
		t.Fatal("overlapping move did not preserve the entries or changed another layer")
	}
	click(roomToolbarAction(w, false).Min)
	if room.Visual[1][1].Tile != 1 || room.Visual[1][2].Tile != 2 || room.Visual[1][3] != covered || !room.Selection[image.Pt(1, 1)] {
		t.Fatal("Undo did not restore the overlapping move and its selection")
	}
	click(roomToolbarAction(w, true).Min)
	if room.Visual[1][3].Tile != 2 || !room.Selection[image.Pt(3, 1)] {
		t.Fatal("Redo did not restore the move and its destination selection")
	}

	room.InspectorScroll[3] = layout.ScrollLimit
	layout = w.Map.Layout()
	click(mapeditor.InspectorHeader(layout.Visibility).Min)
	room.InspectorScroll[3] = w.Map.Layout().ScrollLimit
	layout = w.Map.Layout()
	click(mapPriorityBounds(t, layout, true, false).Min)
	if !room.Overlays[mapeditor.NormalArtwork] || room.Overlays[mapeditor.HighArtwork] {
		t.Fatal("P0 should show only priority zero")
	}
	room.Dirty = false
	click(at(2, 1))
	if room.SelectionCount() != 0 || room.Dirty || room.SelectionCell(image.Pt(2, 1)) != nil {
		t.Fatal("hidden priority 1 artwork remained selectable")
	}
	click(at(1, 1))
	if err := room.MoveSelectedTiles(image.Pt(1, 0)); err == nil || room.Visual[1][2].Tile != 1 || room.Dirty {
		t.Fatal("moving into hidden artwork should preserve the map")
	}
	if err := room.MoveSelectedTiles(image.Pt(-2, 0)); err == nil || room.Dirty {
		t.Fatal("out-of-bounds move should preserve the map")
	}

	click(mapPriorityBounds(t, layout, false, true).Min)
	if room.SelectionCell(image.Pt(1, 1)) != nil || room.SelectionCell(image.Pt(2, 1)) == nil {
		t.Fatal("priority 1 only should hide priority 0 artwork")
	}
	room.InspectorScroll[3] = 0
	layout = w.Map.Layout()
	click(mapPaintTargetBounds(t, layout, mapeditor.PaintScenery).Min)
	if room.SelectionCell(image.Pt(1, 1)) == nil {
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
	w.selectTab(shell.MapTab)
	room := &w.Map.Room
	layout := w.Map.Layout()
	click := func(point image.Point) { w.Map.UpdateRoom(point, true, true); w.Map.UpdateRoom(point, false, false) }
	at := func(x, y int) image.Point {
		return room.ContentOrigin().Add(image.Pt(x*room.CellSize()+2, y*room.CellSize()+2))
	}
	base := room.Visual[8][6]
	tree := room.Scenery[8][6]
	if tree == nil || !tree.Priority || room.Scenery[11][10] != nil {
		t.Fatal("expected a high-priority tree and an open base tile in the sample")
	}

	click(mapToolPoint(t, layout, mapeditor.SelectCells))
	layout = w.Map.Layout()
	click(at(6, 8))
	click(mapSelectionPoint(t, layout, 3))
	if tree.Transform != tilemap.Identity || room.Visual[8][6].Transform != tilemap.Rotate90 {
		t.Fatal("base selection changed the scenery instead of the tile below it")
	}
	room.Visual[8][6] = base
	click(mapPaintTargetBounds(t, layout, mapeditor.PaintScenery).Min)
	click(at(6, 8))
	w.Map.UpdateRoom(at(6, 8), false, false)
	click(mapSelectionPoint(t, layout, 3))
	if tree.Transform != tilemap.Rotate90 || room.Visual[8][6] != base {
		t.Fatal("selecting a tree should transform its scenery entry")
	}
	click(mapToolPoint(t, layout, mapeditor.SelectCells))
	layout = w.Map.Layout()

	click(mapPaintTargetBounds(t, layout, mapeditor.PaintScenery).Min)
	room.Search = "Blue square"
	room.FilterPicker()
	click(layout.Picker.Min)
	room.Priority = true
	click(at(6, 8))
	if room.Scenery[8][6].Tile != 2 || room.Visual[8][6] != base {
		t.Fatal("painting over a same-priority tree should replace its scenery")
	}
	click(mapPaintTargetBounds(t, layout, mapeditor.PaintTiles).Min)
	room.Priority = false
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
	w.selectTab(shell.MapTab)
	click := func(point image.Point) { w.Map.UpdateRoom(point, true, true) }
	createPrimary(t, w)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	room := &w.Map.Room
	w.Map.SetPanelSelection("active_group", 0)
	room.Priority = true
	at := func(column int) image.Point {
		return room.ContentOrigin().Add(image.Pt(column*room.CellSize()+2, 2))
	}

	click(at(1))
	// Draw consumes the invalidation while the left button is still held.
	room.Redraw = false
	w.Map.UpdateRoom(at(2), false, true)
	if !room.Redraw {
		t.Fatal("the second painted cell must invalidate the preview during the same stroke")
	}
	w.Map.UpdateRoom(at(2), false, false)
	if !room.Visual[0][1].Priority || !room.Visual[0][2].Priority || !room.Dirty {
		t.Fatal("paint stroke did not edit both cells")
	}
	click(roomToolbarAction(w, false).Min)
	if room.Visual[0][1].Priority || room.Visual[0][2].Priority || room.Dirty {
		t.Fatal("one undo should restore both cells and the saved revision")
	}
	click(roomToolbarAction(w, true).Min)
	if !room.Visual[0][1].Priority || !room.Visual[0][2].Priority || !room.Dirty {
		t.Fatal("redo should restore the stroke")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	click(roomToolbarAction(w, false).Min)
	if !room.Dirty {
		t.Fatal("undo away from the saved revision must mark the map dirty")
	}
	click(roomToolbarAction(w, true).Min)
	if room.Dirty {
		t.Fatal("redo to the saved revision must clear the dirty flag")
	}
	click(roomToolbarAction(w, false).Min)
	click(at(3))
	click(roomToolbarAction(w, true).Min)
	if !room.Visual[0][3].Priority || room.Visual[0][1].Priority || room.History.Len(true) != 0 {
		t.Fatal("a new edit should discard the old redo branch")
	}
}

func roomToolbarAction(w *workspace, redo bool) image.Rectangle {
	undoButton, redoButton := w.Map.Room.HistoryButtons(w.Map.Layout().Toolbar)
	if redo {
		return redoButton
	}
	return undoButton
}

func TestMapInspectorSearchNavigationAndFallback(t *testing.T) {
	w := &workspace{}
	w.Tab = shell.MapTab
	w.Size = image.Pt(minWidth, minHeight)
	w.bindEditors()
	room := &w.Map.Room
	room.Layers = tilemap.NewLayers()
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Items", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Chest", Width: 1, Height: 1}, {ID: 2, Name: "Key", X: 1, Width: 1, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	room.SyncPicker(p)
	room.Search = "cHeSt"
	room.FilterPicker()
	layout := w.Map.Layout()
	w.Map.UpdateRoom(layout.Picker.Min, true, true)
	if !strings.HasPrefix(room.BrushName(), "Chest") || room.Dirty {
		t.Fatal("group search", room.BrushName())
	}
	room.Search = ""
	room.FilterPicker()
	w.Map.StepBrush(1, layout)
	if !strings.HasPrefix(room.BrushName(), "Key") || room.Dirty {
		t.Fatal("group navigation", room.BrushName())
	}

	room.ToggleSection("visibility")
	layout = w.Map.Layout()
	if layout.ScrollLimit == 0 {
		t.Fatal("expanded sections should enable inspector scrolling at the minimum size")
	}
	room.InspectorScroll[0] = layout.ScrollLimit
	layout = w.Map.Layout()
	if !mapPriorityBounds(t, layout, false, false).In(layout.Clip) {
		t.Fatal("scrolling to the end did not reveal the last priority control")
	}
	w.Map.UpdateRoom(mapPriorityBounds(t, layout, false, false).Min, true, true)
	if !strings.HasPrefix(room.BrushName(), "Key") || room.Dirty {
		t.Fatal("changing visibility changed brush state or authored data")
	}
}

func TestMapCanvasExcludesChromeFromPainting(t *testing.T) {
	w := workspace{}
	w.Map.Room = mapeditor.Room{Viewport: mapeditor.Viewport{Zoom: mapeditor.Workspace.DefaultZoom}, Layers: tilemap.NewLayers()}
	w.bindEditors()
	w.Layout(minWidth, minHeight)
	panel := w.Map.Layout().Canvas
	if w.Map.Room.Panel.Viewport != panel.Viewport {
		t.Fatal("map input and drawing must share a viewport")
	}
	for _, point := range []image.Point{panel.Header.Min, panel.Status.Min, panel.Viewport.Max, w.Map.Room.Content().Bars[1].Track.Min, w.Map.Room.Content().Bars[0].Track.Min} {
		if _, ok := w.Map.Room.CellAt(point); ok {
			t.Fatalf("canvas chrome accepts painting at %v", point)
		}
	}
	cell, ok := w.Map.Room.CellAt(panel.Viewport.Min)
	if !ok || cell != (image.Point{}) {
		t.Fatal("top-left map cell shifted")
	}
	w.Map.Room.Visual[0][0].Tile = 7
	if status := w.Map.Room.CanvasStatus(cell, true); status != "Base    Cell 0,0" {
		t.Fatal(status)
	}
}

func TestRoomSingleCellAttributes(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.MapTab)
	r := &w.Map.Room
	r.Tool = mapeditor.SelectCells
	r.Visual[1][1] = tilemap.Cell{Palette: 1}
	r.Visual[1][2] = tilemap.Cell{Priority: true}
	r.Scenery[1][1] = &tilemap.Cell{Priority: true}
	r.SelectionStart = image.Pt(1, 1)
	r.SelectRectangle(r.SelectionStart)
	check := func(palette, priority string, choices int) {
		t.Helper()
		_, p := r.AttributeState(mapeditor.BrushPalette)
		_, h := r.AttributeState(mapeditor.BrushPriority)
		if p != palette || h != priority || len(r.AttributeChoices()) != choices {
			t.Fatalf("active palette %q, priority %q, choices %v", p, h, r.AttributeChoices())
		}
	}
	choose := func(attr mapeditor.MapBrushAttribute, value int) {
		t.Helper()
		s := w.Map.Layout().Section("attributes")
		for row, c := range mapeditor.Inspector.BrushAttributes {
			if c.Attribute == attr && w.Map.ClickRegionField(s, s.Attribute(row, value, len(r.AttributeChoices())).Min) {
				return
			}
		}
		t.Fatal("attribute button did not accept click")
	}
	check("1", "0", 2)
	choose(mapeditor.BrushPriority, 1)
	check("1", "1", 2)
	if r.Visual[1][1].Priority {
		t.Fatal("changed cell before Apply")
	}
	choose(mapeditor.BrushPriority, 0)
	if r.Region.Attributes != [2]string{} {
		t.Fatal("returning to original value left a pending change")
	}
	choose(mapeditor.BrushPriority, 1)
	w.Map.RegionAction("attributes", "apply")
	check("1", "1", 2)
	r.RestoreHistory(false)
	check("1", "0", 2)
	r.RestoreHistory(true)
	check("1", "1", 2)
	choose(mapeditor.BrushPriority, 0)
	r.SelectionStart = image.Pt(2, 1)
	r.SelectRectangle(r.SelectionStart)
	check("0", "1", 2)
	r.SelectRectangle(image.Pt(1, 1))
	check("", "", 3)
	choose(mapeditor.BrushPriority, 0)
	w.Map.RegionAction("attributes", "apply")
	if r.Visual[1][1].Palette != 1 || r.Visual[1][2].Palette != 0 || r.Visual[1][1].Priority || r.Visual[1][2].Priority {
		t.Fatal("multi-cell Keep changed mixed palettes or missed priority edit")
	}
	r.SelectionStart = image.Pt(1, 1)
	r.SelectRectangle(r.SelectionStart)
	r.SelectionScenery = true
	check("0", "1", 2)
	r.Region.NoVisual = true
	if w.Map.Layout().Section("attributes").Body.Dy() != 0 {
		t.Fatal("hidden artwork exposed attributes")
	}
	if w.Map.ClickRegionField(w.Map.Layout().Section("attributes"), image.Point{}) || r.Region.Attributes != [2]string{} {
		t.Fatal("disabled Visual layer accepted an edit")
	}
}
