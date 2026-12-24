package animations

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func marker(l actorview.Layout, tick int) image.Rectangle {
	x := l.Timeline.X(tick)
	return image.Rect(x-3, l.Markers.Min.Y, x+9, l.Markers.Max.Y)
}

func (w Editor) markers(s *ebiten.Image, l actorview.Layout) {
	e := w.State
	t := &e.Track
	a := e.SelectedAnimation()
	ui.FillRect(s, l.Markers, theme.Canvas)
	if len(a.Events) == 0 {
		theme.DrawCaption(s, w.Face.Source, l.Markers.Add(image.Pt(6, 0)), "+ Event   ·   Click for a tick or Shift-click for a frame")
	}
	ui.Hint(s, l.Markers, "Add event · Shift for frame anchor")
	for i, v := range a.Events {
		tick := a.EventTick(v)
		if t.Drag.Kind == "event" && t.Drag.Index == i && t.Drag.Moved {
			tick = t.Drag.Target
		}
		r := marker(l, tick)
		if !r.Overlaps(l.Markers) {
			continue
		}
		tint := theme.Caution
		label := fmt.Sprintf("T%d", tick)
		if v.Frame > 0 {
			tint = theme.Success
			label = fmt.Sprintf("F%d", v.Frame)
		}
		if t.Event == i+1 || t.AllEvents && t.Event > 0 {
			tint = theme.Focus
		}
		ui.FillRect(s, r.Inset(3), tint)
		right := min(l.Markers.Max.X, r.Max.X+146)
		for _, other := range a.Events {
			if n := a.EventTick(other); n > tick {
				right = min(right, l.Timeline.X(n)-5)
			}
		}
		if right-r.Max.X > 26 {
			theme.DrawCaption(s, w.Face.Source, image.Rect(r.Max.X, r.Min.Y, right, r.Max.Y), label+" "+v.Name)
		}
		ui.Hint(s, r, label+" · "+v.Name+" "+v.Value+" · Enter to edit · Ctrl+D to duplicate · Delete")
	}
}

func (w Editor) eventInput(l actorview.Layout, p image.Point) bool {
	e := w.State
	t := &e.Track
	a := e.SelectedAnimation()
	in := w.Events
	if in.Left.Clicked {
		t.AllEvents = false
		if !p.In(l.Markers) {
			t.Event = 0
			return false
		}
		e.Playing = false
		tick := l.Timeline.Tick(p.X)
		for j := range a.Events {
			i := (j + t.Event) % len(a.Events)
			v := a.Events[i]
			if p.In(marker(l, a.EventTick(v))) && !in.Primary {
				t.Event = i + 1
				e.PreviewTicks = uint32(a.EventTick(v))
				w.follow()
				t.Drag = interaction.TrackDrag{Kind: "event", Start: p, Index: i, Target: a.EventTick(v)}
				return true
			}
		}
		v := actor.Event{Tick: uint16(tick)}
		if in.Shift {
			v.Frame = a.IndexAt(uint32(tick)) + 1
			v.Tick = 0
		}
		t.Event = 0
		t.Draft = actorview.GenerationDraft{Kind: "event", Event: v}
		t.Draft.Name.Focus("")
		return true
	}
	if in.Pressed("animation.paste") && len(t.EventCopy) > 0 {
		for _, v := range t.EventCopy {
			if v.Frame > 0 {
				v.Frame = min(v.Frame, len(a.Frames))
			} else {
				v.Tick = min(v.Tick, uint16(a.Duration()-1))
			}
			a.Events = append(a.Events, v)
		}
		t.Event = len(a.Events)
		t.AllEvents = false
		e.Changed()
		return true
	}
	if t.Event < 1 || t.Event > len(a.Events) {
		return false
	}
	i := t.Event - 1
	switch {
	case in.Pressed("animation.all"):
		t.AllEvents = true
	case in.Pressed("animation.copy"), in.Pressed("animation.cut"):
		t.EventCopy = []actor.Event{a.Events[i]}
		if t.AllEvents {
			t.EventCopy = slices.Clone(a.Events)
		}
		if in.Pressed("animation.cut") {
			if t.AllEvents {
				a.Events = nil
			} else {
				a.Events = slices.Delete(a.Events, i, i+1)
			}
			t.Event = 0
			t.AllEvents = false
			e.Changed()
		}
	case in.Pressed("confirm"):
		t.Draft = actorview.GenerationDraft{Kind: "event", Event: a.Events[i]}
	case in.Pressed("animation.remove"):
		if t.AllEvents {
			a.Events = nil
		} else {
			a.Events = slices.Delete(a.Events, i, i+1)
		}
		t.AllEvents = false
		if len(a.Events) == 0 {
			a.Events = nil
		}
		t.Event = 0
		e.Changed()
	case in.Pressed("animation.duplicate"):
		if t.AllEvents {
			a.Events = append(a.Events, a.Events...)
			t.AllEvents = false
			t.Event = len(a.Events)
			e.Changed()
			return true
		}
		v := a.Events[i]
		if v.Frame > 0 {
			v.Frame = min(v.Frame+1, len(a.Frames))
		} else {
			v.Tick = min(v.Tick+1, uint16(a.Duration()-1))
		}
		a.Events = append(a.Events, v)
		t.Event = len(a.Events)
		e.Changed()
	default:
		return false
	}
	return true
}

func (w Editor) moveEvent(i, tick int) {
	e := w.State
	a := e.SelectedAnimation()
	v := a.Events[i]
	if v.Frame > 0 {
		v.Frame = a.IndexAt(uint32(tick)) + 1
	} else {
		v.Tick = uint16(tick)
	}
	if a.Events[i] != v {
		a.Events[i] = v
		e.Changed()
	}
	e.PreviewTicks = uint32(a.EventTick(v))
	w.follow()
}

func (w Editor) eventDialog(s *ebiten.Image, size image.Point) {
	e := w.State
	t := &e.Track
	d := &t.Draft
	a := e.SelectedAnimation()
	v := &d.Event
	box := ui.LayoutDialog(size, 520, 158)
	b := box.Body
	in := w.Events
	p := w.Cursor
	click := s == nil && in.Left.Clicked
	if s != nil {
		theme.DrawDialog(s, w.Face.Source, box, "Animation event · Editor only", "Apply")
	}
	for i, c := range actorview.AnimationView.Eventfields {
		r := dialogCell(b, i, 0, 1)
		if c.Action == "binding" {
			label := fmt.Sprintf("Animation tick %d", v.Tick)
			if v.Frame > 0 {
				label = fmt.Sprintf("Frame %d · follows pose", v.Frame)
			}
			if s != nil {
				w.DrawControl(s, r, label, c.Hint, false, true)
			} else if click && p.In(r) {
				if v.Frame > 0 {
					v.Tick = uint16(a.EventTick(*v))
					v.Frame = 0
				} else {
					v.Frame = a.IndexAt(uint32(v.Tick)) + 1
					v.Tick = 0
				}
			}
			continue
		}
		field, value := &d.Name, &v.Name
		if c.Action == "parameter" {
			field, value = &d.Ticks, &v.Value
		}
		if s != nil {
			theme.DrawTextInput(s, w.Face.Source, r, *field, *value, c.Label, true)
			ui.Hint(s, r, c.Hint)
		} else if click && !p.In(r) {
			field.Blur()
		} else if click || field.Focused() {
			*value, _ = ui.EditTextInput(w.Face.Source, field, in, r, p, click, *value, 96, nil)
		}
	}
	if s != nil {
		w.Label(s, d.Problem, b.Min.X, b.Min.Y+118, theme.Warning)
		return
	}
	if box.Action(in, p, click) != ui.DialogConfirm {
		return
	}
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" {
		d.Problem = "Enter an event name"
		return
	}
	if t.Event == 0 {
		a.Events = append(a.Events, *v)
		t.Event = len(a.Events)
		e.Changed()
	} else if a.Events[t.Event-1] != *v {
		a.Events[t.Event-1] = *v
		e.Changed()
	}
	e.PreviewTicks = uint32(a.EventTick(*v))
	w.follow()
	*d = actorview.GenerationDraft{}
}
