package editor

import (
	"fmt"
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

		search := func(query string) {
			l := w.actorLayout()
			at := w.actorCards(l).search.Min
			click(at)
			b := e.Browser(actorview.Animation)
			b.Field.SelectAll(b.Query)
			send(at, interaction.Input{Text: []rune(query)})
		}
		// The former button area is informational even with an active selection.
		clickStatus := func() { click(w.actorLayout().Bottom.Max.Sub(image.Pt(200, 88))) }
		e.SelectedAnimation().Frames[0].Ticks = 12
		original := slices.Clone(e.SelectedAnimation().Frames)
		active := w.spriteTabs.active
		tabs := slices.Clone(w.spriteTabs.ids)
		e.Playing, e.PreviewTicks = true, 14
		at := w.actorLayout().AnimationSearch().Min
		click(at)
		send(at, interaction.Input{Text: []rune("spin")})

		search("missing")
		clickStatus()
		search("gEm")
		clickStatus()
		if !e.Playing || e.PreviewTicks >= e.SelectedAnimation().Duration() || !slices.Equal(e.SelectedAnimation().Frames, original) || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("filtering or a hidden source edited the project or reset playback")
		}
		click(w.actorCards(w.actorLayout()).card(0).Min)
		if e.FrameSourceID != "blue-gem" || !e.Playing || e.Frame != e.SelectedAnimation().IndexAt(e.PreviewTicks) || w.hasProjectEdits() || e.Sprite != 0 || active != w.spriteTabs.active || !slices.Equal(tabs, w.spriteTabs.ids) {
			t.Fatal("picking a source changed the document or sequence")
		}

		if e.Browsers[actorview.Animation].Query != "spin" || e.FrameBrowser.Field.Focused() {
			t.Fatal("animation query or focus")
		}

		if e.Browser(actorview.Animation).Query != "gEm" {
			t.Fatal("lost sprite query")
		}
		clickAnimationControl(t, w, "restart")
		dragAnimationSource(t, w, 2, 0)
		dragAnimationSource(t, w, 2, 0)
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
		dragAnimationSource(t, w, 2, -1)
		want := append(slices.Clone(replaced), actor.Frame{Sprite: "blue-gem", Ticks: 8})
		if e.Frame != 2 || !slices.Equal(e.SelectedAnimation().Frames, want) || e.FrameBrowser.Query != "gEm" {
			t.Fatal("append lost selection, filter or frames")
		}
		w.selectTab(shell.TilesTab)
		w.selectTab(shell.SpritesTab)
		if !e.AnimationMode || e.FrameBrowser.Query != "gEm" {
			t.Fatal("lost browser on return")
		}
		click(w.actorCards(w.actorLayout()).search.Min)
		send(w.actorLayout().Canvas.Viewport.Min, interaction.Input{Keys: []string{"Escape"}})
		if e.FrameBrowser.Query != "" || w.actorSearching() || e.FrameSourceID != "blue-gem" {
			t.Fatal("Escape did not clear just the search")
		}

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
		if !slices.Equal(e.SelectedAnimation().Frames, want) || w.hasProjectEdits() || e.FrameSourceID != "" {
			t.Fatal("reopen lost edits or retained picker state")
		}
	}
}

func TestAnimationPickerScrollAndIdentity(t *testing.T) {
	w := animationWorkspace(t, image.Pt(848, 620))
	e := &w.actors
	send, click := navigationInput(t, w)

	cards := func() actorCards { return w.actorCards(w.actorLayout()) }
	s := e.Library.Sprites[1]
	s.ID = "second-coin"
	e.Library.Sprites = append(e.Library.Sprites, s)

	send(cards().card(0).Min, interaction.Input{WheelY: -4})
	click(cards().card(2).Min)

	if e.Browsers[actorview.Animation].First != 0 {
		t.Fatal("scroll crossed browsers")
	}

	if e.FrameBrowser.First != 1 || e.FrameSourceID != "second-coin" {
		t.Fatal("wrong duplicate or scroll position")
	}
	send(cards().card(0).Min, interaction.Input{WheelY: 4})
	click(w.actorLayout().Bottom.Min.Add(image.Pt(508, 20)))
	if w.canRestore(false) {
		t.Fatal("added an offscreen source")
	}
	send(cards().card(0).Min, interaction.Input{WheelY: -4})
	dragAnimationSource(t, w, len(e.Library.Sprites)-1, 0)
	if e.SelectedAnimation().Frames[0].Sprite != "second-coin" {
		t.Fatal("picked by name instead of ID")
	}
	w.restore(false)
	e.Library.Sprites = slices.Delete(e.Library.Sprites, 2, 3)
	if e.FrameSource().ID != "second-coin" {
		t.Fatal("index shift retargeted source")
	}
	e.Library.Sprites = e.Library.Sprites[:len(e.Library.Sprites)-1]
	click(w.actorLayout().Bottom.Min.Add(image.Pt(508, 20)))
	if w.hasProjectEdits() || w.canRestore(false) || e.FrameSource() != nil {
		t.Fatal("missing source silently retargeted")
	}
}

func TestAnimationCreateFromSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		size  image.Point
		order []int
		shift bool
	}{
		{"bottom range", image.Pt(848, 620), []int{0, 1, 2}, true},
		{"browser ordered picks", image.Pt(1160, 820), []int{2, 0, 1}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := animationWorkspace(t, tc.size)
			e := &w.actors
			send, click := navigationInput(t, w)

			cards := w.actorCards(w.actorLayout())
			var want []actor.Frame
			for _, i := range tc.order {
				want = append(want, actor.Frame{Sprite: e.Library.Sprites[i].ID, Ticks: 8})
			}
			click(cards.card(tc.order[0]).Min)
			pick := func(i int, shift bool) {
				at := cards.card(i).Min
				send(at, interaction.Input{Shift: shift, Primary: !shift, Left: interaction.Button{Clicked: true, Down: true}})
				send(at, interaction.Input{})
			}
			if tc.shift {
				pick(2, true)
			} else {
				pick(0, false)
				pick(1, false)
			}
			clickSpriteCommand(t, w, "create")
			if got := e.SelectedAnimation(); len(e.Library.Animations) != 2 || !got.Loop || !slices.Equal(got.Frames, want) || e.Frame != 0 {
				t.Fatalf("created %+v, want %v", got, want)
			}
			w.restore(false)
			if len(e.Library.Animations) != 1 || w.canRestore(false) {
				t.Fatal("creation should undo in one step")
			}
			w.restore(true)
			if !slices.Equal(e.SelectedAnimation().Frames, want) {
				t.Fatal("redo lost frame order")
			}
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			if err := w.open(w.project.Root); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(e.Library.Animations[1].Frames, want) {
				t.Fatal("reopen lost frame order")
			}
		})
	}
}

func TestAnimationPickerResizeAndScroll(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, _ := navigationInput(t, w)
		for i := range 30 {
			sp := e.Library.Sprites[0]
			sp.ID = fmt.Sprintf("pose-%d", i)
			e.Library.Sprites = append(e.Library.Sprites, sp)
		}
		cards := func() actorCards { return w.actorCards(w.actorLayout()) }
		drag := func(from, to image.Point) {
			send(from, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(to, interaction.Input{Left: interaction.Button{Down: true}})
			send(to, interaction.Input{})
		}
		grip := cards().grip.Min.Add(image.Pt(16, 5))
		drag(grip, grip.Sub(image.Pt(0, 60)))
		if size.X == 1160 && cards().rows != 2 || size.X == 848 && cards().rows != 1 {
			t.Fatal("wrong resized row count", size, cards().rows)
		}
		drag(cards().grip.Min, image.Pt(400, -500))
		if w.actorLayout().Right.Dy() < 160 {
			t.Fatal("oversized browser")
		}
		drag(cards().grip.Min, image.Pt(400, 1000))
		b := &e.FrameBrowser
		if b.Height != 100 || b.Resizing {
			t.Fatal("minimum height or release")
		}
		bar := cards().bar
		drag(bar.Thumb.Min, bar.Track.Max)
		if !slices.Contains(cards().visible(b), len(e.Library.Sprites)-1) || b.Scroll.Dragging() {
			t.Fatal("last pose not reachable")
		}
		drag(cards().bar.Thumb.Min, bar.Track.Min)
		if cards().visible(b)[0] != 0 || w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("scroll back changed the project or missed the first pose")
		}
	}
}
