package smsengine

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"image"
	"reflect"
	"strings"
	"testing"
)

func chooseRoom(t *testing.T, w *workspace, row int) {
	t.Helper()
	menu := w.roomDropdown()
	for _, rect := range []image.Rectangle{menu.Trigger(), menu.Row(row)} {
		w.updateMap(rect.Min.Add(image.Pt(3, 3)), true, true)
		w.updateMap(rect.Min, false, false)
	}
	if w.rooms.open {
		t.Fatal("menu did not close")
	}
}

func TestMapRooms(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "grimoires")
			w.Layout(size.X, size.Y)
			w.selectTab(mapTab)
			trigger := w.roomDropdown().Trigger()
			grid := generatedMapToolbar.controlBounds(w.mapLayout().toolbar, "grid")
			if trigger.Min.Y != grid.Min.Y || trigger.Max.Y != grid.Max.Y {
				t.Fatalf("room selector %v is misaligned with grid button %v", trigger, grid)
			}
			if w.roomCount() != 3 || w.roomID(0) != "village" || w.roomID(2) != "dungeon" {
				t.Fatal("missing village or dungeon")
			}
			w.room.recordEdit()
			w.room.Visual[5][2].Tile = 1
			w.room.tool = paintSolid
			chooseRoom(t, w, 2)
			if w.rooms.active != 1 || w.roomID(1) != "forest" || w.room.tool != paintSolid || !w.hasUnsavedChanges() || w.roomDirty(1) {
				t.Fatal("incorrect room state")
			}
			w.room.recordEdit()
			w.room.Environment[0][0].Properties = 0
			w.room.tool = placeSpawn
			w.room.recordEdit()
			w.room.Placements[0].Column = 1
			chooseRoom(t, w, 1)
			w.restoreMapHistory(false)
			if w.roomDirty(0) || !w.roomDirty(1) || w.room.Visual[5][2].Tile != 0 {
				t.Fatal("undo crossed rooms")
			}
			w.restoreMapHistory(true)
			chooseRoom(t, w, 2)
			w.restoreMapHistory(false)
			if w.room.Placements[0].Column != 0 || w.room.Environment[0][0].Properties != 0 {
				t.Fatal("lost forest undo")
			}
			w.restoreMapHistory(true)
			chooseRoom(t, w, 3)
			if w.rooms.active != 2 || w.room.Placements[0].Row != 16 || w.room.Placements[0].Column != 0 {
				t.Fatal("missing chamber landing")
			}
			w.room.recordEdit()
			w.room.Environment[16][14].Properties = 0
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if w.roomsDirty() {
				t.Fatal("dirty after save")
			}
			want := w.roomSnapshots()
			if err := w.open(w.project.root); err != nil {
				t.Fatal(err)
			}
			if !w.matchesRooms(want) {
				t.Fatal("reopened layers differ")
			}
			if err := w.build(false); err != nil {
				t.Fatal(err)
			}
			w.selectTab(mapTab)
			chooseRoom(t, w, 2)
			if w.room.Placements[0].Column != 1 {
				t.Fatal("forest spawn lost")
			}
		})
	}
}
func TestNewMapRoom(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(mapTab)
	primary := w.room.snapshot()
	chooseRoom(t, w, 0)
	if w.rooms.active != 1 || !w.roomDirty(1) {
		t.Fatalf("room creation: %v", w.latest)
	}
	w.room.recordEdit()
	w.room.Environment[1][2].Properties = tilemap.Solid
	w.restoreMapHistory(false)
	if !w.roomsDirty() {
		t.Fatal("new room lost dirty flag")
	}
	w.restoreMapHistory(true)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.root); err != nil {
		t.Fatal(err)
	}
	if w.roomCount() != 2 || w.roomID(1) != "room2" || !reflect.DeepEqual(primary.layers, w.room.Layers) || w.roomAt(1).Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("new room did not round trip")
	}
}
func TestSharedRoomTileRemoval(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	g, _ := w.tiles.Snapshot()
	removal, err := projectassets.PlanRemoval(g, []int{5}, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := w.roomSnapshots()
	err = w.remapRemovedTiles(removal)
	if err == nil || !strings.Contains(err.Error(), "village") || !strings.Contains(err.Error(), "forest") || !w.matchesRooms(before) {
		t.Fatalf("shared tile error: %v", err)
	}
}

func TestCreateNamedRoomsFromEmptyProject(t *testing.T) {
	root := t.TempDir()
	if _, err := createProject(root); err != nil {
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
	w.selectTab(mapTab)
	w.updateMap(w.mapLayout().createButton().Min, true, true)
	chooseRoom(t, w, 0)
	if w.roomCount() != 2 {
		t.Fatalf("new room: %v", w.latest)
	}
	w.selectRoom(0)
	w.restoreMapHistory(false)
	if w.room.Visual == nil {
		t.Fatal("undo removed primary map")
	}
	if err = w.save(); err != nil {
		t.Fatal(err)
	}
	if err = w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.roomCount() != 2 || w.roomID(0) != "main" {
		t.Fatal("missing named rooms")
	}
}

func TestRoomCapacityFailureKeepsEdits(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.room.recordEdit()
	w.room.Visual[5][2].Tile = 1
	for range 12 {
		n := w.roomCount()
		if err := w.createRoom(); err != nil {
			if !strings.Contains(err.Error(), "capacity") || w.roomCount() != n || w.rooms.active != n-1 {
				t.Fatalf("unexpected room rejection: %v", err)
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if err := w.open(w.project.root); err != nil {
				t.Fatal(err)
			}
			if w.room.Visual[5][2].Tile != 1 || w.roomCount() != n {
				t.Fatal("lost prior edits")
			}
			return
		}
	}
	t.Fatal("accepted too many rooms")
}
