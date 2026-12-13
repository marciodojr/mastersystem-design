package smsengine

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
)

func TestMapModuleRoutesOnlyFocusedCommands(t *testing.T) {
	w := toolWorkspace(t)
	defer w.tiles.Dispose()
	for _, id := range []string{mapui.Toolbar, mapui.Canvas, mapui.Rail, mapui.Inspector} {
		if w.mapModule.panels[id] == nil {
			t.Errorf("missing %s", id)
		}
	}
	for _, control := range generatedMapToolbar.Controls {
		point := generatedMapToolbar.controlBounds(w.mapLayout().toolbar, control.ID).Min
		if got := w.room.toolbarActionAt(w.mapLayout().toolbar, point); got != control.Action || !w.mapModule.commands.Has(got) {
			t.Fatalf("control %s resolved to %q", control.ID, got)
		}
	}
	w.executeMap(mapui.Grid)
	if !w.room.hideGrid || w.room.dirty {
		t.Fatal("grid command changed artwork or failed")
	}
	w.room.searchField.Focus("")
	w.executeMap(mapui.Grid)
	w.room.searchField.Blur()
	if !w.room.hideGrid {
		t.Fatal("text field lost input")
	}
	w.selectTab(tilesTab)
	w.executeMap(mapui.Grid)
	w.executeMap("map.tool.environment")
	if !w.room.hideGrid || w.room.tool != paintTiles {
		t.Fatal("inactive map accepted commands")
	}
}

func TestMapPlacementCancellation(t *testing.T) {
	for _, reason := range []string{"tab", "modal", "tool", "focus"} {
		t.Run(reason, func(t *testing.T) {
			w := toolWorkspace(t)
			defer w.tiles.Dispose()
			r := &w.room
			r.priority = true
			at := r.contentOrigin().Add(image.Pt(2, 2))
			next := at.Add(image.Pt(r.cellSize(), 0))
			w.updateRoom(at, true, true)
			w.updateRoom(next, false, true)
			w.updateRoom(image.Pt(-1, -1), false, false)
			if !r.Visual[0][0].Priority || !r.Visual[0][1].Priority || r.history.Len(false) != 1 {
				t.Fatal("drag did not commit once on release outside")
			}
			w.executeMap(mapHistoryCommand(false))
			before := r.snapshot()
			r.tool = paintScenery
			w.updateRoom(at, true, true)
			w.updateRoom(next, false, true)
			if !r.placement.Active() || r.Scenery[0][1] == nil {
				t.Fatal("no live scenery stroke")
			}
			switch reason {
			case "tab":
				w.selectTab(tilesTab)
				w.updateRoom(next, true, true)
				w.selectTab(mapTab)
			case "modal":
				w.showDialog(folderDialog)
				w.updateRoom(next, true, true)
				w.executeMap(mapui.Grid)
				w.dialog = noDialog
			case "tool":
				w.executeMap("map.tool.environment")
				if r.tool != paintSolid {
					t.Fatal("tool switch failed")
				}
				w.executeMap("map.tool.visual")
			case "focus":
				r.searchField.Focus("")
				w.updateRoom(next, false, true)
				r.searchField.Blur()
			}
			w.updateRoom(next, false, true)
			if r.placement.Active() || r.dirty || r.hideGrid || !reflect.DeepEqual(before, r.snapshot()) || r.history.Len(false) != 0 || r.history.Len(true) != 1 {
				t.Fatal("cancel changed artwork, history or focus")
			}
			w.executeMap(mapHistoryCommand(true))
			if !r.Visual[0][1].Priority {
				t.Fatal("redo lost after cancellation")
			}
		})
	}
}
