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

func TestAnimationPicker(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		tab := func(sprites bool) { click(w.actorLayout().BrowserTab(sprites).Min) }
		search := func(query string) {
			l := w.actorLayout()
			at := w.actorCards(l).search.Min
			click(at)
			b := e.Browser(actorview.Animation)
			b.Field.SelectAll(b.Query)
			send(at, interaction.Input{Text: []rune(query)})
		}
		frame := func(action string) { clickAnimationControl(t, w, action) }
		e.SelectedAnimation().Frames[0].Ticks = 12
		original := slices.Clone(e.SelectedAnimation().Frames)
		active := w.spriteTabs.active
		tabs := slices.Clone(w.spriteTabs.ids)
		e.Playing, e.PreviewTicks = true, 14
		search("spin")
		tab(true)
		search("missing")
		frame("add")
		frame("replace_frame")
		search("gEm")
		frame("add")
		frame("replace_frame")
		if !e.Playing || e.PreviewTicks >= e.SelectedAnimation().Duration() || !slices.Equal(e.SelectedAnimation().Frames, original) || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("filtering or a hidden source edited the project or reset playback")
		}
		click(w.actorCards(w.actorLayout()).card(0).Min)
		if e.FrameSourceID != "blue-gem" || !e.Playing || e.Frame != e.SelectedAnimation().IndexAt(e.PreviewTicks) || w.hasProjectEdits() || e.Sprite != 0 || active != w.spriteTabs.active || !slices.Equal(tabs, w.spriteTabs.ids) {
			t.Fatal("picking a source changed the document or sequence")
		}
		tab(false)
		if e.Browser(actorview.Animation).Query != "spin" || e.FrameBrowser.Field.Focused() {
			t.Fatal("animation query or focus")
		}
		tab(true)
		if e.Browser(actorview.Animation).Query != "gEm" {
			t.Fatal("lost sprite query")
		}
		clickAnimationControl(t, w, "restart")
		frame("replace_frame")
		frame("replace_frame")
		replaced := slices.Clone(original)
		replaced[0].Sprite = "blue-gem"
		if e.Playing || e.PreviewTicks != 0 || !slices.Equal(e.SelectedAnimation().Frames, replaced) || e.Frame != 0 {
			t.Fatal("replacement altered timing, position or neighbors")
		}
		w.restore(false)
		if !slices.Equal(e.SelectedAnimation().Frames, original) || w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("replacement was not one edit")
		}
		w.restore(true)
		frame("add")
		want := append(slices.Clone(replaced), actor.Frame{Sprite: "blue-gem", Ticks: 8})
		if e.Frame != 2 || !slices.Equal(e.SelectedAnimation().Frames, want) || e.FrameBrowser.Query != "gEm" {
			t.Fatal("append lost selection, filter or frames")
		}
		w.selectTab(shell.TilesTab)
		w.selectTab(shell.SpritesTab)
		if !w.actorLayout().FramePicker || e.FrameBrowser.Query != "gEm" {
			t.Fatal("lost browser on return")
		}
		click(w.actorCards(w.actorLayout()).search.Min)
		send(w.actorLayout().Canvas.Viewport.Min, interaction.Input{Keys: []string{"Escape"}})
		if e.FrameBrowser.Query != "" || w.actorSearching() || e.FrameSourceID != "blue-gem" {
			t.Fatal("Escape did not clear just the search")
		}
		tab(false)
		clickSpriteCommand(t, w, "create")
		if got := e.SelectedAnimation().Frames; len(got) != 1 || got[0] != want[2] {
			t.Fatal("create ignored chosen source", got)
		}
		w.restore(false)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(e.SelectedAnimation().Frames, want) || w.hasProjectEdits() || e.FrameSourceID != "" || e.PickingFrame {
			t.Fatal("reopen lost edits or retained picker state")
		}
	}
}

func TestAnimationPickerScrollAndIdentity(t *testing.T) {
	w := animationWorkspace(t, image.Pt(848, 620))
	e := &w.actors
	send, click := navigationInput(t, w)
	tab := func(sprites bool) { click(w.actorLayout().BrowserTab(sprites).Min) }
	cards := func() actorCards { return w.actorCards(w.actorLayout()) }
	s := e.Library.Sprites[1]
	s.ID = "second-coin"
	e.Library.Sprites = append(e.Library.Sprites, s)
	tab(true)
	send(cards().card(0).Min, interaction.Input{WheelY: -4})
	click(cards().card(2).Min)
	tab(false)
	if e.Browsers[actorview.Animation].First != 0 {
		t.Fatal("scroll crossed browsers")
	}
	tab(true)
	if e.FrameBrowser.First != 1 || e.FrameSourceID != "second-coin" {
		t.Fatal("wrong duplicate or scroll position")
	}
	send(cards().card(0).Min, interaction.Input{WheelY: 4})
	clickAnimationControl(t, w, "add")
	if w.canRestore(false) {
		t.Fatal("added an offscreen source")
	}
	send(cards().card(0).Min, interaction.Input{WheelY: -4})
	clickAnimationControl(t, w, "replace_frame")
	if e.SelectedAnimation().Frames[0].Sprite != "second-coin" {
		t.Fatal("picked by name instead of ID")
	}
	w.restore(false)
	e.Library.Sprites = slices.Delete(e.Library.Sprites, 2, 3)
	if e.FrameSource().ID != "second-coin" {
		t.Fatal("index shift retargeted source")
	}
	e.Library.Sprites = e.Library.Sprites[:len(e.Library.Sprites)-1]
	clickAnimationControl(t, w, "add")
	clickAnimationControl(t, w, "replace_frame")
	if w.hasProjectEdits() || w.canRestore(false) || e.FrameSource() != nil {
		t.Fatal("missing source silently retargeted")
	}
}
