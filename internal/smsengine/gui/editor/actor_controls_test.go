package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestActorControlOrder(t *testing.T) {
	w := workspace{}
	w.Tab = shell.SpritesTab
	w.bindEditors()
	w.Layout(minWidth, minHeight)
	original := actorview.ActorLibrary
	actorview.ActorLibrary = slices.Clone(original)
	slices.Reverse(actorview.ActorLibrary)
	t.Cleanup(func() { actorview.ActorLibrary = original })
	clickLibrary := func(action string) {
		l := w.actorLayout()
		for i, c := range actorview.ActorLibrary {
			if c.Action == action {
				w.clickActorLibrary(actorListAction(l, i).Min, l)
				return
			}
		}
		t.Fatalf("missing %s", action)
	}
	for _, view := range []*actorview.Definition{&actorview.SpriteView, &actorview.AnimationView, &actorview.EntityView} {
		w.actors.AnimationMode = view == &actorview.AnimationView
		if view == &actorview.EntityView {
			w.Tab = shell.EntitiesTab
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
	w := workspace{}
	w.Tab = shell.SpritesTab
	w.bindEditors()
	w.Layout(1160, 820)
	for _, enabled := range []bool{false, true} {
		w.actors.SpritePan = image.Point{}
		panel := actorview.SpriteView.Canvas.WithScrollbars(enabled).Layout(w.actorLayout().Canvas.Bounds)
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

func TestActorFieldSelection(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for _, tab := range []shell.Tab{shell.SpritesTab, shell.EntitiesTab} {
		w.selectTab(tab)
		w.actors.Field, w.actors.Input = "name", "Café"
		w.actors.InputField.Focus(w.actors.Input)
		if err := w.dispatch(interaction.Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")}); err != nil {
			t.Fatal(err)
		}
		if a, b := w.actors.InputField.Selection(); a != 0 || b != 4 || w.actors.Input != "Café" {
			t.Fatal(tab, a, b, w.actors.Input)
		}
		if err := w.dispatch(interaction.Input{Text: []rune("Gem")}); err != nil || w.actors.Input != "Gem" {
			t.Fatal(tab, w.actors.Input, err)
		}
		if err := w.dispatch(interaction.Input{Keys: []string{"Escape"}}); err != nil || w.actors.Field != "" {
			t.Fatal("cancel", err)
		}
	}
}

func TestActorCanvasWheel(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for _, mode := range []struct {
		tab       shell.Tab
		animation bool
	}{{shell.SpritesTab, false}, {shell.SpritesTab, true}, {shell.EntitiesTab, false}} {
		w.selectTab(mode.tab)
		w.actors.AnimationMode = mode.animation
		w.actors.Zoom, w.actors.EntityZoom = 4, 4
		*w.actorPan() = image.Point{}
		panel := w.actorLayout().Canvas
		origin, _ := w.actorViewport(panel, 4)
		cursor := origin.Add(image.Pt(40, 20))
		wheel := func(shift, ctrl bool) {
			w.Events = interaction.Input{Cursor: cursor, WheelY: -1, Shift: shift, Primary: ctrl}
			w.updateActors(cursor)
		}
		wheel(false, false)
		if *w.actorPan() != image.Pt(0, 24) {
			t.Fatal(mode, "vertical", *w.actorPan())
		}
		wheel(true, false)
		if *w.actorPan() != image.Pt(24, 24) {
			t.Fatal(mode, "horizontal", *w.actorPan())
		}
		before, _ := w.actorViewport(panel, 4)
		wheel(false, true)
		z := w.actors.Zoom
		if mode.tab == shell.EntitiesTab {
			z = w.actors.EntityZoom
		}
		after, _ := w.actorViewport(panel, z)
		if z != 3 || cursor.Sub(before).Div(4) != cursor.Sub(after).Div(z) {
			t.Fatal(mode, "anchor", before, after, z)
		}
	}
}
