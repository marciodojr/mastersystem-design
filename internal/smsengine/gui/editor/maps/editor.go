// Package maps implements the Map tab and keeps editing state for each room.
package maps

import (
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

type Editor struct {
	*shell.State
	BrushConfig  func(tile.Project) (project.Config, error)
	CommitBrush  func(tile.Project) error
	Actors       *actorview.State
	Palettes     *palettes.Editor
	Graphics     func() tile.Project
	ReadConfig   func() (project.Config, error)
	SaveMap      func(project.MapDraft, tile.Project, tile.PalettePair, actor.Library) error
	SaveProject  func()
	DismissClick func()
	Warn         func(error)
	OpenPalette  func(slot, ink int)
	AdoptArtwork func(tile.TileSet)
	KeepAdapted  func(tile.Project, tile.SetID) error
	comparison   *colorComparison

	Module                   Module
	Room                     Room
	Rooms                    RoomList
	panelStates              map[string]*ui.PanelState
	visibilityPreferencePath string
}

var theme = ui.DefaultTheme()

func (w *Editor) Activate() {
	w.Room.RevealPicker = true
}
func (w *Editor) Deactivate() {
	w.Room.Scroll = ui.CanvasScroll{}
	w.Room.Pan = ui.CanvasPan{}
	w.closeComparison()
	w.CancelMapTools()
}

func (w *Editor) Update(in view.Input) error {
	w.UpdateMap(in.Events.Cursor.Sub(in.Content.Min), in.Events.Left.Clicked, in.Events.Left.Down)
	return nil
}

func (w *Editor) Draw(f view.Frame) { f.Canvas(w.DrawRoom) }

func (w *Editor) HasTextFocus() bool {
	return w.MapDialogOpen() || w.Rooms.Browser.Field.Focused() || w.Room.SearchField.Focused() || w.Room.Entities.Field.Focused() || w.Room.Position.Focused()
}
