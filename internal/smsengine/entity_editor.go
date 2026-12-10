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
	case cursor.In(actorButton(r, 8, 40, 192)):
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
	case cursor.In(actorButton(r, 8, 78, 192)):
		e.field = "entity sprite"
		e.input = entity.Sprite
	case cursor.In(actorButton(r, 8, 116, 192)):
		index := slices.IndexFunc(e.library.Sprites, func(s actor.Sprite) bool { return s.ID == entity.Sprite })
		index++
		entity.Sprite = ""
		entity.Animation = ""
		if index < len(e.library.Sprites) {
			entity.Sprite = e.library.Sprites[index].ID
		}
		e.changed()
	case cursor.In(actorButton(r, 8, 154, 192)):
		box := entity.Hitbox
		e.field = "entity hitbox"
		e.input = fmt.Sprintf("%d %d %d %d", box.X, box.Y, box.Width, box.Height)
	case entity.Pickup != nil && cursor.In(actorButton(r, 8, 192, 192)):
		if entity.Pickup.Effect == actor.Coin {
			entity.Pickup.Effect = actor.Score
		} else {
			entity.Pickup.Effect = actor.Coin
		}
		e.changed()
	case cursor.In(actorButton(r, 8, 268, 192)):
		e.field = "entity animation"
		e.input = entity.Animation
	case cursor.In(actorButton(r, 8, 306, 192)):
		index := slices.IndexFunc(e.library.Animations, func(a actor.Animation) bool { return a.ID == entity.Animation }) + 1
		entity.Animation = ""
		if index < len(e.library.Animations) {
			entity.Animation = e.library.Animations[index].ID
			entity.Sprite = ""
		}
		e.previewTicks = 0
		e.changed()
	case entity.Pickup != nil && cursor.In(actorButton(r, 8, 230, 192)):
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
	case "entity animation":
		if _, ok := e.library.Animation(value); value != "" && !ok {
			return false
		}
		entity.Animation = value
		if value != "" {
			entity.Sprite = ""
		}
		e.previewTicks = 0
	case "entity sprite":
		if _, ok := e.library.Sprite(value); value != "" && !ok {
			return false
		}
		entity.Sprite = value
		if value != "" {
			entity.Animation = ""
		}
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
	w.label(screen, "Entity properties", r.Min.X+8, r.Min.Y+8, ink)
	w.button(screen, actorButton(r, 8, 40, 192), "Kind: "+entity.Kind, false)
	name := "No sprite"
	sprite, found := w.actors.library.Sprite(entity.Sprite)
	if found {
		name = sprite.Name
	}
	w.button(screen, actorButton(r, 8, 78, 192), w.short(name, 170), false)
	w.button(screen, actorButton(r, 8, 116, 192), "Next sprite", false)
	box := entity.Hitbox
	w.button(screen, actorButton(r, 8, 154, 192), fmt.Sprintf("Hitbox %d×%d", box.Width, box.Height), false)
	if entity.Pickup != nil {
		w.button(screen, actorButton(r, 8, 192, 192), "Effect: "+entity.Pickup.Effect, false)
		w.button(screen, actorButton(r, 8, 230, 192), fmt.Sprintf("Value: %d", entity.Pickup.Value), false)
	}
	w.button(screen, actorButton(r, 8, 268, 192), w.short("Animation: "+entity.Animation, 170), false)
	w.button(screen, actorButton(r, 8, 306, 192), "Next animation", false)
	w.label(screen, w.short(entity.ID, 192), r.Min.X+8, r.Min.Y+346, muted)
	canvas := screen.SubImage(layout.canvas).(*ebiten.Image)
	canvas.Fill(color.RGBA{R: 29, G: 36, B: 48, A: 255})
	origin := layout.canvas.Min.Add(layout.canvas.Size().Div(2))
	const zoom = 4
	if graphic, ok := w.actors.library.Graphic(*entity, w.actors.previewTicks); ok {
		sprite = graphic
		graphics, _ := w.tiles.Snapshot()
		top := origin.Sub(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
		drawSpriteComposition(canvas, top, zoom, sprite, graphics, w.spritePalette(graphics), -1)
	}
	vector.StrokeRect(canvas, float32(origin.X+box.X*zoom), float32(origin.Y+box.Y*zoom),
		float32(box.Width*zoom), float32(box.Height*zoom), 2, warning, false)
	w.label(screen, "Collision outline", layout.canvas.Min.X, 19, muted)
}
