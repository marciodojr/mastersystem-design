package entities

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) EditLibrary(action string) {
	e := w.State
	entity := e.SelectedDefinition()
	switch action {
	case "create", "copy":
		id := actorview.NextID("entity", func(id string) bool { _, ok := e.Library.Entity(id); return ok })
		result := actor.Definition{ID: id, Name: "New pickup", Kind: actor.Pickup, Hitbox: actor.Hitbox{Width: 8, Height: 8}, Pickup: &actor.Collection{Effect: actor.Coin, Value: 1}}
		if action == "copy" && entity != nil {
			result = *entity
			result.ID = id
			result.Name += " copy"
			if entity.Pickup != nil {
				options := *entity.Pickup
				result.Pickup = &options
			}
		}
		e.Library.Entities = append(e.Library.Entities, result)
		e.Entity = len(e.Library.Entities) - 1
		e.ListOffset = max(0, e.Entity-w.ListHeight+1)
		e.Changed()
	case "rename":
		if entity != nil {
			e.Field = "entity name"
			e.Input = entity.Name
		}
	case "delete":
		if entity == nil {
			return
		}
		if placement, used := w.PrepareChange(entity.ID); used {
			w.Warn(fmt.Errorf("entity %q is used by map placement %q", entity.ID, placement))
			return
		}
		e.Library.Entities = slices.Delete(e.Library.Entities, e.Entity, e.Entity+1)
		e.Entity = max(0, min(e.Entity, len(e.Library.Entities)-1))
		e.ListOffset = min(e.ListOffset, e.Entity)
		e.Changed()
	}
}

func (w Editor) Handle(cursor image.Point, layout actorview.Layout, clicked bool) {
	if !clicked {
		return
	}
	e := w.State
	entity := e.SelectedDefinition()
	if entity == nil {
		return
	}
	switch layout.ActionAt(cursor) {
	case "kind":
		if placement, used := w.PrepareChange(entity.ID); used {
			w.Warn(fmt.Errorf("remove or reassign placement %q before changing this entity kind", placement))
			return
		}
		if entity.Kind == actor.Player {
			entity.Kind = actor.Pickup
			entity.Pickup = &actor.Collection{Effect: actor.Coin, Value: 1}
		} else {
			entity.Kind = actor.Player
			entity.Pickup = nil
		}
		e.Changed()
	case "hitbox":
		box := entity.Hitbox
		e.Field = "entity hitbox"
		e.Input = fmt.Sprintf("%d %d %d %d", box.X, box.Y, box.Width, box.Height)
	case "effect":
		if entity.Pickup == nil {
			return
		}
		if entity.Pickup.Effect == actor.Coin {
			entity.Pickup.Effect = actor.Score
		} else {
			entity.Pickup.Effect = actor.Coin
		}
		e.Changed()
	case "value":
		if entity.Pickup == nil {
			return
		}
		e.Field = "entity effect value"
		e.Input = strconv.Itoa(int(entity.Pickup.Value))
	}
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	entity := e.SelectedDefinition()
	if entity == nil {
		return false
	}
	switch field {
	case "entity name":
		if value == "" {
			return false
		}
		entity.Name = value
	case "entity hitbox":
		fields := strings.Fields(value)
		if len(fields) != 4 {
			return false
		}
		var parsed [4]int
		for i, v := range fields {
			n, err := strconv.Atoi(v)
			if err != nil || (i < 2 && (n < -128 || n > 127)) || (i >= 2 && (n < 1 || n > 255)) {
				return false
			}
			parsed[i] = n
		}
		entity.Hitbox = actor.Hitbox{X: parsed[0], Y: parsed[1], Width: parsed[2], Height: parsed[3]}
	case "entity effect value":
		n, err := strconv.ParseUint(value, 10, 16)
		if err != nil || entity.Pickup == nil {
			return false
		}
		entity.Pickup.Value = uint16(n)
	default:
		return false
	}
	e.Changed()
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	entity := w.State.SelectedDefinition()
	if entity == nil {
		return
	}
	r := layout.Right
	w.Label(screen, layout.View.Inspector, r.Min.X+ui.PanelPadding, r.Min.Y+ui.PanelPadding, theme.Text)
	defer w.drawEntityGraphicPicker(screen, layout, *entity)
	for i, button := range layout.View.Controls {
		label := button.Label
		switch button.Action {
		case "kind":
			label += ": " + entity.Kind
		case "hitbox":
			label += fmt.Sprintf(" %d×%d", entity.Hitbox.Width, entity.Hitbox.Height)
		case "effect":
			if entity.Pickup == nil {
				continue
			}
			label += ": " + entity.Pickup.Effect
		case "value":
			if entity.Pickup == nil {
				continue
			}
			label += fmt.Sprintf(": %d", entity.Pickup.Value)
		}
		w.Button(screen, layout.ControlBounds(i), label, false)
	}
	w.Label(screen, w.Short(entity.ID, 192), r.Min.X+ui.PanelPadding, r.Min.Y+actorview.FieldsTop+114, theme.SecondaryText)

	zoom := w.State.EntityPreviewZoom()
	origin, content := w.Viewport(layout.Canvas, zoom)
	defer theme.DrawCanvasScrollbars(screen, content)
	if !w.State.EntityGridHidden {
		actorview.DrawGrid(canvas, layout.Canvas.Viewport, origin, zoom)
	}
	if graphic, ok := w.State.Library.Graphic(*entity, w.State.PreviewTicks); ok {
		sprite := graphic
		graphics, _ := w.Graphics()
		top := origin.Sub(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
		w.State.DrawSpriteComposition(canvas, top, zoom, sprite, graphics, w.Palette(graphics), -1)
	}
	box := entity.Hitbox
	vector.StrokeRect(canvas, float32(origin.X+box.X*zoom), float32(origin.Y+box.Y*zoom),
		float32(box.Width*zoom), float32(box.Height*zoom), 2, theme.Warning, false)
}

func entityGraphicMenu(layout actorview.Layout) ui.Dropdown {
	return ui.NewDropdown(ui.PanelButtonBounds(layout.Right, actorview.GraphicTop, 0, 1, ui.DropdownTriggerHeight))
}

func graphicMenuRows(layout actorview.Layout, menu ui.Dropdown, count int) int {
	return min(count, max(1, (layout.Right.Max.Y-menu.Trigger().Max.Y)/ui.DropdownRowHeight))
}

func (w Editor) UpdatePicker(cursor image.Point, layout actorview.Layout, clicked bool, wheel float64) bool {
	e := w.State
	entity := e.SelectedDefinition()
	menu := entityGraphicMenu(layout)
	picker := &e.GraphicPicker
	if !picker.Open {
		if entity == nil || e.Field != "" || !clicked || !cursor.In(menu.Trigger()) {
			return false
		}
		picker.Open = true
		picker.Active = e.SelectedGraphicChoice(*entity)
		rows := graphicMenuRows(layout, menu, e.GraphicChoiceCount())
		picker.First = max(0, picker.Active-rows+1)
		return true
	}
	if entity == nil || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		picker.Open = false
		return true
	}

	count := e.GraphicChoiceCount()
	rows := graphicMenuRows(layout, menu, count)
	picker.First = min(picker.First, count-rows)
	choice := -1
	switch {
	case clicked:
		if row := menu.RowAt(cursor, rows); row >= 0 {
			choice = picker.First + row
		}
		picker.Open = false
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		choice = picker.Active
		picker.Open = false
	case inpututil.IsKeyJustPressed(ebiten.KeyUp):
		picker.Active = max(0, picker.Active-1)
		picker.First = min(picker.First, picker.Active)
	case inpututil.IsKeyJustPressed(ebiten.KeyDown):
		picker.Active = min(count-1, picker.Active+1)
		picker.First = max(picker.First, picker.Active-rows+1)
	case menu.RowAt(cursor, rows) >= 0:
		picker.First = min(max(0, picker.First-int(wheel)), count-rows)
	}
	if choice >= 0 && choice != e.SelectedGraphicChoice(*entity) {
		e.SetEntityGraphic(entity, e.GraphicChoice(choice))
	}
	return true
}

func (w Editor) drawEntityGraphicPicker(screen *ebiten.Image, layout actorview.Layout, entity actor.Definition) {
	e := w.State
	menu := entityGraphicMenu(layout)
	picker := e.GraphicPicker
	selected := e.SelectedGraphicChoice(entity)
	theme.DrawDropdown(screen, w.Face.Source, menu, e.GraphicChoice(selected).Label, picker.Open)
	if !picker.Open {
		return
	}
	count := e.GraphicChoiceCount()
	rows := graphicMenuRows(layout, menu, count)
	first := min(picker.First, count-rows)
	for row := range rows {
		index := first + row
		theme.DrawDropdownOption(screen, w.Face.Source, menu, row, e.GraphicChoice(index).Label, index == picker.Active)
	}
}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
	PrepareChange func(string) (string, bool)
}
