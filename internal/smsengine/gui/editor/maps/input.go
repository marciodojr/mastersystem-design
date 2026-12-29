package maps

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *Editor) UpdateMap(cursor image.Point, clicked, pressed bool) {
	if w.Tab != shell.MapTab || w.Dialog != shell.NoDialog {
		return
	}
	if w.MapDialogOpen() {
		w.mapDialog(nil, cursor, clicked)
		return
	}
	if w.comparison != nil {
		w.compareInput(cursor, clicked)
		return
	}
	if w.Room.placementMenu {
		w.choosePlacementColors(w.Layout(), cursor, clicked)
		return
	}
	if w.Room.Placement.Active() && w.Events.Pressed("cancel") {
		w.Room.Placement.Cancel()
		w.Room.clearBrush()
		return
	}
	if w.routePlacement(cursor, clicked, pressed) {
		return
	}
	layout := w.Layout()
	if clicked && !cursor.In(layout.Browser.Search) {
		w.Rooms.Browser.Field.Blur()
	}
	if w.Room.Visual != nil && !w.Room.PickerFilter.Open && (w.updateToolInputs(cursor, clicked, layout) || w.updatePickerSearch(cursor, clicked, layout)) {
		if clicked {
			w.PointerClaimed = true
		}
		if cursor.In(layout.PickerPanel.Intersect(layout.Clip)) {
			w.updatePickerWheel(cursor, layout)
		}
		return
	}
	if !w.Room.PickerFilter.Open && !w.capturing() {
		if w.browserInput(layout.Browser, cursor, clicked, pressed) || (clicked || w.Events.WheelY != 0) && w.mapTabs(nil, layout, cursor, clicked) {
			if clicked {
				w.PointerClaimed = true
			}
			return
		}
	}
	if w.Events.Pressed(mapui.Selection) {
		w.ExecuteMap(mapui.Selection)
		return
	}
	if w.Events.Pressed(mapui.Inspect) || w.Room.Tool == InspectCells && w.Events.Pressed("cancel") && !w.Room.PickerFilter.Open {
		w.ExecuteMap(mapui.Inspect)
		return
	}
	if w.Room.Tool == SelectCells && w.Events.Pressed("cancel") && !w.Room.PickerFilter.Open {
		w.cancelSelection()
		return
	}
	if w.Room.Tool == SelectCells && w.regionShortcut() {
		return
	}
	if w.updateHistoryShortcut() {
		return
	}
	if w.Events.Pressed("cancel") {
		if !w.Room.PickerFilter.Open && w.Room.Tool.Layer() == 0 {
			w.Room.clearBrush()
		}
		w.Room.PickerFilter.Open = false
		w.Room.CancelSelectionMove()
		w.Room.Env.Dragging = false
		w.Room.Entities.mode = ""
		w.Room.MoveEntity = false
	}
	if w.Room.Tool.Layer() == 2 {
		switch {
		case w.Events.Pressed("map.move_entity"):
			w.Room.Entities.mode = ""
			w.Room.MoveEntity = w.Room.SelectedEntity != "" && !w.Room.MoveEntity
		case w.Events.Pressed("map.remove_entity"):
			w.Room.RemoveSelectedEntity()
		}
	}
	wheelY := w.Events.WheelY
	if w.Room.PickerFilter.Open {
		graphics := w.Graphics()
		w.Room.PickerFilter.ScrollMenu(layout.filterMenu(), cursor, graphics, wheelY)
		if clicked {
			w.PointerClaimed = true
			w.UpdateRoom(cursor, true, false)
		}
		return
	}
	if w.Room.Visual != nil {
		if delta, captured := w.Room.Pan.Update(w.Events, layout.Canvas.Viewport, cursor); captured {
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
			fit := w.Room.Fit
			w.Room.Navigate(w.Events, cursor)
			if fit && !w.Room.Fit {
				w.Room.SetPanel(w.Layout().Canvas)
			}
		case cursor.In(layout.PickerPanel.Intersect(layout.Clip)) && !w.Events.Held("map.scroll_inspector") && w.updatePickerWheel(cursor, layout):
			// The grid consumed the wheel. Otherwise scroll the inspector below.
		case cursor.In(layout.Sidebar) && (w.Room.Tool.Layer() != 2 || !cursor.In(layout.entityBrowser()) || len(w.EntityChoices()) <= layout.entityRows() || w.Events.Held("map.scroll_inspector")):
			offset := &w.Room.InspectorScroll[w.Room.Tool.Layer()]
			*offset = min(max(0, *offset-int(wheelY*32)), layout.ScrollLimit)
		}
		if !pressed && cursor.In(layout.PickerPanel) {
			if w.Events.Pressed("map.previous_brush") {
				w.StepBrush(-1, layout)
			}
			if w.Events.Pressed("map.next_brush") {
				w.StepBrush(1, layout)
			}
		}
	}
	if w.Events.Right.Clicked {
		graphics := w.Graphics()
		w.Room.RightClick(cursor, graphics)
	}
	if clicked && cursor.In(layout.Sidebar) {
		w.PointerClaimed = true
	}
	w.UpdateRoom(cursor, clicked, pressed && (!w.PointerClaimed || clicked || w.Room.Browser.Dragging))
}

func (w *Editor) CancelMapTools() {
	w.Room.placementMenu = false
	w.CancelBrowser()
	w.Room.Placement.Cancel()

	w.Room.Browser.Dragging = false
	w.Room.inspectorDrag = false
	w.Room.SearchField.Blur()
	w.Room.Entities.Field.Blur()
	for i := range w.Room.Position.fields {
		w.Room.Position.fields[i].Blur()
	}

	w.Room.PickerFilter.Open = false
	if w.Room.selectionDragging {
		w.cancelSelection()
	}
	w.Room.CancelSelectionMove()
	w.Room.Env.Dragging = false
	w.Room.Entities.mode = ""
	w.Room.MoveEntity = false
	w.Room.History.StrokeRecorded = false
}
