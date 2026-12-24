package animations

import (
	"image"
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
	check("add", "Select a sprite")
	state.Library.Sprites = []actor.Sprite{{ID: "coin"}}
	check("remove", "one frame")
	check("earlier", "first frame")
	check("later", "last frame")
	check("cycle_sprite", "another sprite")
	a := state.SelectedAnimation()
	a.Frames[0].Ticks = 65528
	check("add", "8 ticks")
	a.Frames = make([]actor.Frame, 127)
	check("add", "127 frames")
	a.Frames = []actor.Frame{{Sprite: "coin", Ticks: 65527}}
	if editor.disabledReason("add") != "" {
		t.Fatal("rejected exact duration limit")
	}
	for i, button := range layout.View.Controls {
		if button.Action == "add" {
			editor.Handle(layout.ControlBounds(i).Min, layout, true)
		}
	}
	if !state.Dirty || len(a.Frames) != 2 || a.Duration() != 65535 || editor.disabledReason("earlier") != "" {
		t.Fatal("could not append and enable Earlier")
	}
}
