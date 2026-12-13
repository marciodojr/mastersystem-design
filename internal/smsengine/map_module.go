package smsengine

import (
	"errors"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type mapPanel func(*ebiten.Image, mapLayout, tile.Project)
type mapPanelFactory = edit.PanelFactory[string, *workspace, mapPanel]
type mapModule struct {
	panels   map[string]mapPanel
	commands command.Registry[struct{}]
}

// Bind to the host, so replacement projects always use the current room.
func newMapModule(w *workspace) (mapModule, error) {
	factories := []mapPanelFactory{
		{ID: mapui.Toolbar, Create: func(w *workspace) mapPanel {
			return func(s *ebiten.Image, l mapLayout, _ tile.Project) { w.drawMapToolbar(s, l.toolbar) }
		}},
		{ID: mapui.Canvas, Create: func(w *workspace) mapPanel {
			return func(s *ebiten.Image, l mapLayout, g tile.Project) { w.drawRoomViewport(s, l.canvas, g) }
		}},
		{ID: mapui.Rail, Create: func(w *workspace) mapPanel {
			return func(s *ebiten.Image, l mapLayout, _ tile.Project) { w.drawRoomTools(s, l) }
		}},
		{ID: mapui.Inspector, Create: func(w *workspace) mapPanel { return w.drawMapInspector }},
	}
	var required []string
	for _, region := range generatedMapWorkspace.Regions {
		if region.Enabled && region.ID != "application_toolbar" && region.ID != "status_bar" {
			required = append(required, region.ID)
		}
	}
	if err := edit.ValidatePanels(factories, required); err != nil {
		return mapModule{}, fmt.Errorf("Map: %w", err)
	}
	m := mapModule{panels: make(map[string]mapPanel)}
	for _, f := range factories {
		panel := f.Create(w)
		if panel == nil {
			return mapModule{}, fmt.Errorf("missing Map renderer %q", f.ID)
		}
		m.panels[f.ID] = panel
	}
	ready := func() bool { return w.mapFocused() && !w.room.placement.Active() }
	definition := func(id string, available func() bool, run func()) command.Definition[struct{}] {
		return command.Definition[struct{}]{ID: id, Enabled: func() bool { return ready() && available() }, Run: func(struct{}) error { run(); return nil }}
	}
	definitions := []command.Definition[struct{}]{
		definition(mapui.Undo, func() bool { return w.room.history.Len(false) > 0 }, func() { w.room.restoreHistory(false) }),
		definition(mapui.Redo, func() bool { return w.room.history.Len(true) > 0 }, func() { w.room.restoreHistory(true) }),
		definition(mapui.Grid, func() bool { return w.room.Visual != nil }, func() { w.room.hideGrid = !w.room.hideGrid }),
	}
	for _, control := range generatedMapWorkspace.ToolRail {
		definitions = append(definitions, command.Definition[struct{}]{
			ID:      control.Action,
			Enabled: func() bool { return w.mapFocused() && w.room.Visual != nil },
			Run:     func(struct{}) error { w.selectMapTool(control.Tool); return nil },
		})
	}
	commands, err := command.New(definitions...)
	if err != nil {
		return mapModule{}, err
	}
	for _, control := range generatedMapToolbar.Controls {
		if !commands.Has(control.Action) {
			return mapModule{}, fmt.Errorf("missing Map command %q", control.Action)
		}
	}
	m.commands = commands
	return m, nil
}

func (w *workspace) mapFocused() bool {
	return w.tab == mapTab && w.dialog == noDialog && !w.hasTextFocus() && !w.room.pickerFilter.Open
}

func (w *workspace) executeMap(id string) {
	if err := w.mapModule.commands.Execute(id, struct{}{}); err != nil && !errors.Is(err, command.ErrDisabled) {
		w.warn(err)
	}
}
