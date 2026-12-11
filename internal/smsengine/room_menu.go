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
		box = box.Sub(image.Pt(0, 32))
	}
	return box
}

func (layout mapLayout) priorityDropdown() image.Rectangle {
	last := layout.overlayOption(gameplayOverlay)
	y := last.Max.Y + 12
	return image.Rect(layout.sidebar.Min.X+ui.PanelPadding, y, layout.sidebar.Max.X-ui.PanelPadding, y+23)
}

func mapDropdown(box image.Rectangle) ui.Dropdown {
	return ui.Dropdown{Trigger: box, RowHeight: 28}
}

func (w *workspace) updateRoomMenu(cursor image.Point, layout mapLayout) bool {
	room := &w.room
	priorityBox := layout.priorityDropdown()
	layerBox := layout.artworkDropdown(room.tool)
	switch {
	case cursor.In(priorityBox):
		room.menu = toggleRoomMenu(room.menu, priorityArtworkMenu)
	case (room.tool.layer() == 0 || room.tool == selectCells) && cursor.In(layerBox) && room.menu != priorityArtworkMenu:
		room.menu = toggleRoomMenu(room.menu, artworkLayerMenu)
	case room.menu == priorityArtworkMenu:
		if i := mapDropdown(priorityBox).RowAt(cursor, 2); i >= 0 {
			index := normalArtwork + i
			room.overlays[index] = !room.overlays[index]
			room.redraw = true
			room.cancelSelectionMove()
			return true
		}
		room.menu = noRoomMenu
	case room.menu == artworkLayerMenu:
		if i := mapDropdown(layerBox).RowAt(cursor, 2); i >= 0 {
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
	priorityBox := layout.priorityDropdown()
	ruleY := priorityBox.Min.Y - 6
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
	theme.DrawDropdown(screen, w.face.Source, mapDropdown(priorityBox), "Priority art · "+status, room.menu == priorityArtworkMenu)

	layerBox := layout.artworkDropdown(room.tool)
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
		theme.DrawDropdown(screen, w.face.Source, mapDropdown(layerBox), labels[label], room.menu == artworkLayerMenu)
		if room.menu == artworkLayerMenu {
			for i, name := range labels {
				bounds := mapDropdown(layerBox).Row(i)
				ui.FillRect(screen, bounds, theme.Background)
				if label == i {
					ui.FillRect(screen, bounds.Inset(2), theme.Accent)
				}
				ui.DrawButtonLabel(screen, w.face.Source, name, bounds.Min.Add(image.Pt(10, 7)), theme.Text)
			}
		}
	}
	if room.menu == priorityArtworkMenu {
		for i, name := range [...]string{"Priority 0 art", "Priority 1 art"} {
			bounds := mapDropdown(priorityBox).Row(i)
			ui.FillRect(screen, bounds, theme.Background)
			theme.DrawCheckboxMark(screen, bounds.Min.Add(image.Pt(10, 8)), room.overlays[normalArtwork+i])
			ui.DrawButtonLabel(screen, w.face.Source, name, bounds.Min.Add(image.Pt(30, 7)), theme.Text)
		}
	}
}
