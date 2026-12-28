package editor

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestMapInspectAllLayers(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {848, 620}} {
		t.Run(size.String(), func(t *testing.T) {
			w := toolWorkspace(t)
			defer w.tiles.Dispose()
			w.Layout(size.X, size.Y)
			m := &w.Map
			r := &m.Room
			r.Scenery[5][6] = &tilemap.Cell{Priority: true}
			r.Environment[5][6].Properties = tilemap.Solid | tilemap.Hazard
			r.Placements = []tilemap.Placement{{ID: "pilot", Type: tilemap.Spawn, Column: 4, Row: 5}, {ID: "food", Type: tilemap.Pickup, Column: 4, Row: 5}}
			original := r.Snapshot()
			key := func(k string) { mapInput(t, w, interaction.Input{Keys: []string{k}}) }
			point := func(col int) image.Point {
				return w.ContentBounds().Min.Add(r.ContentOrigin()).Add(image.Pt(col, 5).Mul(r.CellSize())).Add(image.Pt(2, 2))
			}
			l := m.Layout()
			inspect := maps.Toolbar.ControlBounds(l.Toolbar, "inspect")
			if inspect.Size() != ui.IconOnly.Size() || !inspect.In(l.Toolbar.Bounds) || inspect.Overlaps(maps.Toolbar.ControlBounds(l.Toolbar, "selection")) || inspect.Overlaps(l.PaintTarget(0)) {
				t.Fatal("Inspect button does not fit")
			}
			mapClick(t, w, l.PaintTarget(1))
			mapClick(t, w, inspect)
			for layer, name := range []string{"Visual", "Environment", "Entities"} {
				if layer != 0 {
					mapClick(t, w, m.Layout().Tool(layer))
				}
				l = m.Layout()
				if r.Tool != maps.InspectCells || !strings.Contains(r.CanvasStatus(image.Point{}, false), name) || l.Section("inspection").Body.Empty() || !l.Section("inspection").Body.In(l.Clip) || !l.BrushSection.Empty() || !l.Section("definitions").Body.Empty() {
					t.Fatal("missing contextual inspector", name)
				}
				// Click, drag and right-click over both empty and occupied cells.
				for _, x := range []int{4, 6, 8} {
					mapInput(t, w, interaction.Input{Cursor: point(x)})
					mapInput(t, w, interaction.Input{Cursor: point(x), Left: interaction.Button{Clicked: true, Down: true}})
					mapInput(t, w, interaction.Input{Cursor: point(x + 1), Left: interaction.Button{Down: true}})
					mapInput(t, w, interaction.Input{Cursor: point(x + 1)})
					mapInput(t, w, interaction.Input{Cursor: point(x), Right: interaction.Button{Clicked: true, Down: true}})
				}
				for _, k := range []string{"M", "Delete", "Backspace", "Left"} {
					key(k)
				}
				if !reflect.DeepEqual(original, r.Snapshot()) || r.Dirty || r.History.Len(false) != 0 || r.SelectedEntity != "" || r.MoveEntity || r.Env.Dragging || r.Placement.Active() {
					t.Fatalf("Inspect edited %s or armed a gesture", name)
				}
			}
			key("Escape")
			if r.Tool != maps.PlaceSpawn {
				t.Fatal("Esc did not restore Entities")
			}
			r.SelectedEntity = "food"
			m.EntityAction("instance", "move")
			key("I")
			if r.Tool != maps.InspectCells || r.SelectedEntity != "" || r.MoveEntity {
				t.Fatal("Inspect retained entity selection or move")
			}
			mapInput(t, w, interaction.Input{Keys: []string{"M"}, Shift: true})
			if r.Tool != maps.SelectCells || !r.Region.Entities || !r.Region.NoVisual {
				t.Fatal("Inspect lost its layer on Select")
			}
			r.SelectionStart = image.Pt(4, 5)
			r.SelectRectangle(r.SelectionStart)
			m.RegionAction("clipboard", "duplicate")
			key("I")
			if r.Tool != maps.InspectCells || len(r.Selection) != 0 || r.Region.Pending {
				t.Fatal("Inspect retained a pending selection operation")
			}
			mapClick(t, w, m.Layout().Tool(0))
			mapClick(t, w, inspect)
			if r.Tool != maps.PaintScenery || r.Dirty {
				t.Fatal("Inspect did not restore the Scenery brush")
			}
		})
	}
}

func TestMapInspectFocusAndNavigation(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.selectTab(shell.MapTab)
	m := &w.Map
	mapClick(t, w, m.Layout().Browser.Search)
	mapInput(t, w, interaction.Input{Text: []rune("i"), Keys: []string{"I"}})
	if m.Room.Tool == maps.InspectCells || m.Rooms.Browser.Query != "i" {
		t.Fatal("Inspect intercepted typing")
	}
	mapInput(t, w, interaction.Input{Keys: []string{"Escape"}})
	m.Room.Env.Dragging = true
	m.ExecuteMap(mapui.Inspect)
	m.Room.Env.Dragging = false
	if m.Room.Tool == maps.InspectCells {
		t.Fatal("Inspect stole a drag")
	}
	m.ExecuteMap(mapui.Inspect)
	mapClick(t, w, m.Layout().Browser.Card(1))
	if m.Room.Tool != maps.InspectCells || m.Rooms.Active != 1 || m.RoomsDirty() {
		t.Fatal("switching maps left Inspect or changed data")
	}
}
