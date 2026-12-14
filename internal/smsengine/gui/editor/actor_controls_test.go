package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func TestActorControlOrder(t *testing.T) {
	w := workspace{tab: spritesTab}
	w.Layout(minWidth, minHeight)
	original := generatedActorLibrary
	generatedActorLibrary = slices.Clone(original)
	slices.Reverse(generatedActorLibrary)
	t.Cleanup(func() { generatedActorLibrary = original })
	clickLibrary := func(action string) {
		l := w.actorLayout()
		for i, c := range generatedActorLibrary {
			if c.Action == action {
				w.clickActorLibrary(actorListAction(l, i).Min, l)
				return
			}
		}
		t.Fatalf("missing %s", action)
	}
	for _, view := range []*actorview.Definition{&generatedSpriteView, &generatedAnimationView, &generatedEntityView} {
		w.actors.AnimationMode = view == &generatedAnimationView
		if view == &generatedEntityView {
			w.tab = entitiesTab
		}
		clickLibrary("create")
		controls := view.Controls
		view.Controls = slices.Clone(controls)
		t.Cleanup(func() { view.Controls = controls })
		slices.Reverse(view.Controls)
		l := w.actorLayout()
		if l.View != view {
			t.Fatal("wrong actor view")
		}
		for i, c := range view.Controls {
			b := l.ControlBounds(i)
			if !b.In(l.Right) || l.ActionAt(b.Min) != c.Action {
				t.Fatalf("invalid bounds for %s: %v", c.Action, b)
			}
			switch c.Action {
			case "snap":
				w.spriteEditor().Click(b.Min, l, 1)
				if !w.actors.Snap {
					t.Fatal("snap failed")
				}
			case "play":
				w.animationEditor().Handle(b.Min, l, true)
				if !w.actors.Playing {
					t.Fatal("play failed")
				}
			case "kind":
				w.entityEditor().Handle(b.Min, l, true)
				if w.actors.SelectedDefinition().Kind != actor.Player {
					t.Fatal("entity kind failed")
				}
			}
		}
	}
	if w.actors.SelectedAnimation().Frames[0].Sprite != w.actors.SelectedSprite().ID {
		t.Fatal("lost frame reference")
	}
}

func TestActorCanvasPan(t *testing.T) {
	w := workspace{tab: spritesTab}
	w.Layout(1160, 820)
	for _, enabled := range []bool{false, true} {
		w.actors.SpritePan = image.Point{}
		panel := generatedSpriteView.Canvas.WithScrollbars(enabled).Layout(w.actorLayout().Canvas.Bounds)
		center, content := w.actorViewport(panel, 4)
		if center != panel.Viewport.Min.Add(panel.Viewport.Size().Div(2)) || !panel.Viewport.In(panel.Bounds) {
			t.Fatal("misaligned actor canvas")
		}
		for _, bar := range content.Bars {
			if bar.Thumb.Empty() == enabled || bar.Track.Overlaps(panel.Viewport) {
				t.Fatalf("invalid canvas bar %+v", bar)
			}
		}
		w.updateActorPan(panel, 4, center, false, false, -1, 1)
		shifted, _ := w.actorViewport(panel, 4)
		if shifted.X >= center.X || shifted.Y <= center.Y {
			t.Fatal("signed pan failed")
		}
	}
}
