package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/animations"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestAnimationDirectEditing(t *testing.T) {
	w := animationWorkspace(t, image.Pt(848, 620))
	e := &w.actors
	send, click := navigationInput(t, w)
	a := e.SelectedAnimation()
	a.Frames = []actor.Frame{{Sprite: "gold-coin", Ticks: 8}, {Sprite: "coin-edge", Ticks: 8}, {Sprite: "blue-gem", Ticks: 8}, {Sprite: "coin-edge", Ticks: 8}}
	original := slices.Clone(a.Frames)
	drag := func(p, q image.Point) {
		send(p, interaction.Input{Left: interaction.Button{Down: true, Clicked: true}})
		send(q, interaction.Input{Left: interaction.Button{Down: true}})
		send(q, interaction.Input{})
	}
	track := func(i int) image.Rectangle { return w.actorLayout().Timeline.Block(i) }
	check := func(n, ticks int) {
		t.Helper()
		seq := e.SelectedAnimation()
		if len(seq.Frames) != n || int(seq.Duration()) != ticks {
			t.Fatal(seq)
		}
		snapshot := slices.Clone(seq.Frames)
		w.restore(false)
		if slices.Equal(snapshot, e.SelectedAnimation().Frames) {
			t.Fatal("missing edit")
		}
		w.restore(true)
		if !slices.Equal(snapshot, e.SelectedAnimation().Frames) {
			t.Fatal("redo")
		}
	}
	p := track(1).Max.Sub(image.Pt(2, 4))
	drag(p, p.Add(image.Pt(4*w.actorLayout().Timeline.Scale, 0)))
	check(4, 36)
	drag(track(3).Min, track(0).Min)
	check(4, 36)
	if e.SelectedAnimation().Frames[2].Ticks != 12 {
		t.Fatal("lost resize")
	}
	key := func(k string, ctrl bool) { send(track(0).Min, interaction.Input{Primary: ctrl, Keys: []string{k}}) }
	key("D", true)
	check(5, 44)
	key("Delete", false)
	check(4, 36)
	for range 4 {
		w.restore(false)
	}
	if !slices.Equal(original, e.SelectedAnimation().Frames) || w.canRestore(false) {
		t.Fatal("drag was not atomic")
	}

	drag(w.actorCards(w.actorLayout()).card(2).Min, track(1).Min)
	check(5, 40)
	if e.SelectedAnimation().Frames[1].Sprite != "blue-gem" {
		t.Fatal("drop missed")
	}
	click(track(0).Min)
	send(track(1).Min, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}, Shift: true})
	send(track(1).Min, interaction.Input{})
	key("X", true)
	check(3, 24)
	key("V", true)
	check(5, 40)
	r := w.actorLayout().Ruler.Min
	drag(r, r.Add(image.Pt(w.actorLayout().Timeline.Scale*10, 0)))
	if e.Frame != 1 || e.PreviewTicks != 10 {
		t.Fatal("scrub", e.Frame, e.PreviewTicks)
	}
}

func TestAnimationCreationOptions(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		clickAnimationControl(t, w, "close_timeline")
		l := w.actorLayout()
		arrow := l.AnimationOptions()
		d := &e.Track.Draft
		click(arrow.Min)
		if d.Kind != "" || w.canRestore(false) || !l.Strip.Empty() {
			t.Fatal("options used the active document without a sprite selection")
		}
		cards := w.actorCards(l)
		click(cards.card(2).Min)
		p := cards.card(0).Min
		send(p, interaction.Input{Primary: true, Left: interaction.Button{Clicked: true, Down: true}})
		send(p, interaction.Input{})
		click(arrow.Max.Sub(image.Pt(1, 1)))
		if d.Kind != "generate" || len(d.Sources) != 2 || d.Sources[0].ID != e.Library.Sprites[2].ID || d.Sources[1].ID != e.Library.Sprites[0].ID {
			t.Fatal("options lost the numbered selection", d.Sources)
		}
		send(p, interaction.Input{Keys: []string{"Escape"}})
		if d.Kind != "" || !w.actorLayout().Strip.Empty() || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("cancelling creation changed the project or opened a timeline")
		}
		click(arrow.Min)
		send(p, interaction.Input{Keys: []string{"Enter"}})
		if d.Kind != "" || w.actorLayout().Strip.Empty() || len(e.Library.Animations) != 2 || len(e.SelectedAnimation().Frames) != 2 || e.SelectedAnimation().Frames[0].Sprite != e.Library.Sprites[2].ID {
			t.Fatal("options did not create and open the ordered animation")
		}
		w.restore(false)
		if w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("advanced creation must undo in one step")
		}
	}
}

func TestAnimationGeneratorProject(t *testing.T) {
	w := animationWorkspace(t, image.Pt(848, 620))
	e := &w.actors
	send, click := navigationInput(t, w)
	l := w.actorLayout()

	cards := w.actorCards(w.actorLayout())
	click(cards.card(0).Min)
	at := cards.card(2).Min
	send(at, interaction.Input{Shift: true, Left: interaction.Button{Clicked: true, Down: true}})
	send(at, interaction.Input{})
	click(l.AnimationOptions().Min)
	if len(e.Track.Draft.Sources) != 3 {
		t.Fatal("range", e.Track.Draft)
	}
	e.Track.Draft.Config.Pattern = "Ping-pong"
	e.Track.Draft.Config.Anchor = "center"
	send(at, interaction.Input{Keys: []string{"Enter"}})
	if len(e.Library.Animations) != 2 || e.SelectedAnimation().Duration() != 32 {
		t.Fatal("generate", e.SelectedAnimation())
	}
	w.restore(false)
	if len(e.Library.Animations) != 1 || w.canRestore(false) {
		t.Fatal("one edit")
	}
	w.restore(true)
	send(at, interaction.Input{Shift: true, Keys: []string{"ArrowLeft"}})
	if e.SelectedAnimation().Frames[0].X != -1 {
		t.Fatal("offset")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if a := w.actors.Library.Animations[1]; a.Anchor != "center" || a.Frames[0].X != -1 || a.Duration() != 32 {
		t.Fatal("lost alignment", a)
	}
}

func TestAnimationEventsAndSets(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		l := w.actorLayout()
		point := func(tick int) image.Point { return image.Pt(l.Timeline.X(tick), l.Markers.Min.Y+6) }
		input := func(in interaction.Input) { send(point(4), in) }
		key := func(name string) { input(interaction.Input{Keys: []string{name}}) }
		click(point(4))
		input(interaction.Input{Text: []rune("attack_hit")})
		key("Enter")
		events := func() []actor.Event { return e.SelectedAnimation().Events }
		if len(events()) != 1 || events()[0].Name != "attack_hit" || events()[0].Tick != 4 {
			t.Fatal(events(), e.Track.Draft)
		}
		send(point(4), interaction.Input{Left: interaction.Button{Down: true, Clicked: true}})
		send(point(11), interaction.Input{Left: interaction.Button{Down: true}})
		send(point(11), interaction.Input{})
		if events()[0].Tick != 11 || e.Frame != 1 {
			t.Fatal("drag", events())
		}
		w.restore(false)
		if events()[0].Tick != 4 {
			t.Fatal("undo drag")
		}
		w.restore(true)
		click(point(11))
		input(interaction.Input{Primary: true, Keys: []string{"D"}})
		if len(events()) != 2 {
			t.Fatal("duplicate")
		}
		key("Delete")
		if len(events()) != 1 {
			t.Fatal("delete")
		}
		for i, c := range l.View.Tools {
			if c.Action == "sets" {
				click(animations.ToolBounds(l, i).Min)
			}
		}
		if e.Track.Draft.Kind != "sets" {
			t.Fatal("sets")
		}
		e.Track.Draft.Config.Name = "Hero"
		key("Enter")
		if len(e.Library.Sets) != 1 {
			t.Fatal("missing set", e.Track.Draft)
		}
		w.restore(false)
		if len(e.Library.Sets) != 0 {
			t.Fatal("undo set")
		}
		w.restore(true)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if len(events()) != 1 || events()[0].Tick != 11 || e.Library.Sets[0] != "Hero" {
			t.Fatal("lost authoring metadata")
		}
	}
}

func TestAnimationCancelAndTiming(t *testing.T) {
	w := animationWorkspace(t, image.Pt(1160, 820))
	e := &w.actors
	send, click := navigationInput(t, w)
	l := w.actorLayout()
	a := e.SelectedAnimation()
	f := l.Timeline.Block(0)
	p := f.Max.Sub(image.Pt(3, 8))
	send(p, interaction.Input{Left: interaction.Button{Down: true, Clicked: true}})
	send(p.Add(image.Pt(80, 0)), interaction.Input{Left: interaction.Button{Down: true}, Keys: []string{"Escape"}})
	send(p, interaction.Input{})
	if e.Track.Drag.Kind != "" || w.canRestore(false) || a.Frames[0].Ticks != 8 {
		t.Fatal("cancel")
	}
	click(l.Ruler.Min.Add(image.Pt(7*l.Timeline.Scale, 0)))
	e.Playing = true
	w.animationEditor().Advance()
	if e.Frame != 1 || e.PreviewTicks != 8 {
		t.Fatal("boundary")
	}
	e.PreviewTicks = 15
	w.animationEditor().Advance()
	if e.Frame != 0 || e.PreviewTicks != 0 || w.canRestore(false) {
		t.Fatal("loop")
	}
	e.PreviewTicks = 15
	a.Loop = false
	w.animationEditor().Advance()
	if e.Playing || e.Frame != 1 || e.PreviewTicks != 15 {
		t.Fatal("hold")
	}
}

func TestAnimationDirectionalWorkflow(t *testing.T) {
	w := openGraphicsFixture(t, "grimoires")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	send, click := navigationInput(t, w)
	click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
	l := w.actorLayout()
	e := &w.actors
	for _, sp := range e.Library.Sprites[:12] {
		e.Track.Sources = append(e.Track.Sources, sp.ID)
	}
	e.FrameSourceID = e.Track.Sources[0]
	tool := func(action string) {
		t.Helper()
		for i, c := range l.View.Tools {
			if c.Action == action {
				click(animations.ToolBounds(l, i).Min)
				return
			}
		}
		t.Fatal(action)
	}
	cell := func(body image.Rectangle, row, col, columns int) {
		click(ui.PanelButtonBounds(body.Inset(-ui.PanelPadding), ui.PanelPadding+row*36, col, columns, ui.PanelButtonHeight).Min.Add(image.Pt(4, 4)))
	}
	enter := func() { send(l.Canvas.Viewport.Min, interaction.Input{Keys: []string{"Enter"}}) }
	click(l.AnimationOptions().Min)
	box := ui.LayoutDialog(w.ContentBounds().Size(), 734, 366)
	for _, action := range []string{"template", "template", "directions"} {
		for i, c := range l.View.Generator {
			if c.Action == action {
				cell(box.Body, i/4, i%4, 4)
			}
		}
	}
	d := &e.Track.Draft
	if d.Template != 2 || len(d.Variants) != 4 {
		t.Fatalf("template %d, %d variants, %s", d.Template, len(d.Variants), d.Problem)
	}
	enter()
	if len(e.Library.Animations) != 4 {
		t.Fatal(d.Problem)
	}
	for _, a := range e.Library.Animations {
		if !a.Loop || a.Duration() != 32 || len(a.Frames) != 4 || a.Frames[1] != a.Frames[3] {
			t.Fatal(a)
		}
	}
	w.restore(false)
	if len(e.Library.Animations) != 0 {
		t.Fatal("generation was not a single edit")
	}
	w.restore(true)
	tool("skin")
	cell(ui.LayoutDialog(w.ContentBounds().Size(), 500, 116).Body, 0, 0, 2)
	if d.Depth != 1 {
		t.Fatal("missing preview depth")
	}
	send(l.Canvas.Viewport.Min, interaction.Input{Keys: []string{"Escape"}})
	if e.Track.Depth != 0 || d.Kind != "" {
		t.Fatal("cancelled tint changed preview")
	}
}

func TestAnimationLegacyProject(t *testing.T) {
	w := animationWorkspace(t, image.Pt(1160, 820))
	e := &w.actors
	send, click := navigationInput(t, w)
	l := w.actorLayout()
	at := l.AnimationSearch().Min.Add(image.Pt(12, 12))
	click(at)
	send(at, interaction.Input{Text: []rune("coin")})
	send(at, interaction.Input{Keys: []string{"Delete"}})
	if !e.Browsers[actorview.Animation].Field.Focused() || w.hasProjectEdits() {
		t.Fatal("search did not own input")
	}
	click(ui.ToolButtonBounds(l.List, 0).Min)
	if w.actorSearching() {
		t.Fatal("explorer consumed sprite keys")
	}
	click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
	send(at, interaction.Input{Keys: []string{"ArrowRight"}})
	if e.Frame != 1 || w.canRestore(false) {
		t.Fatal("navigation over explorer")
	}
	want := []actor.Frame{{Sprite: "gold-coin", Ticks: 8}, {Sprite: "coin-edge", Ticks: 8}}
	check := func() {
		t.Helper()
		a := e.SelectedAnimation()
		if a == nil || a.ID != "coin-spin" || a.Anchor != "" || !a.Loop || !slices.Equal(a.Frames, want) || a.FrameAt(7) != "gold-coin" || a.FrameAt(8) != "coin-edge" || a.FrameAt(16) != "gold-coin" {
			t.Fatalf("legacy animation changed: %+v", a)
		}
		for _, f := range a.Frames {
			if _, ok := e.Library.Sprite(f.Sprite); !ok {
				t.Fatal(f.Sprite)
			}
		}
	}
	check()
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestAnimationSpriteDrops(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		send, click := navigationInput(t, w)
		a := e.SelectedAnimation()
		a.Frames = []actor.Frame{{Sprite: "gold-coin", Ticks: 5, X: -3}, {Sprite: "gold-coin", Ticks: 7, Y: 4}, {Sprite: "gold-coin", Ticks: 8}}
		a.Events = []actor.Event{{Name: "swing", Frame: 2}, {Name: "hit", Tick: 9}}
		original := a.Clone()

		l := w.actorLayout()
		cards := w.actorCards(l)
		click(cards.card(2).Min)
		send(cards.card(0).Min, interaction.Input{Primary: true, Left: interaction.Button{Clicked: true, Down: true}})
		send(cards.card(0).Min, interaction.Input{})
		dragAnimationSource(t, w, 2, 2)
		if !slices.Equal(a.Frames, original.Frames) || w.canRestore(false) {
			t.Fatal("partial replacement when two sprites cannot fit")
		}
		dragAnimationSource(t, w, 2, 0)
		want := slices.Clone(original.Frames)
		want[0].Sprite = "blue-gem"
		want[1].Sprite = "player-marker"
		if !slices.Equal(a.Frames, want) || !slices.Equal(a.Events, original.Events) {
			t.Fatal("replacement changed timing, offsets or events", a)
		}
		w.restore(false)
		if !slices.Equal(e.SelectedAnimation().Frames, original.Frames) || w.canRestore(false) {
			t.Fatal("undo batch")
		}
		w.restore(true)
		if !slices.Equal(e.SelectedAnimation().Frames, want) {
			t.Fatal("redo batch")
		}

		// One sprite fills a non-contiguous target selection without changing its gaps.
		click(l.Timeline.Block(0).Min)
		send(l.Timeline.Block(2).Min, interaction.Input{Primary: true, Left: interaction.Button{Down: true, Clicked: true}})
		send(l.Timeline.Block(2).Min, interaction.Input{})
		click(cards.card(3).Min)
		dragAnimationSource(t, w, 3, 2)
		want[0].Sprite = e.Library.Sprites[3].ID
		want[2].Sprite = e.Library.Sprites[3].ID
		if !slices.Equal(e.SelectedAnimation().Frames, want) {
			t.Fatal("selection replacement", e.SelectedAnimation())
		}
		revision := e.EditRevision
		for _, cancel := range []bool{false, true} {
			send(cards.card(2).Min, interaction.Input{Left: interaction.Button{Down: true, Clicked: true}})
			to := l.Timeline.Block(1).Min.Add(image.Pt(45, 8))
			send(to, interaction.Input{Left: interaction.Button{Down: true}})
			if cancel {
				send(to, interaction.Input{Left: interaction.Button{Down: true}, Keys: []string{"Escape"}})
			} else {
				to = l.Canvas.Viewport.Min
			}
			send(to, interaction.Input{})
			if e.EditRevision != revision || !slices.Equal(e.SelectedAnimation().Frames, want) {
				t.Fatal("cancel changed sequence")
			}
		}
	}
}

func TestAnimationToolbarLayout(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		l := w.actorLayout()
		origin := w.ContentBounds().Min
		buttons := []image.Rectangle{w.historyBounds(false).Sub(origin), w.historyBounds(true).Sub(origin), l.GridButton()}
		for i, c := range actorview.ActorLibrary {
			r := l.BrowserButton(i)
			if c.Action == "create" {
				options := l.AnimationOptions()
				if !options.In(l.Bottom) || options.Size() != ui.IconOnly.Size() || options.Min != r.Min.Add(image.Pt(r.Dx()+1, 0)) || l.ActionAt(options.Min) != "generate" {
					t.Fatalf("%v: animation options at %v must sit beside %v", size, options, r)
				}
				if !r.In(l.Bottom) || r.Size() != ui.IconOnly.Size() || c.Icon != "New" || r.Overlaps(w.actorCards(l).search) {
					t.Fatalf("%v: invalid Create animation icon at %v", size, r)
				}
				continue
			}
			buttons = append(buttons, r)
		}
		for i, c := range l.View.Tools {
			if c.Action == "generate" || c.Action == "templates" {
				t.Fatal("duplicate toolbar action", c.Action)
			}
			if c.Icon == "" || c.Hint == "" {
				t.Fatalf("missing icon or hint for %s", c.Action)
			}
			buttons = append(buttons, animations.ToolBounds(l, i))
		}
		for i, r := range buttons {
			if r != l.Toolbar.CenteredButton(i, len(buttons)) || r.Size() != ui.IconOnly.Size() || !r.In(l.Toolbar.Bounds) {
				t.Fatalf("%v: toolbar button %d misplaced at %v", size, i, r)
			}
		}
	}
}
