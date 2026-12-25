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

func TestFindSpriteKeepsKeyboardOverOverview(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.Fit, e.Sprite, e.Part = false, 2, 0
		l := w.actorLayout()
		offset := w.ContentBounds().Min
		importClick(t, w, w.actorCards(l).search.Min.Add(offset))
		b := &e.Browsers[actorview.Sprite]
		overview := l.Canvas.Viewport
		key := func(in interaction.Input) {
			t.Helper()
			in.Cursor = image.Pt(overview.Max.X-42, overview.Min.Y+42).Add(offset)
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		key(interaction.Input{Text: []rune("GoLdX")})
		key(interaction.Input{Keys: []string{"ArrowLeft"}})
		key(interaction.Input{Keys: []string{"Delete"}})
		if b.Query != "GoLd" || !slices.Equal(w.actorCards(l).matches, []int{1}) {
			t.Errorf("%v: overview intercepted search input, query %q", size, b.Query)
		}
		key(interaction.Input{Keys: []string{"Escape"}})
		if b.Query != "" || b.Field.Focused() || e.Sprite != 2 || e.Part != 0 || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Errorf("%v: clearing search lost focus routing or edited Blue gem", size)
		}
	}
}

func TestFindSpriteFilteredSelection(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	e.Library.Sprites = append(e.Library.Sprites, actor.Sprite{ID: "late", Name: "Extra gold", Parts: slices.Clone(e.Library.Sprites[1].Parts)})
	e.Sprite, e.Part = 1, 0
	l := w.actorLayout()
	b := &e.Browsers[actorview.Sprite]
	offset := w.ContentBounds().Min
	filter := func(query string) {
		t.Helper()
		importClick(t, w, w.actorCards(l).search.Min.Add(offset))
		b.Field.SelectAll(b.Query)
		if err := w.dispatch(interaction.Input{Text: []rune(query)}); err != nil {
			t.Fatal(err)
		}
	}
	filter(" Extra ")
	for i, action := range actorview.ActorLibrary {
		if action.Action != "create" {
			importClick(t, w, actorListAction(l, i).Min.Add(offset))
			if e.Sprite != 1 || e.Part != 0 || e.Field != "" || w.hasUnsavedChanges() {
				t.Fatal("hidden Gold coin changed", action.Action)
			}
		}
	}
	importClick(t, w, w.actorCards(l).card(0).Min.Add(offset))
	if e.Sprite != len(e.Library.Sprites)-1 || e.Part != -1 {
		t.Fatal("first result should select Extra gold and clear the old part")
	}
	filter("   ")
	if !slices.Contains(w.actorCards(l).visible(b), e.Sprite) {
		t.Fatal("blank filter did not reveal the selected result")
	}
}

func TestActorSearchEmptyLibraryAndNoMatches(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	for _, kind := range []actorview.Kind{actorview.Sprite, actorview.Animation} {
		w.actors.AnimationMode = kind == actorview.Animation
		b := w.actors.Browser(kind)
		l := w.actorLayout()
		b.Query = "missing"
		c := w.actorCards(l)
		if got := c.status(&actorview.SpriteView, b); got != actorview.SpriteView.NoMatches || got == "" {
			t.Fatal("missing search feedback", kind, got)
		}
		full := w.actors.Library
		w.actors.Library = actor.Library{}
		for _, query := range []string{"missing", ""} {
			b.Query = query
			c = w.actorCards(l)
			if got := c.status(&actorview.SpriteView, b); got != actorview.SpriteView.EmptyLibrary || got == actorview.SpriteView.NoMatches {
				t.Fatal("empty project reported failed search", kind, got)
			}
			for _, action := range actorview.ActorLibrary {
				if action.Action == "create" {
					continue
				}
				if hint, enabled := w.browserAction(action, c, b); enabled || hint != actorview.SpriteView.EmptyLibrary {
					t.Fatal("empty library allowed an edit or suggested a hidden selection", kind, action.Action, hint)
				}
			}
		}
		w.actors.Library = full
	}
}

func TestFindSpriteHistoryWithHiddenPart(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.Fit, e.Sprite, e.Zoom = false, 1, 6
		l := w.actorLayout()
		offset := w.ContentBounds().Min
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		start := center.Add(offset).Add(image.Pt(12, 12))
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		check := func(x int) {
			t.Helper()
			if e.Sprite != 1 || e.SelectedSprite().Parts[0].X != x || e.Dirty != (x != 0) || e.Browsers[actorview.Sprite].Query != "blue" {
				t.Fatalf("%v: expected Gold coin at X = %d with the blue filter", size, x)
			}
		}
		send(interaction.Input{Cursor: start, Left: interaction.Button{Clicked: true, Down: true}})
		send(interaction.Input{Cursor: start.Add(image.Pt(8*e.Zoom, 0))})
		importClick(t, w, w.actorCards(l).search.Min.Add(offset))
		send(interaction.Input{Text: []rune("blue")})
		undo := interaction.Input{Keys: []string{"Z"}, Primary: true}
		send(undo)
		check(8)
		// A disabled Rename click leaves the field without changing the target.
		for i, button := range actorview.ActorLibrary {
			if button.Action == "rename" {
				importClick(t, w, actorListAction(l, i).Min.Add(offset))
			}
		}
		send(undo)
		check(0)
		send(interaction.Input{Keys: []string{"Y"}, Primary: true})
		check(8)
	}
}
