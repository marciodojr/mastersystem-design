package animations

import (
	"fmt"
	"image"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) LayoutTrack(l *actorview.Layout) {
	e := w.State
	t := &e.Track
	r := l.Strip
	rulerY := r.Min.Y + ui.IconOnlyButtonSize + ui.ToolbarButtonGap
	l.Ruler = image.Rect(r.Min.X, rulerY, r.Max.X, rulerY+22)
	l.Markers = image.Rect(r.Min.X, r.Max.Y-32, r.Max.X, r.Max.Y-10)
	if t.Scale == 0 {
		t.Scale = 20
	}
	v := interaction.Timeline{Track: image.Rect(r.Min.X, l.Ruler.Max.Y, r.Max.X, l.Markers.Min.Y), Scale: t.Scale, Scroll: t.Offset, Stops: []int{0}}
	if a := e.SelectedAnimation(); a != nil {
		for _, f := range a.Frames {
			v.Stops = append(v.Stops, v.End()+int(f.Ticks))
		}
		// A ruler seek targets a tick. Revealing the whole block can move
		// the ruler under a stationary pointer before the button is released.
		reveal := e.RevealFrame && e.Frame < len(a.Frames)
		if reveal {
			e.RevealFrame = false
			if e.PreviewTicks == 0 {
				v.Scroll = v.Reveal(e.Frame)
			}
		}
		if e.Playing || (reveal && e.PreviewTicks != 0) {
			x := v.X(int(e.PreviewTicks))
			if x < v.Track.Min.X || x >= v.Track.Max.X {
				v.Scroll += x - v.Track.Min.X
			}
		}
	}
	v.Scroll = min(v.Limit(), max(0, v.Scroll))
	t.Offset = v.Scroll
	l.Timeline = v
	l.TrackBar = ui.LayoutScrollbar(image.Rect(r.Min.X, r.Max.Y-9, r.Max.X, r.Max.Y), false, r.Dx(), v.Limit(), v.Scroll)
}

func (w Editor) Advance() {
	e := w.State
	if !e.Playing {
		return
	}
	a := e.SelectedAnimation()
	if a == nil || a.Duration() == 0 {
		e.Playing = false
		return
	}
	t := &e.Track
	t.Fraction += []int{2, 4, 1}[t.Speed]
	e.PreviewTicks += uint32(t.Fraction / 2)
	t.Fraction %= 2
	if !a.Loop && e.PreviewTicks >= a.Duration() {
		e.SeekPreview(a.Duration() - 1)
		t.Finished = true
	}
	if a.Loop {
		e.PreviewTicks %= a.Duration()
	}
	w.follow()
}

func (w Editor) follow() {
	e := w.State
	i := e.SelectedAnimation().IndexAt(e.PreviewTicks)
	if i >= 0 && e.Frame != i {
		e.Frame = i
		e.RevealFrame = true
		e.Track.Selection.Pick(i, false, false)
	}
}

func (w Editor) selected() []int {
	e := w.State
	items := e.Track.Selection.Items
	if len(items) == 0 || !slices.Contains(items, e.Frame) || slices.Max(items) >= len(e.SelectedAnimation().Frames) {
		return []int{e.Frame}
	}
	list := slices.Clone(items)
	slices.Sort(list)
	return list
}

func (w Editor) focus(i int) {
	e := w.State
	e.Track.Event, e.Track.AllEvents = 0, false
	e.SeekPreview(0)
	e.Frame = i
	e.RevealFrame = true
	e.Track.Selection.Pick(i, false, false)
}

func (w Editor) PickSprite(i int, p image.Point) {
	e := w.State
	t := &e.Track
	id := e.Library.Sprites[i].ID
	if w.Events.Shift && len(t.Sources) > 0 && t.SourceAnchor < len(e.Library.Sprites) {
		t.Sources = nil
		for j := min(i, t.SourceAnchor); j <= max(i, t.SourceAnchor); j++ {
			if strings.Contains(strings.ToLower(e.Library.Sprites[j].Name), strings.ToLower(strings.TrimSpace(e.FrameBrowser.Query))) {
				t.Sources = append(t.Sources, e.Library.Sprites[j].ID)
			}
		}
	} else {
		t.SourceAnchor = i
		if w.Events.Primary {
			if j := slices.Index(t.Sources, id); j >= 0 {
				t.Sources = slices.Delete(t.Sources, j, j+1)
				id = ""
				if len(t.Sources) > 0 {
					id = t.Sources[len(t.Sources)-1]
				}
			} else {
				t.Sources = append(t.Sources, id)
			}
		} else if !slices.Contains(t.Sources, id) {
			t.Sources = []string{id}
		}
	}
	e.FrameSourceID = id
	if w.Events.Left.Down && !w.Events.Shift && !w.Events.Primary {
		t.Drag = interaction.TrackDrag{Kind: "source", Start: p, Index: i}
	}
}

func (w Editor) Sources() []actor.Frame {
	return w.sourceFrames(w.defaultTicks())
}

func (w Editor) sourceFrames(ticks uint16) []actor.Frame {
	e := w.State
	ids := e.Track.Sources
	if len(ids) == 0 || !slices.Contains(ids, e.FrameSourceID) {
		return nil
	}
	out := make([]actor.Frame, 0, len(ids))
	for _, id := range ids {
		if _, ok := e.Library.Sprite(id); !ok {
			return nil
		}
		out = append(out, actor.Frame{Sprite: id, Ticks: ticks})
	}
	return out
}

func (w Editor) defaultTicks() uint16 {
	if a := w.State.SelectedAnimation(); a != nil && a.DefaultTicks > 0 {
		return a.DefaultTicks
	}
	return 8
}

func (w Editor) commit(next actor.Animation, i, n int) {
	e := w.State
	a := e.SelectedAnimation()
	next.ClampEvents()
	if err := next.CheckSequence(); err != nil {
		w.Warn(err)
		return
	}
	for _, f := range next.Frames {
		if _, ok := e.Library.Sprite(f.Sprite); !ok {
			w.Warn(fmt.Errorf("missing sprite %s", f.Sprite))
			return
		}
	}
	if reflect.DeepEqual(*a, next) {
		return
	}
	*a = next
	w.focus(min(i, len(a.Frames)-1))
	if n > 1 {
		e.Track.Selection.Pick(i+n-1, false, true)
	}
	e.Changed()
}

func (w Editor) splice(remove []int, at int, insert []actor.Frame, events ...actor.Event) {
	if w.State.SelectedAnimation() == nil {
		return
	}
	next, start, err := w.State.SelectedAnimation().Splice(remove, at, insert)
	if err != nil {
		w.Warn(err)
		return
	}
	if at < 0 {
		start = remove[0]
	}
	if len(events) > 0 {
		next.InsertEvents(start, events)
	}
	w.commit(next, start, len(insert))
}

func (w Editor) modify(fn func(*actor.Frame)) {
	e := w.State
	a := *e.SelectedAnimation()
	a.Frames = slices.Clone(a.Frames)
	items := w.selected()
	for _, i := range items {
		fn(&a.Frames[i])
	}
	w.commit(a, e.Frame, 1)
	e.Track.Selection.Items = items
}

func (w Editor) command(action string) {
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return
	}
	t := &e.Track
	items := w.selected()
	first, last := items[0], items[len(items)-1]
	var frames []actor.Frame
	for _, i := range items {
		frames = append(frames, a.Frames[i])
	}
	switch action {
	case "close_timeline":
		e.Playing = false
		t.Closed = true
		t.Event, t.AllEvents = 0, false
		e.Inspectors[actorview.Animation].ShowAnimations()
	case "play":
		if e.Playing {
			e.Playing = false
			return
		}
		if t.Finished {
			w.focus(0)
		}
		if e.PreviewTicks == 0 {
			e.PreviewTicks = uint32(a.Start(e.Frame))
		}
		t.Selection.Pick(e.Frame, false, false)
		e.Playing = true
	case "speed":
		t.Speed = (t.Speed + 1) % 3
		t.Fraction = 0
	case "loop":
		a.Loop = !a.Loop
		e.Changed()
	case "restart":
		w.focus(0)
	case "last":
		w.focus(len(a.Frames) - 1)
	case "previous":
		w.focus(max(0, e.Frame-1))
	case "next":
		w.focus(min(len(a.Frames)-1, e.Frame+1))
	case "all":
		e.Playing = false
		t.Selection.Pick(0, false, false)
		t.Selection.Pick(len(a.Frames)-1, false, true)
	case "copy", "cut":
		t.EventCopy = nil
		t.Clipboard = frames
		t.ClipboardEvents = a.FrameEvents(items)
		if action == "cut" {
			w.splice(items, -1, nil)
		}
	case "paste":
		if len(t.Clipboard) > 0 {
			w.splice(nil, last+1, t.Clipboard, t.ClipboardEvents...)
		}
	case "duplicate":
		w.splice(nil, last+1, frames, a.FrameEvents(items)...)
	case "remove":
		w.splice(items, -1, nil)
	case "earlier":
		if first > 0 {
			w.splice(items, first-1, frames)
		}
	case "later":
		if last+1 < len(a.Frames) {
			w.splice(items, last+2, frames)
		}
	case "duration":
		e.Field = "frame duration"
		e.Input = fmt.Sprint(a.Frames[e.Frame].Ticks)
		e.Playing = false
	case "offset", "anchor", "default", "reset":
		w.property(action)
	case "closer", "farther":
		if action == "closer" {
			t.Scale = min(128, t.Scale*2)
		} else {
			t.Scale = max(1, t.Scale/2)
		}
		e.RevealFrame = true
	}
}

func (w Editor) TrackInput(l actorview.Layout, p image.Point) bool {
	e := w.State
	t := &e.Track
	d := &t.Drag
	in := w.Events
	v := l.Timeline
	a := e.SelectedAnimation()
	if in.Pressed("cancel") {
		t.Event = 0
		d.Kind = ""
		t.Scroll = ui.CanvasScroll{}
		return true
	}
	if d.Kind != "" {
		d.Move(p)
		if d.Kind == "source" && a == nil {
			if !in.Left.Down {
				if !d.Moved {
					t.Sources = []string{e.FrameSourceID}
				}
				d.Kind = ""
			}
			return true
		}
		if a == nil {
			d.Kind = ""
			return true
		}
		if in.Left.Down && (p.In(v.Track) || p.In(l.Ruler) || p.In(l.Markers)) {
			if p.X < v.Track.Min.X+12 {
				t.Offset -= 10
			} else if p.X >= v.Track.Max.X-12 {
				t.Offset += 10
			}
		}
		switch d.Kind {
		case "source":
			if d.Moved {
				e.Playing = false
			}
		case "event":
			d.Target = v.Tick(p.X)
			if a.Events[d.Index].Frame > 0 {
				d.Target = a.Start(a.IndexAt(uint32(d.Target)))
			}
		case "seek":
			e.SeekPreview(uint32(v.Tick(p.X)))
			w.follow()
		case "resize":
			d.Target = min(actor.MaxTicks, max(1, int(a.Frames[d.Index].Ticks)+int(math.Round(float64(d.Delta.X)/float64(v.Scale)))))
		default:
			d.Target = v.Insert(p.X)
		}
		if !in.Left.Down {
			kind := d.Kind
			d.Kind = ""
			if !d.Moved {
				if kind == "source" {
					t.Sources = []string{e.FrameSourceID}
				}
				if kind == "move" {
					w.focus(d.Index)
				}
				return true
			}
			if kind == "event" {
				w.moveEvent(d.Index, d.Target)
			} else if kind == "align" {
				w.translate(d.Delta.Div(max(1, e.AnimationZoom)))
			} else if kind == "resize" {
				w.modify(func(f *actor.Frame) { f.Ticks = uint16(d.Target) })
			} else if p.In(v.Track) || p.In(l.Ruler) {
				switch kind {
				case "source":
					w.dropSprites(l, p)
				case "move":
					items := w.selected()
					var frames []actor.Frame
					for _, i := range items {
						frames = append(frames, a.Frames[i])
					}
					w.splice(items, d.Target, frames)
				}
			}
		}
		return true
	}
	pt := image.Pt(t.Offset, 0)
	if t.Scroll.Update([2]ui.Scrollbar{l.TrackBar, {}}, &pt, p, in.Left.Clicked, in.Left.Down) {
		t.Offset = pt.X
		return true
	}
	if a == nil {
		return false
	}
	if w.eventInput(l, p) {
		return true
	}
	if len(in.Keys) > 0 {
		for _, action := range []string{"play", "previous", "next", "restart", "last", "remove", "all", "copy", "cut", "paste", "duplicate", "closer", "farther"} {
			if in.Pressed(interaction.Shortcut("animation." + action)) {
				w.command(action)
				return true
			}
		}
	}
	if w.alignInput(l, p) {
		return true
	}
	if !p.In(l.Strip) {
		return false
	}
	if in.WheelY != 0 || in.WheelX != 0 {
		if in.Primary {
			if in.WheelY > 0 {
				w.command("closer")
			} else {
				w.command("farther")
			}
		} else {
			t.Offset -= int(70 * (in.WheelY + in.WheelX))
		}
		return true
	}
	if !in.Left.Clicked {
		return true
	}
	if p.In(l.Ruler) {
		e.SeekPreview(uint32(v.Tick(p.X)))
		w.follow()
		t.Selection.Pick(e.Frame, false, false)
		*d = interaction.TrackDrag{Kind: "seek", Start: p}
		return true
	}
	if p.In(v.Track) {
		i := v.Hit(p.X)
		if i >= len(a.Frames) {
			return true
		}
		e.SeekPreview(0)
		kind := "move"
		if v.Block(i).Max.X-p.X <= min(6, v.Block(i).Dx()/3) {
			kind = "resize"
		}
		if len(t.Selection.Items) == 0 {
			t.Selection.Pick(e.Frame, false, false)
		}
		if in.Shift || in.Primary || !slices.Contains(t.Selection.Items, i) {
			t.Selection.Pick(i, in.Primary, in.Shift)
		}
		if len(t.Selection.Items) == 0 {
			t.Selection.Pick(i, false, false)
		}
		e.Frame = i
		if !slices.Contains(t.Selection.Items, i) {
			e.Frame = t.Selection.Items[len(t.Selection.Items)-1]
		}
		if !in.Shift && !in.Primary {
			*d = interaction.TrackDrag{Kind: kind, Index: i, Start: p, Target: int(a.Frames[i].Ticks)}
		}
		return true
	}
	w.Handle(p, l, true)
	return true
}

func (w Editor) drawTrack(screen *ebiten.Image, l actorview.Layout) {
	e := w.State
	t := &e.Track
	a := e.SelectedAnimation()
	v := l.Timeline
	ui.FillRect(screen, l.Ruler, theme.Canvas)
	ui.FillRect(screen, v.Track, theme.Panel)
	theme.DrawScrollbar(screen, l.TrackBar)
	if a == nil {
		return
	}
	clip := screen.SubImage(l.Strip).(*ebiten.Image)
	w.markers(clip, l)
	theme.DrawTickRuler(clip, w.Face.Source, l.Ruler, v)
	g := w.Graphics()
	palette := w.Palette(g)
	items := w.selected()
	for i, f := range a.Frames {
		r := v.Block(i)
		if !r.Overlaps(v.Track) {
			continue
		}
		theme.DrawTimelineBlock(clip, r, slices.Contains(items, i), i == e.Frame)
		sp, _ := e.Library.Sprite(f.Sprite)
		if r.Dx() >= 32 {
			b := r.Inset(4)
			if r.Dx() >= 94 {
				b.Max.X = b.Min.X + 36
			}
			e.Thumbnail(clip, b, sp, g, palette)
			if r.Dx() >= 94 {
				theme.DrawCaption(clip, w.Face.Source, image.Rect(b.Max.X+4, b.Min.Y, r.Max.X-6, b.Min.Y+24), w.Short(sp.Name, r.Dx()-54))
				w.Label(clip, fmt.Sprintf("%d t", f.Ticks), b.Max.X+4, b.Min.Y+24, theme.SecondaryText)
			}
		}
		if t.Drag.Kind == "" {
			ui.Hint(clip, r, fmt.Sprintf("%d · %s · %d ticks · Drag edge to resize", i+1, sp.Name, f.Ticks))
		}
	}
	tick := int(e.PreviewTicks)
	if tick == 0 && !e.Playing {
		tick = a.Start(e.Frame)
	}
	theme.DrawPlayhead(clip, v, l.Ruler.Min.Y, tick)
	d := t.Drag
	if d.Moved && d.Kind == "source" {
		w.drawSpriteDrop(clip, l, d.Start.Add(d.Delta))
	}
	if d.Moved && (d.Kind == "move" || d.Kind == "resize") {
		x := v.X(v.Stops[min(d.Target, len(v.Stops)-1)])
		if d.Kind == "resize" {
			x = v.X(v.Stops[d.Index] + d.Target)
			w.Label(clip, fmt.Sprintf("%d ticks", d.Target), max(v.Track.Min.X, min(x, v.Track.Max.X-100)), l.Markers.Min.Y, theme.Warning)
		}
		ui.FillRect(clip, image.Rect(x-2, v.Track.Min.Y, x+2, v.Track.Max.Y), theme.Success)
	}
}
