package editor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestActorControlOrder(t *testing.T) {
	w := workspace{tiles: openGraphicsFixture(t, "gopickuproom").tiles}
	w.bindEditors()
	w.Tab = shell.SpritesTab
	w.Layout(initialWidth, initialHeight)
	original := actorview.ActorLibrary
	actorview.ActorLibrary = slices.Clone(original)
	slices.Reverse(actorview.ActorLibrary)
	t.Cleanup(func() { actorview.ActorLibrary = original })
	clickLibrary := func(action string) {
		l := w.actorLayout()
		for i, c := range actorview.ActorLibrary {
			if c.Action == action {
				w.clickCards(l.BrowserButton(i).Min, l)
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
		if w.actors.AnimationMode {
			w.animationEditor().PickSprite(0, image.Point{})
		}
		clickLibrary("create")
		if w.actors.AnimationMode {
			w.actors.Inspectors[actorview.Animation].Handle(w.actorLayout(), interaction.Input{Left: interaction.Button{Clicked: true}}, w.actorLayout().Explorer.Header.Min)
		}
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
			area := l.Right
			switch c.Action {
			case "play", "restart", "loop", "remove", "earlier", "later", "previous", "next", "last", "speed", "duplicate", "farther", "closer", "close_timeline":
				area = l.Strip
			case "snap", "move_pose", "select_parts":
				area = l.Toolbar.Bounds
			case "save_sprite", "save_entity", "generate":
				area = l.Bottom
			case "fit", "edit":
				area = l.Canvas.Header
			}
			if !b.In(area) || l.ActionAt(b.Min) != c.Action {
				t.Fatalf("invalid bounds for %s: %v", c.Action, b)
			}
			switch c.Action {
			case "snap":
				w.spriteEditor().Click(b.Min, l)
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

func TestSpritesTabReturnsToPartAndFrame(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {minWidth, minHeight}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		visit := func(tab shell.Tab) {
			t.Helper()
			for i, item := range shell.Navigation {
				if item.Tab == tab {
					importClick(t, w, shell.NavRect(size.X, i).Min)
					if w.Tab != tab {
						t.Fatalf("%v: expected tab %v, got %v", size, tab, w.Tab)
					}
					return
				}
			}
			t.Fatalf("missing tab %v", tab)
		}
		visit(shell.SpritesTab)
		layout := w.actorLayout()
		content := w.ContentBounds().Min
		importClick(t, w, w.actorCards(layout).card(1).Min.Add(content))
		layout = w.actorLayout() // the second sprite opens the tab strip
		for i, c := range layout.View.Controls {
			if c.Action == "tiles" {
				importClick(t, w, layout.ControlBounds(i).Min.Add(content))
			}
		}
		e := &w.actors
		e.Pattern = 2
		e.Fit = false
		center, _ := w.actorViewport(layout.Canvas, e.Zoom)
		importClick(t, w, center.Add(content).Add(image.Pt(8*e.Zoom, 0)))
		visit(shell.MapTab)
		visit(shell.SpritesTab)
		visit(shell.SpritesTab)
		if e.AnimationMode || e.Sprite != 1 || e.Part != 1 || e.Pattern != 2 || !e.Dirty {
			t.Fatalf("%v: lost the selected part on return from Map", size)
		}

		importClick(t, w, ui.ToolButtonBounds(layout.List, 1).Min.Add(content))
		e.Frame = 1
		visit(shell.TilesTab)
		visit(shell.SpritesTab)
		if !e.AnimationMode || e.Frame != 1 || !e.Dirty {
			t.Fatalf("%v: lost the selected frame on return from Tiles", size)
		}
		// The two modes share one history. Pick a source other than the
		// frame being edited, then undo the append from the pose view.
		mode := func(i int) { importClick(t, w, ui.ToolButtonBounds(layout.List, i).Min.Add(content)) }
		mode(0)
		importClick(t, w, w.actorCards(layout).card(2).Min.Add(content))
		mode(1)
		dragAnimationSource(t, w, e.Sprite, -1)
		parts := func() []actor.Part { return e.Library.Sprites[1].Parts }
		frames := func() []actor.Frame { return e.SelectedAnimation().Frames }
		if len(frames()) != 3 || frames()[2] != (actor.Frame{Sprite: "blue-gem", Ticks: 8}) {
			t.Fatal("wrong frame source", frames())
		}
		mode(0)
		importClick(t, w, w.historyBounds(false).Min)
		if len(frames()) != 2 || len(parts()) != 2 || e.Frame != 1 || e.Sprite != 2 || e.AnimationMode {
			t.Fatal("undo of append changed the pose, mode or selection")
		}
		mode(1)
		w.restore(false)
		if len(parts()) != 1 || w.canRestore(false) || e.Dirty {
			t.Fatalf("%v: navigation changed the undo unit", size)
		}
		visit(shell.MapTab)
		visit(shell.SpritesTab)
		w.restore(true)
		if len(parts()) != 2 || parts()[1] != (actor.Part{Tile: 2, X: 8}) || !e.Dirty {
			t.Fatalf("%v: redo after navigation restored %v", size, parts())
		}
		mode(0)
		importClick(t, w, w.historyBounds(true).Min)
		if len(frames()) != 3 || e.Frame != 2 || e.Sprite != 2 || w.canRestore(true) || e.AnimationMode {
			t.Fatal("redo lost the appended frame or switched modes")
		}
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
		w.actors.Fit = false
		w.actors.Zoom, w.actors.AnimationZoom, w.actors.EntityZoom = 4, 4, 4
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
		} else if mode.animation {
			z = w.actors.AnimationZoom
		}
		after, _ := w.actorViewport(panel, z)
		if z != 3 || cursor.Sub(before).Div(4) != cursor.Sub(after).Div(z) {
			t.Fatal(mode, "anchor", before, after, z)
		}
	}
}

func TestSpritesTabResumesDraftWithoutCapturingOtherTabs(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {minWidth, minHeight}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		click := func(r image.Rectangle) {
			t.Helper()
			importClick(t, w, w.ContentBounds().Min.Add(r.Min).Add(r.Size().Div(2)))
		}
		send := func(in interaction.Input) {
			t.Helper()
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
		}
		rename := func(name string) {
			t.Helper()
			for i, c := range actorview.ActorLibrary {
				if c.Action == "rename" {
					click(w.actorLayout().BrowserButton(i))
					send(interaction.Input{Primary: true, Keys: []string{"A"}})
					send(interaction.Input{Text: []rune(name)})
					if !w.hasTextFocus() || e.Input != name {
						t.Fatal("rename did not start", e.Field, e.Input)
					}
					return
				}
			}
			t.Fatal("missing rename")
		}
		escape := interaction.Input{Keys: []string{"Escape"}}
		confirm := interaction.Input{Keys: []string{"Enter"}}
		click(w.actorCards(w.actorLayout()).card(1))
		rename("Coin draft")
		click(ui.ToolButtonBounds(w.actorLayout().List, 1))
		if e.AnimationMode || !w.hasTextFocus() || e.Input != "Coin draft" {
			t.Fatal("mode click lost pending rename")
		}
		w.selectTab(shell.MapTab)
		if w.hasTextFocus() || !w.hasUnsavedChanges() || w.hasProjectEdits() {
			t.Fatal("a suspended field must guard against discard without taking focus or dirtying the project")
		}
		if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
			t.Fatal("close ignored draft", err)
		}
		send(escape)
		w.selectTab(shell.EntitiesTab)
		rename("Player draft")
		send(escape)
		w.selectTab(shell.SpritesTab)
		if e.Input != "Coin draft" || e.SelectedSprite().ID != "gold-coin" || !w.hasTextFocus() {
			t.Fatal("wrong target on resume", e.Input, e.Sprite)
		}
		send(confirm)
		if e.SelectedSprite().Name != "Coin draft" || !w.hasProjectEdits() {
			t.Fatal("confirmation failed")
		}
		w.restore(false)
		if e.SelectedSprite().Name != "Gold coin" || w.canRestore(false) || w.hasUnsavedChanges() {
			t.Fatal("navigation entered history")
		}
		click(ui.ToolButtonBounds(w.actorLayout().List, 1))
		rename("Turn draft")
		click(ui.ToolButtonBounds(w.actorLayout().List, 0))
		if !e.AnimationMode || !w.hasTextFocus() || e.Input != "Turn draft" {
			t.Fatal("mode click lost animation draft")
		}
		w.selectTab(shell.TilesTab)
		root := w.project.Root
		w.ConfirmFolder(root)
		if w.Dialog != shell.ReplaceDialog {
			t.Fatal("replacement ignored draft")
		}
		send(escape)
		w.selectTab(shell.SpritesTab)
		if !e.AnimationMode || e.Input != "Turn draft" || !w.hasTextFocus() {
			t.Fatal("lost animation draft")
		}
		send(escape)
		if w.hasUnsavedChanges() || !w.canRestore(true) || e.SelectedAnimation().Name != "Coin spin" {
			t.Fatal("cancel changed history or name")
		}
		rename("Not saved")
		w.selectTab(shell.MapTab)
		w.ConfirmFolder(root)
		send(confirm)
		w.selectTab(shell.SpritesTab)
		if w.hasUnsavedChanges() || w.hasTextFocus() || e.AnimationMode || e.SelectedAnimation().Name != "Coin spin" {
			t.Fatal("replacement leaked a draft")
		}
	}
}

func TestSpriteModeSwitchIsolatesPreviewAndViewports(t *testing.T) {
	for _, size := range []image.Point{{1160, 820}, {minWidth, minHeight}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		l := w.actorLayout()
		origin := w.ContentBounds().Min
		click := func(p image.Point) { importClick(t, w, origin.Add(p)) }
		poses, turns := ui.ToolButtonBounds(l.List, 0), ui.ToolButtonBounds(l.List, 1)
		click(w.actorCards(l).card(2).Min)
		e.Fit, e.Zoom, e.SpritePan = false, 6, image.Pt(420, -390)
		click(turns.Max)
		if e.AnimationMode {
			t.Fatal("mode button captured outside its bounds")
		}
		click(turns.Min)
		if !e.AnimationMode || *w.actorPan() != (image.Point{}) || e.SelectedSprite().ID != "blue-gem" {
			t.Fatal("timeline inherited an off-screen pose view", *w.actorPan())
		}
		l = w.actorLayout()
		center := l.Canvas.Viewport.Min.Add(l.Canvas.Viewport.Size().Div(2))
		if err := w.dispatch(interaction.Input{Cursor: origin.Add(center), WheelY: -1}); err != nil {
			t.Fatal(err)
		}
		for i, c := range l.View.Controls {
			if c.Action == "play" {
				click(l.ControlBounds(i).Min)
			}
		}
		click(turns.Min)
		if !e.Playing || e.PreviewTicks == 0 {
			t.Fatal("reselecting Animations interrupted playback")
		}
		click(poses.Max.Sub(image.Pt(1, 1)))
		tick := e.PreviewTicks
		if e.AnimationMode || e.Playing || e.Zoom != 6 || *w.actorPan() != image.Pt(420, -390) {
			t.Fatal("did not pause and restore pose view")
		}
		click(turns.Min)
		if *w.actorPan() != image.Pt(0, 24) || e.Playing || e.PreviewTicks != tick {
			t.Fatal("did not retain paused animation view")
		}
		w.selectTab(shell.EntitiesTab)
		for range 9 {
			if err := w.dispatch(interaction.Input{}); err != nil {
				t.Fatal(err)
			}
		}
		w.selectTab(shell.SpritesTab)
		if e.PreviewTicks != tick || w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("Entities or navigation advanced the playhead or changed history")
		}
	}
}

func TestAnimationTimelineIconButtons(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		l := w.actorLayout()
		var buttons []image.Rectangle
		for i, c := range l.View.Controls {
			r := l.ControlBounds(i)
			if c.Icon == "" {
				continue
			}
			if r.Empty() || !r.In(l.Strip) {
				continue
			}
			if r.Size() != ui.IconOnly.Size() || c.Icon == "" || c.Hint == "" || r.Max.Y > l.Ruler.Min.Y {
				t.Fatalf("%v: bad timeline button %+v at %v", size, c, r)
			}
			if c.Action == "play" && (c.Icon != "Play" || c.ActiveIcon != "Pause") {
				t.Fatal("missing playback icons")
			}
			for _, prev := range buttons {
				if r.Overlaps(prev) {
					t.Fatalf("%s overlaps another timeline button", c.Action)
				}
			}
			for _, p := range []image.Point{r.Min, r.Max.Sub(image.Pt(1, 1))} {
				if l.ActionAt(p) != c.Action {
					t.Fatalf("%s misses %v", c.Action, p)
				}
			}
			buttons = append(buttons, r)
		}
		if len(buttons) != 14 {
			t.Fatalf("%v: found %d timeline buttons", size, len(buttons))
		}
		for _, speed := range []int{1, 2, 0} {
			clickAnimationControl(t, w, "speed")
			if w.actors.Track.Speed != speed || w.canRestore(false) || w.hasProjectEdits() {
				t.Fatal("preview speed should change only the session")
			}
		}
	}
}
