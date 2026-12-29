package editor

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func mapClick(t *testing.T, w *workspace, rect image.Rectangle) {
	t.Helper()
	if rect.Empty() {
		t.Fatal("missing map control")
	}
	p := rect.Min.Add(rect.Size().Div(2))
	importClick(t, w, p.Add(w.ContentBounds().Min))
}

func acceptMapName(t *testing.T, w *workspace) {
	t.Helper()
	if !w.Map.MapDialogOpen() {
		t.Fatal("expected a naming dialog")
	}
	mapClick(t, w, ui.LayoutDialog(w.ContentBounds().Size(), 490, 105).Confirm)
	if w.Map.MapDialogOpen() {
		t.Fatal("map name was rejected")
	}
}

func createPrimary(t *testing.T, w *workspace) {
	t.Helper()
	mapClick(t, w, w.Map.Layout().CreateButton())
	acceptMapName(t, w)
}

func chooseRoom(t *testing.T, w *workspace, row int) {
	t.Helper()
	b := w.Map.Layout().Browser
	if row == 0 {
		mapClick(t, w, b.Action(mapui.New))
		acceptMapName(t, w)
		return
	}
	mapClick(t, w, b.Card(row-1))
}

func TestMapRooms(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "grimoires")
			w.Layout(size.X, size.Y)
			w.selectTab(shell.MapTab)
			layout := w.Map.Layout()
			if layout.Browser.Bounds.Empty() || !layout.Tabs.Empty() || !layout.Browser.Action(mapui.Save).In(layout.Browser.Bounds) {
				t.Fatal("expected single map with project controls")
			}
			if w.Map.RoomCount() != 5 || w.Map.RoomID(0) != "village" || w.Map.RoomID(2) != "dungeon" || w.Map.RoomID(3) != "chamber" || w.Map.RoomID(4) != "city" {
				t.Fatal("missing Grimoires room")
			}
			w.Map.Room.RecordEdit()
			w.Map.Room.Visual[5][2].Tile = 1
			w.Map.Room.Tool = mapeditor.PaintSolid
			chooseRoom(t, w, 2)
			if w.Map.Rooms.Active != 1 || w.Map.RoomID(1) != "forest" || w.Map.Room.Tool != mapeditor.PaintSolid || !w.hasUnsavedChanges() || w.Map.RoomDirty(1) {
				t.Fatal("incorrect room state")
			}
			w.Map.Room.RecordEdit()
			w.Map.Room.Environment[0][0].Properties = 0
			w.Map.Room.Tool = mapeditor.PlaceSpawn
			w.Map.Room.RecordEdit()
			w.Map.Room.Placements[0].Column = 1
			chooseRoom(t, w, 1)
			w.Map.RestoreMapHistory(false)
			if w.Map.RoomDirty(0) || !w.Map.RoomDirty(1) || w.Map.Room.Visual[5][2].Tile != 0 {
				t.Fatal("undo crossed rooms")
			}
			w.Map.RestoreMapHistory(true)
			chooseRoom(t, w, 2)
			w.Map.RestoreMapHistory(false)
			if w.Map.Room.Placements[0].Column != 0 || w.Map.Room.Environment[0][0].Properties != 0 {
				t.Fatal("lost forest undo")
			}
			w.Map.RestoreMapHistory(true)
			chooseRoom(t, w, 3)
			if w.Map.Rooms.Active != 2 || w.Map.Room.Placements[0].Row != 16 || w.Map.Room.Placements[0].Column != 0 {
				t.Fatal("missing chamber landing")
			}
			w.Map.Room.RecordEdit()
			w.Map.Room.Environment[16][14].Properties = 0
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if w.Map.RoomsDirty() {
				t.Fatal("dirty after save")
			}
			want := w.History.Source.RoomSnapshots()
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			if !history.MatchesRooms(w.History.Source.RoomSnapshots(), want) {
				t.Fatal("reopened layers differ")
			}
			if err := w.build(false); err != nil {
				t.Fatal(err)
			}
			w.selectTab(shell.MapTab)
			chooseRoom(t, w, 2)
			if w.Map.Room.Placements[0].Column != 1 {
				t.Fatal("forest spawn lost")
			}
		})
	}
}

func TestNewMapRoom(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.MapTab)
	primary := w.Map.Room.Snapshot()
	chooseRoom(t, w, 0)
	if w.Map.Rooms.Active != 1 || !w.Map.RoomDirty(1) {
		t.Fatalf("room creation: %v", w.Logs.Latest)
	}
	w.Map.Room.RecordEdit()
	w.Map.Room.Environment[1][2].Properties = tilemap.Solid
	w.Map.RestoreMapHistory(false)
	if !w.Map.RoomsDirty() {
		t.Fatal("new room lost dirty flag")
	}
	w.Map.RestoreMapHistory(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if w.Map.RoomCount() != 2 || w.Map.RoomID(1) != "room2" || !reflect.DeepEqual(primary.Layers, w.Map.Room.Layers) || w.Map.RoomAt(1).Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("new room did not round trip")
	}
}

func TestSharedRoomTileRemoval(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	g := w.tiles.Snapshot()
	// Isolate the shared room references from the earlier sheet guard.
	g = g.Clone()
	g.Catalog.Sheets = nil
	removal, err := projectassets.PlanRemoval(g, []int{5})
	if err != nil {
		t.Fatal(err)
	}
	before := w.History.Source.RoomSnapshots()
	err = w.remapRemovedTiles(removal)
	if err == nil || !strings.Contains(err.Error(), "village") || !strings.Contains(err.Error(), "forest") || !history.MatchesRooms(w.History.Source.RoomSnapshots(), before) {
		t.Fatalf("shared tile error: %v", err)
	}
}

func TestCreateNamedRoomsFromEmptyProject(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Create(root); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err = w.open(root); err != nil {
		t.Fatal(err)
	}
	defer func() { w.tiles.Dispose() }()
	w.selectTab(shell.MapTab)
	createPrimary(t, w)
	chooseRoom(t, w, 0)
	if w.Map.RoomCount() != 2 {
		t.Fatalf("new room: %v", w.Logs.Latest)
	}
	w.Map.SelectRoom(0)
	w.Map.RestoreMapHistory(false)
	if w.Map.Room.Visual == nil {
		t.Fatal("undo removed primary map")
	}
	if err = w.save(); err != nil {
		t.Fatal(err)
	}
	if err = w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.Map.RoomCount() != 2 || w.Map.RoomID(0) != "main" {
		t.Fatal("missing named rooms")
	}
}

func TestRoomCapacityFailureKeepsEdits(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Map.Room.RecordEdit()
	w.Map.Room.Visual[5][2].Tile = 1
	for range 32 { // Enough empty maps to exceed the 64 KiB asset budget.
		n := w.Map.RoomCount()
		if err := w.Map.CreateRoom(); err != nil {
			if !strings.Contains(err.Error(), "capacity") || w.Map.RoomCount() != n || w.Map.Rooms.Active != n-1 {
				t.Fatalf("unexpected room rejection: %v", err)
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			if w.Map.Room.Visual[5][2].Tile != 1 || w.Map.RoomCount() != n {
				t.Fatal("lost prior edits")
			}
			return
		}
	}
	t.Fatal("accepted too many rooms")
}

func TestChamberObstacleBuildAndPlay(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	t.Cleanup(func() {
		if err := w.closePlayback(); err != nil {
			t.Error(err)
		}
	})
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 4)
	r := &w.Map.Room
	if w.Map.Rooms.Active != 3 || r.Environment[18][15].Properties&tilemap.Solid != 0 {
		t.Fatal("expected an open aisle in the chamber")
	}
	r.RecordEdit()
	r.Visual[18][15] = r.Visual[14][8]
	r.Environment[18][15].Properties |= tilemap.Solid
	want := r.Visual[18][15]
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.MapTab)
	chooseRoom(t, w, 4)
	if w.Map.Room.Visual[18][15] != want || w.Map.Room.Environment[18][15].Properties&tilemap.Solid == 0 {
		t.Fatal("chamber obstacle lost on reopen")
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if w.play == nil || w.Tab != shell.PlayTab || len(w.playingROM) != 65536 {
		t.Fatal("edited chamber did not launch")
	}
}
