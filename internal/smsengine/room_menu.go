package smsengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	return image.Rect(layout.sidebar.Min.X+12, y, layout.sidebar.Max.X-12, y+23)
}

func roomMenuOption(box image.Rectangle, index int) image.Rectangle {
	y := box.Max.Y + 28*index
	return image.Rect(box.Min.X, y, box.Max.X, y+28)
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
		for i := range 2 {
			if cursor.In(roomMenuOption(priorityBox, i)) {
				index := normalArtwork + i
				room.overlays[index] = !room.overlays[index]
				room.redraw = true
				room.cancelSelectionMove()
				return true
			}
		}
		room.menu = noRoomMenu
	case room.menu == artworkLayerMenu:
		for i := range 2 {
			if !cursor.In(roomMenuOption(layerBox, i)) {
				continue
			}
			if room.tool == selectCells {
				room.selectionScenery = i == 1
				room.cancelSelectionMove()
			} else {
				room.tool = [...]roomTool{paintTiles, paintScenery}[i]
			}
			break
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
	fillRoomRect(screen, image.Rect(priorityBox.Min.X, ruleY, priorityBox.Max.X, ruleY+1), muted)
	status := "None"
	switch {
	case room.overlays[normalArtwork] && room.overlays[highArtwork]:
		status = "0 and 1"
	case room.overlays[normalArtwork]:
		status = "0"
	case room.overlays[highArtwork]:
		status = "1"
	}
	w.drawRoomDropdown(screen, priorityBox, "Priority art · "+status, room.menu == priorityArtworkMenu)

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
		w.drawRoomDropdown(screen, layerBox, labels[label], room.menu == artworkLayerMenu)
		if room.menu == artworkLayerMenu {
			for i, name := range labels {
				bounds := roomMenuOption(layerBox, i)
				fillRoomRect(screen, bounds, background)
				if label == i {
					fillRoomRect(screen, bounds.Inset(2), accent)
				}
				w.label(screen, name, bounds.Min.X+10, bounds.Min.Y+4, ink)
			}
		}
	}
	if room.menu == priorityArtworkMenu {
		for i, name := range [...]string{"Priority 0 art", "Priority 1 art"} {
			bounds := roomMenuOption(priorityBox, i)
			fillRoomRect(screen, bounds, background)
			x, y := float32(bounds.Min.X+10), float32(bounds.Min.Y+8)
			vector.StrokeRect(screen, x, y, 12, 12, 1, muted, false)
			if room.overlays[normalArtwork+i] {
				vector.FillRect(screen, x+3, y+3, 6, 6, ink, false)
			}
			w.label(screen, name, bounds.Min.X+30, bounds.Min.Y+4, ink)
		}
	}
}

func (w *workspace) drawRoomDropdown(screen *ebiten.Image, box image.Rectangle, label string, open bool) {
	fillRoomRect(screen, box, background)
	vector.StrokeRect(screen, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx()-1), float32(box.Dy()-1), 1, muted, false)
	arrow := image.Rect(box.Max.X-29, box.Min.Y+1, box.Max.X-1, box.Max.Y-1)
	fill := panel
	if open {
		fill = accent
	}
	fillRoomRect(screen, arrow, fill)
	w.label(screen, label, box.Min.X+10, box.Min.Y+(box.Dy()-19)/2, ink)
	x, y := float32(arrow.Min.X+arrow.Dx()/2), float32(box.Min.Y+box.Dy()/2)
	vector.StrokeLine(screen, x-4, y-2, x, y+2, 1.5, ink, true)
	vector.StrokeLine(screen, x, y+2, x+4, y-2, 1.5, ink, true)
}
