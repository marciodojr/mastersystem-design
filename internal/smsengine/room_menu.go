package smsengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type roomMenu int

const (
	noRoomMenu roomMenu = iota
	artworkLayerMenu
	priorityArtworkMenu
)

func (layout mapLayout) artworkDropdown(tool roomTool) image.Rectangle {
	box := layout.contextButton(0)
	if tool.layer() == 0 {
		box = box.Sub(image.Pt(0, ui.PanelButtonHeight+2))
	}
	box.Min.Y = box.Max.Y - ui.DropdownTriggerHeight
	return box
}

func (layout mapLayout) priorityDropdown() image.Rectangle {
	last := layout.overlayOption(gameplayOverlay)
	top := last.Max.Y - layout.sidebar.Min.Y + 5
	return ui.PanelButtonBounds(layout.sidebar, top, 0, 1, ui.DropdownTriggerHeight)
}

func mapDropdown(box image.Rectangle) ui.Dropdown {
	return ui.NewDropdown(box)
}

func (w *workspace) updateRoomMenu(cursor image.Point, layout mapLayout) bool {
	room := &w.room
	priority := mapDropdown(layout.priorityDropdown())
	layer := mapDropdown(layout.artworkDropdown(room.tool))
	switch {
	case cursor.In(priority.Trigger()):
		room.menu = toggleRoomMenu(room.menu, priorityArtworkMenu)
	case (room.tool.layer() == 0 || room.tool == selectCells) && cursor.In(layer.Trigger()) && room.menu != priorityArtworkMenu:
		room.menu = toggleRoomMenu(room.menu, artworkLayerMenu)
	case room.menu == priorityArtworkMenu:
		if i := priority.RowAt(cursor, 2); i >= 0 {
			index := normalArtwork + i
			room.overlays[index] = !room.overlays[index]
			room.redraw = true
			room.cancelSelectionMove()
			return true
		}
		room.menu = noRoomMenu
	case room.menu == artworkLayerMenu:
		if i := layer.RowAt(cursor, 2); i >= 0 {
			if room.tool == selectCells {
				room.selectionScenery = i == 1
				room.cancelSelectionMove()
			} else {
				room.tool = [...]roomTool{paintTiles, paintScenery}[i]
			}
		}
		room.menu = noRoomMenu
	default:
		return false
	}
	return true
}

func toggleRoomMenu(current, next roomMenu) roomMenu {
	if current == next {
		return noRoomMenu
	}
	return next
}

func (w *workspace) drawRoomMenus(screen *ebiten.Image, layout mapLayout) {
	room := &w.room
	priority := mapDropdown(layout.priorityDropdown())
	priorityBox := priority.Trigger()
	ruleY := priorityBox.Min.Y - 3
	ui.FillRect(screen, image.Rect(priorityBox.Min.X, ruleY, priorityBox.Max.X, ruleY+1), theme.SecondaryText)
	status := "None"
	switch {
	case room.overlays[normalArtwork] && room.overlays[highArtwork]:
		status = "0 and 1"
	case room.overlays[normalArtwork]:
		status = "0"
	case room.overlays[highArtwork]:
		status = "1"
	}
	theme.DrawDropdown(screen, w.face.Source, priority, "Priority art · "+status, room.menu == priorityArtworkMenu)

	layer := mapDropdown(layout.artworkDropdown(room.tool))
	if room.tool.layer() == 0 || room.tool == selectCells {
		labels := [...]string{"Base tiles", "Scenery"}
		scenery := room.selectionScenery
		if room.tool.layer() == 0 {
			labels = [...]string{"Paint base tiles", "Paint scenery"}
			scenery = room.tool == paintScenery
		}
		label := 0
		if scenery {
			label = 1
		}
		theme.DrawDropdown(screen, w.face.Source, layer, labels[label], room.menu == artworkLayerMenu)
		if room.menu == artworkLayerMenu {
			for i, name := range labels {
				theme.DrawDropdownOption(screen, w.face.Source, layer, i, name, label == i)
			}
		}
	}
	if room.menu == priorityArtworkMenu {
		for i, name := range [...]string{"Priority 0 art", "Priority 1 art"} {
			theme.DrawDropdownCheckbox(screen, w.face.Source, priority, i, name, room.overlays[normalArtwork+i])
		}
	}
}
