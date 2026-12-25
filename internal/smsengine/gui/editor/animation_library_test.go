package editor

import (
	"fmt"
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func animationWorkspace(t *testing.T, size image.Point) *workspace {
	t.Helper()
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(size.X, size.Y)
	w.selectTab(shell.SpritesTab)
	_, click := navigationInput(t, w)
	click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
	if !w.actors.AnimationMode {
		t.Fatal("could not enter Animations")
	}
	return w
}

func animationRowFor(t *testing.T, l actorview.Layout, index int) image.Rectangle {
	t.Helper()
	for i, row := range l.Rows {
		if row.Index == index {
			return l.AnimationRow(i)
		}
	}
	t.Fatal("animation missing from right panel", index)
	return image.Rectangle{}
}

func TestAnimationBrowser(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		b := &e.Browsers[actorview.Animation]
		filter := func(q string) {
			at := w.actorLayout().AnimationSearch().Min
			click(at)
			b.Field.SelectAll(b.Query)
			send(at, interaction.Input{Text: []rune(q)})
		}
		for i := 1; i <= 30; i++ {
			name := fmt.Sprintf("Turn %02d", i)
			if i == 17 || i == 29 {
				name = "Jump " + name
			}
			e.Library.Animations = append(e.Library.Animations, actor.Animation{ID: fmt.Sprintf("turn-%d", i), Name: name, Frames: []actor.Frame{{Sprite: "player-marker", Ticks: 3}}})
		}
		filter(" zZ ")
		if len(w.actorLayout().Rows) != 0 {
			t.Fatal("expected no matches")
		}
		send(w.actorLayout().AnimationSearch().Min, interaction.Input{Keys: []string{"Escape"}})
		if b.Query != "" || b.Field.Focused() {
			t.Fatal("Esc did not clear search")
		}
		filter("jUMp")
		for _, action := range []string{"rename", "copy", "delete"} {
			clickSpriteCommand(t, w, action)
		}
		if e.Animation != 0 || e.Field != "" || len(e.Library.Animations) != 31 || w.canRestore(false) {
			t.Fatal("acted on a filtered selection")
		}
		e.Playing, e.Frame, e.PreviewTicks = true, 1, 7
		click(animationRowFor(t, w.actorLayout(), 17).Min)
		if e.Animation != 17 || e.Frame != 0 || e.PreviewTicks != 0 || e.Playing {
			t.Fatal("switch did not reset preview")
		}
		clickSpriteCommand(t, w, "delete")
		clickSpriteCommand(t, w, "delete")
		if len(e.Library.Animations) != 30 || e.SelectedAnimation().ID != "turn-29" || b.Query != "jUMp" {
			t.Fatal("double delete or lost next match")
		}
		w.restore(false)
		if e.Animation != 17 || w.canRestore(false) {
			t.Fatal("browser added history")
		}
		w.restore(true)
		filter(" ")
		send(w.actorLayout().AnimationSearch().Min, interaction.Input{Keys: []string{"Escape"}})
		l := w.actorLayout()
		if !l.AnimationSearch().In(l.Right) || l.Explorer.Header.Empty() || l.Bar.Track.Empty() {
			t.Fatal("right list missing")
		}
		send(l.Right.Min, interaction.Input{WheelY: -22})
		l = w.actorLayout()
		if !animationRowFor(t, l, 29).In(l.Clip) {
			t.Fatal("last animation unreachable", animationRowFor(t, l, 29), l.Clip)
		}
		click(animationRowFor(t, l, 29).Min)
		w.selectTab(shell.TilesTab)
		w.selectTab(shell.SpritesTab)
		w.Layout(848, 620)
		l = w.actorLayout()
		if e.Animation != 29 || !animationRowFor(t, l, 29).In(l.Clip) {
			t.Fatal("resize hid the last animation")
		}
		w.restore(false)
		if w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("navigation added history")
		}
	}
}

func TestAnimationEmptyAndFilteredDelete(t *testing.T) {
	w := openGraphicsFixture(t, "gotiles")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	w.actors.AnimationMode = true
	e := &w.actors
	sprite := actor.Sprite{ID: "dot", Name: "Dot", Parts: []actor.Part{{Tile: 1}}}
	clickSpriteCommand(t, w, "create")
	if e.SelectedAnimation() != nil || w.canRestore(false) || w.hasProjectEdits() {
		t.Fatal("created an animation without a pose")
	}
	e.Library.Sprites = []actor.Sprite{sprite}
	_, click := navigationInput(t, w)
	clickSpriteCommand(t, w, "create")
	if !w.actorLayout().Strip.Empty() || e.SelectedAnimation() != nil || w.canRestore(false) {
		t.Fatal("implicit selection created an animation")
	}
	click(w.actorCards(w.actorLayout()).card(0).Min)
	clickSpriteCommand(t, w, "create")
	dragAnimationSource(t, w, 0, 0)
	if e.SelectedAnimation().Frames[0].Sprite != sprite.ID {
		t.Fatal("changed only pose")
	}
	w.restore(false)
	if e.SelectedAnimation() != nil || w.canRestore(false) {
		t.Fatal("only pose added history", e.SelectedAnimation(), w.canRestore(false), w.Logs.Latest.Footer)
	}
	w.restore(true)

	clickSpriteCommand(t, w, "copy")
	b := &e.Browsers[actorview.Animation]
	b.Query = "copy"
	clickSpriteCommand(t, w, "delete")
	if b.Query != "" || e.Animation != 0 || len(e.Library.Animations) != 1 {
		t.Fatal("last filtered result left an invisible selection")
	}
}

func TestAnimationNameAndDependency(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		command := func(action string) { clickSpriteCommand(t, w, action) }
		command("delete")
		if !strings.Contains(w.Logs.Latest.Footer, "spinning-coin") || w.hasProjectEdits() {
			t.Fatal("missing pickup dependency")
		}
		b := &e.Browsers[actorview.Animation]
		pt := w.actorLayout().AnimationSearch().Min
		click(pt)
		send(pt, interaction.Input{Text: []rune("spin")})
		key := func(k string) { send(pt, interaction.Input{Keys: []string{k}}) }
		command("rename")
		if e.Input != "Coin spin" {
			t.Fatal("wrong rename target")
		}
		key("Escape")
		command("rename")
		paste := func(text string) {
			send(pt, interaction.Input{Text: []rune(text), Keys: []string{"V"}, Primary: true})
		}
		paste("two\nlines")
		if e.Input != "Coin spin" {
			t.Fatal("multiline paste replaced the name")
		}
		paste("  ")
		key("Enter")
		if e.Field != "animation name" || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("blank rename dismissed or committed")
		}
		paste(" Pivot ")
		key("Enter")
		if b.Query != "" || e.Field != "" || e.SelectedAnimation().Name != "Pivot" {
			t.Fatal("rename hid target", b.Query, e.Input)
		}
		w.restore(false)
		if e.SelectedAnimation().Name != "Coin spin" || w.hasProjectEdits() {
			t.Fatal("rename undo")
		}
		command("delete")
		if !w.canRestore(true) {
			t.Fatal("rejected deletion branched")
		}
		w.restore(true)
		root := w.project.Root
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		if e.Library.Animations[0].ID != "coin-spin" || e.Library.Animations[0].Name != "Pivot" || e.Library.Entities[3].Animation != "coin-spin" {
			t.Fatal("rename broke pickup reference")
		}
	}
}

// Drag a visible source onto a frame, or past the end for an append.
func dragAnimationSource(t *testing.T, w *workspace, source, target int) {
	t.Helper()
	send, _ := navigationInput(t, w)
	l := w.actorLayout()
	c := w.actorCards(l)
	i := slices.Index(c.visible(&w.actors.FrameBrowser), source)
	if i < 0 {
		t.Fatalf("source %d is not visible", source)
	}
	v := l.Timeline
	if target < 0 {
		send(l.Ruler.Min, interaction.Input{WheelY: -300000})
		v = w.actorLayout().Timeline
	}
	to := image.Pt(v.X(v.End())+2, v.Track.Min.Y+12)
	if target >= 0 {
		r := v.Block(target).Intersect(v.Track)
		to = r.Min.Add(r.Size().Div(2))
	}
	if !to.In(v.Track) {
		t.Fatalf("unreachable drop: %v in %v", to, v.Track)
	}
	send(c.card(i).Min, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
	send(to, interaction.Input{Left: interaction.Button{Down: true}})
	send(to, interaction.Input{})
}

func clickAnimationControl(t *testing.T, w *workspace, action string) {
	t.Helper()
	send, click := navigationInput(t, w)
	l := w.actorLayout()
	send(l.Right.Min.Add(image.Pt(12, 12)), interaction.Input{WheelY: 150})
	l = w.actorLayout()
	if action == "duration" || action == "offset" || action == "reset" {
		if !l.Panels[1].Header.In(l.Clip) {
			click(l.Explorer.Header.Min)
			l = w.actorLayout()
		}
		if l.Panels[1].Body.Empty() {
			click(l.Panels[1].Header.Min)
			l = w.actorLayout()
		}
	}
	for i, c := range l.View.Controls {
		if c.Action == action {
			r := l.ControlBounds(i)
			if r.Empty() || !(r.In(l.Clip) || r.In(l.Bottom) || r.In(l.Strip)) {
				t.Fatalf("cannot reach %s in %v: %v", action, l.Clip, r)
			}
			click(r.Min)
			return
		}
	}
	t.Fatal("no control", action)
}

func TestAnimationTurn(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		command := func(action string) { clickSpriteCommand(t, w, action) }
		frame := func(action string) { clickAnimationControl(t, w, action) }
		enter := func(s string) {
			e.InputField.SelectAll(e.Input)
			send(image.Point{}, interaction.Input{Text: []rune(s)})
			send(image.Point{}, interaction.Input{Keys: []string{"Enter"}})
			if e.Field != "" {
				t.Fatal("failed to confirm", s)
			}
		}
		selectPose := func(i int) {
			click(ui.ToolButtonBounds(w.actorLayout().List, 0).Min)
			click(w.actorCards(w.actorLayout()).card(i).Min)
			click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
			if e.Sprite != i || !e.AnimationMode {
				t.Fatal("pose source", i)
			}
		}
		selectPose(0)
		click(w.actorCards(w.actorLayout()).card(0).Min)
		command("create")
		command("create")
		a := e.SelectedAnimation()
		if len(e.Library.Animations) != 2 || !a.Loop || !slices.Equal(a.Frames, []actor.Frame{{Sprite: "player-marker", Ticks: 8}}) {
			t.Fatal("creation defaults or rapid repeat")
		}
		command("rename")
		enter("Turn")
		frame("duration")
		enter("3")
		selectPose(1)
		dragAnimationSource(t, w, 1, -1)
		frame("duration")
		enter("11")
		selectPose(2)
		dragAnimationSource(t, w, 2, -1)
		frame("duration")
		enter("18")
		original := []actor.Frame{{Sprite: "player-marker", Ticks: 3}, {Sprite: "gold-coin", Ticks: 11}, {Sprite: "blue-gem", Ticks: 18}}
		if !slices.Equal(e.SelectedAnimation().Frames, original) {
			t.Fatal("turn", e.SelectedAnimation())
		}

		command("copy")
		command("copy")
		if e.Animation != 2 || e.Frame != 0 || e.SelectedAnimation().Name != "Turn copy" {
			t.Fatal("copy or rapid repeat")
		}
		command("rename")
		enter("Turn back")
		frame("earlier")
		frame("later")
		frame("later")
		frame("later")
		a = e.SelectedAnimation()
		if e.Frame != 2 || a.Frames[2] != original[0] || a.Duration() != 32 {
			t.Fatal("moving to end split a frame")
		}
		w.restore(false)
		if e.Frame != 1 || e.SelectedAnimation().Frames[1] != original[0] {
			t.Fatal("unavailable Later created a step")
		}
		w.restore(true)
		frame("earlier")

		click(w.actorCards(w.actorLayout()).card(1).Min)
		dragAnimationSource(t, w, 1, 1)
		frame("duration")
		enter("17")
		want := []actor.Frame{original[1], {Sprite: "gold-coin", Ticks: 17}, original[2]}
		if !slices.Equal(e.Library.Animations[1].Frames, original) || !slices.Equal(e.SelectedAnimation().Frames, want) {
			t.Fatal("source changed or copied timing wrong", e.SelectedAnimation())
		}
		click(w.actorCards(w.actorLayout()).card(2).Min)
		dragAnimationSource(t, w, 2, -1)
		if e.Frame != 3 || e.SelectedAnimation().Frames[3] != (actor.Frame{Sprite: "blue-gem", Ticks: 8}) {
			t.Fatal("append from middle")
		}
		w.restore(false)
		if e.Frame != 1 || !w.canRestore(true) {
			t.Fatal("append undo")
		}
		frame("remove")
		if e.Frame != 1 || e.SelectedAnimation().Frames[1] != original[2] || w.canRestore(true) {
			t.Fatal("middle removal did not select successor and branch")
		}
		w.restore(false)
		root := w.project.Root
		w.project.Root = w.project.Manifest
		if w.save() == nil || !w.hasUnsavedChanges() {
			t.Fatal("failed save lost turn")
		}
		w.project.Root = root
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		cfg, err := w.project.ReadConfig()
		if err != nil || !reflect.DeepEqual(cfg.ActorLibrary, &e.Library) {
			t.Fatal("manifest differs", err)
		}

		command("delete")
		if len(e.Library.Animations) != 2 {
			t.Fatal("unused copy survived delete")
		}
		if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
			t.Fatal("no close guard", err)
		}
		send(image.Point{}, interaction.Input{Keys: []string{"Escape"}})
		if !w.hasProjectEdits() || len(e.Library.Animations) != 2 {
			t.Fatal("cancel discarded deletion")
		}
		other := openGraphicsFixture(t, "gotiles").project.Root
		w.ConfirmFolder(other)
		if w.Dialog != shell.ReplaceDialog {
			t.Fatal("no replacement guard")
		}
		send(image.Point{}, interaction.Input{Keys: []string{"Enter"}})
		if w.project.Root != other || w.hasProjectEdits() {
			t.Fatal("discard failed")
		}
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(&e.Library, cfg.ActorLibrary) || w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("saved turn not recovered")
		}
	}
}

func TestAnimationTimeline(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		a := e.SelectedAnimation()
		a.Frames = make([]actor.Frame, 127)
		for i := range a.Frames {
			a.Frames[i] = actor.Frame{Sprite: e.Library.Sprites[i%len(e.Library.Sprites)].ID, Ticks: uint16(i + 1)}
		}
		before := slices.Clone(a.Frames)
		frame := func(action string) { clickAnimationControl(t, w, action) }
		frame("earlier")
		dragAnimationSource(t, w, 0, -1)
		send(w.actorLayout().Ruler.Min, interaction.Input{Keys: []string{"Home"}})
		// Reach every block, including frames wider than the viewport.
		for i := range a.Frames {
			l := w.actorLayout()
			if i > 0 {
				send(l.Ruler.Min, interaction.Input{Keys: []string{"ArrowRight"}})
				l = w.actorLayout()
			}
			r := l.Timeline.Block(i)
			if !r.Min.In(l.Timeline.Track) {
				t.Fatal("unreachable block", i, r)
			}
			click(r.Min)
			if e.Frame != i || e.Playing || e.PreviewTicks != 0 || a.Frames[i] != before[i] {
				t.Fatal("bad selection", i)
			}
		}
		frame("later")
		l := w.actorLayout()
		if e.Frame != 126 || w.canRestore(false) || w.hasProjectEdits() || !slices.Equal(before, a.Frames) {
			t.Fatal("boundary edit")
		}
		send(l.Ruler.Min, interaction.Input{WheelY: 50})
		if w.actorLayout().Timeline.Block(126).Min.In(l.Timeline.Track) {
			t.Fatal("wheel did not move")
		}
		send(l.Ruler.Min, interaction.Input{Keys: []string{"End"}})
		l = w.actorLayout()
		click(l.Timeline.Block(126).Min)
		frame("earlier")
		if e.Frame != 125 || a.Frames[125] != before[126] || !w.actorLayout().Timeline.Block(125).Min.In(l.Timeline.Track) {
			t.Fatal("Earlier lost pose or scroll")
		}
		w.restore(false)
		if e.Frame != 126 || !slices.Equal(before, e.SelectedAnimation().Frames) || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("navigation added history")
		}
		dragAnimationSource(t, w, 0, -1)
		frame("later")
		if !w.canRestore(true) {
			t.Fatal("boundary consumed redo")
		}
		w.restore(true)
		frame("later")
		if !slices.Equal(before, e.SelectedAnimation().Frames) || e.Frame != 126 {
			t.Fatal("Later lost duration")
		}
	}
}

func TestAnimationFrameLimits(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		frame := func(action string) { clickAnimationControl(t, w, action) }
		a := e.SelectedAnimation()
		// Remove first, then try every unavailable operation on the sole survivor.
		last := a.Frames[1]
		frame("remove")
		if len(a.Frames) != 1 || a.Frames[0] != last || e.Frame != 0 {
			t.Fatal("first removal")
		}
		for _, action := range []string{"remove", "earlier", "later"} {
			frame(action)
		}
		w.restore(false)
		if w.hasProjectEdits() || len(e.SelectedAnimation().Frames) != 2 {
			t.Fatal("only-frame edit")
		}
		e.Frame = 1
		frame("remove")
		if e.Frame != 0 || len(e.SelectedAnimation().Frames) != 1 {
			t.Fatal("last removal")
		}
		w.restore(false)
		e.SelectedAnimation().Frames[1].Ticks = 65519
		dragAnimationSource(t, w, 0, -1)
		if e.SelectedAnimation().Duration() != 65535 || e.Frame != 2 {
			t.Fatal("exact tick ceiling")
		}
		dragAnimationSource(t, w, 0, -1)
		w.restore(false)
		if e.SelectedAnimation().Duration() != 65527 || w.canRestore(false) {
			t.Fatal("over-limit append")
		}
		_, click := navigationInput(t, w)
		click(w.actorCards(w.actorLayout()).card(2).Min)
		dragAnimationSource(t, w, 2, 1)
		if e.SelectedAnimation().Frames[1].Sprite != "blue-gem" || e.SelectedAnimation().Duration() != 65527 {
			t.Fatal("lost timing on replacement")
		}
	}
}

func TestAnimationCloseAndReopen(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		original := e.SelectedAnimation().Clone()
		l := w.actorLayout()
		create := slices.IndexFunc(actorview.ActorLibrary, func(c actorview.Control) bool { return c.Action == "create" })
		button := actorview.ActorLibrary[create]
		enabled := func() bool { _, ok := w.animationCommand(button, w.actorLayout()); return ok }
		if !l.BrowserButton(create).In(l.Bottom) || enabled() || e.FrameSource() != nil {
			t.Fatal("create must start disabled in the bottom list")
		}
		p := w.actorCards(l).card(0).Min
		click(p)
		if !enabled() {
			t.Fatal("create disabled after a pick")
		}
		send(p, interaction.Input{Primary: true, Left: interaction.Button{Clicked: true, Down: true}})
		send(p, interaction.Input{})
		clickSpriteCommand(t, w, "create")
		if enabled() || len(e.Library.Animations) != 1 {
			t.Fatal("last deselection left create enabled")
		}
		click(l.Explorer.Header.Min)
		clickAnimationControl(t, w, "play")
		if !e.Playing {
			t.Fatal("play did not start")
		}
		clickAnimationControl(t, w, "close_timeline")
		closed := w.actorLayout()
		if e.Playing || !closed.Strip.Empty() || !closed.Ruler.Empty() || !closed.Timeline.Track.Empty() || closed.Canvas.Viewport.Dy() <= l.Canvas.Viewport.Dy() || closed.AnimationSearch().Empty() {
			t.Fatal("closing must stop playback, free the canvas and show the right list")
		}
		for i, c := range closed.View.Controls {
			if c.Action != "generate" && !closed.ControlBounds(i).Empty() {
				t.Fatal("hidden control remains interactive", c.Action)
			}
		}
		for _, key := range []string{"Space", "Delete", "ArrowRight"} {
			send(closed.Canvas.Viewport.Min, interaction.Input{Keys: []string{key}})
		}
		click(animationRowFor(t, closed, 0).Min)
		if w.actorLayout().Strip.Empty() || e.Playing || !reflect.DeepEqual(e.SelectedAnimation(), &original) || w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("reopening an animation should be view-only")
		}
		clickAnimationControl(t, w, "close_timeline")
		click(w.actorCards(w.actorLayout()).card(1).Min)
		clickSpriteCommand(t, w, "create")
		if w.actorLayout().Strip.Empty() || len(e.Library.Animations) != 2 || e.SelectedAnimation().Frames[0].Sprite != e.Library.Sprites[1].ID {
			t.Fatal("creating while closed should open the new animation")
		}
		w.restore(false)
		if w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("creation was not a single edit")
		}
	}
}

func TestAnimationOptionsAtLibraryLimit(t *testing.T) {
	w := animationWorkspace(t, image.Pt(848, 620))
	e := &w.actors
	for i := 1; i < 64; i++ {
		a := e.SelectedAnimation().Clone()
		a.ID = fmt.Sprintf("loop-%d", i)
		e.Library.Animations = append(e.Library.Animations, a)
	}
	send, click := navigationInput(t, w)
	l := w.actorLayout()
	click(w.actorCards(l).card(2).Min)
	clickSpriteCommand(t, w, "create")
	if w.canRestore(false) || len(e.Library.Animations) != 64 {
		t.Fatal("quick create exceeded the library limit")
	}
	click(l.AnimationOptions().Min)
	if e.Track.Draft.Kind != "generate" {
		t.Fatal("existing animations should still allow edits")
	}
	e.Track.Draft.Target = 1 // Append
	send(l.Canvas.Viewport.Min, interaction.Input{Keys: []string{"Enter"}})
	if len(e.Library.Animations) != 64 || len(e.SelectedAnimation().Frames) != 3 || e.SelectedAnimation().Frames[2].Sprite != e.Library.Sprites[2].ID {
		t.Fatal("append did not update the open animation")
	}
	w.restore(false)
	if w.canRestore(false) || len(e.SelectedAnimation().Frames) != 2 {
		t.Fatal("append was not one edit")
	}
}
