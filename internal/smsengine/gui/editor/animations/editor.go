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

// NewAnimation requires an explicit selection in the bottom sprite list.
// A new sequence starts with eight-tick holds regardless of the current timeline.
func (w Editor) NewAnimation() (actor.Animation, error) {
	entry := actor.Animation{Name: "New animation", Loop: true, Frames: w.sourceFrames(8)}
	if len(entry.Frames) == 0 {
		if len(w.State.Library.Sprites) == 0 {
			return entry, fmt.Errorf("Create a sprite first")
		}
		return entry, fmt.Errorf("Select sprites below first")
	}
	return entry, entry.CheckSequence()
}

// RevealAnimation opens the new sequence even if the tree was filtered or collapsed.
func (w Editor) RevealAnimation() {
	e := w.State
	e.Track.Closed = false
	b := &e.Browsers[actorview.Animation]
	b.Query = ""
	b.Reveal = true
	e.Inspectors[actorview.Animation].ShowAnimations()
	if a := e.SelectedAnimation(); a != nil {
		delete(e.Track.Folded, a.Set)
		if a.Direction != "" {
			delete(e.Track.Folded, "action/"+a.Set+"/"+strings.TrimSpace(strings.TrimSuffix(a.Name, a.Direction)))
		}
	}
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
		w.addAnimation(entry)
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
		e.Frame = 0
		e.SeekPreview(0)
		e.Changed()
	}
}

// Quick creation, generation and copying open the new sequence as one edit.
func (w Editor) addAnimation(entry actor.Animation) {
	e := w.State
	entry.ID = actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
	e.Animation = len(e.Library.Animations)
	e.Library.Animations = append(e.Library.Animations, entry)
	w.RevealAnimation()
	e.Track.Offset = 0
	w.focus(0)
	e.Changed()
}

func (w Editor) Handle(cursor image.Point, l actorview.Layout, clicked bool) {
	if !clicked {
		return
	}
	action := l.ActionAt(cursor)
	if w.disabledReason(action) != "" {
		return
	}
	if action == "generate" {
		w.openGenerator()
		return
	}
	w.command(action)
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
		items := w.selected()
		remaining := actor.MaxTicks - int(a.Duration())
		for _, i := range items {
			remaining += int(a.Frames[i].Ticks)
		}
		limit := remaining / len(items)
		duration, err := strconv.ParseUint(value, 10, 16)
		if err != nil || duration == 0 || int(duration) > limit {
			w.Warn(fmt.Errorf("enter 1–%d ticks per frame", limit))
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
	w.Tools(screen, layout, image.Point{})
	var summary [3]string
	if a != nil {
		w.drawTrack(screen, layout)
		summary[0] = w.Short(a.Name, layout.Right.Dx()-178)
		summary[1] = fmt.Sprintf("%d ticks", a.Frames[e.Frame].Ticks)
	}
	inspector := w.InspectorScreen(screen, layout, summary)
	w.Explore(inspector, layout, image.Point{})
	w.drawControls(screen, inspector, layout)
	if a == nil {
		return
	}
	w.hardware(inspector, layout.Panels[2].Content, layout.Right.Dx())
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

func (w Editor) drawControls(screen, inspector *ebiten.Image, layout actorview.Layout) {
	e := w.State
	a := e.SelectedAnimation()
	for i, button := range layout.View.Controls {
		if a == nil && button.Action != "generate" {
			continue
		}
		label := button.Label
		bounds := layout.ControlBounds(i)
		hint := button.Hint
		reason := w.disabledReason(button.Action)
		if reason != "" {
			hint = label + " · " + reason
		}
		if button.Icon != "" {
			icon := button.Icon
			switch button.Action {
			case "play":
				if e.Playing {
					icon, label = button.ActiveIcon, button.ActiveLabel
				}
				if reason == "" {
					hint = label + " · " + hint
				}
			case "speed":
				if reason == "" {
					hint += " · " + []string{"1×", "2×", "½×"}[e.Track.Speed]
					icon += []string{"", "Fast", "Slow"}[e.Track.Speed]
				}
			}
			state := ui.SelectionState(button.Action == "loop" && a.Loop, ui.Hovered(screen, bounds))
			if reason != "" {
				state = ui.ButtonDisabled
			}
			theme.DrawActionFormat(screen, w.Face.Source, bounds, ui.IconOnly, hint, icon, state)
			continue
		}
		switch button.Action {
		case "offset":
			f := a.Frames[e.Frame]
			label = fmt.Sprintf("Offset %d,%d", f.X, f.Y)
		case "anchor":
			label = anchorName(a.Anchor)
		case "default":
			label = fmt.Sprintf("Default · %d", w.defaultTicks())
		case "duration":
			label = fmt.Sprintf("Duration · %d t", a.Frames[e.Frame].Ticks)
			if n := len(w.selected()); n > 1 {
				label = fmt.Sprintf("Duration · %d selected", n)
			}
		}
		w.DrawControl(inspector, bounds, label, hint, false, reason == "")
	}
}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
}

// disabledReason is shared by the click guard and the floating label.
func (w Editor) disabledReason(action string) string {
	if action == "generate" {
		if len(w.Sources()) == 0 {
			return "Select sprites below first"
		}
		return ""
	}
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return "Create an animation first"
	}
	switch action {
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
	}
	return ""
}
