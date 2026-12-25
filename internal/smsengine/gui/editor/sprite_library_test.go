package editor

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func clickSpriteCommand(t *testing.T, w *workspace, action string) {
	t.Helper()
	for i, button := range actorview.ActorLibrary {
		if button.Action == action {
			importClick(t, w, actorListAction(w.actorLayout(), i).Min.Add(w.ContentBounds().Min))
			return
		}
	}
	t.Fatal("missing command", action)
}

func TestSpriteLibraryDoubleClick(t *testing.T) {
	for _, action := range []string{"create", "copy", "delete"} {
		t.Run(action, func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.Layout(1160, 820)
			w.selectTab(shell.SpritesTab)
			e := &w.actors
			w.spriteSource.Groups, e.Pattern = false, 1
			e.Sprite = 2
			if action == "delete" {
				for _, id := range []string{"unused", "neighbor"} {
					e.Library.Sprites = append(e.Library.Sprites, actor.Sprite{ID: id, Name: id, Parts: []actor.Part{{Tile: 1}}})
				}
				e.Sprite = len(e.Library.Sprites) - 2
				e.Browsers[actorview.Sprite].Reveal = true
			}
			n := len(e.Library.Sprites)
			want := n + 1
			if action == "delete" {
				want = n - 1
			}
			clickSpriteCommand(t, w, action)
			clickSpriteCommand(t, w, action)
			if len(e.Library.Sprites) != want {
				t.Fatalf("double click produced %d sprites, want %d", len(e.Library.Sprites), want)
			}
			s := e.SelectedSprite()
			switch action {
			case "create":
				if !slices.Equal(s.Parts, []actor.Part{{Tile: 1}}) {
					t.Fatal("wrong starting pattern", s)
				}
			case "copy":
				src := e.Library.Sprites[2]
				if s.ID == src.ID || !slices.Equal(s.Parts, src.Parts) || &s.Parts[0] == &src.Parts[0] {
					t.Fatal("linked copy", s)
				}
			case "delete":
				if s.ID != "neighbor" {
					t.Fatal("lost neighbor", s)
				}
			}
			w.restore(false)
			if len(e.Library.Sprites) != n || w.canRestore(false) || w.hasUnsavedChanges() {
				t.Fatal("expected exactly one history step")
			}
			w.restore(true)
			if len(e.Library.Sprites) != want || e.SelectedSprite().ID != s.ID {
				t.Fatal("redo lost edited selection")
			}
		})
	}
}

func TestSpriteNameRetryAndReferences(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	b := &e.Browsers[actorview.Sprite]
	send := func(in interaction.Input) {
		t.Helper()
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	enter := interaction.Input{Keys: []string{"Enter"}}
	paste := func(s string) { send(interaction.Input{Keys: []string{"V"}, Primary: true, Text: []rune(s)}) }
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	for index, dependency := range []string{"default-player", "coin-spin"} {
		e.Sprite = index
		clickSpriteCommand(t, w, "delete")
		if !strings.Contains(w.Logs.Latest.Footer, dependency) {
			t.Fatal("missing dependency in footer", w.Logs.Latest.Footer)
		}
		if e.Sprite != index || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("deleted a referenced sprite", index)
		}
	}
	e.Sprite, b.Query = 1, " Gold "
	clickSpriteCommand(t, w, "rename")
	paste("a\nb")
	paste(strings.Repeat("é", 97))
	if e.Input != "Gold coin" {
		t.Fatal("bad paste replaced selection")
	}
	paste("   ")
	send(enter)
	if e.Field != "sprite name" || e.Input != "   " || e.SelectedSprite().Name != "Gold coin" || e.Dirty {
		t.Fatal("lost rejected draft")
	}
	send(interaction.Input{Keys: []string{"Escape"}})
	if w.canRestore(false) || w.hasUnsavedChanges() {
		t.Fatal("cancel added an edit")
	}
	clickSpriteCommand(t, w, "rename")
	name := strings.Repeat("é", 96)
	paste(name + "\r\n")
	send(enter)
	if e.Field != "" || e.SelectedSprite().Name != name || b.Query != "" || e.SelectedSprite().ID != "gold-coin" {
		t.Fatal("renamed sprite is hidden or changed identity")
	}
	w.restore(false)
	clickSpriteCommand(t, w, "rename")
	send(enter)
	if !w.canRestore(true) || w.canRestore(false) || e.SelectedSprite().Name != "Gold coin" {
		t.Fatal("unchanged name lost redo")
	}
	w.restore(true)
	send(interaction.Input{Keys: []string{"S"}, Primary: true})
	saved, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.ActorLibrary.Sprites[1].Name = name
	if !reflect.DeepEqual(saved.ActorLibrary, cfg.ActorLibrary) {
		t.Fatal("save changed more than the name")
	}
}

func TestSpriteFilteredDeletion(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	b := &e.Browsers[actorview.Sprite]
	e.Sprite = len(e.Library.Sprites)
	b.Query = "pick"
	for _, name := range []string{"pick 1", "other", "pick 2", "skip", "pick 3"} {
		e.Library.Sprites = append(e.Library.Sprites, actor.Sprite{ID: strings.ReplaceAll(name, " ", "-"), Name: name, Parts: []actor.Part{{Tile: 1}}})
	}
	for _, step := range []struct {
		card int
		want string
	}{{0, "pick 2"}, {1, "pick 2"}, {0, "skip"}} {
		importClick(t, w, w.actorCards(w.actorLayout()).card(step.card).Min.Add(w.ContentBounds().Min))
		clickSpriteCommand(t, w, "delete")
		if e.SelectedSprite().Name != step.want || !slices.Contains(w.actorCards(w.actorLayout()).visible(b), e.Sprite) {
			t.Fatal("unexpected survivor", step.want, e.SelectedSprite(), b.Query)
		}
	}
}

func TestSpriteBrowserBetweenEdits(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		for len(e.Library.Sprites) < 20 {
			w.spriteEditor().EditLibrary("copy")
		}
		e.Sprite, e.Part = 1, 0
		b := &e.Browsers[actorview.Sprite]
		cards := func() actorCards { return w.actorCards(w.actorLayout()) }
		clickSpriteCommand(t, w, "copy")
		send := func(in interaction.Input) {
			t.Helper()
			in.Cursor = in.Cursor.Add(w.ContentBounds().Min)
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		drag := func(from, to image.Point) {
			send(interaction.Input{Cursor: from, Left: interaction.Button{Down: true, Clicked: true}})
			send(interaction.Input{Cursor: to, Left: interaction.Button{Down: true}})
			send(interaction.Input{Cursor: to})
		}
		grip := cards().grip.Min.Add(image.Pt(20, 4))
		drag(grip, grip.Sub(image.Pt(0, 60)))
		if cards().rows != 2 || !slices.Contains(cards().visible(b), 20) {
			t.Fatal("resize hid copy")
		}
		pan, zoom := e.SpritePan, e.Zoom
		send(interaction.Input{Cursor: cards().card(0).Min, WheelY: 100})
		if cards().visible(b)[0] != 0 || pan != e.SpritePan || zoom != e.Zoom {
			t.Fatal("wheel leaked")
		}
		e.Part = 0
		bar := cards().bar
		drag(bar.Thumb.Min, bar.Track.Max)
		if !slices.Contains(cards().visible(b), 20) || b.Scroll.Dragging() {
			t.Fatal("lost thumb capture")
		}
		index := cards().visible(b)[0]
		importClick(t, w, cards().card(0).Min.Add(w.ContentBounds().Min))
		if e.Sprite != index || e.Part != -1 {
			t.Fatal("card retained stale part")
		}
		clickSpriteCommand(t, w, "copy")
		w.restore(false)
		if len(e.Library.Sprites) != 21 || e.Sprite != index {
			t.Fatal("undo missed second copy")
		}
		w.restore(false)
		if len(e.Library.Sprites) != 20 || e.Sprite != 1 || w.canRestore(false) {
			t.Fatal("navigation added a step")
		}
		w.restore(true)
		if !slices.Contains(cards().visible(b), 20) {
			t.Fatal("redo did not reveal copy")
		}
		clickSpriteCommand(t, w, "delete")
		if w.canRestore(true) || !slices.Contains(cards().visible(b), 19) {
			t.Fatal("branch retained redo or hid last card")
		}
	}
}
