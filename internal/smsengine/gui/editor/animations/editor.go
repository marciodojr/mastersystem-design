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
		var entry actor.Animation
		if action == "copy" {
			if a == nil {
				return
			}
			entry = *a
			entry.Name += " copy"
			entry.Frames = slices.Clone(a.Frames)
		} else {
			sprite := e.FrameSource()
			if sprite == nil {
				w.Warn(fmt.Errorf("select a sprite before adding an animation"))
				return
			}
			entry = actor.Animation{Name: "New animation", Loop: true, Frames: []actor.Frame{{Sprite: sprite.ID, Ticks: 8}}}
		}
		entry.ID = actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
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
	default:
		return
	}
	e.PreviewTicks = 0
	e.Inspectors[actorview.Animation].Reveal(layout, FrameRow(layout, e.Frame))
	e.Changed()
}

// The picker only supplies a visible sprite. Its selection is separate from the edited row.
func (w Editor) frameActionReason(action string, visible bool) string {
	if !visible && w.State.SelectedAnimation() != nil {
		return "Select a visible sprite first"
	}
	return w.disabledReason(action)
}

func (w Editor) EditFrame(action string, visible bool) {
	if w.frameActionReason(action, visible) != "" {
		return
	}
	e := w.State
	a := e.SelectedAnimation()
	switch action {
	case "add":
		a.Frames = append(a.Frames, actor.Frame{Sprite: e.FrameSource().ID, Ticks: 8})
		e.Frame = len(a.Frames) - 1
	case "replace_frame":
		a.Frames[e.Frame].Sprite = e.FrameSource().ID
	default:
		return
	}
	e.Playing, e.PreviewTicks = false, 0
	e.RevealFrame = true
	e.Changed()
}

func (w Editor) DrawFrameActions(screen *ebiten.Image, layout actorview.Layout, visible bool) {
	e := w.State
	frame := ""
	if e.SelectedAnimation() != nil {
		frame = strconv.Itoa(e.Frame + 1)
	}
	for i, button := range layout.View.Controls {
		if button.Action != "add" && button.Action != "replace_frame" {
			continue
		}
		label := strings.TrimSpace(strings.ReplaceAll(button.Label, "{frame}", frame))
		reason := w.frameActionReason(button.Action, visible)
		hint := label + " · " + reason
		if reason == "" {
			hint = strings.NewReplacer("{frame}", frame, "{sprite}", e.FrameSource().Name).Replace(button.Hint)
		}
		w.DrawControl(screen, layout.ControlBounds(i), label, hint, false, reason == "")
	}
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
		if button.Action == "add" || button.Action == "replace_frame" {
			continue
		}
		label := button.Label
		if button.Action == "play" && e.Playing {
			label = button.ActiveLabel
		}
		hint := button.Hint
		reason := w.disabledReason(button.Action)
		if reason != "" {
			hint = label + " · " + reason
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
		case e.FrameSource() == nil:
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
	case "replace_frame":
		sprite := e.FrameSource()
		if sprite == nil {
			return "Select a sprite first"
		}
		if a.Frames[e.Frame].Sprite == sprite.ID {
			return "This frame already uses " + sprite.Name
		}
	}
	return ""
}
