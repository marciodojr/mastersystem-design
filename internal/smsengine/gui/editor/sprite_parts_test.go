package editor

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
)

func TestSpritePartRemoval(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		send, click := navigationInput(t, w)
		e := &w.actors
		w.selectSprite(2)
		e.Fit, e.Zoom = false, 5
		l := w.actorLayout()
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		at := func(x, y int) image.Point { return center.Add(image.Pt(x, y).Mul(e.Zoom)) }
		right := func(p image.Point) {
			send(p, interaction.Input{Right: interaction.Button{Clicked: true, Down: true}})
			send(p, interaction.Input{})
		}
		del := func(p image.Point) { send(p, interaction.Input{Keys: []string{"Delete"}}) }
		before := slices.Clone(e.SelectedSprite().Parts)
		w.spriteSource.Groups, e.Pattern, e.Part = false, 1, 0
		// The paint preview covers this empty cell. It must never be a removal target.
		right(at(-1, -1))
		del(l.Canvas.Status.Min)
		if w.hasProjectEdits() || w.canRestore(false) || e.Part != 0 {
			t.Fatal("deleted a distant selection")
		}
		clickSpriteCommand(t, w, "rename")
		del(at(1, 1))
		right(at(1, 1))
		if w.hasProjectEdits() || e.Field == "" {
			t.Fatal("field leaked removal to the canvas")
		}
		send(center, interaction.Input{Keys: []string{"Escape"}})
		// Right-click on the selection, the overlapping sparkle and its exposed edge.
		right(at(1, 1))
		right(at(6, 1))
		right(at(12, -2))
		send(at(1, 1), interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		right(at(10, 1))
		if e.Dragging || !slices.Equal(before, e.SelectedSprite().Parts) {
			t.Fatal("right-click should only cancel a drag")
		}
		if e.Part != 0 || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("right button changed selection or parts")
		}
		send(center, interaction.Input{Shift: true, Keys: []string{"M"}})
		click(at(6, 1))
		if e.PartMask != 2 {
			t.Fatal("Snap retargeted a click")
		}
		send(at(1, 1), interaction.Input{})
		if !strings.HasPrefix(w.spriteEditor().CanvasStatus(l.Canvas, ""), "Part offset (0, 0)") || e.PartMask != 2 {
			t.Fatal("hover retargeted the selection")
		}
		del(at(1, 1))
		if !slices.Equal(e.SelectedSprite().Parts, before[:1]) {
			t.Fatal("Delete followed hover")
		}
		w.restore(false)
		if e.PartMask != 2 || w.canRestore(false) || w.hasProjectEdits() {
			t.Fatal("undo lost selected sparkle")
		}
		right(at(1, 1))
		right(at(6, 1))
		if !slices.Equal(e.SelectedSprite().Parts, before) || e.PartMask != 2 || !w.canRestore(true) {
			t.Fatal("right-click consumed redo or changed selection")
		}
		w.restore(true)
		click(at(1, 1))
		del(at(1, 1))
		if !strings.Contains(w.Logs.Latest.Footer, "at least one") || len(e.SelectedSprite().Parts) != 1 {
			t.Fatal("last part needs protection and a reason")
		}
		w.restore(false)
		click(at(1, 1))
		del(at(7, 1))
		if !slices.Equal(e.SelectedSprite().Parts, before[1:]) || w.canRestore(true) {
			t.Fatal("changing the selection before Delete did not branch")
		}
		w.restore(false)
		send(center, interaction.Input{Keys: []string{"Escape"}})
		del(center)
		if w.hasProjectEdits() || !w.canRestore(true) {
			t.Fatal("empty selection consumed redo")
		}
		w.restore(true)
		w.saveActiveSprite()
		if err := w.open(w.project.Root); err != nil || !slices.Equal(e.Library.Sprites[2].Parts, before[1:]) || w.hasUnsavedChanges() {
			t.Fatal("saved removal changed on reopen", err)
		}
	}
}

func TestSpritePartWorkflow(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		send, click := navigationInput(t, w)
		e := &w.actors
		e.Fit, e.Zoom = false, 5
		l := w.actorLayout()
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		at := func(x, y int) image.Point { return center.Add(image.Pt(x, y).Mul(e.Zoom)) }
		drag := func(start, end image.Point) {
			send(start, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(end, interaction.Input{Left: interaction.Button{Down: true}})
			send(end, interaction.Input{})
		}
		check := func(want []actor.Part, bounds image.Point, cost string) {
			t.Helper()
			s := *e.SelectedSprite()
			if !slices.Equal(s.Parts, want) || s.Bounds().Size() != bounds || sprites.PatternSummary(s, w.tiles.Snapshot().Tiles) != cost {
				t.Fatalf("wrong pose %v, %v", s.Parts, s.Bounds())
			}
		}
		w.spriteSource.Groups, e.Pattern = false, 3
		drag(at(17, 2), at(9, 2))
		repeated := []actor.Part{{Tile: 3}, {Tile: 3, X: 8}}
		check(repeated, image.Pt(16, 8), "2 parts · 1 pattern · 32 bytes")
		click(l.Panels[1].Header.Min)
		click(w.actorLayout().Panels[1].Header.Min)
		click(l.GridButton().Min)
		e.Pattern = 1
		click(at(-1, 2))
		spaced := append(slices.Clone(repeated), actor.Part{Tile: 1, X: -8})
		check(spaced, image.Pt(24, 8), "3 parts · 2 patterns · 64 bytes")
		w.restore(false)
		check(repeated, image.Pt(16, 8), "2 parts · 1 pattern · 32 bytes")
		w.restore(false)
		if w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("view changes added history")
		}
		w.restore(true)
		w.restore(true)
		send(center, interaction.Input{Keys: []string{"Escape"}})
		click(l.Toolbar.CenteredButton(3, actorview.SpriteToolbarCount).Min)
		drag(at(11, 3), at(10, 3))
		moved := slices.Clone(spaced)
		moved[1].X = 7
		check(moved, image.Pt(23, 8), "3 parts · 2 patterns · 64 bytes")
		if e.PartMask != 2 || e.Snap || !e.HideGrid {
			t.Fatal("wrong drag handle or coupled guides")
		}
		click(l.Canvas.Status.Min)
		drag(at(11, 3), l.Bottom.Min)
		w.restore(false)
		check(spaced, image.Pt(24, 8), "3 parts · 2 patterns · 64 bytes")
		w.restore(true)
		root := w.project.Root
		w.project.Root = w.project.Manifest
		if err := w.save(); err == nil || !w.hasUnsavedChanges() {
			t.Fatal("failed write consumed edits")
		}
		w.project.Root = root
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		cfg, err := w.project.ReadConfig()
		if err != nil || !reflect.DeepEqual(cfg.ActorLibrary, &e.Library) {
			t.Fatal("saved pose and references differ", err)
		}
		w.restore(false)
		drag(at(11, 3), at(-1, 3))
		if w.canRestore(true) || e.SelectedSprite().Parts[1].X != -4 {
			t.Fatal("crossing zero failed to branch")
		}
		cancel := interaction.Input{Keys: []string{"Escape"}}
		if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
			t.Fatal("missing close prompt", err)
		}
		send(center, cancel)
		b := openGraphicsFixture(t, "gotiles").project.Root
		w.ConfirmFolder(b)
		if w.Dialog != shell.ReplaceDialog {
			t.Fatal("missing replace prompt")
		}
		send(center, cancel)
		if !w.hasUnsavedChanges() || e.SelectedSprite().Parts[1].X != -4 {
			t.Fatal("cancel lost branch")
		}
		if size.X == 848 {
			w.ConfirmFolder(b)
			send(center, interaction.Input{Keys: []string{"Enter"}})
			if w.project.Root != b || w.hasUnsavedChanges() {
				t.Fatal("replacement did not discard branch")
			}
		} else {
			if err := w.requestClose(); err != nil {
				t.Fatal(err)
			}
			if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != ebiten.Termination {
				t.Fatal(err)
			}
		}
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		check(moved, image.Pt(23, 8), "3 parts · 2 patterns · 64 bytes")
		if w.hasUnsavedChanges() || w.canRestore(false) {
			t.Fatal("reopened project retained history")
		}
	}
}

func TestSpriteBoardCapacity(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		send, click := navigationInput(t, w)
		e := &w.actors
		e.Fit, e.Zoom, e.Snap = false, 4, false
		w.spriteSource.Groups, e.Pattern = false, 1
		s := e.SelectedSprite()
		for i := range 62 {
			s.Parts = append(s.Parts, actor.Part{Tile: 3, X: -120 + i%8*8, Y: -120 + i/8*8})
		}
		l := w.actorLayout()
		// Keep the edge beside the pointer without covering it with the overview.
		e.SpritePan = image.Pt(120*e.Zoom, 0)
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		at := func(x int) image.Point { return center.Add(image.Pt(x*e.Zoom, 0)) }
		click(at(121))
		if len(s.Parts) != 63 || w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("partial footprint accepted")
		}
		click(at(120))
		click(at(104))
		if len(s.Parts) != 64 || e.Part != 63 || s.Parts[63].X != 120 || !strings.Contains(w.Logs.Latest.Footer, "64") {
			t.Fatal("part limit", w.Logs.Latest.Footer)
		}
		// A rejected translation of the whole pose preserves every part.
		click(l.Toolbar.CenteredButton(4, actorview.SpriteToolbarCount).Min)
		original := slices.Clone(s.Parts)
		send(at(123), interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		send(at(124), interaction.Input{})
		if !slices.Equal(s.Parts, original) {
			t.Fatal("part crossed right edge")
		}
		w.restore(false)
		if w.canRestore(false) || len(e.SelectedSprite().Parts) != 63 {
			t.Fatal("extra step after rejection")
		}
		w.restore(true)
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil || !slices.Equal(e.SelectedSprite().Parts, original) {
			t.Fatal("64-part round trip", err)
		}
	}
}

func TestSpriteFootAlignment(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		send, click := navigationInput(t, w)
		e := &w.actors
		e.Fit, e.Zoom = false, 4
		a := &e.Library.Animations[0]
		entity := &e.Library.Entities[0]
		entity.Sprite, entity.Animation = "", a.ID
		for i, tile := range []int{1, 188} {
			pose := &e.Library.Sprites[i]
			pose.Parts = []actor.Part{{Tile: 3, X: i}, {Tile: tile, X: i, Y: -8}}
			a.Frames[i] = actor.Frame{Sprite: pose.ID, Ticks: 40}
		}
		for i := range 2 {
			w.selectSprite(i)
			l := w.actorLayout()
			center, _ := w.actorViewport(l.Canvas, e.Zoom)
			if i == 0 {
				click(l.Toolbar.CenteredButton(4, actorview.SpriteToolbarCount).Min)
			} else {
				click(l.Toolbar.CenteredButton(3, actorview.SpriteToolbarCount).Min)
			}
			grab := center.Add(image.Pt(3+i, 4).Mul(e.Zoom))
			send(grab, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(center.Add(image.Pt(3, -4).Mul(e.Zoom)), interaction.Input{})
			if !e.MovePose || e.Snap != (i == 0) || e.SelectedSprite().Parts[0].Y != -8 {
				t.Fatal("incorrect pose shift", i)
			}
		}
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		lib := e.Library
		for _, tick := range []uint32{0, 39, 40, 79, 80} {
			i := int(tick / 40 % 2)
			frame, ok := lib.Sprite(lib.Animations[0].FrameAt(tick))
			graphic, found := lib.Graphic(lib.Entities[0], tick)
			if !found || !ok || !reflect.DeepEqual(frame, graphic) || frame.ID != lib.Sprites[i].ID || frame.Offset(frame.Parts[0]) != image.Pt(0, -8) || frame.Bounds() != image.Rect(0, -16, 8, 0) {
				t.Fatal("contact point moved at tick", tick)
			}
		}
	}
}
