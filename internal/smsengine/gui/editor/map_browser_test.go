package editor

import (
	"bytes"
	"errors"
	"image"
	"os"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func mapInput(t *testing.T, w *workspace, in interaction.Input) {
	t.Helper()
	if err := w.dispatch(in); err != nil {
		t.Fatal(err)
	}
}

func nameMap(t *testing.T, w *workspace, command, name string) {
	t.Helper()
	mapClick(t, w, w.Map.Layout().Browser.Action(command))
	if !w.Map.MapDialogOpen() {
		t.Fatal("missing prompt for", command)
	}
	mapInput(t, w, interaction.Input{Text: []rune(name)})
	mapInput(t, w, interaction.Input{Keys: []string{"Enter"}})
	if w.Map.MapDialogOpen() || w.Map.RoomName(w.Map.Rooms.Active) != name {
		t.Fatalf("name not applied: %s, %s", command, w.Map.RoomName(w.Map.Rooms.Active))
	}
}

func TestMapCardsAndTabs(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "grimoires")
			w.Layout(size.X, size.Y)
			w.selectTab(shell.MapTab)
			m := &w.Map
			l := m.Layout()
			if !m.Room.Fit || !m.Room.Content().Bounds.In(l.Canvas.Viewport) || l.Browser.Card(0).Empty() || !l.Tabs.Empty() {
				t.Fatal("initial map did not fit")
			}
			if size.X == 848 {
				if !l.Browser.Card(4).Empty() {
					t.Fatal("expected overflow")
				}
				m.Events.WheelY = -1
				m.UpdateMap(l.Browser.Bounds.Min, false, false)
				m.Events.WheelY = 0
				if m.Layout().Browser.Card(4).Empty() {
					t.Fatal("wheel failed to reveal city")
				}
				m.SelectRoom(0)
			}
			mapClick(t, w, m.Layout().CameraButton(false))
			m.Room.SetOffset(image.Pt(45, 20))
			pan := m.Room.Offset
			mapClick(t, w, m.Layout().Browser.Card(1))
			m.Room.RecordEdit()
			m.Room.Visual[0][0].Priority = true
			mapClick(t, w, m.Layout().Browser.Card(1))
			l = m.Layout()
			if l.Tabs.Empty() || !m.Room.Fit || !m.Room.Content().Bounds.In(l.Canvas.Viewport) {
				t.Fatal("new view cropped")
			}
			if size.X == 848 && m.Room.Zoom != 1 || size.X == 1160 && m.Room.Zoom != 2 {
				t.Fatal("fit zoom", m.Room.Zoom)
			}
			mapClick(t, w, image.Rect(0, 0, 15, 20).Add(l.Tabs.Min))
			if m.Rooms.Active != 0 || m.Room.Fit || m.Room.Offset != pan {
				t.Fatal("did not restore Edit camera", m.Room.Offset)
			}
			m.ExecuteMap(mapui.Selection)
			m.Room.SelectionStart = image.Pt(2, 2)
			m.Room.SelectRectangle(image.Pt(2, 2))
			mapClick(t, w, image.Rect(276, 6, 284, 16).Add(l.Tabs.Min))
			if len(m.Room.Selection) != 1 || !m.Layout().Tabs.Empty() || !m.RoomDirty(1) {
				t.Fatal("inactive close changed selection, duplicated tab or lost edits")
			}
			mapClick(t, w, m.Layout().Browser.Card(1))
			if !m.Room.Fit || m.Room.History.Len(false) != 1 || !m.RoomDirty(1) || m.Room.Tool != maps.SelectCells || len(m.Room.Selection) != 0 {
				t.Fatal("reopened view lost its draft")
			}
			mapClick(t, w, image.Rect(276, 6, 284, 16).Add(m.Layout().Tabs.Min))
			if m.Rooms.Active != 0 || !m.Layout().Tabs.Empty() {
				t.Fatal("active close failed")
			}
			mapClick(t, w, m.Layout().Browser.Search)
			mapInput(t, w, interaction.Input{Text: []rune("FOREST")})
			if !m.Layout().Browser.Card(0).Empty() || m.Layout().Browser.Card(1).Empty() || m.Rooms.Active != 0 {
				t.Fatal("search changed active room or missed case-insensitive ID")
			}
			mapInput(t, w, interaction.Input{Shift: true, Keys: []string{"M"}, Text: []rune("M")})
			if m.Room.Tool != maps.SelectCells || !m.Layout().Browser.Card(1).Empty() {
				t.Fatal("search leaked keyboard input")
			}
			mapInput(t, w, interaction.Input{Keys: []string{"Escape"}})
			if m.Layout().Browser.Card(0).Empty() || m.HasTextFocus() {
				t.Fatal("search did not reset")
			}
		})
	}
}

func TestMapIndependentSave(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.selectTab(shell.MapTab)
	m := &w.Map
	read := func() project.Config {
		c, err := w.project.ReadConfig()
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	original := read()
	nameMap(t, w, mapui.Rename, "Cinder")
	mapClick(t, w, m.Layout().Browser.Card(1))
	nameMap(t, w, mapui.Rename, "Shoal")
	m.Room.RecordEdit()
	m.Room.Environment[2][7].Properties ^= tilemap.Hazard
	m.Room.Visual[4][3].Priority = !m.Room.Visual[4][3].Priority
	m.Room.Scenery[5][5] = nil
	m.Room.Placements[0].ID = "new-id"
	before := m.Room.Snapshot()
	save := m.SaveMap
	m.SaveMap = func(project.MapDraft, tile.Project, tile.PalettePair, actor.Library) error {
		return errors.New("failed write")
	}
	mapClick(t, w, m.Layout().Browser.Action(mapui.Save))
	if !m.RoomDirty(1) || !reflect.DeepEqual(read(), original) || !reflect.DeepEqual(before, m.Room.Snapshot()) {
		t.Fatal("failed write affected state")
	}
	m.SaveMap = save
	mapClick(t, w, m.Layout().Browser.Action(mapui.Save))
	disk := read()
	if !m.RoomDirty(0) || m.RoomDirty(1) || disk.Rooms[0].Name != "Shoal" || disk.Rooms[0].ID != "forest" {
		t.Fatal("wrong save point or name", w.Logs.Latest.Text)
	}
	g, _, err := disk.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	layers, err := disk.Rooms[0].Layers(g)
	if err != nil || !reflect.DeepEqual(layers, before.Layers) {
		t.Fatal("saved map layers differ", err)
	}
	original.Rooms[0] = disk.Rooms[0]
	if !reflect.DeepEqual(original, disk) {
		t.Fatal("another asset was saved")
	}
	m.RestoreMapHistory(false)
	if !m.RoomDirty(1) {
		t.Fatal("undo across save was clean")
	}
	m.RestoreMapHistory(true)
	if m.RoomDirty(1) {
		t.Fatal("redo to save was dirty")
	}
	mapClick(t, w, m.Layout().Browser.Card(0))
	mapClick(t, w, m.Layout().Browser.Action(mapui.Save))
	if m.RoomsDirty() || read().RoomName != "Cinder" {
		t.Fatal("primary save failed", w.Logs.Latest.Text)
	}
	nameMap(t, w, mapui.Duplicate, "Shard")
	if m.RoomID(m.Rooms.Active) == "village" || !m.RoomsDirty() || m.Room.History.Len(false) != 0 || !reflect.DeepEqual(m.Room.Layers, m.RoomAt(0).Layers) {
		t.Fatal("invalid duplicate")
	}
	m.Room.Visual[0][0].Priority = !m.Room.Visual[0][0].Priority
	if m.Room.Visual[0][0] == m.RoomAt(0).Visual[0][0] {
		t.Fatal("aliased duplicate")
	}
	prior, _ := os.ReadFile(w.project.Manifest)
	mapClick(t, w, m.Layout().Browser.Action(mapui.Save))
	after, _ := os.ReadFile(w.project.Manifest)
	if !bytes.Equal(prior, after) || !m.RoomDirty(m.Rooms.Active) {
		t.Fatal("single save created bindings")
	}
	if !m.MapDialogOpen() {
		t.Fatal("missing offer to save project")
	}
	mapInput(t, w, interaction.Input{Keys: []string{"Escape"}})
	if !m.RoomsDirty() || m.MapDialogOpen() {
		t.Fatal("cancelling project save changed the draft")
	}
	mapClick(t, w, m.Layout().Browser.Action(mapui.Save))
	mapInput(t, w, interaction.Input{Keys: []string{"Enter"}})
	if m.RoomsDirty() {
		t.Fatal("confirmed project save did not save all rooms")
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if m.RoomName(0) != "Cinder" || m.RoomName(1) != "Shoal" || m.RoomName(5) != "Shard" || m.RoomCount() != 6 || !m.Layout().Tabs.Empty() {
		t.Fatal("map names or session did not round trip")
	}
}

func TestMapContextualSelection(t *testing.T) {
	w := toolWorkspace(t)
	m := &w.Map
	r := &m.Room
	key := func(name string, shift bool) { mapInput(t, w, interaction.Input{Keys: []string{name}, Shift: shift}) }
	selectCells := func() { mapClick(t, w, maps.Toolbar.ControlBounds(m.Layout().Toolbar, "selection")) }
	r.Visual[4][4] = tilemap.Cell{Tile: 7}
	r.Environment[4][4].Properties = tilemap.Solid
	r.Placements = []tilemap.Placement{{ID: "ration", Type: tilemap.Pickup, Column: 5, Row: 4}}
	r.SelectedEntity = "ration"
	for layer := range 3 {
		// Clicking the label below the icon must switch the active layer too.
		button := ui.ToolButtonBounds(m.Layout().Rail, layer)
		mapClick(t, w, image.Rect(button.Min.X, button.Max.Y-14, button.Max.X, button.Max.Y))
		if layer == 0 {
			key("M", true)
		}
		if r.Tool != maps.SelectCells || r.Region.NoVisual != (layer != 0) || r.Region.Environment != (layer == 1) || r.Region.Entities != (layer == 2) || len(r.Selection) != 0 {
			t.Fatalf("wrong targets in layer %d", layer)
		}
		if layer == 2 {
			key("M", false)
			key("Backspace", false)
			key("Delete", false)
			if r.MoveEntity || len(r.Placements) != 1 || r.Dirty {
				t.Fatal("instance action leaked into selection")
			}
			r.SelectionStart = image.Pt(0, 0)
			r.SelectRectangle(image.Pt(0, 0))
			key("Delete", false)
			if r.Dirty {
				t.Fatal("empty entity selection created a history entry")
			}
		}
		r.SelectionStart = image.Pt(4, 4)
		r.SelectRectangle(image.Pt(5, 4))
		if layer == 0 {
			m.RegionAction("clipboard", "copy")
		} else {
			if err := r.PasteRegion(image.Pt(10, 10)); err == nil {
				t.Fatal("mismatched clipboard allowed artwork")
			}
		}
		old := r.Snapshot()
		if err := r.MoveSelectedTiles(image.Pt(0, 1)); err != nil {
			t.Fatal(err)
		}
		if (r.Visual[5][4].Tile == 7) != (layer == 0) || (r.Environment[5][4].Properties != 0) != (layer == 1) || (r.Placements[0].Row == 5) != (layer == 2) || r.Placements[0].ID != "ration" {
			t.Fatal("selection changed another layer", layer)
		}
		m.RestoreMapHistory(false)
		if !reflect.DeepEqual(old.Layers, r.Layers) || r.Dirty {
			t.Fatal("undo failed")
		}
	}
	mapClick(t, w, m.Layout().ToolButton("layers", "environment"))
	if !r.Region.Environment || !r.Region.Entities || !r.Region.NoVisual {
		t.Fatal("multi-layer opt-in")
	}
	key("Escape", false)
	if len(r.Selection) > 0 || r.Tool != maps.SelectCells {
		t.Fatal("Escape did not clear")
	}
	key("Escape", false)
	if r.Tool != maps.PlaceSpawn {
		t.Fatal("Escape did not restore tool", r.Tool)
	}
	selectCells()
	selectCells()
	if r.Tool != maps.PlaceSpawn || r.Dirty {
		t.Fatal("toolbar toggle changed data")
	}
}

func TestMapBoxAndBrowserCapture(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(848, 620)
	w.selectTab(shell.MapTab)
	m := &w.Map
	mapClick(t, w, m.Layout().Browser.Card(1))
	mapClick(t, w, m.Layout().Tool(1))
	mapInput(t, w, interaction.Input{Keys: []string{"M"}, Shift: true, Cursor: m.Layout().Browser.Card(0).Min.Add(w.ContentBounds().Min)})
	if m.Room.Tool != maps.SelectCells {
		t.Fatal("hovering a card consumed the shortcut")
	}
	drag := func(p image.Point, start, held bool) {
		mapInput(t, w, interaction.Input{Cursor: p.Add(w.ContentBounds().Min), Left: interaction.Button{Clicked: start, Down: held}})
	}
	cell := func(x, y int) image.Point {
		return m.Room.ContentOrigin().Add(image.Pt(x, y).Mul(m.Room.CellSize())).Add(image.Pt(3, 3))
	}
	drag(cell(1, 1), true, true)
	drag(cell(2, 2), false, false)
	if len(m.Room.Selection) != 4 {
		t.Fatal("quick drag dropped release cell")
	}
	drag(cell(3, 5), true, true)
	drag(cell(6, 9), false, true)
	if len(m.Room.Selection) != 20 {
		t.Fatal("drag did not select a box", len(m.Room.Selection))
	}
	drag(m.Layout().Browser.Card(0).Min, false, false)
	if m.Rooms.Active != 1 || len(m.Room.Selection) != 20 {
		t.Fatal("release on another map changed selection")
	}
	drag(cell(9, 4), true, true)
	drag(cell(13, 7), false, true)
	mapInput(t, w, interaction.Input{Keys: []string{"Escape"}, Cursor: cell(13, 7).Add(w.ContentBounds().Min), Left: interaction.Button{Down: true}})
	drag(cell(13, 7), false, false)
	if !m.Room.Selection[image.Pt(3, 5)] || len(m.Room.Selection) != 20 {
		t.Fatal("Escape did not restore original selection")
	}
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		w.Layout(size.X, size.Y)
		b := m.Layout().Browser.Bounds
		start := image.Pt(b.Min.X+b.Dx()/2, b.Min.Y+2)
		drag(start, true, true)
		drag(start.Sub(image.Pt(0, 390)), false, true)
		drag(start.Sub(image.Pt(0, 390)), false, false)
		if !m.Room.Content().Bounds.In(m.Layout().Canvas.Viewport) || len(m.Room.Selection) != 20 {
			t.Fatal("resizing clipped Fit or lost selection", size)
		}
		if size.X == 1160 && m.Layout().Browser.Bounds.Dy() < 200 {
			t.Fatal("grip did not resize browser")
		}
	}
	mapClick(t, w, m.Layout().Browser.Action(mapui.New))
	mapInput(t, w, interaction.Input{Text: []rune("   ")})
	mapInput(t, w, interaction.Input{Keys: []string{"Enter"}})
	if !m.MapDialogOpen() || m.RoomCount() != 5 {
		t.Fatal("blank map name accepted")
	}
	mapInput(t, w, interaction.Input{Keys: []string{"Escape"}})
	if m.MapDialogOpen() || m.RoomsDirty() {
		t.Fatal("cancelling new map changed project")
	}
}

func TestMapTabOverflowAndClose(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(848, 620)
	w.selectTab(shell.MapTab)
	m := &w.Map
	for i := 1; i <= 2; i++ {
		mapClick(t, w, m.Layout().Browser.Card(i))
	}
	strip := m.Layout().Tabs
	click := func(x int) { mapClick(t, w, image.Rect(x, 8, x+3, 14).Add(strip.Min)) }
	// Initialize the strip's visible range at the active document.
	click(strip.Dx() - 2)
	click(strip.Dx() - 48)
	if m.Rooms.Active != 2 {
		t.Fatal("scrolling tabs changed the active map")
	}
	click(12)
	if m.Rooms.Active != 0 {
		t.Fatal("left arrow did not reveal primary tab")
	}
	click(strip.Dx() - 2) // Settle the newly focused tab before manual scrolling.
	mapInput(t, w, interaction.Input{Cursor: strip.Min.Add(w.ContentBounds().Min), WheelY: -1})
	if m.Rooms.Active != 0 {
		t.Fatal("tab wheel changed map")
	}
	click(12)
	if m.Rooms.Active != 1 {
		t.Fatal("tab wheel did not reveal second map")
	}
	m.ExecuteMap(mapui.Selection)
	m.Room.SelectionStart = image.Pt(1, 1)
	m.Room.SelectRectangle(image.Pt(3, 3))
	m.RegionAction("clipboard", "duplicate")
	if !m.Room.Region.Pending {
		t.Fatal("expected a pending duplicate")
	}
	// Closing the middle view picks the map to its right. A double click
	// must not close the next map or drop the pending duplicate.
	click(119)
	click(119)
	if m.Rooms.Active != 2 || m.Layout().Tabs.Empty() || m.Room.Region.Pending || len(m.Room.Selection) != 0 || !m.Room.Region.Clipboard.Bounds.Empty() || m.RoomsDirty() {
		t.Fatal("close did not isolate the next view", m.Rooms.Active)
	}
}
