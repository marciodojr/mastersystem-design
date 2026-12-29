package maps

import (
	"errors"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type mapPanelFactory = edit.PanelFactory[string, *Editor, Panel]

// Bind to the host, so replacement projects always use the current room.
func BindModule(w *Editor) (Module, error) {
	factories := []mapPanelFactory{
		{ID: mapui.Browser, Create: func(w *Editor) Panel { return w.drawBrowser }},
		{ID: mapui.Toolbar, Create: func(w *Editor) Panel {
			return func(s *ebiten.Image, l Layout, _ tile.Project) { w.drawMapToolbar(s, l) }
		}},
		{ID: mapui.Canvas, Create: func(w *Editor) Panel {
			return func(s *ebiten.Image, l Layout, g tile.Project) { w.drawRoomViewport(s, l.Canvas, g) }
		}},
		{ID: mapui.Rail, Create: func(w *Editor) Panel {
			return func(s *ebiten.Image, l Layout, _ tile.Project) { w.drawRoomTools(s, l) }
		}},
		{ID: mapui.Inspector, Create: func(w *Editor) Panel { return w.drawMapInspector }},
	}
	var required []string
	for _, region := range Workspace.Regions {
		if region.Enabled && region.ID != "application_toolbar" && region.ID != "status_bar" {
			required = append(required, region.ID)
		}
	}
	actions := Actions{
		Focused:         w.mapFocused,
		Placing:         func() bool { return w.Room.Placement.Active() },
		HasArtwork:      func() bool { return w.Room.Visual != nil },
		CanRestore:      func(redo bool) bool { return w.Room.History.Len(redo) > 0 },
		Restore:         w.RestoreMapHistory,
		CanChange:       w.canChangeTool,
		CanSave:         func() bool { return w.canChangeTool() && w.RoomDirty(w.Rooms.Active) },
		ToggleSelection: func() { w.Room.toggleMode(SelectCells) },
		ToggleInspect:   func() { w.Room.toggleMode(InspectCells) },
		NameMap:         w.startName,
		SaveMap:         w.saveActive,
		ToggleGrid:      func() { w.Room.HideGrid = !w.Room.HideGrid },
	}
	for _, control := range Workspace.ToolRail {
		actions.Tools = append(actions.Tools, Tool{Action: control.Action, Select: func() { w.selectMapTool(control.Tool) }})
	}
	for _, control := range Toolbar.Controls {
		actions.Toolbar = append(actions.Toolbar, control.Action)
	}
	return newModule(w, factories, required, actions)
}

func (w *Editor) mapFocused() bool {
	return w.Tab == shell.MapTab && w.Dialog == shell.NoDialog && !w.HasTextFocus() && !w.Room.PickerFilter.Open && !w.Room.placementMenu && w.comparison == nil
}

func (w *Editor) ExecuteMap(id string) {
	if err := w.Module.Commands.Execute(id, struct{}{}); err != nil && !errors.Is(err, command.ErrDisabled) {
		w.Warn(err)
	}
}
