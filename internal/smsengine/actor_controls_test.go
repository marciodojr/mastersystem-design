package smsengine

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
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
	for _, view := range []*actorViewDefinition{&generatedSpriteView, &generatedAnimationView, &generatedEntityView} {
		w.actors.animationMode = view == &generatedAnimationView
		if view == &generatedEntityView {
			w.tab = entitiesTab
		}
		clickLibrary("create")
		controls := view.Controls
		view.Controls = slices.Clone(controls)
		t.Cleanup(func() { view.Controls = controls })
		slices.Reverse(view.Controls)
		l := w.actorLayout()
		if l.view != view {
			t.Fatal("wrong actor view")
		}
		for i, c := range view.Controls {
			b := l.controlBounds(i)
			if !b.In(l.right) || l.actionAt(b.Min) != c.Action {
				t.Fatalf("invalid bounds for %s: %v", c.Action, b)
			}
			switch c.Action {
			case "snap":
				w.clickSpriteControls(b.Min, l, 1)
				if !w.actors.snap {
					t.Fatal("snap failed")
				}
			case "play":
				w.clickAnimation(b.Min, l)
				if !w.actors.playing {
					t.Fatal("play failed")
				}
			case "kind":
				w.clickEntityFields(b.Min, l)
				if w.actors.selectedDefinition().Kind != actor.Player {
					t.Fatal("entity kind failed")
				}
			}
		}
	}
	if w.actors.selectedAnimation().Frames[0].Sprite != w.actors.selectedSprite().ID {
		t.Fatal("lost frame reference")
	}
}

func TestActorCanvasPan(t *testing.T) {
	w := workspace{tab: spritesTab}
	w.Layout(1160, 820)
	for _, enabled := range []bool{false, true} {
		w.actors.spritePan = image.Point{}
		panel := generatedSpriteView.Canvas.WithScrollbars(enabled).Layout(w.actorLayout().canvas.Bounds)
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
