package animations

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
	a := e.SelectedAnimation()
	switch action {
	case "create", "copy":
		sprite := e.SelectedSprite()
		if sprite == nil {
			w.Warn(fmt.Errorf("create a sprite before adding an animation"))
			return
		}
		id := actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
		entry := actor.Animation{ID: id, Name: "New animation", Loop: true, Frames: []actor.Frame{{Sprite: sprite.ID, Ticks: 8}}}
		if action == "copy" && a != nil {
			entry = *a
			entry.ID = id
			entry.Name += " copy"
			entry.Frames = slices.Clone(a.Frames)
		}
		e.Library.Animations = append(e.Library.Animations, entry)
		e.Animation = len(e.Library.Animations) - 1

		e.Frame, e.PreviewTicks, e.Playing = 0, 0, false
		e.Changed()
	case "rename":
		if a != nil {
			e.Field = "animation name"
			e.Input = a.Name
		}
	case "delete":
		if a == nil {
			return
		}
		if err := e.Library.RemoveAnimation(a.ID); err != nil {
			w.Warn(err)
			return
		}
		e.Animation = max(0, min(e.Animation, len(e.Library.Animations)-1))

		e.Frame, e.PreviewTicks, e.Playing = 0, 0, false
		e.Changed()
	}
}

// FrameRow is shared by timeline input, rendering and history reveal.
func FrameRow(l actorview.Layout, index int) image.Rectangle {
	r := l.Panels[2].Content
	if r.Empty() {
		return image.Rectangle{}
	}
	r.Min.Y += index * 32
	r.Max.Y = r.Min.Y + 26
	return r
}

func (w Editor) Handle(cursor image.Point, layout actorview.Layout, clicked bool) {
	if !clicked || !cursor.In(layout.Clip) {
		return
	}
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return
	}
	if timeline := layout.Panels[2].Content; cursor.In(timeline) {
		i := (cursor.Y - timeline.Min.Y) / 32
		if i < len(a.Frames) && cursor.In(FrameRow(layout, i)) {
			e.Frame = i
			e.Playing = false
			e.PreviewTicks = 0
		}
		return
	}
	action := layout.ActionAt(cursor)
	if w.disabledReason(action) != "" {
		return
	}
	switch action {
	case "play":
		e.Playing = !e.Playing
		return
	case "restart":
		e.PreviewTicks = 0
		return
	case "loop":
		a.Loop = !a.Loop
	case "add":
		a.Frames = append(a.Frames, actor.Frame{Sprite: e.SelectedSprite().ID, Ticks: 8})
		e.Frame = len(a.Frames) - 1
	case "remove":
		a.Frames = slices.Delete(a.Frames, e.Frame, e.Frame+1)
		e.Frame = min(e.Frame, len(a.Frames)-1)
	case "duration":
		e.Field = "frame duration"
		e.Input = strconv.Itoa(int(a.Frames[e.Frame].Ticks))
		return
	case "earlier":
		a.Frames[e.Frame], a.Frames[e.Frame-1] = a.Frames[e.Frame-1], a.Frames[e.Frame]
		e.Frame--
	case "later":
		a.Frames[e.Frame], a.Frames[e.Frame+1] = a.Frames[e.Frame+1], a.Frames[e.Frame]
		e.Frame++
	case "cycle_sprite":
		a.Frames[e.Frame].Sprite = w.nextSprite().ID
	default:
		return
	}
	e.PreviewTicks = 0
	e.Inspectors[actorview.Animation].Reveal(layout, FrameRow(layout, e.Frame))
	e.Changed()
}

// The action and its hint must agree, including when wrapping to the first pose.
func (w Editor) nextSprite() actor.Sprite {
	e := w.State
	id := e.SelectedAnimation().Frames[e.Frame].Sprite
	i := slices.IndexFunc(e.Library.Sprites, func(s actor.Sprite) bool { return s.ID == id })
	return e.Library.Sprites[(i+1)%len(e.Library.Sprites)]
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return false
	}
	switch field {
	case "animation name":
		if value == "" {
			return false
		}
		if a.Name == value {
			return true
		}
		a.Name = value
	case "frame duration":
		duration, err := strconv.ParseUint(value, 10, 16)
		if err != nil || duration == 0 || a.Duration()-uint32(a.Frames[e.Frame].Ticks)+uint32(duration) > 65535 {
			return false
		}
		if a.Frames[e.Frame].Ticks == uint16(duration) {
			return true
		}
		a.Frames[e.Frame].Ticks = uint16(duration)
		e.PreviewTicks = 0
	default:
		return false
	}
	e.Changed()
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	e := w.State
	a := e.SelectedAnimation()
	var summary [3]string
	if a != nil {
		summary[0] = "Loop off"
		if a.Loop {
			summary[0] = "Loop on"
		}
		summary[1] = actorview.Count(int(a.Frames[e.Frame].Ticks), "tick")
		summary[2] = fmt.Sprintf("%d of %d", e.Frame+1, len(a.Frames))
	}
	inspector := w.InspectorScreen(screen, layout, summary)
	for i, button := range layout.View.Controls {
		label := button.Label
		if button.Action == "play" && e.Playing {
			label = button.ActiveLabel
		}
		hint := button.Hint
		reason := w.disabledReason(button.Action)
		if reason != "" {
			hint = label + " · " + reason
		} else if button.Action == "add" {
			hint = strings.ReplaceAll(hint, "{sprite}", e.SelectedSprite().Name)
		} else if button.Action == "cycle_sprite" {
			hint = strings.ReplaceAll(hint, "{sprite}", w.nextSprite().Name)
		}
		w.DrawControl(inspector, layout.ControlBounds(i), label, hint, button.Action == "loop" && a != nil && a.Loop, reason == "")
	}
	if a == nil {
		return
	}
	for i, frame := range a.Frames {
		row := FrameRow(layout, i)
		if !row.Overlaps(layout.Clip) {
			continue
		}
		sprite, _ := e.Library.Sprite(frame.Sprite)
		ticks := actorview.Count(int(frame.Ticks), "tick")
		label := fmt.Sprintf("%d  %s · %s", i+1, w.Short(sprite.Name, row.Dx()-130), ticks)
		w.DrawControl(inspector, row, label, fmt.Sprintf("Select frame %d · %s for %s", i+1, sprite.Name, ticks), i == e.Frame, true)
	}
	zoom := e.AnimationZoom
	if zoom == 0 {
		zoom = actorview.DefaultZoom
	}
	anchor, content := w.Viewport(layout.Canvas, zoom)
	defer theme.DrawCanvasScrollbars(screen, content)
	if !e.HideGrid {
		actorview.DrawGrid(canvas, layout.Canvas.Viewport, anchor, zoom)
	}
	id := a.Frames[e.Frame].Sprite
	if e.Playing || e.PreviewTicks != 0 {
		id = a.FrameAt(e.PreviewTicks)
	}
	if sprite, ok := e.Library.Sprite(id); ok {
		graphics := w.Graphics()
		top := anchor.Sub(image.Pt(sprite.OriginX*zoom, sprite.OriginY*zoom))
		w.State.DrawSpriteComposition(canvas, top, zoom, sprite, graphics, w.Palette(graphics), -1)
	}
}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
}

// disabledReason is shared by the click guard and the floating label.
func (w Editor) disabledReason(action string) string {
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return "Create an animation first"
	}
	switch action {
	case "add":
		switch {
		case e.SelectedSprite() == nil:
			return "Select a sprite first"
		case len(a.Frames) >= 127:
			return "An animation can have at most 127 frames"
		case a.Duration()+8 > 65535:
			return "Shorten the animation to make room for 8 ticks"
		}
	case "remove":
		if len(a.Frames) <= 1 {
			return "Keep at least one frame"
		}
	case "earlier":
		if e.Frame == 0 {
			return "Already the first frame"
		}
	case "later":
		if e.Frame+1 >= len(a.Frames) {
			return "Already the last frame"
		}
	case "cycle_sprite":
		if len(e.Library.Sprites) <= 1 {
			return "Create another sprite first"
		}
	}
	return ""
}
