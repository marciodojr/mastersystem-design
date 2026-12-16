package editor

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/animations"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/entities"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
)

func (w *workspace) actorLayout() actorview.Layout {
	toolbar, columns := w.Columns(ui.AssetListWidth, mapeditor.InspectorWidth(w.ContentBounds().Dx()))
	switch w.Tab {
	case shell.SpritesTab:
		toolbar = toolbar.WithZoomActions().WithoutZoom()
	case shell.EntitiesTab:
		toolbar = toolbar.WithZoomGrid().WithoutZoom()
	}
	view := w.actorView()
	panel := view.Canvas.Layout(columns.Center)
	return actorview.Layout{View: view, Canvas: panel, Toolbar: toolbar, List: columns.Left, Right: columns.Right}
}

func actorPanelButton(area image.Rectangle, top, column, columns int) image.Rectangle {
	return ui.PanelButtonBounds(area, top, column, columns, ui.PanelButtonHeight)
}

func actorListRow(layout actorview.Layout, index int) image.Rectangle {
	return actorPanelButton(layout.List, 36+index*(ui.PanelButtonHeight+ui.PanelButtonGap), 0, 1)
}

func actorListAction(layout actorview.Layout, index int) image.Rectangle {
	top := layout.List.Dy() - ui.PanelPadding - (2-index/2)*ui.PanelButtonHeight - (1-index/2)*ui.PanelButtonGap
	return actorPanelButton(layout.List, top, index%2, 2)
}

func animationSwitch(layout actorview.Layout) image.Rectangle {
	return layout.Toolbar.WithZoomActions().HistoryZoomControl(4)
}

func (w *workspace) updateActors(cursor image.Point) {
	editor, layout := &w.actors, w.actorLayout()
	if editor.Playing && w.Tab == shell.SpritesTab && editor.AnimationMode ||
		w.Tab == shell.EntitiesTab {
		editor.PreviewTicks++
	}
	clicked := w.Events.Left.Clicked
	pressed := w.Events.Left.Down
	wheel := w.Events.WheelY
	if w.Tab == shell.SpritesTab && !editor.AnimationMode && editor.Field == "" && w.spritePaletteMenu(nil, layout, cursor, clicked) {
		return
	}
	if w.Tab == shell.EntitiesTab && w.entityEditor().UpdatePicker(cursor, layout, clicked, wheel) {
		return
	}
	if editor.Field == "" {
		zoom, hidden := &editor.Zoom, &editor.HideGrid
		if w.Tab == shell.EntitiesTab {
			zoom, hidden = &editor.EntityZoom, &editor.EntityGridHidden
		}
		if *zoom == 0 {
			*zoom = actorview.DefaultZoom
		}
		if clicked && cursor.In(layout.Toolbar.GridButton()) {
			*hidden = !*hidden
			return
		}
		scrollX, scrollY, zoomWheel := w.Events.CanvasWheelAt(cursor, layout.Canvas.Viewport)
		if next := ui.ZoomByWheel(*zoom, zoomWheel); next != *zoom {
			origin, _ := w.actorViewport(layout.Canvas, *zoom)
			position := cursor.Sub(origin).Mul(next).Div(*zoom)
			center := layout.Canvas.Viewport.Min.Add(layout.Canvas.Viewport.Size().Div(2))
			*w.actorPan() = center.Add(position).Sub(cursor)
			*zoom = next
		}
		if w.updateActorPan(layout.Canvas, *zoom, cursor, clicked, pressed, scrollX, scrollY) {
			editor.Dragging = false
			return
		}
	}
	if w.Tab == shell.SpritesTab && w.Events.Left.Clicked && cursor.In(animationSwitch(layout)) {
		editor.AnimationMode = !editor.AnimationMode
		editor.ListOffset = 0
		editor.Field = ""
		return
	}
	if editor.Field != "" {
		switch {
		case w.Events.Pressed("cancel"):
			editor.Field = ""
		case w.Events.Pressed("confirm"):
			w.finishActorField()
		default:
			bounds := actorInputBounds(layout)
			if !editor.InputField.Focused() {
				editor.InputField.Focus(editor.Input)
			}
			editor.Input, _ = ui.EditTextInput(w.Face.Source, &editor.InputField, w.Events, bounds, cursor, clicked && cursor.In(bounds), editor.Input, 96, nil)
		}
		return
	}
	if cursor.In(layout.List) {
		count := len(editor.Library.Sprites)
		if w.Tab == shell.SpritesTab && editor.AnimationMode {
			count = len(editor.Library.Animations)
		}
		if w.Tab == shell.EntitiesTab {
			count = len(editor.Library.Entities)
		}
		editor.ListOffset = min(max(0, editor.ListOffset-int(wheel)), max(0, count-actorListHeight(layout)))
	}
	if !pressed {
		editor.Dragging = false
	}
	if clicked && cursor.In(layout.List) {
		w.clickActorLibrary(cursor, layout)
		return
	}
	w.actorTool().Handle(cursor, layout, clicked)
	if editor.Field != "" {
		editor.InputField.Focus(editor.Input)
	}
}

func actorListHeight(layout actorview.Layout) int {
	available := actorListAction(layout, 0).Min.Y - actorListRow(layout, 0).Min.Y
	return max(1, available/(ui.PanelButtonHeight+ui.PanelButtonGap))
}

func (w *workspace) clickActorLibrary(point image.Point, layout actorview.Layout) {
	editor := &w.actors
	index := (point.Y-actorListRow(layout, 0).Min.Y)/(ui.PanelButtonHeight+ui.PanelButtonGap) + editor.ListOffset
	count := len(editor.Library.Sprites)
	if w.Tab == shell.SpritesTab && editor.AnimationMode {
		count = len(editor.Library.Animations)
	}
	if w.Tab == shell.EntitiesTab {
		count = len(editor.Library.Entities)
	}
	if index >= editor.ListOffset && index < count && index < editor.ListOffset+actorListHeight(layout) && point.In(actorListRow(layout, index-editor.ListOffset)) {
		if w.Tab == shell.EntitiesTab {
			editor.Entity = index
		} else if editor.AnimationMode {
			editor.Animation = index
			editor.Frame = 0
			editor.PreviewTicks = 0
		} else {
			editor.Sprite = index
			editor.Part = -1
		}
		return
	}
	action := ""
	for i, button := range actorview.ActorLibrary {
		if point.In(actorListAction(layout, i)) {
			action = button.Action
		}
	}
	if action == "" {
		return
	}
	w.actorTool().EditLibrary(action)
}

func spriteGridButton(layout actorview.Layout) image.Rectangle {
	return layout.Toolbar.WithZoomActions().WithoutZoom().GridButton()
}

func (w *workspace) finishActorField() {
	e := &w.actors
	value := strings.TrimSpace(e.Input)
	field := e.Field
	e.Field = ""
	if w.actorTool().FinishField(field, value) {
		return
	}
	w.Logs.Warn(fmt.Errorf("invalid value for %s", field))
}

func (w *workspace) drawActors(screen *ebiten.Image) {
	e, layout := &w.actors, w.actorLayout()
	ui.FillRect(screen, layout.Toolbar.Bounds, theme.Panel)
	ui.FillRect(screen, layout.List, theme.Panel)
	ui.FillRect(screen, layout.Right, theme.Panel)
	view := theme.DrawCanvas(screen, w.Face.Source, layout.Canvas, layout.View.Title, strings.ReplaceAll(layout.View.Status, "{remove}", interaction.Shortcut("sprite.delete_part").Primary()))
	if w.Tab != shell.SpritesTab || !e.AnimationMode {
		e.CanvasPan.Cursor(screen, layout.Canvas.Viewport)
		if e.Dragging && w.Tab == shell.SpritesTab {
			ui.CaptureCursor(ebiten.CursorShapePointer)
		}
	}
	w.Label(screen, layout.View.Title, layout.List.Min.X+ui.PanelPadding, layout.List.Min.Y+ui.PanelPadding, theme.Text)
	count, selected := len(e.Library.Sprites), e.Sprite
	if w.Tab == shell.SpritesTab {
		label := actorview.AnimationView.Title
		if e.AnimationMode {
			label = actorview.SpriteView.Title
			count, selected = len(e.Library.Animations), e.Animation
		}
		state := ui.ButtonDefault
		if e.AnimationMode {
			state = ui.ButtonSelected
		}
		grid := spriteGridButton(layout)
		theme.DrawGridFormat(screen, w.Face.Source, grid, ui.IconOnly, !e.HideGrid, w.DrawCursor(screen).In(grid))
		icon := "Animations"
		if e.AnimationMode {
			icon = "Sprites"
		}
		bounds := animationSwitch(layout)
		theme.DrawActionFormat(screen, w.Face.Source, bounds, ui.IconOnly, label, icon, ui.SelectionState(state == ui.ButtonSelected, w.DrawCursor(screen).In(bounds)))
	}
	if w.Tab == shell.EntitiesTab {
		count, selected = len(e.Library.Entities), e.Entity
		grid := layout.Toolbar.GridButton()
		theme.DrawGridFormat(screen, w.Face.Source, grid, ui.IconOnly, !e.EntityGridHidden, w.DrawCursor(screen).In(grid))
	}
	for i := e.ListOffset; i < min(count, e.ListOffset+actorListHeight(layout)); i++ {
		name := ""
		if w.Tab == shell.EntitiesTab {
			name = e.Library.Entities[i].Name
		} else if e.AnimationMode {
			name = e.Library.Animations[i].Name
		} else {
			name = e.Library.Sprites[i].Name
		}
		w.Button(screen, actorListRow(layout, i-e.ListOffset), w.Short(name, 140), i == selected)
		ui.Hint(screen, actorListRow(layout, i-e.ListOffset), "Select "+name)
	}
	for i, button := range actorview.ActorLibrary {
		w.Button(screen, actorListAction(layout, i), button.Label, false)
		ui.Hint(screen, actorListAction(layout, i), button.Hint)
	}
	w.actorTool().Render(screen, view, layout)
	if layout.View.Kind == actorview.Sprite {
		w.spritePaletteMenu(screen, layout, image.Point{}, false)
	}
	if e.Field != "" {
		field := actorInputBounds(layout)
		theme.DrawTextInput(screen, w.Face.Source, field, e.InputField, e.Input, "", true)
		ui.Hint(screen, field, "Edit "+e.Field)
	}
}

func actorInputBounds(layout actorview.Layout) image.Rectangle {
	area := layout.Canvas.Viewport.Inset(ui.PanelPadding)
	return image.Rect(area.Min.X, area.Min.Y, min(area.Min.X+360, area.Max.X), area.Min.Y+36)
}

func (w *workspace) spritePalette(graphics tile.Project) [tile.Colors]byte {
	return w.Map.Room.MapPalettes(graphics)[1]
}

func (w *workspace) actorView() *actorview.Definition {
	if w.Tab == shell.EntitiesTab {
		return &actorview.EntityView
	}
	if w.actors.AnimationMode {
		return &actorview.AnimationView
	}
	return &actorview.SpriteView
}

// Each actor tool uses the same list, history, viewport and text input.
type actorTool interface {
	Handle(image.Point, actorview.Layout, bool)
	EditLibrary(string)
	FinishField(string, string) bool
	Render(*ebiten.Image, *ebiten.Image, actorview.Layout)
}

func (w *workspace) actorTool() actorTool {
	switch w.actorView().Kind {
	case actorview.Entity:
		return w.entityEditor()
	case actorview.Animation:
		return w.animationEditor()
	default:
		return w.spriteEditor()
	}
}

func (w *workspace) actorHost() actorview.Host {
	return actorview.Host{
		Events: w.Events,
		State:  &w.actors, Face: w.Face, ListHeight: actorListHeight(w.actorLayout()),
		Warn: w.Logs.Warn, Label: w.Label, Button: w.Button, Short: w.Short,
		Viewport: w.actorViewport, Palette: w.spritePalette,
		Graphics: w.tiles.Snapshot,
	}
}

func (w *workspace) spriteEditor() sprites.Editor {
	host := w.actorHost()
	host.Palette = w.spritePreviewColors
	return sprites.Editor{Host: host}
}

func (w *workspace) animationEditor() animations.Editor {
	return animations.Editor{Host: w.actorHost()}
}

func (w *workspace) entityEditor() entities.Editor {
	return entities.Editor{Host: w.actorHost(), PrepareChange: w.prepareEntityChange}
}

// A definition in use cannot change kind or be deleted. Discard obsolete
// history only after checking every room.
func (w *workspace) prepareEntityChange(id string) (string, bool) {
	for i := range w.Map.RoomCount() {
		for _, p := range w.Map.RoomAt(i).Placements {
			if p.DefinitionID == id {
				return p.ID, true
			}
		}
	}
	for i := range w.Map.RoomCount() {
		w.Map.RoomAt(i).ForgetDefinitionHistory(id)
	}
	return "", false
}
