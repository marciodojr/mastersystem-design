package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

func (w *workspace) editEntityLibrary(action int) {
	e := &w.actors
	entity := e.selectedDefinition()
	switch action {
	case 0, 1:
		id := nextAssetID("entity", func(id string) bool { _, ok := e.library.Entity(id); return ok })
		result := actor.Definition{ID: id, Name: "New pickup", Kind: actor.Pickup, Hitbox: actor.Hitbox{Width: 8, Height: 8}, Pickup: &actor.Collection{Effect: actor.Coin, Value: 1}}
		if action == 1 && entity != nil {
			result = *entity
			result.ID = id
			result.Name += " copy"
			if entity.Pickup != nil {
				options := *entity.Pickup
				result.Pickup = &options
			}
		}
		e.library.Entities = append(e.library.Entities, result)
		e.entity = len(e.library.Entities) - 1
		e.listOffset = max(0, e.entity-actorListHeight(w.actorLayout())+1)
		e.changed()
	case 2:
		if entity != nil {
			e.field = "entity name"
			e.input = entity.Name
		}
	case 3:
		if entity == nil {
			return
		}
		for _, placement := range w.room.Placements {
			if placement.DefinitionID == entity.ID {
				w.warn(fmt.Errorf("entity %q is used by map placement %q", entity.ID, placement.ID))
				return
			}
		}
		w.room.forgetDefinitionHistory(entity.ID)
		e.library.Entities = slices.Delete(e.library.Entities, e.entity, e.entity+1)
		e.entity = max(0, min(e.entity, len(e.library.Entities)-1))
		e.listOffset = min(e.listOffset, e.entity)
		e.changed()
	}
}

func (w *workspace) clickEntityFields(cursor image.Point, layout actorLayout) {
	e := &w.actors
	entity := e.selectedDefinition()
	if entity == nil {
		return
	}
	r := layout.right
	switch {
	case cursor.In(actorPanelButton(r, 40, 0, 1)):
		for _, placement := range w.room.Placements {
			if placement.DefinitionID == entity.ID {
				w.warn(fmt.Errorf("remove or reassign placement %q before changing this entity kind", placement.ID))
				return
			}
		}
		w.room.forgetDefinitionHistory(entity.ID)
		if entity.Kind == actor.Player {
			entity.Kind = actor.Pickup
			entity.Pickup = &actor.Collection{Effect: actor.Coin, Value: 1}
		} else {
			entity.Kind = actor.Player
			entity.Pickup = nil
		}
		e.changed()
	case cursor.In(actorPanelButton(r, entityFieldsTop, 0, 1)):
		box := entity.Hitbox
		e.field = "entity hitbox"
		e.input = fmt.Sprintf("%d %d %d %d", box.X, box.Y, box.Width, box.Height)
	case entity.Pickup != nil && cursor.In(actorPanelButton(r, entityFieldsTop+38, 0, 1)):
		if entity.Pickup.Effect == actor.Coin {
			entity.Pickup.Effect = actor.Score
		} else {
			entity.Pickup.Effect = actor.Coin
		}
		e.changed()
	case entity.Pickup != nil && cursor.In(actorPanelButton(r, entityFieldsTop+76, 0, 1)):
		e.field = "entity effect value"
		e.input = strconv.Itoa(int(entity.Pickup.Value))
	}
}

func (w *workspace) finishEntityField(field, value string) bool {
	e := &w.actors
	entity := e.selectedDefinition()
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
	e.changed()
	return true
}

func (w *workspace) drawEntityFields(screen *ebiten.Image, layout actorLayout) {
	entity := w.actors.selectedDefinition()
	if entity == nil {
		return
	}
	r := layout.right
	w.label(screen, "Entity properties", r.Min.X+ui.PanelPadding, r.Min.Y+ui.PanelPadding, theme.Text)
	w.button(screen, actorPanelButton(r, 40, 0, 1), "Kind: "+entity.Kind, false)
	defer w.drawEntityGraphicPicker(screen, layout, *entity)
	box := entity.Hitbox
	w.button(screen, actorPanelButton(r, entityFieldsTop, 0, 1), fmt.Sprintf("Hitbox %d×%d", box.Width, box.Height), false)
	if entity.Pickup != nil {
		w.button(screen, actorPanelButton(r, entityFieldsTop+38, 0, 1), "Effect: "+entity.Pickup.Effect, false)
		w.button(screen, actorPanelButton(r, entityFieldsTop+76, 0, 1), fmt.Sprintf("Value: %d", entity.Pickup.Value), false)
	}
	w.label(screen, w.short(entity.ID, 192), r.Min.X+ui.PanelPadding, r.Min.Y+entityFieldsTop+114, theme.SecondaryText)
	canvas := screen.SubImage(layout.canvas).(*ebiten.Image)
	canvas.Fill(color.RGBA{R: 29, G: 36, B: 48, A: 255})
	zoom := w.actors.entityPreviewZoom()
	origin, bars := w.actorViewport(layout.canvas, zoom)
	defer drawActorScrollbars(screen, bars)
	if !w.actors.entityGridHidden {
		drawActorGrid(canvas, layout.canvas, origin, zoom)
	}
	if graphic, ok := w.actors.library.Graphic(*entity, w.actors.previewTicks); ok {
		sprite := graphic
		graphics, _ := w.tiles.Snapshot()
		top := origin.Sub(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
		drawSpriteComposition(canvas, top, zoom, sprite, graphics, w.spritePalette(graphics), -1)
	}
	vector.StrokeRect(canvas, float32(origin.X+box.X*zoom), float32(origin.Y+box.Y*zoom),
		float32(box.Width*zoom), float32(box.Height*zoom), 2, theme.Warning, false)
}
