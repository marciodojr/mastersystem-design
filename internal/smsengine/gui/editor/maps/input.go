package maps

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *Editor) UpdateMap(cursor image.Point, clicked, pressed bool) {
	if w.Tab != shell.MapTab || w.Dialog != shell.NoDialog {
		return
	}
	if !w.Room.Placement.Active() && (w.roomMenu(nil, cursor, clicked) || w.mapPaletteMenus(nil, cursor, clicked)) {
		return
	}
	if w.Room.Placement.Active() && ui.Shortcut("cancel").Pressed() {
		w.Room.Placement.Cancel()
		return
	}
	if w.routePlacement(cursor, clicked, pressed) {
		return
	}
	layout := w.Layout()
	if w.Room.Visual != nil && !w.Room.PickerFilter.Open && (w.updateToolInputs(cursor, clicked, layout) || w.updatePickerSearch(cursor, clicked, layout)) {
		if clicked {
			w.PointerClaimed = true
		}
		if cursor.In(layout.PickerPanel.Intersect(layout.Clip)) {
			w.updatePickerWheel(cursor, layout)
		}
		return
	}
	if w.Room.Tool == SelectCells && w.regionShortcut() {
		return
	}
	if w.updateHistoryShortcut() {
		return
	}
	if ui.Shortcut("cancel").Pressed() {

		w.Room.PickerFilter.Open = false
		w.Room.CancelSelectionMove()
		w.Room.Env.Dragging = false
		w.Room.Entities.mode = ""
		w.Room.MoveEntity = false
	}
	if w.Room.Tool.Layer() == 2 {
		switch {
		case ui.Shortcut("map.move_entity").Pressed():
			w.Room.Entities.mode = ""
			w.Room.MoveEntity = w.Room.SelectedEntity != "" && !w.Room.MoveEntity
		case ui.Shortcut("map.remove_entity").Pressed():
			w.Room.RemoveSelectedEntity()
		}
	}
	_, wheelY := ebiten.Wheel()
	if w.Room.PickerFilter.Open {
		graphics, _ := w.Graphics()
		w.Room.PickerFilter.ScrollMenu(layout.filterMenu(), cursor, graphics, wheelY)
		if clicked {
			w.PointerClaimed = true
			w.UpdateRoom(cursor, true, false)
		}
		return
	}
	if w.Room.Visual != nil {
		if delta, captured := w.Room.Pan.Update(layout.Canvas.Viewport, cursor); captured {
			w.Room.SetOffset(w.Room.Offset.Sub(delta))
			w.PointerClaimed = pressed
			return
		}
	}
	if w.UpdateMapInspector(cursor, clicked, pressed, wheelY, layout) {
		w.PointerClaimed = pressed
		return
	}
	if w.Room.Visual != nil {
		switch {
		case cursor.In(w.Room.Panel.Viewport):
			x, y, zoom := ui.CanvasWheel()
			w.Room.ZoomByWheel(cursor, zoom)
			w.Room.ScrollBy(x, y)
		case cursor.In(layout.PickerPanel.Intersect(layout.Clip)):
			w.updatePickerWheel(cursor, layout)
		case cursor.In(layout.Sidebar) && (w.Room.Tool.Layer() != 2 || !cursor.In(layout.entityBrowser()) || len(w.EntityChoices()) <= layout.entityRows() || ui.Gesture("map.scroll_inspector").Held()):
			offset := &w.Room.InspectorScroll[w.Room.Tool.Layer()]
			*offset = min(max(0, *offset-int(wheelY*32)), layout.ScrollLimit)
		}
		if !pressed && cursor.In(layout.PickerPanel) {
			if ui.Shortcut("map.previous_brush").Pressed() {
				w.StepBrush(-1, layout)
			}
			if ui.Shortcut("map.next_brush").Pressed() {
				w.StepBrush(1, layout)
			}
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		graphics, _ := w.Graphics()
		w.Room.RightClick(cursor, graphics)
	}
	if clicked && cursor.In(layout.Sidebar) {
		w.PointerClaimed = true
	}
	w.UpdateRoom(cursor, clicked, pressed && (!w.PointerClaimed || clicked || w.Room.pickerDrag))
}

func (w *Editor) CancelMapTools() {
	w.Rooms.Open = false
	w.Room.Placement.Cancel()

	w.Room.pickerDrag = false
	w.Room.inspectorDrag = false
	w.Room.SearchField.Blur()
	w.Room.Entities.Field.Blur()
	for i := range w.Room.Position.fields {
		w.Room.Position.fields[i].Blur()
	}

	w.Room.PickerFilter.Open = false
	w.Room.CancelSelectionMove()
	w.Room.Env.Dragging = false
	w.Room.Entities.mode = ""
	w.Room.MoveEntity = false
	w.Room.History.StrokeRecorded = false
}
