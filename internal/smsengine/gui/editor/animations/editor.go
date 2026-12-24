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

// NewAnimation prepares the same ordered selection for both Create buttons.
// A new sequence starts with eight-tick holds regardless of the current timeline.
func (w Editor) NewAnimation() (actor.Animation, error) {
	entry := actor.Animation{Name: "New animation", Loop: true, Frames: w.sourceFrames(8)}
	if len(entry.Frames) == 0 {
		if len(w.State.Library.Sprites) == 0 {
			return entry, fmt.Errorf("Create a sprite first")
		}
		return entry, fmt.Errorf("Choose a sprite in the Sprites tab first")
	}
	return entry, entry.CheckSequence()
}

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
			entry = a.Clone()
			entry.Name += " copy"
		} else {
			var err error
			entry, err = w.NewAnimation()
			if err != nil {
				w.Warn(err)
				return
			}
		}
		entry.ID = actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
		e.Library.Animations = append(e.Library.Animations, entry)
		e.Animation = len(e.Library.Animations) - 1

		e.Track.Event, e.Track.AllEvents = 0, false
		e.Track.Selection.Items = nil
		e.Track.Offset = 0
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

		e.Track.Event, e.Track.AllEvents = 0, false
		e.Track.Selection.Items = nil
		e.Track.Offset = 0
		e.Frame, e.PreviewTicks, e.Playing = 0, 0, false
		e.Changed()
	}
}

func (w Editor) Handle(cursor image.Point, l actorview.Layout, clicked bool) {
	if !clicked {
		return
	}
	action := l.ActionAt(cursor)
	if action == "add" || action == "replace_frame" {
		return
	}
	if w.disabledReason(action) == "" {
		w.command(action)
	}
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
	w.command(action)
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
		if button.Action == "add" && reason == "" {
			hint = fmt.Sprintf("Append %s · %d ticks each", actorview.Count(len(w.Sources()), "sprite"), w.defaultTicks())
			if len(w.Sources()) == 1 {
				hint = fmt.Sprintf("Append %s · %d ticks", e.FrameSource().Name, w.defaultTicks())
			}
		}
		if a := e.SelectedAnimation(); a != nil && button.Action == "replace_frame" && len(w.selected()) > 1 {
			label = fmt.Sprintf("Replace %d frames", len(w.selected()))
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
		if err != nil || duration == 0 {
			return false
		}
		total := int(a.Duration())
		for _, i := range w.selected() {
			total += int(duration) - int(a.Frames[i].Ticks)
		}
		if total > actor.MaxTicks {
			return false
		}
		w.modify(func(f *actor.Frame) { f.Ticks = uint16(duration) })
		return true
	default:
		return w.finishProperty(field, value)
	}
	e.Changed()
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	e := w.State
	a := e.SelectedAnimation()
	w.Explore(screen, layout, image.Point{})
	w.Tools(screen, layout, image.Point{})
	w.drawTrack(screen, layout)
	var summary [3]string
	if a != nil {
		summary[0] = w.Short(a.Name, layout.Right.Dx()-178)
		summary[1] = fmt.Sprintf("%d ticks", a.Frames[e.Frame].Ticks)
	}
	inspector := w.InspectorScreen(screen, layout, summary)
	if a != nil {
		w.hardware(inspector, layout.Panels[2].Content)
		r := layout.Panels[0].Content
		if !r.Empty() {
			w.Label(inspector, w.Short(a.Name+" · "+setName(a.Set), r.Dx()), r.Min.X, r.Min.Y, theme.Text)
			mode := "Once"
			if a.Loop {
				mode = "Loop"
			}
			text := fmt.Sprintf("%d frames · %d ticks · %s", len(a.Frames), a.Duration(), mode)
			w.Label(inspector, w.Short(text, r.Dx()), r.Min.X, r.Min.Y+24, theme.SecondaryText)
			ui.Hint(inspector, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+46), a.Name+" · "+setName(a.Set)+" · "+text)
		}
		r = layout.Panels[1].Content
		if !r.Empty() && layout.Right.Dy() >= 300 {
			sp, _ := e.Library.Sprite(a.Frames[e.Frame].Sprite)
			text := fmt.Sprintf("%d · %s", e.Frame+1, sp.Name)
			start := a.Start(e.Frame)
			end := start + int(a.Frames[e.Frame].Ticks)
			for _, event := range a.Events {
				if tick := a.EventTick(event); tick >= start && tick < end {
					text += " · " + event.Name
				}
			}
			w.Label(inspector, w.Short(text, r.Dx()), r.Min.X, r.Min.Y+38, theme.Text)
			ui.Hint(inspector, image.Rect(r.Min.X, r.Min.Y+36, r.Max.X, r.Min.Y+62), text)
		}
	}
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
		target := screen
		if button.Action == "offset" || button.Action == "reset" || button.Action == "anchor" || button.Action == "default" {
			target = inspector
			if a != nil {
				switch button.Action {
				case "offset":
					f := a.Frames[e.Frame]
					label = fmt.Sprintf("Offset %d,%d", f.X, f.Y)
				case "anchor":
					label = anchorName(a.Anchor)
				case "default":
					label = fmt.Sprintf("Default · %d", w.defaultTicks())
				}
			}
		}
		if button.Action == "duration" {
			target = inspector
			if a != nil {
				label = fmt.Sprintf("Duration · %d t", a.Frames[e.Frame].Ticks)
				if n := len(w.selected()); n > 1 {
					label = fmt.Sprintf("Duration · %d selected", n)
				}
			}
		}
		if button.Action == "speed" {
			label = []string{"1×", "2×", "½×"}[e.Track.Speed]
		}
		w.DrawControl(target, layout.ControlBounds(i), label, hint, button.Action == "loop" && a != nil && a.Loop, reason == "")
	}
	if a == nil {
		return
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
	w.drawPose(canvas, anchor, zoom)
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
		case len(w.Sources()) == 0:
			return "Select a sprite first"
		case len(a.Frames)+len(w.Sources()) > actor.MaxFrames:
			return "An animation can have at most 127 frames"
		case int(a.Duration())+int(w.defaultTicks())*len(w.Sources()) > actor.MaxTicks:
			return fmt.Sprintf("Shorten the animation to make room for %d ticks", int(w.defaultTicks())*len(w.Sources()))
		}
	case "remove":
		if len(a.Frames) <= len(w.selected()) {
			return "Keep at least one frame"
		}
	case "earlier":
		if w.selected()[0] == 0 {
			return "Already the first frame"
		}
	case "later":
		if slices.Max(w.selected())+1 >= len(a.Frames) {
			return "Already the last frame"
		}
	case "replace_frame":
		sprite := e.FrameSource()
		if sprite == nil || len(w.Sources()) == 0 {
			return "Select a sprite first"
		}
		if len(w.selected()) == 1 && a.Frames[e.Frame].Sprite == w.Sources()[0].Sprite {
			return "This frame already uses " + sprite.Name
		}
	}
	return ""
}
