package entities

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) EditLibrary(action string) {
	e := w.State
	entity := e.SelectedDefinition()
	switch action {
	case "create", "copy":
		if len(e.Library.Entities) >= 255 || action == "copy" && entity == nil {
			return
		}
		id := actorview.NextID("entity", func(id string) bool {
			_, live := e.Library.Entity(id)
			_, saved := e.Saved.Entity(id)
			return live || saved
		})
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
		e.Changed()
	}
}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
	PrepareChange func(string) (string, bool)
}

func (w Editor) Handle(cursor image.Point, l actorview.Layout, clicked bool) {
	if !clicked {
		return
	}
	e := w.State
	d := e.SelectedDefinition()
	if d == nil {
		return
	}
	if w.tools(nil, l, cursor) {
		return
	}
	if cursor.In(l.Canvas.Viewport) {
		if e.EditHitbox && !w.Events.Space {
			box, handle := w.boxBounds(l)
			if cursor.In(box) || cursor.In(handle) {
				e.HitDrag = &actorview.HitboxDrag{Start: cursor, Box: d.Hitbox, Resize: cursor.In(handle)}
			}
		}
		return
	}
	key := l.ActionAt(cursor)
	switch key {
	case "kind", "effect":
		left, right := choices(l.EntityControl(key))
		if !cursor.In(left) && !cursor.In(right) {
			return
		}
		first := cursor.In(left)
		if key == "kind" {
			if first == (d.Kind == actor.Player) {
				return
			}
			if placement, used := w.PrepareChange(d.ID); used {
				w.Warn(fmt.Errorf("remove or reassign placement %q before changing this entity kind", placement))
				return
			}
			if first {
				d.Kind, d.Pickup = actor.Player, nil
			} else {
				d.Kind, d.Pickup = actor.Pickup, &actor.Collection{Effect: actor.Coin, Value: 1}
			}
		} else {
			if d.Pickup == nil || first == (d.Pickup.Effect == actor.Score) {
				return
			}
			d.Pickup.Effect = actor.Coin
			if first {
				d.Pickup.Effect = actor.Score
			}
		}
		e.Changed()
	case "x", "y", "width", "height", "value":
		e.Field = "entity " + key
		e.Input = strconv.Itoa(number(key, d, d.Hitbox))
	}
}

func number(key string, d *actor.Definition, box actor.Hitbox) int {
	switch key {
	case "x":
		return box.X
	case "y":
		return box.Y
	case "width":
		return box.Width
	case "height":
		return box.Height
	}
	return int(d.Pickup.Value)
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	d := e.SelectedDefinition()
	if d == nil {
		return false
	}
	switch field {
	case "entity name":
		if value == "" {
			return false
		}
		if d.Name == value {
			return true
		}
		d.Name = value
	case "entity value":
		n, err := strconv.ParseUint(value, 10, 16)
		if err != nil || d.Pickup == nil {
			return false
		}
		if d.Pickup.Value == uint16(n) {
			return true
		}
		d.Pickup.Value = uint16(n)
	default:
		n, err := strconv.Atoi(value)
		if err != nil {
			return false
		}
		box := d.Hitbox
		switch strings.TrimPrefix(field, "entity ") {
		case "x":
			box.X = n
		case "y":
			box.Y = n
		case "width":
			box.Width = n
		case "height":
			box.Height = n
		default:
			return false
		}
		return w.SetHitbox(box)
	}
	e.Changed()
	return true
}

// SetHitbox commits either a numeric edit or one completed gesture.
func (w Editor) SetHitbox(box actor.Hitbox) bool {
	d := w.State.SelectedDefinition()
	if d == nil || !box.Valid() {
		return false
	}
	if d.Hitbox != box {
		d.Hitbox = box
		w.State.Changed()
	}
	return true
}

func (w Editor) Drag(cursor image.Point, viewport image.Rectangle) {
	e := w.State
	drag := e.HitDrag
	d := e.SelectedDefinition()
	if w.Events.Pressed("cancel") || d == nil || !w.Events.Left.Down && !cursor.In(viewport) {
		e.HitDrag = nil
		return
	}
	// Always round relative to the original press, never the previous sample.
	z := e.EntityPreviewZoom()
	round := func(n int) int {
		if n < 0 {
			return (n - z/2) / z
		}
		return (n + z/2) / z
	}
	delta := cursor.Sub(drag.Start)
	dx, dy := round(delta.X), round(delta.Y)
	b := d.Hitbox
	if drag.Resize {
		b.Width = max(1, min(255, b.Width+dx))
		b.Height = max(1, min(255, b.Height+dy))
	} else {
		b.X = max(-128, min(127, b.X+dx))
		b.Y = max(-128, min(127, b.Y+dy))
	}
	drag.Box = b
	if !w.Events.Left.Down {
		e.HitDrag = nil
		w.SetHitbox(b)
	}
}

func (w Editor) animation() (actor.Animation, bool) {
	if d := w.State.SelectedDefinition(); d != nil && d.Animation != "" {
		if a, ok := w.State.Library.Animation(d.Animation); ok && len(a.Frames) > 0 {
			return a, true
		}
	}
	return actor.Animation{}, false
}

func (w Editor) Advance() {
	e := w.State
	if !e.EntityPlaying {
		return
	}
	a, ok := w.animation()
	if !ok {
		e.EntityPlaying = false
		return
	}
	e.EntityTicks++
	if e.EntityTicks >= a.Duration() {
		if a.Loop {
			e.EntityTicks = 0
		} else {
			e.EntityTicks = a.Duration() - 1
			e.EntityPlaying = false
		}
	}
}

func (w Editor) tools(screen *ebiten.Image, l actorview.Layout, cursor image.Point) bool {
	e := w.State
	a, animated := w.animation()
	for i, c := range l.View.Tools {
		r := l.EntityTool(i)
		if screen == nil && !cursor.In(r) {
			continue
		}
		format, selected, enabled := ui.IconOnly, false, e.SelectedDefinition() != nil
		hint, icon := c.Hint, c.Icon
		switch c.Action {
		case "preview", "hitbox":
			format = ui.IconName
			selected = e.EditHitbox == (c.Action == "hitbox")
		case "center":
		default:
			enabled = animated && !e.EditHitbox
			if !animated {
				hint = "Choose an animation in Graphic"
			} else if e.EditHitbox {
				hint = "Return to Preview to play the animation"
			} else if c.Action == "play" {
				hint = c.Label
				if e.EntityPlaying {
					hint, icon = c.ActiveLabel, c.ActiveIcon
				}
			}
		}
		if screen != nil {
			state := ui.SelectionState(selected, ui.Hovered(screen, r))
			if !enabled {
				state = ui.ButtonDisabled
			}
			theme.DrawActionFormat(screen, w.Face.Source, r, format, c.Label, icon, state)
			ui.Hint(screen, r, hint)
			continue
		}
		if !enabled {
			return true
		}
		switch c.Action {
		case "preview":
			e.EditHitbox = false
		case "hitbox":
			e.EditHitbox, e.EntityPlaying = true, false
			e.Inspectors[actorview.Entity].ShowHitbox()
		case "center":
			e.EntityPan = image.Point{}
		case "play":
			if !a.Loop && e.EntityTicks+1 >= a.Duration() {
				e.EntityTicks = 0
			}
			e.EntityPlaying = !e.EntityPlaying
		case "previous", "next":
			i := a.IndexAt(e.EntityTicks)
			if c.Action == "previous" {
				i--
			} else {
				i++
			}
			if a.Loop {
				i = (i + len(a.Frames)) % len(a.Frames)
			}
			e.EntityTicks = uint32(a.Start(max(0, min(len(a.Frames)-1, i))))
			e.EntityPlaying = false
		}
		return true
	}
	return false
}
