package editor

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestPanelInstancesKeepIndependentStateAndOptions(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	definition := mapeditor.PanelDefinition{ID: "visibility", MinWidth: 200, MaxWidth: 360, Scrollable: true, Resizable: true, Collapsible: true, Visible: true}
	first := w.Map.PanelState("map", definition, 280)
	second := w.Map.PanelState("sprites", definition, 300)
	first.Collapsed = true
	first.Scroll = 24
	if second.Collapsed || second.Scroll != 0 || second.Width != 300 {
		t.Fatalf("panel instances share state: map=%+v sprites=%+v", *first, *second)
	}
	options := definition.InteractionOptions(400, 160)
	if !options.Scrollable || !options.Resizable || !options.Collapsible || options.MinimumWidth != 200 || options.MaximumWidth != 360 || options.ContentExtent != 400 || options.ViewportExtent != 160 {
		t.Fatalf("panel interaction options do not reflect the generated definition: %+v", options)
	}
}

func TestMapInspectorUsesConfiguredResizeState(t *testing.T) {
	w := &workspace{}
	w.Size = image.Pt(minWidth, minHeight)
	w.bindEditors()
	w.Layout(minWidth, minHeight)
	layout := w.Map.Layout()
	if !layout.PanelVisible || layout.PanelState == nil || !layout.PanelOptions.Resizable {
		t.Fatalf("Map inspector did not receive generated panel options: %+v", layout)
	}
	expanded := layout
	oldWidth := expanded.PanelState.Width
	handle := expanded.PanelRegions.Resize
	start := image.Pt(handle.Min.X+1, handle.Min.Y+ui.PanelHeaderHeight+20)
	if !w.Map.UpdateMapInspector(start, true, true, 0, expanded) {
		t.Fatal("inspector resize handle did not capture pointer")
	}
	dragged := w.Map.Layout()
	if !w.Map.UpdateMapInspector(image.Pt(start.X+24, start.Y), false, true, 0, dragged) {
		t.Fatal("inspector resize drag was not captured")
	}
	if got := w.Map.Layout().PanelState.Width; got != oldWidth-24 {
		t.Fatalf("inspector width after drag = %d, want %d", got, oldWidth-24)
	}
}

func TestPanelReadOnlyValuesAndPredicatesUseTypedAdapters(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	if value, ok := w.Map.PanelReadOnlyValue("selected_group"); !ok || value != -1 {
		t.Fatalf("selected group binding = %v, %v; want -1, true", value, ok)
	}
	if value, ok := w.Map.PanelReadOnlyValue("selected_transform"); !ok || value != "" {
		t.Fatalf("selected transform binding = %v, %v; want identity string, true", value, ok)
	}
	if value, ok := w.Map.PanelPredicate("has_groups"); !ok || value {
		t.Fatalf("empty group collection predicate = %v, %v; want false, true", value, ok)
	}
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Objects", 1, 1, 0); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.SyncPicker(p)
	if value, ok := w.Map.PanelPredicate("has_groups"); !ok || !value {
		t.Fatalf("loaded group collection predicate = %v, %v; want true, true", value, ok)
	}
	child := mapeditor.PanelChild{Label: "Selected group", Binding: "selected_group", VisibleWhen: "has_groups", EnabledWhen: "has_groups", SelectedWhen: "has_groups"}
	if label := w.Map.PanelChildLabel(child); label != "Selected group: -1" {
		t.Fatalf("read-only label = %q", label)
	}
	if !w.Map.PanelChildVisible(child) || !w.Map.PanelChildEnabled(child) || !w.Map.PanelChildSelected(child) {
		t.Fatal("predicate conditions were not evaluated for the active tile state")
	}
	w.Map.Room.SyncPicker(tile.Project{})
	if w.Map.PanelChildVisible(child) || w.Map.PanelChildEnabled(child) || w.Map.PanelChildSelected(child) {
		t.Fatal("predicate conditions remained true after their state changed")
	}
}

func TestPanelCollectionAndSelectionUseTypedAdapters(t *testing.T) {
	w := &workspace{}
	w.bindEditors()
	p := tile.NewProject()
	for _, name := range []string{"A", "B", "C"} {
		if _, err := p.SizeSheet(0, name, 1, 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	w.Map.Room.SyncPicker(p)
	w.Map.Room.Transform = tilemap.FlipHorizontal
	if options, ok := w.Map.PanelCollection("group_options"); !ok || len(options) != 3 || options[1] != 1 {
		t.Fatalf("group collection = %v, %v", options, ok)
	}
	if selected, ok := w.Map.PanelSelection("active_group"); !ok || selected != -1 {
		t.Fatalf("active selection = %d, %v; want -1, true", selected, ok)
	}
	if !w.Map.SetPanelSelection("active_group", 1) || w.Map.Room.BrushName() != "Whole set · B" || w.Map.Room.Transform != tilemap.Identity || !w.Map.Room.Redraw {
		t.Fatalf("group selection did not update/reset transform: room=%+v", w.Map.Room)
	}
	if w.Map.SetPanelSelection("active_group", 99) {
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
		for _, item := range shell.Navigation {
			w.selectTab(item.Tab)
			toolbar := w.SecondaryToolbar()
			if toolbar.Format != ui.IconOnly {
				t.Fatal("workspace must use icon-only controls")
			}
			buttons := []image.Rectangle{w.historyBounds(false), w.historyBounds(true)}
			switch item.Tab {
			case shell.PlayTab:
				for i, b := range w.EmulatorBounds() {
					if shell.EmulatorToolbar.Items[i].Type == "button" {
						buttons = append(buttons, b)
					}
				}
			case shell.SpritesTab, shell.EntitiesTab:
				l := w.actorLayout()
				buttons = append(buttons, l.GridButton().Add(w.ContentBounds().Min))
				if item.Tab == shell.SpritesTab {
					for i := range 2 {
						if r := ui.ToolButtonBounds(l.List, i); r.Size() != ui.IconName.Size() || !r.In(l.List) {
							t.Fatal("invalid sprite mode button", r)
						}
					}
				}
			case shell.SoundTab:
				for i := range w.sound.ToolbarActionCount() {
					buttons = append(buttons, toolbar.CenteredButton(i+2, w.sound.ToolbarActionCount()+2))
				}
			case shell.LogTab:
				filter := w.Logs.LogFilterMenu().Trigger()
				anchor := shell.ToolbarDropdown(toolbar.Bounds, ui.ToolbarDropdownWidth, 0).Trigger()
				if filter.Max != anchor.Max || filter.Min.Y != anchor.Min.Y || filter.Dy() != ui.DropdownTriggerHeight || !filter.In(toolbar.Bounds) {
					t.Fatalf("Log filter %v does not align with toolbar %v", filter, anchor)
				}
				for i, b := range buttons {
					if b != toolbar.CenteredButton(i, 2) || b.Overlaps(filter) {
						t.Fatalf("Log history %v and filter %v", buttons, filter)
					}
				}
			}
			for i, b := range buttons {
				if item.Tab == shell.MapTab && !mapeditor.Workspace.RegionEnabled("workspace_toolbar") {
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
	w := workspace{}
	w.Tab = shell.MapTab
	w.bindEditors()
	w.Map.Room.SearchField.Focus("")
	if !w.hasTextFocus() {
		t.Fatal("Map search did not capture shortcuts")
	}
	w.Map.Room.SearchField.Blur()
	if w.hasTextFocus() {
		t.Fatal("Map search kept shortcuts after blur")
	}
}

func TestVerticalEmulatorToolbar(t *testing.T) {
	old := shell.EmulatorToolbar.Orientation
	defer func() { shell.EmulatorToolbar.Orientation = old }()
	shell.EmulatorToolbar.Orientation = ui.ToolbarVertical
	for _, size := range []image.Point{{minWidth, minHeight}, {initialWidth, initialHeight}} {
		w := workspace{}
		w.Tab = shell.PlayTab
		w.Size = size
		w.bindEditors()
		bar := w.SecondaryToolbar().Bounds
		if !bar.In(w.ContentBounds()) || bar.Dy() != w.ContentBounds().Dy() || bar.Overlaps(w.PlaybackBounds()) || w.PlaybackBounds().Empty() {
			t.Fatalf("toolbar %v vs playback %v", bar, w.PlaybackBounds())
		}
		undo, previous := w.historyBounds(false), w.historyBounds(true)
		items := w.EmulatorBounds()
		if undo.Min.Y-bar.Min.Y != bar.Max.Y-items[len(items)-1].Max.Y ||
			previous.Min.Y-undo.Max.Y != shell.EmulatorToolbar.Spacing || items[0].Min.Y-previous.Max.Y != shell.EmulatorToolbar.Spacing {
			t.Fatalf("history and playback do not form a centered group: %v %v %v", undo, previous, items)
		}
		for i, rect := range items {
			if rect.Min.Y < previous.Max.Y || !rect.In(bar) {
				t.Fatalf("%v: item %d %v after %v", size, i, rect, previous)
			}
			if shell.EmulatorToolbar.Items[i].Action == "project.build" {
				w.click(rect.Min)
				if w.QueuedBuild != shell.BuildROM {
					t.Fatal("vertical Build missed click")
				}
			}
			previous = rect
		}
	}
}

func TestDispatchDialogInput(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.Size = image.Pt(initialWidth, initialHeight)
	w.Dialog = shell.FolderDialog
	w.FolderField.Focus("")
	if err := w.dispatch(interaction.Input{Text: []rune("forest")}); err != nil {
		t.Fatal(err)
	}
	if err := w.dispatch(interaction.Input{}); err != nil {
		t.Fatal(err)
	}
	if w.Folder != "forest" {
		t.Fatalf("text should be delivered once, got %q", w.Folder)
	}
	click := interaction.Input{Cursor: w.DialogLayout().Cancel.Min, Left: interaction.Button{Clicked: true, Down: true}}
	if err := w.dispatch(click); err != nil {
		t.Fatal(err)
	}
	if w.Dialog != shell.NoDialog || !w.PointerClaimed {
		t.Fatal("dialog did not consume the cancel click")
	}
}
