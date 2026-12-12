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
)

func (layout mapLayout) artworkDropdown() image.Rectangle {
	box := layout.contextButton(0)
	box.Min.Y = box.Max.Y - ui.DropdownTriggerHeight
	return box
}

func mapDropdown(box image.Rectangle) ui.Dropdown {
	return ui.NewDropdown(box)
}

func (w *workspace) updateRoomMenu(cursor image.Point, layout mapLayout) bool {
	room := &w.room
	layer := mapDropdown(layout.artworkDropdown())
	switch {
	case room.tool == selectCells && cursor.In(layer.Trigger()):
		room.menu = toggleRoomMenu(room.menu, artworkLayerMenu)
	case room.menu == artworkLayerMenu:
		choices := generatedMapInspector.SelectionLayers
		if i := layer.RowAt(cursor, len(choices)); i >= 0 {
			room.selectionScenery = choices[i].Scenery
			room.cancelSelectionMove()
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
	layer := mapDropdown(layout.artworkDropdown())
	if room.tool == selectCells {
		choices := generatedMapInspector.SelectionLayers
		for _, choice := range choices {
			if choice.Scenery == room.selectionScenery {
				theme.DrawDropdown(screen, w.face.Source, layer, choice.Label, room.menu == artworkLayerMenu)
				break
			}
		}
		if room.menu == artworkLayerMenu {
			for i, choice := range choices {
				theme.DrawDropdownOption(screen, w.face.Source, layer, i, choice.Label, choice.Scenery == room.selectionScenery)
			}
		}
	}
}
