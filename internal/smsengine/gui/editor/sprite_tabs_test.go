package editor

import (
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestSpriteTabsSaveOnlyActive(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		send, click := navigationInput(t, w)
		rename := func(name string) {
			clickSpriteCommand(t, w, "rename")
			send(image.Point{}, interaction.Input{Text: []rune(name)})
			send(image.Point{}, interaction.Input{Keys: []string{"Enter"}})
			if e.SelectedSprite().Name != name {
				t.Fatal("rename failed", e.Input, e.Field)
			}
		}
		disk := func() actor.Library {
			cfg, err := w.project.ReadConfig()
			if err != nil {
				t.Fatal(err)
			}
			return *cfg.ActorLibrary
		}
		l := w.actorLayout()
		if !l.Tabs.Empty() {
			t.Fatal("one sprite needs no tab row")
		}
		saved := disk()
		rename("Hero")
		e.Fit, e.Zoom, e.SpritePan = false, 6, image.Pt(24, 18)
		click(w.actorCards(l).card(1).Min.Add(image.Pt(3, 3)))
		l = w.actorLayout()
		if l.Tabs.Empty() || e.Sprite != 1 || e.SpritePan != (image.Point{}) {
			t.Fatal("second tab did not open independently")
		}
		rename("Prize")
		e.Fit = true
		save := func() { click(l.BrowserButton(-1).Min.Add(image.Pt(10, 10))) }
		root := w.project.Root
		w.project.Root = w.project.Manifest
		save()
		w.project.Root = root
		if !reflect.DeepEqual(saved, disk()) || !w.spriteDirty(*e.SelectedSprite()) || !strings.Contains(w.Logs.Latest.Footer, "failed") {
			t.Fatal("failed save changed disk or dirty state", w.Logs.Latest.Footer)
		}
		save()
		saved.Sprites[1].Name = "Prize"
		if !reflect.DeepEqual(saved, disk()) || !w.hasUnsavedChanges() || !w.spriteDirty(e.Library.Sprites[0]) || w.spriteDirty(e.Library.Sprites[1]) {
			t.Fatal("partial save included another edit or lost dirty status", w.Logs.Latest.Footer)
		}
		w.restore(false)
		if !w.spriteDirty(e.Library.Sprites[1]) || e.Library.Sprites[1].Name == "Prize" {
			t.Fatal("undo should cross the saved pose")
		}
		w.restore(true)
		if w.spriteDirty(e.Library.Sprites[1]) || !w.hasProjectEdits() {
			t.Fatal("redo lost the other edit")
		}
		click(l.Tabs.Min.Add(image.Pt(18, 12)))
		if e.Sprite != 0 || e.Fit || e.Zoom != 6 || e.SpritePan != image.Pt(24, 18) {
			t.Fatal("tab camera not restored", e.Sprite, e.Zoom, e.SpritePan)
		}
		click(l.Tabs.Min.Add(image.Pt(132, 12)))
		if !w.actorLayout().Tabs.Empty() || e.Sprite != 1 || !e.Fit || !w.hasProjectEdits() || e.Library.Sprites[0].Name != "Hero" {
			t.Fatal("closing a tab lost edits or the neighboring view")
		}
		click(w.actorCards(w.actorLayout()).card(0).Min.Add(image.Pt(3, 3)))
		save()
		if w.hasUnsavedChanges() || !reflect.DeepEqual(e.Library, disk()) {
			t.Fatal("saving last sprite left edits")
		}
		w.restore(false)
		if !w.hasUnsavedChanges() {
			t.Fatal("undo after individual saves must be dirty")
		}
		w.restore(true)
		if w.hasUnsavedChanges() {
			t.Fatal("redo should match disk")
		}
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		if len(w.spriteTabs.ids) != 1 || w.actors.Library.Sprites[0].Name != "Hero" || w.actors.Library.Sprites[1].Name != "Prize" {
			t.Fatal("reopen lost saves or kept old tabs")
		}
	}
}

func TestSpriteSaveNewOutOfOrder(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	n := len(e.Library.Sprites)
	w.spriteSource.Groups, e.Pattern = false, 1
	clickSpriteCommand(t, w, "copy")
	w.selectSprite(0)
	clickSpriteCommand(t, w, "create")
	if len(e.Library.Sprites) != n+2 {
		t.Fatal("expected two new sprites", w.Logs.Latest.Footer)
	}
	w.saveActiveSprite()
	if len(e.Saved.Sprites) != n+1 || e.Saved.Sprites[n].ID != e.Library.Sprites[n+1].ID || !w.hasProjectEdits() {
		t.Fatal("saved the wrong copy", w.Logs.Latest.Footer)
	}
	w.selectSprite(n)
	w.saveActiveSprite()
	if w.hasProjectEdits() || !reflect.DeepEqual(e.Saved, e.Library) {
		t.Fatal("saved order differs")
	}
	e.SelectedSprite().Parts[0].X++
	if !w.spriteDirty(*e.SelectedSprite()) {
		t.Fatal("saved parts aliased the editable pose")
	}
}

func TestSpriteClearPickAndDragSelection(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.Fit, e.Zoom = false, 4
		send, click := navigationInput(t, w)
		l := w.actorLayout()
		center, _ := w.actorViewport(l.Canvas, e.Zoom)
		at := func(x, y int) image.Point { return center.Add(image.Pt(x, y).Mul(e.Zoom)) }
		pick := func(i int) {
			_, g := w.spriteEditor().PickerBounds(w.actorLayout())
			click(g.Bounds.Min.Add(g.Picture(i).Min).Add(image.Pt(3, 3)))
		}
		clear := func() {
			t.Helper()
			send(l.Bottom.Min, interaction.Input{Keys: []string{"Escape"}})
			if e.Pattern != -1 || w.spriteSource.Active() || e.Part != -1 || e.PartMask != 0 || !e.SelectParts || e.MovePose {
				t.Fatal("Escape left a pick or selection behind")
			}
		}
		drag := func(start, end image.Point) {
			send(start, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(end, interaction.Input{Left: interaction.Button{Down: true}})
			send(end, interaction.Input{})
		}
		pick(9)
		if !w.spriteSource.Active() {
			t.Fatal("expected active group")
		}
		clear()
		click(at(-10, -10))
		if w.hasProjectEdits() || w.canRestore(false) {
			t.Fatal("cleared stamp painted or created history")
		}
		pick(9)
		click(at(9, 1))
		if e.PartMask != 6 {
			t.Fatal("expected two stamped parts", e.PartMask)
		}
		clear()
		drag(at(25, 9), at(8, -1))
		if e.PartMask != 6 {
			t.Fatal("reverse drag missed stamped parts", e.PartMask)
		}
		drag(at(9, 1), at(9, -7))
		if e.SelectedSprite().Parts[1].Y != -8 || e.SelectedSprite().Parts[2].Y != -8 {
			t.Fatal("selection did not move together")
		}
		for i, c := range l.View.Controls {
			if c.Action == "tiles" {
				click(l.ControlBounds(i).Min)
			}
		}
		pick(1)
		click(at(-7, 1))
		if e.Pattern != 1 || e.Part != 3 {
			t.Fatal("expected repeated tile brush", e.Pattern, e.Part)
		}
		clear()
		w.selectTab(shell.TilesTab)
		w.selectTab(shell.SpritesTab)
		if e.Pattern != -1 {
			t.Fatal("workspace switch rearmed the tile")
		}
		drag(at(-9, -1), at(-3, 4))
		if e.PartMask != 8 || len(e.SelectedSprite().Parts) != 4 {
			t.Fatal("box should select just the new tile", e.PartMask)
		}
		clear()
		w.restore(false)
		if len(e.SelectedSprite().Parts) != 3 {
			t.Fatal("selection or Escape took an undo step")
		}
	}
}

func TestSpriteSaveAndDiscardRemainingEdits(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	send, click := navigationInput(t, w)
	original := e.Saved
	w.selectSprite(1)
	e.SelectedSprite().Name = "Saved pose"
	e.Library.Sprites[0].Name = "Pending pose"
	e.Library.Animations[0].Name = "Pending animation"
	e.Changed()
	l := w.actorLayout()
	click(l.Tabs.Min.Add(image.Pt(132, 12)))
	if e.Sprite != 1 || len(w.spriteTabs.ids) != 1 {
		t.Fatal("closing the inactive tab changed the active pose")
	}
	click(w.actorLayout().BrowserButton(-1).Min)
	if !w.hasUnsavedChanges() || w.spriteDirty(*e.SelectedSprite()) {
		t.Fatal("saved the wrong scope")
	}
	w.ConfirmFolder(w.project.Root)
	if w.Dialog != shell.ReplaceDialog {
		t.Fatal("pending edits need discard confirmation")
	}
	send(image.Point{}, interaction.Input{Keys: []string{"Escape"}})
	if e.Library.Animations[0].Name != "Pending animation" || e.Library.Sprites[0].Name != "Pending pose" || !w.hasUnsavedChanges() {
		t.Fatal("cancel lost pending edits")
	}
	w.ConfirmFolder(w.project.Root)
	send(image.Point{}, interaction.Input{Keys: []string{"Enter"}})
	if w.Dialog != shell.NoDialog || w.hasUnsavedChanges() || e.Library.Sprites[0].Name != original.Sprites[0].Name || e.Library.Animations[0].Name != original.Animations[0].Name || e.Library.Sprites[1].Name != "Saved pose" {
		t.Fatal("discard did not restore just the remaining edits")
	}
}

func TestSpriteSaveFirstPoseWithEmptyAnimations(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.tiles.Dispose() })
	e := &w.actors
	e.Library.Animations = []actor.Animation{}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.Layout(848, 620)
	w.selectTab(shell.SpritesTab)
	clickSpriteCommand(t, w, "create")
	if len(w.spriteTabs.ids) != 1 || !w.hasProjectEdits() {
		t.Fatal("first sprite did not open", w.Logs.Latest.Footer)
	}
	w.saveActiveSprite()
	if w.hasProjectEdits() {
		t.Fatal("an empty animation list should match the omitted list on disk", w.Logs.Latest.Footer)
	}
}

func TestSpriteTabOverflowAndFrameSource(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(1160, 820)
	w.selectTab(shell.SpritesTab)
	send, click := navigationInput(t, w)
	e := &w.actors
	for i := 1; i < 6; i++ {
		click(w.actorCards(w.actorLayout()).card(i).Min.Add(image.Pt(4, 4)))
	}
	reveal := func() { w.spriteTabBar(nil, w.actorLayout(), image.Point{}) }
	reveal()
	if w.spriteTabs.strip.First != 2 || e.Sprite != 5 {
		t.Fatal("last tab should be visible")
	}
	w.Layout(848, 620)
	reveal()
	bar := w.actorLayout().Tabs
	if w.spriteTabs.strip.First != 4 {
		t.Fatal("window resize hid active tab")
	}
	send(bar.Min, interaction.Input{WheelY: 1})
	if w.spriteTabs.strip.First != 3 || e.Sprite != 5 {
		t.Fatal("wheel switched poses or missed a tab")
	}
	click(image.Pt(bar.Max.X-48, bar.Min.Y+5))
	if w.spriteTabs.strip.First != 2 {
		t.Fatal("left arrow missed")
	}
	click(bar.Min.Add(image.Pt(5, 5)))
	if e.Sprite != 2 || w.hasProjectEdits() || w.canRestore(false) {
		t.Fatal("wrong tab")
	}
	clickSpriteCommand(t, w, "copy")
	id := e.SelectedSprite().ID
	if len(w.spriteTabs.ids) != 7 || w.spriteTabs.active != id {
		t.Fatal("copy did not open")
	}
	clickSpriteCommand(t, w, "rename")
	send(image.Point{}, interaction.Input{Text: []rune("Glint")})
	send(image.Point{}, interaction.Input{Keys: []string{"Enter"}})
	if e.SelectedSprite().Name != "Glint" || w.spriteTabs.active != id {
		t.Fatal("rename changed tab identity")
	}
	clickSpriteCommand(t, w, "delete")
	if slices.Contains(w.spriteTabs.ids, id) {
		t.Fatal("deleted tab still open")
	}
	w.restore(false)
	if e.SelectedSprite().ID != id || w.spriteTabs.active != id {
		t.Fatal("undo did not reopen deleted tab")
	}
	w.restore(true)
	if slices.Contains(w.spriteTabs.ids, id) {
		t.Fatal("redo left stale tab")
	}
	w.restore(false)
	e.AnimationMode = true
	l := w.actorLayout()
	if !l.Tabs.Empty() {
		t.Fatal("sprite tabs leaked into animation mode")
	}
	if l.Panels[1].Body.Empty() {
		click(l.Panels[1].Header.Min)
	}
	l = w.actorLayout()
	for i, c := range l.View.Controls {
		if c.Action == "add" {
			click(l.ControlBounds(i).Min)
		}
	}
	if frames := e.SelectedAnimation().Frames; len(frames) != 3 || frames[2] != (actor.Frame{Sprite: id, Ticks: 8}) || w.canRestore(true) {
		t.Fatal("restored tab not used as frame source")
	}
}
