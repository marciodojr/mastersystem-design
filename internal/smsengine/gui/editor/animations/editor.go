package animations

import (
	"fmt"
	"image"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) EditLibrary(action string) {
	e := w.State
	a := e.SelectedAnimation()
	switch action {
	case "create", "copy":
		sprite := e.SelectedSprite()
		if sprite == nil {
			w.Warn(fmt.Errorf("create a sprite before adding an animation"))
			return
		}
		id := actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
		entry := actor.Animation{ID: id, Name: "New animation", Loop: true, Frames: []actor.Frame{{Sprite: sprite.ID, Ticks: 8}}}
		if action == "copy" && a != nil {
			entry = *a
			entry.ID = id
			entry.Name += " copy"
			entry.Frames = slices.Clone(a.Frames)
		}
		e.Library.Animations = append(e.Library.Animations, entry)
		e.Animation = len(e.Library.Animations) - 1
		e.ListOffset = max(0, e.Animation-w.ListHeight+1)
		e.Frame, e.PreviewTicks = 0, 0
		e.Changed()
	case "rename":
		if a != nil {
			e.Field = "animation name"
			e.Input = a.Name
		}
	case "delete":
		if a == nil {
			return
		}
		if err := e.Library.RemoveAnimation(a.ID); err != nil {
			w.Warn(err)
			return
		}
		e.Animation = max(0, min(e.Animation, len(e.Library.Animations)-1))
		e.ListOffset = min(e.ListOffset, e.Animation)
		e.Frame, e.PreviewTicks = 0, 0
		e.Changed()
	}
}

const (
	animationListTop    = 254
	animationRowHeight  = 26
	animationRowSpacing = 28
)

func animationRow(layout actorview.Layout, index int) image.Rectangle {
	return ui.PanelButtonBounds(layout.Right, animationListTop+index*animationRowSpacing, 0, 1, animationRowHeight)
}

func animationPageSize(layout actorview.Layout) int {
	height := layout.Right.Dy() - ui.PanelPadding - animationListTop
	return min(8, max(1, (height+animationRowSpacing-animationRowHeight)/animationRowSpacing))
}

func (w Editor) Handle(cursor image.Point, layout actorview.Layout, clicked bool) {
	if !clicked {
		return
	}
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return
	}
	pageSize := animationPageSize(layout)
	start := max(0, e.Frame-pageSize+1)
	for i := start; i < min(start+pageSize, len(a.Frames)); i++ {
		if cursor.In(animationRow(layout, i-start)) {
			e.Frame = i
			return
		}
	}
	switch layout.ActionAt(cursor) {
	case "play":
		e.Playing = !e.Playing
		return
	case "restart":
		e.PreviewTicks = 0
		return
	case "loop":
		a.Loop = !a.Loop
	case "add":
		if sprite := e.SelectedSprite(); sprite != nil && len(a.Frames) < 127 {
			a.Frames = append(a.Frames, actor.Frame{Sprite: sprite.ID, Ticks: 8})
			e.Frame = len(a.Frames) - 1
		}
	case "remove":
		if len(a.Frames) > 1 {
			a.Frames = slices.Delete(a.Frames, e.Frame, e.Frame+1)
			e.Frame = min(e.Frame, len(a.Frames)-1)
		}
	case "duration":
		e.Field = "frame duration"
		e.Input = strconv.Itoa(int(a.Frames[e.Frame].Ticks))
		return
	case "earlier":
		if e.Frame > 0 {
			a.Frames[e.Frame], a.Frames[e.Frame-1] = a.Frames[e.Frame-1], a.Frames[e.Frame]
			e.Frame--
		}
	case "later":
		if e.Frame+1 < len(a.Frames) {
			a.Frames[e.Frame], a.Frames[e.Frame+1] = a.Frames[e.Frame+1], a.Frames[e.Frame]
			e.Frame++
		}
	case "cycle_sprite":
		index := slices.IndexFunc(e.Library.Sprites, func(sprite actor.Sprite) bool { return sprite.ID == a.Frames[e.Frame].Sprite })
		a.Frames[e.Frame].Sprite = e.Library.Sprites[(index+1)%len(e.Library.Sprites)].ID
	default:
		return
	}
	e.PreviewTicks = 0
	e.Changed()
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	a := e.SelectedAnimation()
	if a == nil {
		return false
	}
	switch field {
	case "animation name":
		if value == "" {
			return false
		}
		a.Name = value
	case "frame duration":
		duration, err := strconv.ParseUint(value, 10, 16)
		if err != nil || duration == 0 || a.Duration()-uint32(a.Frames[e.Frame].Ticks)+uint32(duration) > 65535 {
			return false
		}
		a.Frames[e.Frame].Ticks = uint16(duration)
		e.PreviewTicks = 0
	default:
		return false
	}
	e.Changed()
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	e, r := w.State, layout.Right
	a := e.SelectedAnimation()
	if a == nil {
		return
	}
	w.Label(screen, layout.View.Inspector, r.Min.X+ui.PanelPadding, r.Min.Y+ui.PanelPadding, theme.Text)
	for i, button := range layout.View.Controls {
		label := button.Label
		if button.Action == "play" && e.Playing {
			label = button.ActiveLabel
		}
		w.Button(screen, layout.ControlBounds(i), label, button.Action == "loop" && a.Loop)
		ui.Hint(screen, layout.ControlBounds(i), button.Hint)
	}
	w.Label(screen, "Timeline", r.Min.X+ui.PanelPadding, r.Min.Y+225, theme.Text)
	pageSize := animationPageSize(layout)
	start := max(0, e.Frame-pageSize+1)
	for i := start; i < min(start+pageSize, len(a.Frames)); i++ {
		frame := a.Frames[i]
		sprite, _ := e.Library.Sprite(frame.Sprite)
		w.Button(screen, animationRow(layout, i-start), w.Short(fmt.Sprintf("%d  %s · %d", i+1, sprite.Name, frame.Ticks), 174), i == e.Frame)
		if ui.Hovered(screen, animationRow(layout, i-start)) {
			ui.Hint(screen, animationRow(layout, i-start), fmt.Sprintf("Select frame %d · %s for %d ticks", i+1, sprite.Name, frame.Ticks))
		}
	}

	anchor, content := w.Viewport(layout.Canvas, e.Zoom)
	defer theme.DrawCanvasScrollbars(screen, content)
	if !e.HideGrid {
		actorview.DrawGrid(canvas, layout.Canvas.Viewport, anchor, e.Zoom)
	}
	id := a.Frames[e.Frame].Sprite
	if e.Playing || e.PreviewTicks != 0 {
		id = a.FrameAt(e.PreviewTicks)
	}
	if sprite, ok := e.Library.Sprite(id); ok {
		graphics, _ := w.Graphics()
		top := anchor.Sub(image.Pt(sprite.OriginX*e.Zoom, sprite.OriginY*e.Zoom))
		w.State.DrawSpriteComposition(canvas, top, e.Zoom, sprite, graphics, w.Palette(graphics), -1)
	}
}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
}
