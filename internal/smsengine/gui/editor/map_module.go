package editor

import (
	"errors"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
)

type mapPanel = mapeditor.Panel[mapLayout]
type mapPanelFactory = edit.PanelFactory[string, *workspace, mapPanel]

// Bind to the host, so replacement projects always use the current room.
func newMapModule(w *workspace) (mapeditor.Module[mapLayout], error) {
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
	actions := mapeditor.Actions{
		Focused:    w.mapFocused,
		Placing:    func() bool { return w.room.placement.Active() },
		HasArtwork: func() bool { return w.room.Visual != nil },
		CanRestore: func(redo bool) bool { return w.room.history.Len(redo) > 0 },
		Restore:    w.restoreMapHistory,
		ToggleGrid: func() { w.room.hideGrid = !w.room.hideGrid },
	}
	for _, control := range generatedMapWorkspace.ToolRail {
		actions.Tools = append(actions.Tools, mapeditor.Tool{Action: control.Action, Select: func() { w.selectMapTool(control.Tool) }})
	}
	for _, control := range generatedMapToolbar.Controls {
		actions.Toolbar = append(actions.Toolbar, control.Action)
	}
	return mapeditor.NewModule(w, factories, required, actions)
}

func (w *workspace) mapFocused() bool {
	return w.tab == mapTab && w.dialog == noDialog && !w.hasTextFocus() && !w.room.pickerFilter.Open
}

func (w *workspace) executeMap(id string) {
	if err := w.mapModule.Commands.Execute(id, struct{}{}); err != nil && !errors.Is(err, command.ErrDisabled) {
		w.warn(err)
	}
}
