package tileeditor

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

func TestModuleRegistrationAndRollback(t *testing.T) {
	m, err := NewModule()
	if err != nil {
		t.Fatal(err)
	}
	pencil := m.tools["pencil"]
	if _, err := registerModule([]tileui.Tool{pencil, pencil}, m.factories); err == nil {
		t.Fatal("accepted duplicate tool")
	}
	if _, err := registerModule([]tileui.Tool{pencil}, append(slices.Clone(m.factories), m.factories[0])); err == nil {
		t.Fatal("accepted duplicate panel")
	}
	if _, err := registerModule([]tileui.Tool{pencil}, m.factories[1:]); err == nil {
		t.Fatal("accepted missing canvas")
	}

	var released []tileComponent
	for i, f := range m.factories {
		m.factories[i].Create = func(e *editor) tilePanel {
			p := f.Create(e)
			if f.ID == tileui.RoomPreview {
				p.draw = nil
			}
			p.dispose = func() { released = append(released, f.ID) }
			return p
		}
	}
	if v, err := m.PrepareEmbedded(tile.NewProject(), nil, "", nil); err == nil || v != nil {
		t.Fatal("incomplete panel factory exposed a view")
	}
	if !slices.Equal(released, []tileComponent{tileui.RoomPreview, tileui.TileBrowser, tileui.TilePalette, tileui.TileCanvas}) {
		t.Fatalf("rollback order: %v", released)
	}
	m, err = NewModule()
	if err != nil {
		t.Fatal(err)
	}
	delete(m.tools, "erase")
	if v, err := m.PrepareEmbedded(tile.NewProject(), nil, "", nil); err == nil || !strings.Contains(err.Error(), "tile.editor.erase") || v != nil {
		t.Fatalf("missing tool handler: view %v, error %v", v, err)
	}
	// A tool also registers a selection command. It may not shadow Fit.
	m, err = NewModule()
	if err != nil {
		t.Fatal(err)
	}
	m.tools["fit"] = tileui.Tool{ID: "fit"}
	if v, err := m.PrepareEmbedded(tile.NewProject(), nil, "", nil); err == nil || !strings.Contains(err.Error(), "duplicate command") || v != nil {
		t.Fatalf("command collision: view %v, error %v", v, err)
	}
}

func TestTilePanelLifetime(t *testing.T) {
	m, err := NewModule()
	if err != nil {
		t.Fatal(err)
	}
	updates, releases := 0, 0
	for i, f := range m.factories {
		if f.ID != tileui.TilePalette {
			continue
		}
		m.factories[i].Create = func(e *editor) tilePanel {
			p := f.Create(e)
			p.update = func(editorLayout, bool) { updates++ }
			p.dispose = func() { releases++ }
			return p
		}
	}
	v, err := m.PrepareEmbedded(tile.NewProject(), nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	send := func(want int) {
		t.Helper()
		if err := v.UpdateAt(123, 222); err != nil || updates != want {
			t.Fatalf("updates %d, want %d, error %v", updates, want, err)
		}
		if v.commands.Enabled("tile.editor.fit") != v.Active() {
			t.Fatal("command availability does not follow activation")
		}
	}
	send(0)
	v.Activate()
	send(1)
	v.zoomStep = 25
	v.project.Tiles[0][1] = 2
	v.markDirty()
	revision := v.EditRevision()
	v.startStroke(image.Point{}, false)
	if !v.gesture.Active() || v.project.Tiles[0][0] == 0 {
		t.Fatal("stroke did not begin")
	}
	v.Deactivate()
	send(1)
	if v.gesture.Active() || v.project.Tiles[0][0] != 0 || v.project.Tiles[0][1] != 2 || !v.dirty || v.EditRevision() != revision {
		t.Fatal("deactivation should revert only the pending stroke")
	}
	v.Activate()
	send(2)
	if v.zoomStep != 25 || releases != 0 {
		t.Fatal("return lost the session")
	}
	v.confirmRemoval(false)
	v.Deactivate()
	if v.removal != nil || v.confirmDialog.Open {
		t.Fatal("pending deletion survived navigation")
	}
	v.Activate()
	v.Dispose()
	v.Dispose()
	v.Activate()
	send(2)
	if v.Active() || releases != 1 || v.panels != nil {
		t.Fatalf("disposed view reactivated or released %d times", releases)
	}
}

func TestTileSessionRetainsDraftAndMode(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	v.setName = &setNameEdit{name: "Draft"}
	v.setName.field.Focus("Draft")
	v.Deactivate()
	if v.setName.field.Focused() {
		t.Fatal("inactive draft holds focus")
	}
	v.Activate()
	if v.setName.name != "Draft" || !v.setName.field.Focused() {
		t.Fatal("lost pending name edit")
	}
	v.setName = nil
	v.selectMode(tileModeGenerator)
	v.generation.selected = 2
	v.generation.typing = true
	v.generation.field.Focus("42")
	v.overflow = true
	v.docks[tileModeGenerator].resizing = true
	v.Deactivate()
	v.Activate()
	if v.mode() != tileModeGenerator || v.generation.selected != 2 || v.generation.field.Focused() || v.HasTextFocus() || v.overflow || v.docks[tileModeGenerator].resizing {
		t.Fatal("Generator did not retain selection or release capture")
	}
}
