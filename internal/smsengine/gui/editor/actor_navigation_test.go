package editor

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestActorPointerZoom(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.Fit = false
		for _, anim := range []bool{false, true} {
			e.AnimationMode = anim
			panel := w.actorLayout().Canvas
			zoom := &e.Zoom
			if anim {
				zoom = &e.AnimationZoom
			}
			*zoom = ui.ZoomSteps
			center := panel.Viewport.Min.Add(panel.Viewport.Size().Div(2))
			cursor := center.Sub(image.Pt(1, 9))
			// At 8x these are the last screen pixels of source pixels -1 and -2.
			// Check the signed intervals directly, independently of the projection.
			for _, delta := range []float64{-1, 1} {
				for range ui.ZoomSteps {
					prev := *zoom
					input := interaction.Input{Cursor: cursor.Add(w.ContentBounds().Min), WheelY: delta, Primary: true}
					if err := w.dispatch(input); err != nil {
						t.Fatal(err)
					}
					if *zoom != max(1, min(ui.ZoomSteps, prev+int(delta))) {
						t.Fatalf("zoom %d after %d", *zoom, prev)
					}
					z := *zoom
					origin, c := w.actorViewport(panel, z)
					p := cursor.Sub(origin)
					if c.Limit.X > 0 && (p.X < -z || p.X >= 0) || c.Limit.Y > 0 && (p.Y < -2*z || p.Y >= -z) {
						t.Fatalf("%v animation=%t zoom %d: pointer %v lost signed pixel (-1,-2)", size, anim, *zoom, p)
					}
					// Recenter the probe at the same source pixel after a fitting axis forced a clamp.
					if c.Limit.X == 0 {
						cursor.X = origin.X - z
					}
					if c.Limit.Y == 0 {
						cursor.Y = origin.Y - 2*z
					}
				}
			}
			if w.hasProjectEdits() || w.canRestore(false) {
				t.Fatal("zoom edited project")
			}
		}
	}
}

func TestSpriteOverviewExcludesEdits(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		w.spriteSource.Groups = false
		e := &w.actors
		e.Fit, e.Zoom, e.Pattern = false, 8, 1
		v := w.actorLayout().Canvas.Viewport.Add(w.ContentBounds().Min)
		frame := image.Pt(v.Max.X-78, v.Min.Y+24)
		press := v.Min.Add(image.Pt(40, 50))
		if err := w.dispatch(interaction.Input{Cursor: press, Left: interaction.Button{Clicked: true, Down: true}}); err != nil {
			t.Fatal(err)
		}
		if !e.Dragging {
			t.Fatal("tile drag not started")
		}
		if err := w.dispatch(interaction.Input{Cursor: frame}); err != nil {
			t.Fatal(err)
		}
		if w.hasProjectEdits() || w.canRestore(false) || e.Dragging {
			t.Fatal("dropping on overview border painted underneath")
		}
		for _, x := range []int{-128, 120} {
			for _, y := range []int{-128, 120} {
				at := image.Pt(x, y)
				importClick(t, w, image.Pt(v.Max.X-76, v.Min.Y+12).Add(at.Add(image.Pt(128, 128)).Div(4)))
				origin, _ := w.actorViewport(w.actorLayout().Canvas, e.Zoom)
				top := origin.Add(w.ContentBounds().Min).Add(at.Mul(e.Zoom))
				footprint := image.Rect(0, 0, 8*e.Zoom, 8*e.Zoom).Add(top)
				if !footprint.In(v) || footprint.Overlaps(image.Rect(v.Max.X-80, v.Min.Y+8, v.Max.X-8, v.Min.Y+80)) || w.hasProjectEdits() {
					t.Fatal(size, at, footprint, v)
				}
			}
		}
		importClick(t, w, press)
		if !w.hasProjectEdits() {
			t.Fatal("next canvas click blocked")
		}
	}
}

// Run the navigation routes between two real edits. A view change must
// neither replace the first step nor leave an extra step below the second.
func TestActorNavigationHistory(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := openGraphicsFixture(t, "gopickuproom")
			w.Layout(size.X, size.Y)
			w.selectTab(shell.SpritesTab)
			e := &w.actors
			send, click := navigationInput(t, w)
			action := func(id string) {
				t.Helper()
				l := w.actorLayout()
				for i, c := range l.View.Controls {
					if c.Action == id {
						click(l.ControlBounds(i).Min)
						return
					}
				}
				t.Fatal(id)
			}
			panel := w.actorLayout().Canvas
			center := panel.Viewport.Min.Add(panel.Viewport.Size().Div(2))
			action("edit")
			action("tiles")
			e.Pattern = 1
			click(center.Add(image.Pt(8*e.Zoom, 0)))
			if len(e.SelectedSprite().Parts) != 2 || !e.Dirty {
				t.Fatal("first placement")
			}
			rev := e.EditRevision
			click(image.Pt(panel.Viewport.Max.X-13, panel.Viewport.Min.Y+12))
			action("fit")
			if !e.Fit || e.SpritePan != (image.Point{}) {
				t.Fatal("Fit failed to recenter")
			}
			action("edit")
			if e.Fit || e.SpritePan != (image.Point{}) {
				t.Fatal("Edit failed to recenter")
			}
			action("snap")
			exerciseActorViews(t, w)
			if e.EditRevision != rev {
				t.Fatal("navigation changed the library")
			}
			dragAnimationSource(t, w, e.Sprite, -1)
			check := func(parts, frames int, dirty bool) {
				t.Helper()
				if len(e.Library.Sprites[0].Parts) != parts || len(e.Library.Animations[0].Frames) != frames || w.hasProjectEdits() != dirty {
					t.Fatalf("want %d parts, %d frames, dirty %v", parts, frames, dirty)
				}
			}
			check(2, 3, true)
			w.restore(false)
			check(2, 2, true)
			w.restore(false)
			check(1, 2, false)
			if w.canRestore(false) {
				t.Fatal("extra navigation step")
			}
			w.restore(true)
			w.restore(true)
			check(2, 3, true)
			root := w.project.Root
			w.project.Root = w.project.Manifest
			if err := w.save(); err == nil {
				t.Fatal("expected write failure")
			}
			w.project.Root = root
			check(2, 3, true)
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			check(2, 3, false)
			w.restore(false)
			// Restoring the frame may have scrolled Playback above the clip.
			send(w.actorLayout().Clip.Min, interaction.Input{WheelY: 20})
			action("loop")
			if w.canRestore(true) {
				t.Fatal("new edit left stale redo")
			}
			check(2, 2, true)
			if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
				t.Fatal("missing close protection", err)
			}
			send(center, interaction.Input{Keys: []string{"Escape"}})
			check(2, 2, true)
			b := openGraphicsFixture(t, "gotiles").project.Root
			w.ConfirmFolder(b)
			send(center, interaction.Input{Keys: []string{"Escape"}})
			check(2, 2, true)
			w.ConfirmFolder(b)
			if w.Dialog != shell.ReplaceDialog {
				t.Fatal("missing replacement protection")
			}
			if size.X == 848 {
				importClick(t, w, w.DialogLayout().Confirm.Min)
				if w.project.Root != b || w.hasUnsavedChanges() {
					t.Fatal("discard failed")
				}
			} else {
				send(center, interaction.Input{Keys: []string{"Escape"}})
				if err := w.requestClose(); err != nil {
					t.Fatal(err)
				}
				if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != ebiten.Termination {
					t.Fatal("close discard", err)
				}
			}
			if err := w.open(root); err != nil {
				t.Fatal(err)
			}
			check(2, 3, false)
			if e.Library.Sprites[0].Parts[1] != (actor.Part{Tile: 1, X: 8}) || e.Library.Animations[0].Frames[2] != (actor.Frame{Sprite: "player-marker", Ticks: 8}) {
				t.Fatal("changed part or frame on disk")
			}
		})
	}
}

func navigationInput(t *testing.T, w *workspace) (func(image.Point, interaction.Input), func(image.Point)) {
	send := func(at image.Point, in interaction.Input) {
		t.Helper()
		in.Cursor = at.Add(w.ContentBounds().Min)
		if err := w.dispatch(in); err != nil {
			t.Fatal(err)
		}
	}
	click := func(at image.Point) { t.Helper(); importClick(t, w, at.Add(w.ContentBounds().Min)) }
	return send, click
}

// Start in Sprites, navigate each view, and leave the timeline ready for a sprite drop.
func exerciseActorViews(t *testing.T, w *workspace) {
	t.Helper()
	send, click := navigationInput(t, w)
	panel := w.actorLayout().Canvas
	center := panel.Viewport.Min.Add(panel.Viewport.Size().Div(2))
	e := &w.actors
	// Each entity opens framed on its graphic, which may be off the origin.
	entityPan, entityZoom := e.EntityPan, e.EntityZoom
	for _, anim := range []bool{false, true} {
		l := w.actorLayout()
		panel = l.Canvas
		center = panel.Viewport.Min.Add(panel.Viewport.Size().Div(2))
		pan := w.actorPan()
		z := e.Zoom
		if anim {
			z = e.AnimationZoom
		}
		snap, hidden := e.Snap, e.HideGrid
		click(l.GridButton().Max.Sub(image.Pt(1, 1)))
		if e.HideGrid == hidden || e.Snap != snap {
			t.Fatal("Grid changed Snap or missed its last pixel")
		}
		send(center, interaction.Input{WheelY: -1, Primary: true})
		z--
		if anim && e.AnimationZoom != z || !anim && e.Zoom != z {
			t.Fatal("missed zoom")
		}
		_, c := w.actorViewport(panel, z)
		limit := c.Limit.Div(2)
		for _, sign := range []int{-1, 1} {
			send(center, interaction.Input{WheelY: float64(-100 * sign)})
			y := sign * limit.Y
			if pan.Y != y {
				t.Fatal("vertical bound", *pan, limit)
			}
			send(center, interaction.Input{WheelY: float64(-100 * sign), Shift: true})
			if *pan != image.Pt(sign*limit.X, y) {
				t.Fatal("axis drift", *pan)
			}
		}
		send(l.Bottom.Min.Add(image.Pt(15, 15)), interaction.Input{WheelY: 1})
		if !anim {
			row, _ := w.spriteEditor().PickerBounds(l)
			click(row.Set.Trigger().Min)
			send(center, interaction.Input{WheelY: 1})
			if !w.spriteSource.Picker().Filter.Open {
				t.Fatal("expected menu")
			}
			send(center, interaction.Input{Keys: []string{"Escape"}})
		}
		if *pan != limit {
			t.Fatal("wheel leaked to canvas")
		}
		for axis := range 2 {
			_, content := w.actorViewport(panel, z)
			bar := content.Bars[axis]
			click(bar.Track.Min)
			get := func(p image.Point) int {
				if axis == 0 {
					return p.X
				}
				return p.Y
			}
			if get(*pan) != -get(limit) {
				t.Fatal("track press", axis, *pan)
			}
			_, content = w.actorViewport(panel, z)
			send(content.Bars[axis].Thumb.Min, interaction.Input{Left: interaction.Button{Down: true, Clicked: true}})
			send(bar.Track.Max.Add(image.Pt(15, 15)), interaction.Input{Left: interaction.Button{Down: true}})
			send(center, interaction.Input{})
			if get(*pan) != get(limit) || e.CanvasScroll.Dragging() {
				t.Fatal("thumb capture", axis, *pan)
			}
		}
		for _, middle := range []bool{true, false} {
			down := interaction.Button{Clicked: true, Down: true}
			in := interaction.Input{Space: !middle}
			if middle {
				in.Middle = down
			} else {
				in.Left = down
			}
			send(center, in)
			in.Space, in.Left.Clicked, in.Middle.Clicked = false, false, false
			before := *pan
			delta := image.Pt(28, 13)
			send(center.Add(delta), in)
			if !e.CanvasPan.Active() || *pan != before.Sub(delta) || e.Dragging {
				t.Fatal("lost pan", middle, *pan)
			}
			in.Keys = []string{"Escape"}
			send(center, in)
			send(center, interaction.Input{})
			if e.CanvasPan.Active() {
				t.Fatal("Escape kept pan captured")
			}
		}
		before := *pan
		w.selectTab(shell.EntitiesTab)
		if e.EntityGridHidden || e.EntityPan != entityPan || e.EntityZoom != entityZoom {
			t.Fatal("leak into Entities")
		}
		w.selectTab(shell.SpritesTab)
		if *pan != before || e.AnimationMode != anim || e.HideGrid == hidden {
			t.Fatal("return from Entities lost view")
		}
		if !anim {
			click(ui.ToolButtonBounds(l.List, 1).Min)
		}
	}

}

func TestActorNavigationResize(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SpritesTab)
	e := &w.actors
	e.Fit = false
	e.Zoom, e.AnimationZoom = 1, 1
	for _, anim := range []bool{false, true} {
		e.AnimationMode = anim
		w.Layout(848, 620)
		_, c := w.actorViewport(w.actorLayout().Canvas, 1)
		if c.Bars[1].Thumb.Empty() {
			t.Fatal("compact view needs vertical scroll")
		}
		importClick(t, w, c.Bars[1].Track.Min.Add(w.ContentBounds().Min))
		if w.actorPan().Y >= 0 {
			t.Fatal("vertical track missed")
		}
		w.Layout(1400, 1250)
		panel := w.actorLayout().Canvas
		origin, c := w.actorViewport(panel, 1)
		if c.Limit != (image.Point{}) || origin != panel.Viewport.Min.Add(panel.Viewport.Size().Div(2)) {
			t.Fatal("resize did not center content")
		}
		for _, bar := range c.Bars {
			if !bar.Thumb.Empty() {
				t.Fatal("fitting axis has thumb")
			}
			in := interaction.Input{Cursor: bar.Track.Min.Add(w.ContentBounds().Min), Left: interaction.Button{Clicked: true, Down: true}}
			if err := w.dispatch(in); err != nil {
				t.Fatal(err)
			}
			if e.CanvasScroll.Dragging() || *w.actorPan() != (image.Point{}) {
				t.Fatal("inactive gutter captured a press")
			}
			if err := w.dispatch(interaction.Input{}); err != nil {
				t.Fatal(err)
			}
		}
		if w.hasUnsavedChanges() {
			t.Fatal("resize edited project")
		}
	}
}
