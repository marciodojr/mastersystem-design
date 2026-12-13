package smsengine

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestGeneratedLayoutBoundsUseSharedGeometry(t *testing.T) {
	bounds := image.Rect(20, 30, 820, 630)
	grid := layoutDefinition{Type: "grid", Columns: 3, Rows: 2, Gap: 8}.bounds(bounds)
	if len(grid) != 6 {
		t.Fatalf("grid generated %d cells, want 6", len(grid))
	}
	for i, cell := range grid {
		if !cell.In(bounds) {
			t.Fatalf("grid cell %d escaped %v: %v", i, bounds, cell)
		}
	}
	split := layoutDefinition{Type: "split", Axis: "vertical", Gap: 10, Regions: []layoutRegionConfig{
		{ID: "header", Type: "fixed", Fixed: 96, Minimum: 60},
		{ID: "content", Type: "flexible", Minimum: 80},
	}}.bounds(bounds)
	if len(split) != 2 || !split[0].In(bounds) || !split[1].In(bounds) || split[0].Max.Y+10 != split[1].Min.Y {
		t.Fatalf("split bounds are incorrect: %v", split)
	}
}

func TestMapToolbarControlOrderUsesGeneratedConfiguration(t *testing.T) {
	toolbar, _ := ui.LayoutWorkspaceToolbar(image.Pt(600, 400))
	definition := mapToolbarDefinition{Controls: []mapToolbarControl{{ID: "grid", Action: "map.toggle_grid"}, {ID: "undo", Action: "map.undo"}, {ID: "redo", Action: "map.redo"}}}
	grid := definition.controlBounds(toolbar, "grid")
	undo := definition.controlBounds(toolbar, "undo")
	redo := definition.controlBounds(toolbar, "redo")
	if grid.Min.X >= undo.Min.X || undo.Min.X >= redo.Min.X || grid.Size() != ui.IconOnly.Size() {
		t.Fatalf("toolbar controls did not follow generated order: grid=%v undo=%v redo=%v", grid, undo, redo)
	}
	if !definition.controlBounds(toolbar, "unknown").Empty() {
		t.Fatal("unconfigured toolbar control received a hit region")
	}
	for id, want := range map[string]string{"undo": "map.undo", "redo": "map.redo", "grid": "map.toggle_grid"} {
		if got := generatedMapToolbar.controlAction(id); got != want {
			t.Fatalf("toolbar control %q action = %q, want %q", id, got, want)
		}
	}
}

func TestMapTilePickerUsesConfiguredDefaultZoom(t *testing.T) {
	room := roomEditor{}
	if got := room.pickerZoom(); got != generatedMapWorkspace.TilePickerZoom {
		t.Fatalf("default tile picker zoom = %d×, want configured %d×", got, generatedMapWorkspace.TilePickerZoom)
	}
	room.thumbnailZoom = 6
	if got := room.pickerZoom(); got != 6 {
		t.Fatalf("explicit tile picker zoom = %d×, want 6×", got)
	}
}

func TestPanelInstancesKeepIndependentStateAndOptions(t *testing.T) {
	w := &workspace{}
	definition := panelDefinition{ID: "visibility", MinWidth: 200, MaxWidth: 360, Scrollable: true, Resizable: true, Collapsible: true, Visible: true}
	first := w.panelState("map", definition, 280)
	second := w.panelState("sprites", definition, 300)
	first.Collapsed = true
	first.Scroll = 24
	if second.Collapsed || second.Scroll != 0 || second.Width != 300 {
		t.Fatalf("panel instances share state: map=%+v sprites=%+v", *first, *second)
	}
	options := definition.interactionOptions(400, 160)
	if !options.Scrollable || !options.Resizable || !options.Collapsible || options.MinimumWidth != 200 || options.MaximumWidth != 360 || options.ContentExtent != 400 || options.ViewportExtent != 160 {
		t.Fatalf("panel interaction options do not reflect the generated definition: %+v", options)
	}
}

func TestMapInspectorUsesConfiguredResizeState(t *testing.T) {
	w := &workspace{size: image.Pt(minWidth, minHeight)}
	w.Layout(minWidth, minHeight)
	layout := w.mapLayout()
	if !layout.panelVisible || layout.panelState == nil || !layout.panelOptions.Resizable {
		t.Fatalf("Map inspector did not receive generated panel options: %+v", layout)
	}
	expanded := layout
	oldWidth := expanded.panelState.Width
	handle := expanded.panelRegions.Resize
	start := image.Pt(handle.Min.X+1, handle.Min.Y+ui.PanelHeaderHeight+20)
	if !w.updateMapInspector(start, true, true, 0, expanded) {
		t.Fatal("inspector resize handle did not capture pointer")
	}
	dragged := w.mapLayout()
	if !w.updateMapInspector(image.Pt(start.X+24, start.Y), false, true, 0, dragged) {
		t.Fatal("inspector resize drag was not captured")
	}
	if got := w.mapLayout().panelState.Width; got != oldWidth-24 {
		t.Fatalf("inspector width after drag = %d, want %d", got, oldWidth-24)
	}
}

func TestPanelReadOnlyValuesAndPredicatesUseTypedAdapters(t *testing.T) {
	w := &workspace{}
	if value, ok := w.panelReadOnlyValue("selected_tile"); !ok || value != 0 {
		t.Fatalf("selected tile binding = %v, %v; want 0, true", value, ok)
	}
	if value, ok := w.panelReadOnlyValue("selected_transform"); !ok || value != "" {
		t.Fatalf("selected transform binding = %v, %v; want identity string, true", value, ok)
	}
	if value, ok := w.panelPredicate("has_tiles"); !ok || value {
		t.Fatalf("empty tile collection predicate = %v, %v; want false, true", value, ok)
	}
	w.room.pickerSlots = []int{0}
	if value, ok := w.panelPredicate("has_tiles"); !ok || !value {
		t.Fatalf("loaded tile collection predicate = %v, %v; want true, true", value, ok)
	}
	child := panelChild{Label: "Selected tile", Binding: "selected_tile", VisibleWhen: "has_tiles", EnabledWhen: "has_tiles", SelectedWhen: "has_tiles"}
	if label := w.panelChildLabel(child); label != "Selected tile: 0" {
		t.Fatalf("read-only label = %q", label)
	}
	if !w.panelChildVisible(child) || !w.panelChildEnabled(child) || !w.panelChildSelected(child) {
		t.Fatal("predicate conditions were not evaluated for the active tile state")
	}
	w.room.pickerSlots = nil
	if w.panelChildVisible(child) || w.panelChildEnabled(child) || w.panelChildSelected(child) {
		t.Fatal("predicate conditions remained true after their state changed")
	}
}

func TestPanelCollectionAndSelectionUseTypedAdapters(t *testing.T) {
	w := &workspace{}
	w.room.pickerSlots = []int{4, 7, 9}
	w.room.selected = 4
	w.room.transform = tilemap.FlipHorizontal
	if options, ok := w.panelCollection("tile_options"); !ok || len(options) != 3 || options[1] != 7 {
		t.Fatalf("tile collection = %v, %v", options, ok)
	}
	if selected, ok := w.panelSelection("active_tile"); !ok || selected != 4 {
		t.Fatalf("active selection = %d, %v; want 4, true", selected, ok)
	}
	if !w.setPanelSelection("active_tile", 7) || w.room.selected != 7 || w.room.transform != tilemap.Identity || !w.room.redraw {
		t.Fatalf("tile selection did not update/reset transform: room=%+v", w.room)
	}
	if w.setPanelSelection("active_tile", 99) {
		t.Fatal("selection accepted an item outside its declared collection")
	}
}

func TestWorkspaceToolbarButtonsAreIconOnly(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{minWidth, 1160} {
		w.Layout(width, 820)
		for _, item := range generatedNavigation {
			w.selectTab(item.Tab)
			toolbar := w.secondaryToolbar()
			if toolbar.Format != ui.IconOnly {
				t.Fatal("workspace must use icon-only controls")
			}
			buttons := []image.Rectangle{w.historyBounds(false), w.historyBounds(true)}
			switch item.Tab {
			case playTab:
				for i, b := range w.emulatorBounds() {
					if emulatorToolbar.Items[i].Type == "button" {
						buttons = append(buttons, b)
					}
				}
			case spritesTab, entitiesTab:
				l := w.actorLayout()
				buttons = append(buttons, l.toolbar.GridButton().Add(w.contentBounds().Min))
				if item.Tab == spritesTab {
					buttons = append(buttons, animationSwitch(l).Add(w.contentBounds().Min))
				}
			case soundTab:
				for i := range w.sound.ToolbarActionCount() {
					buttons = append(buttons, toolbar.CenteredButton(i+2, w.sound.ToolbarActionCount()+2))
				}
			case logTab:
				filter := w.logFilterMenu().Trigger()
				palette := mapPaletteMenu(w.mapLayout().toolbar.Bounds, 1).Trigger().Add(w.contentBounds().Min)
				if filter.Max != palette.Max || filter.Min.Y != palette.Min.Y || filter.Dy() != ui.DropdownTriggerHeight || !filter.In(toolbar.Bounds) {
					t.Fatalf("Log filter %v does not align with Map selector %v", filter, palette)
				}
				for i, b := range buttons {
					if b != toolbar.CenteredButton(i, 2) || b.Overlaps(filter) {
						t.Fatalf("Log history %v and filter %v", buttons, filter)
					}
				}
			}
			for i, b := range buttons {
				if item.Tab == mapTab && !generatedMapWorkspace.regionEnabled("workspace_toolbar") {
					continue
				}
				if b.Size() != ui.IconOnly.Size() || !b.In(toolbar.Bounds) {
					t.Fatalf("%s button %d: %v", item.Label, i, b)
				}
				for _, other := range buttons[:i] {
					if b.Overlaps(other) {
						t.Fatalf("%s overlap: %v and %v", item.Label, b, other)
					}
				}
			}
		}
	}
}

func TestMapSearchCapturesShellShortcuts(t *testing.T) {
	w := workspace{tab: mapTab}
	w.room.searchField.Focus("")
	if !w.hasTextFocus() {
		t.Fatal("Map search did not capture shortcuts")
	}
	w.room.searchField.Blur()
	if w.hasTextFocus() {
		t.Fatal("Map search kept shortcuts after blur")
	}
}

func TestVerticalEmulatorToolbar(t *testing.T) {
	old := emulatorToolbar.Orientation
	defer func() { emulatorToolbar.Orientation = old }()
	emulatorToolbar.Orientation = ui.ToolbarVertical
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w := workspace{tab: playTab, size: size}
		bar := w.secondaryToolbar().Bounds
		if !bar.In(w.contentBounds()) || bar.Dy() != w.contentBounds().Dy() || bar.Overlaps(w.playbackBounds()) || w.playbackBounds().Empty() {
			t.Fatalf("toolbar %v vs playback %v", bar, w.playbackBounds())
		}
		undo, previous := w.historyBounds(false), w.historyBounds(true)
		items := w.emulatorBounds()
		if undo.Min.Y-bar.Min.Y != bar.Max.Y-items[len(items)-1].Max.Y ||
			previous.Min.Y-undo.Max.Y != emulatorToolbar.Spacing || items[0].Min.Y-previous.Max.Y != emulatorToolbar.Spacing {
			t.Fatalf("history and playback do not form a centered group: %v %v %v", undo, previous, items)
		}
		for i, rect := range items {
			if rect.Min.Y < previous.Max.Y || !rect.In(bar) {
				t.Fatalf("%v: item %d %v after %v", size, i, rect, previous)
			}
			if emulatorToolbar.Items[i].Action == "project.build" {
				w.click(rect.Min)
				if w.queuedBuild != buildROM {
					t.Fatal("vertical Build missed click")
				}
			}
			previous = rect
		}
	}
}
