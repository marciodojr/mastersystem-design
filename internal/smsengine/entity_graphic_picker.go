package smsengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

type entityGraphicPicker struct {
	open          bool
	first, active int
}

type graphicChoice struct {
	id, label string
	animation bool
}

const (
	entityGraphicTop = 78
	entityFieldsTop  = entityGraphicTop + ui.DropdownTriggerHeight + 8
)

func entityGraphicMenu(layout actorLayout) ui.Dropdown {
	return ui.NewDropdown(ui.PanelButtonBounds(layout.right, entityGraphicTop, 0, 1, ui.DropdownTriggerHeight))
}

func (e *actorEditor) graphicChoice(index int) graphicChoice {
	if index == 0 {
		return graphicChoice{label: "No graphic"}
	}
	index--
	if index < len(e.library.Sprites) {
		sprite := e.library.Sprites[index]
		return graphicChoice{id: sprite.ID, label: "Sprite · " + sprite.Name}
	}
	animation := e.library.Animations[index-len(e.library.Sprites)]
	return graphicChoice{id: animation.ID, label: "Animation · " + animation.Name, animation: true}
}

func (e *actorEditor) graphicChoiceCount() int {
	return 1 + len(e.library.Sprites) + len(e.library.Animations)
}

func (e *actorEditor) selectedGraphicChoice(entity actor.Definition) int {
	if entity.Animation != "" {
		for i, animation := range e.library.Animations {
			if animation.ID == entity.Animation {
				return 1 + len(e.library.Sprites) + i
			}
		}
	}
	for i, sprite := range e.library.Sprites {
		if sprite.ID == entity.Sprite {
			return 1 + i
		}
	}
	return 0
}

func graphicMenuRows(layout actorLayout, menu ui.Dropdown, count int) int {
	return min(count, max(1, (layout.right.Max.Y-menu.Trigger().Max.Y)/ui.DropdownRowHeight))
}

func (w *workspace) updateEntityGraphicPicker(cursor image.Point, layout actorLayout, clicked bool, wheel float64) bool {
	e := &w.actors
	entity := e.selectedDefinition()
	menu := entityGraphicMenu(layout)
	picker := &e.graphicPicker
	if !picker.open {
		if entity == nil || e.field != "" || !clicked || !cursor.In(menu.Trigger()) {
			return false
		}
		picker.open = true
		picker.active = e.selectedGraphicChoice(*entity)
		rows := graphicMenuRows(layout, menu, e.graphicChoiceCount())
		picker.first = max(0, picker.active-rows+1)
		return true
	}
	if entity == nil || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		picker.open = false
		return true
	}

	count := e.graphicChoiceCount()
	rows := graphicMenuRows(layout, menu, count)
	picker.first = min(picker.first, count-rows)
	choice := -1
	switch {
	case clicked:
		if row := menu.RowAt(cursor, rows); row >= 0 {
			choice = picker.first + row
		}
		picker.open = false
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		choice = picker.active
		picker.open = false
	case inpututil.IsKeyJustPressed(ebiten.KeyUp):
		picker.active = max(0, picker.active-1)
		picker.first = min(picker.first, picker.active)
	case inpututil.IsKeyJustPressed(ebiten.KeyDown):
		picker.active = min(count-1, picker.active+1)
		picker.first = max(picker.first, picker.active-rows+1)
	case menu.RowAt(cursor, rows) >= 0:
		picker.first = min(max(0, picker.first-int(wheel)), count-rows)
	}
	if choice >= 0 && choice != e.selectedGraphicChoice(*entity) {
		e.setEntityGraphic(entity, e.graphicChoice(choice))
	}
	return true
}

func (e *actorEditor) setEntityGraphic(entity *actor.Definition, choice graphicChoice) {
	entity.Sprite, entity.Animation = "", ""
	if choice.animation {
		entity.Animation = choice.id
	} else {
		entity.Sprite = choice.id
	}
	e.previewTicks = 0
	e.changed()
}

func (w *workspace) drawEntityGraphicPicker(screen *ebiten.Image, layout actorLayout, entity actor.Definition) {
	e := &w.actors
	menu := entityGraphicMenu(layout)
	picker := e.graphicPicker
	selected := e.selectedGraphicChoice(entity)
	theme.DrawDropdown(screen, w.face.Source, menu, e.graphicChoice(selected).label, picker.open)
	if !picker.open {
		return
	}
	count := e.graphicChoiceCount()
	rows := graphicMenuRows(layout, menu, count)
	first := min(picker.first, count-rows)
	for row := range rows {
		index := first + row
		theme.DrawDropdownOption(screen, w.face.Source, menu, row, e.graphicChoice(index).label, index == picker.active)
	}
}
