package animations

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

type spriteDrop struct {
	at      int
	targets []int // Empty for insertion.
	frames  []actor.Frame
}

// The border, picker explanation and release use the same targets. The ruler
// always inserts, even when the blocks are too small to aim at their edges.
func (w Editor) planDrop(l actorview.Layout, p image.Point) (spriteDrop, error) {
	a := w.State.SelectedAnimation()
	var d spriteDrop
	var replace bool
	if p.In(l.Ruler) {
		d.at = l.Timeline.Insert(p.X)
	} else {
		d.at, replace = l.Timeline.Drop(p.X)
	}
	d.frames = w.Sources()
	if len(d.frames) == 0 {
		return d, fmt.Errorf("pick the sprites again")
	}
	if !replace {
		if len(a.Frames)+len(d.frames) > actor.MaxFrames {
			return d, fmt.Errorf("insertion would exceed %d frames", actor.MaxFrames)
		}
		if int(a.Duration())+len(d.frames)*int(w.defaultTicks()) > actor.MaxTicks {
			return d, fmt.Errorf("insertion would exceed %d ticks", actor.MaxTicks)
		}
		return d, nil
	}
	items := w.selected()
	if len(items) > 1 && slices.Contains(items, d.at) {
		d.targets = items
	} else {
		for i := d.at; i < min(len(a.Frames), d.at+len(d.frames)); i++ {
			d.targets = append(d.targets, i)
		}
	}
	if len(d.targets) < len(d.frames) {
		return d, fmt.Errorf("need %d frames to replace · only %d targeted", len(d.frames), len(d.targets))
	}
	return d, nil
}

func (w Editor) dropSprites(l actorview.Layout, p image.Point) {
	d, err := w.planDrop(l, p)
	if err != nil {
		w.Warn(err)
		return
	}
	if len(d.targets) == 0 {
		w.splice(nil, d.at, d.frames)
		return
	}
	next := *w.State.SelectedAnimation()
	next.Frames = slices.Clone(next.Frames)
	for j, i := range d.targets {
		next.Frames[i].Sprite = d.frames[j%len(d.frames)].Sprite
	}
	if !slices.Equal(next.Frames, w.State.SelectedAnimation().Frames) {
		w.commit(next, d.at, 1)
		w.State.Track.Selection.Items = d.targets
	}
}

func (w Editor) PickerStatus(l actorview.Layout, status string) string {
	t := &w.State.Track
	drag := t.Drag
	if drag.Kind == "source" && drag.Moved && w.State.SelectedAnimation() != nil {
		p := drag.Start.Add(drag.Delta)
		if p.In(l.Timeline.Track) || p.In(l.Ruler) {
			d, err := w.planDrop(l, p)
			if err != nil {
				return "Cannot drop · " + err.Error()
			}
			if len(d.targets) > 0 {
				return "Replace " + actorview.Count(len(d.targets), "frame") + " · Keep timing and offsets"
			}
			if d.at == len(l.Timeline.Stops)-1 {
				return "Append " + actorview.Count(len(d.frames), "frame")
			}
			return fmt.Sprintf("Insert %s before frame %d", actorview.Count(len(d.frames), "frame"), d.at+1)
		}
	}
	if len(t.Sources) > 0 {
		status = fmt.Sprintf("%d selected", len(t.Sources))
	}
	if w.State.SelectedAnimation() == nil {
		if len(t.Sources) == 0 {
			return "Select sprites to create an animation"
		}
		return status
	}
	return status + " · Edge inserts, center replaces"
}

func (w Editor) drawSpriteDrop(screen *ebiten.Image, l actorview.Layout, p image.Point) {
	v := l.Timeline
	if !p.In(v.Track) && !p.In(l.Ruler) {
		return
	}
	d, err := w.planDrop(l, p)
	tint := theme.Success
	if err != nil {
		tint = theme.Warning
	}
	if len(d.targets) == 0 {
		x := v.X(v.Stops[d.at])
		ui.FillRect(screen, image.Rect(x-2, v.Track.Min.Y, x+2, v.Track.Max.Y), tint)
		return
	}
	if err == nil {
		tint = theme.Focus
	}
	for _, i := range d.targets {
		r := v.Block(i).Intersect(v.Track)
		if r.Empty() {
			continue
		}
		if r.Dx() < 5 {
			ui.FillRect(screen, r, tint)
			continue
		}
		r = r.Inset(1)
		vector.StrokeRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 2, tint, false)
	}
}
