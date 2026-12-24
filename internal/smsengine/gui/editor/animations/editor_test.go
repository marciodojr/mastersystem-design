package animations

import (
	"image"
	"strconv"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func TestDisabledFrameActionsExplainAndReject(t *testing.T) {
	var state actorview.State
	editor := Editor{Host: actorview.Host{State: &state}}
	layout := actorview.Layout{View: &actorview.AnimationView, Right: image.Rect(0, 0, 380, 520)}
	state.Inspectors[actorview.Animation].Layout(&layout, 0, 1)
	check := func(action, reason string) {
		t.Helper()
		if !strings.Contains(editor.disabledReason(action), reason) {
			t.Fatalf("%s: %q", action, editor.disabledReason(action))
		}
		for i, button := range layout.View.Controls {
			if button.Action == action {
				editor.Handle(layout.ControlBounds(i).Min, layout, true)
				if state.Dirty || state.Playing || state.Field != "" {
					t.Fatalf("%s accepted while disabled", action)
				}
				return
			}
		}
		t.Fatal("missing action", action)
	}
	check("play", "Create an animation")
	state.Library.Animations = []actor.Animation{{Frames: []actor.Frame{{Sprite: "coin", Ticks: 8}}}}
	state.Library.Sprites = []actor.Sprite{{ID: "coin"}}
	editor.PickSprite(0, image.Point{})
	check("remove", "one frame")
	check("earlier", "first frame")
	check("later", "last frame")
	a := state.SelectedAnimation()
	a.Frames[0].Ticks = 65528
	layout.Timeline.Stops = []int{0, 65528}
	// The end boundary inserts. The frame center remains available at the tick limit.
	layout.Timeline.Scale = 1
	if _, err := editor.planDrop(layout, image.Pt(65528, 0)); err == nil {
		t.Fatal("insert past tick limit")
	}
	if d, err := editor.planDrop(layout, image.Pt(30, 0)); err != nil || len(d.targets) != 1 {
		t.Fatal("replacement rejected", err)
	}
}

func TestCreateValidatesWholeSelection(t *testing.T) {
	var state actorview.State
	var warning error
	editor := Editor{Host: actorview.Host{State: &state, Warn: func(err error) { warning = err }}}
	for i := range actor.MaxFrames + 1 {
		id := strconv.Itoa(i)
		state.Library.Sprites = append(state.Library.Sprites, actor.Sprite{ID: id})
		state.Track.Sources = append(state.Track.Sources, id)
	}
	state.FrameSourceID = state.Track.Sources[0]
	reject := func() {
		t.Helper()
		warning = nil
		editor.EditLibrary("create")
		if warning == nil || state.Dirty || len(state.Library.Animations) != 0 {
			t.Fatal("invalid selection accepted")
		}
	}
	reject()
	state.Track.Sources = state.Track.Sources[:actor.MaxFrames]
	state.Track.Sources[1] = "deleted"
	reject()
	state.Track.Sources[1] = "1"
	editor.EditLibrary("create")
	if got := state.SelectedAnimation(); got == nil || len(got.Frames) != actor.MaxFrames || got.Duration() != 8*actor.MaxFrames {
		t.Fatal("failed to retry at frame limit")
	}
}

func TestSpriteDropRulerAndStaleSelection(t *testing.T) {
	var state actorview.State
	w := Editor{Host: actorview.Host{State: &state}}
	state.Library.Sprites = []actor.Sprite{{ID: "left"}, {ID: "right"}}
	state.Library.Animations = []actor.Animation{{DefaultTicks: 6, Frames: []actor.Frame{{Sprite: "left", Ticks: 10}}}}
	state.FrameSourceID = "right"
	state.Track.Sources = []string{"right", "left"}
	l := actorview.Layout{Ruler: image.Rect(0, 0, 140, 20)}
	l.Timeline.Track = image.Rect(0, 20, 140, 60)
	l.Timeline.Scale = 10
	l.Timeline.Stops = []int{0, 10}
	if _, err := w.planDrop(l, image.Pt(60, 30)); err == nil {
		t.Fatal("two replacements cannot fit in one frame")
	}
	d, err := w.planDrop(l, image.Pt(60, 10))
	if err != nil || d.at != 1 || len(d.targets) != 0 || len(d.frames) != 2 || d.frames[0].Ticks != 6 {
		t.Fatal("ruler should insert at nearest edge using the animation default", d, err)
	}
	state.Track.Sources[1] = "removed"
	if _, err := w.planDrop(l, image.Pt(100, 30)); err == nil {
		t.Fatal("lost a source without rejecting the batch")
	}
}
