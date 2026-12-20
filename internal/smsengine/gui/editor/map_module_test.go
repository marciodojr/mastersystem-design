package editor

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestMapModuleRoutesOnlyFocusedCommands(t *testing.T) {
	w := toolWorkspace(t)
	defer w.tiles.Dispose()
	for _, id := range []string{mapui.Toolbar, mapui.Canvas, mapui.Rail, mapui.Inspector} {
		if w.Map.Module.Panels[id] == nil {
			t.Errorf("missing %s", id)
		}
	}
	for _, control := range mapeditor.Toolbar.Controls {
		point := mapeditor.Toolbar.ControlBounds(w.Map.Layout().Toolbar, control.ID).Min
		if got := w.Map.Room.ToolbarActionAt(w.Map.Layout().Toolbar, point); got != control.Action || !w.Map.Module.Commands.Has(got) {
			t.Fatalf("control %s resolved to %q", control.ID, got)
		}
	}
	w.Map.ExecuteMap(mapui.Grid)
	if !w.Map.Room.HideGrid || w.Map.Room.Dirty {
		t.Fatal("grid command changed artwork or failed")
	}
	w.Map.Room.SearchField.Focus("")
	w.Map.ExecuteMap(mapui.Grid)
	w.Map.Room.SearchField.Blur()
	if !w.Map.Room.HideGrid {
		t.Fatal("text field lost input")
	}
	w.selectTab(shell.TilesTab)
	w.Map.ExecuteMap(mapui.Grid)
	w.Map.ExecuteMap("map.tool.environment")
	if !w.Map.Room.HideGrid || w.Map.Room.Tool != mapeditor.PaintTiles {
		t.Fatal("inactive map accepted commands")
	}
}

func TestMapPlacementCancellation(t *testing.T) {
	for _, reason := range []string{"tab", "modal", "tool", "focus"} {
		t.Run(reason, func(t *testing.T) {
			w := toolWorkspace(t)
			defer w.tiles.Dispose()
			r := &w.Map.Room
			w.Map.SetPanelSelection("active_group", 0)
			r.Priority = true
			at := r.ContentOrigin().Add(image.Pt(2, 2))
			next := at.Add(image.Pt(r.CellSize(), 0))
			w.Map.UpdateRoom(at, true, true)
			w.Map.UpdateRoom(next, false, true)
			w.Map.UpdateRoom(image.Pt(-1, -1), false, false)
			if !r.Visual[0][0].Priority || !r.Visual[0][1].Priority || r.History.Len(false) != 1 {
				t.Fatal("drag did not commit once on release outside")
			}
			w.Map.ExecuteMap(mapeditor.MapHistoryCommand(false))
			before := r.Snapshot()
			r.Tool = mapeditor.PaintScenery
			w.Map.UpdateRoom(at, true, true)
			w.Map.UpdateRoom(next, false, true)
			if !r.Placement.Active() || r.Scenery[0][1] == nil {
				t.Fatal("no live scenery stroke")
			}
			switch reason {
			case "tab":
				w.selectTab(shell.TilesTab)
				w.Map.UpdateRoom(next, true, true)
				w.selectTab(shell.MapTab)
			case "modal":
				w.showDialog(shell.FolderDialog)
				w.Map.UpdateRoom(next, true, true)
				w.Map.ExecuteMap(mapui.Grid)
				w.Dialog = shell.NoDialog
			case "tool":
				w.Map.ExecuteMap("map.tool.environment")
				if r.Tool != mapeditor.PaintSolid {
					t.Fatal("tool switch failed")
				}
				w.Map.ExecuteMap("map.tool.visual")
			case "focus":
				r.SearchField.Focus("")
				w.Map.UpdateRoom(next, false, true)
				r.SearchField.Blur()
			}
			w.Map.UpdateRoom(next, false, true)
			if r.Placement.Active() || r.Dirty || r.HideGrid || !reflect.DeepEqual(before, r.Snapshot()) || r.History.Len(false) != 0 || r.History.Len(true) != 1 {
				t.Fatal("cancel changed artwork, history or focus")
			}
			w.Map.ExecuteMap(mapeditor.MapHistoryCommand(true))
			if !r.Visual[0][1].Priority {
				t.Fatal("redo lost after cancellation")
			}
		})
	}
}

func TestEmptyMapBrushAndEscape(t *testing.T) {
	w := toolWorkspace(t)
	defer w.tiles.Dispose()
	r := &w.Map.Room
	at := r.ContentOrigin().Add(image.Pt(2, 2))
	before := r.Snapshot()
	empty := func() {
		t.Helper()
		if r.BrushName() != "" {
			t.Fatal("unexpected brush", r.BrushName())
		}
		w.Map.UpdateRoom(at, true, true)
		if r.Placement.Active() {
			t.Fatal("empty brush started placement")
		}
		w.Map.UpdateRoom(at, false, false)
		if !reflect.DeepEqual(before, r.Snapshot()) || r.History.Len(false) != 0 {
			t.Fatal("empty brush changed room")
		}
	}
	empty()
	for _, drag := range []bool{false, true} {
		if !w.Map.SetPanelSelection("active_group", 0) || r.BrushName() == "" {
			t.Fatal("cannot select group")
		}
		if drag {
			r.Priority = true
			w.Map.UpdateRoom(at, true, true)
			if !r.Placement.Active() {
				t.Fatal("expected live placement")
			}
		}
		if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil {
			t.Fatal(err)
		}
		empty()
	}
}
