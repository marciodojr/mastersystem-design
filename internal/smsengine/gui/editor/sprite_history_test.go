package editor

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/animations"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSpriteHistoryDuringSave(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.Fit, e.Sprite, e.Zoom = false, 1, 4
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		center, _ := w.actorViewport(w.actorLayout().Canvas, e.Zoom)
		at := func(x int) image.Point {
			return center.Add(w.ContentBounds().Min).Add(image.Pt((x+2)*e.Zoom, 2*e.Zoom))
		}
		start := func(x int) {
			send(interaction.Input{Cursor: at(x), Left: interaction.Button{Clicked: true, Down: true}})
			for dx := 1; dx <= 8; dx++ {
				send(interaction.Input{Cursor: at(x + dx), Left: interaction.Button{Down: true}})
			}
		}
		check := func(x int, dirty, undo, redo bool) {
			t.Helper()
			if e.SelectedSprite().Parts[0].X != x || e.Dirty != dirty || w.canRestore(false) != undo || w.canRestore(true) != redo {
				t.Fatalf("%v: part %+v, dirty %v undo %v redo %v", size, e.SelectedSprite().Parts[0], e.Dirty, w.canRestore(false), w.canRestore(true))
			}
		}
		undo := interaction.Input{Primary: true, Keys: []string{"Z"}}
		send(undo)
		check(0, false, false, false)
		start(0)
		send(interaction.Input{Cursor: at(8)})
		check(8, true, true, false)
		start(8)
		send(interaction.Input{Cursor: at(16), Left: interaction.Button{Down: true}, Primary: true, Keys: []string{"S"}})
		check(8, false, false, false)
		cfg, err := w.project.ReadConfig()
		if err != nil || cfg.ActorLibrary.Sprites[1].Parts[0].X != 8 {
			t.Fatal("save included preview or missed first drag", err)
		}
		// A shortcut on the release tick must not steal the drag's commit.
		send(interaction.Input{Cursor: at(16), Primary: true, Keys: []string{"Z"}})
		check(16, true, true, false)
		importClick(t, w, w.historyBounds(false).Max.Sub(image.Pt(1, 1)))
		check(8, false, true, true)
		send(undo)
		check(0, true, false, true)
		send(interaction.Input{Primary: true, Keys: []string{"Y"}})
		check(8, false, true, true)
		start(8)
		send(interaction.Input{Cursor: at(16), Left: interaction.Button{Down: true}, Keys: []string{"Escape"}})
		send(interaction.Input{Cursor: at(16)})
		check(8, false, true, true)
		send(interaction.Input{Primary: true, Shift: true, Keys: []string{"Z"}})
		check(16, true, true, false)
	}
}

func TestSpriteHistoryFrameRevealAndBranch(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		a := e.SelectedAnimation()
		for len(a.Frames) < 20 {
			a.Frames = append(a.Frames, a.Frames[0])
		}
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		click := func(r image.Rectangle) {
			t.Helper()
			if r.Empty() {
				t.Fatal("empty target")
			}
			importClick(t, w, r.Min.Add(w.ContentBounds().Min))
		}
		mode := func(i int) { click(ui.ToolButtonBounds(w.actorLayout().List, i)) }
		mode(1)
		l := w.actorLayout()
		if l.Panels[1].Body.Empty() {
			click(l.Panels[1].Header)
			l = w.actorLayout()
		}
		for i, c := range l.View.Controls {
			if c.Action == "add" {
				click(l.ControlBounds(i))
			}
		}
		if e.Frame != 20 {
			t.Fatal("append failed")
		}
		send(interaction.Input{Cursor: l.Right.Min.Add(w.ContentBounds().Min), WheelY: 40})
		mode(0)
		importClick(t, w, w.historyBounds(false).Min)
		if e.AnimationMode || e.Frame != 0 || e.Dirty || !w.canRestore(true) {
			t.Fatal("undo did not restore first frame in place")
		}
		for _, field := range []struct {
			mode        int
			name, value string
		}{
			{0, "sprite name", e.SelectedSprite().Name},
			{1, "animation name", e.SelectedAnimation().Name},
			{1, "frame duration", "08"},
		} {
			mode(field.mode)
			e.Field, e.Input = field.name, field.value
			e.InputField.Focus(e.Input)
			send(interaction.Input{Primary: true, Keys: []string{"Y"}})
			importClick(t, w, w.historyBounds(true).Min)
			if e.Frame != 0 || e.Field != field.name || w.canRestore(true) {
				t.Fatal("history stole text focus", field)
			}
			send(interaction.Input{Keys: []string{"Enter"}})
			if e.Field != "" || e.Dirty || w.canRestore(false) || !w.canRestore(true) {
				t.Fatal("unchanged field branched", field)
			}
		}
		mode(0)
		send(interaction.Input{Primary: true, Shift: true, Keys: []string{"Z"}})
		if e.AnimationMode || e.Frame != 20 {
			t.Fatal("redo changed modes or lost selection")
		}
		mode(1)
		l = w.actorLayout()
		if !animations.FrameRow(l, 20).In(l.Clip) {
			t.Fatal("restored frame offscreen", size)
		}
		send(interaction.Input{Cursor: l.Right.Min.Add(w.ContentBounds().Min), WheelY: 40})
		if animations.FrameRow(w.actorLayout(), 20).In(l.Clip) {
			t.Fatal("restore locked scrolling")
		}
		send(interaction.Input{Primary: true, Keys: []string{"Z"}})
		e.Field, e.Input = "frame duration", "12"
		send(interaction.Input{Keys: []string{"Enter"}})
		send(interaction.Input{Primary: true, Keys: []string{"Y"}})
		if w.canRestore(true) || len(e.SelectedAnimation().Frames) != 20 || e.SelectedAnimation().Frames[0].Ticks != 12 {
			t.Fatal("stale redo survived branch")
		}
	}
}

func TestSpriteDragAllowsFocusLossUpdate(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	screen := ebiten.NewImage(848, 620)
	defer screen.Dispose()
	defer ebiten.SetRunnableOnUnfocused(ebiten.IsRunnableOnUnfocused())
	check := func(want bool) {
		t.Helper()
		w.Draw(screen)
		if ebiten.IsRunnableOnUnfocused() != want {
			t.Fatalf("run on focus loss = %v, want %v", !want, want)
		}
	}
	check(false)
	w.actors.Dragging = true
	check(true)
	w.actors.Dragging = false
	w.actors.Browsers[0].Resizing = true
	check(true)
	w.cancelActorNavigation()
	check(false)
}
