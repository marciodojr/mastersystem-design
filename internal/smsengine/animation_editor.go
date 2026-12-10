package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

func (e *actorEditor) selectedAnimation() *actor.Animation {
	if e.animation >= len(e.library.Animations) {
		return nil
	}
	return &e.library.Animations[e.animation]
}

func animationSwitch(layout actorLayout) image.Rectangle {
	return image.Rect(layout.canvas.Max.X-118, 10, layout.canvas.Max.X, 40)
}

func (w *workspace) editAnimationLibrary(action int) {
	e := &w.actors
	a := e.selectedAnimation()
	switch action {
	case 0, 1:
		sprite := e.selectedSprite()
		if sprite == nil {
			w.warn(fmt.Errorf("create a sprite before adding an animation"))
			return
		}
		id := nextAssetID("animation", func(id string) bool { _, ok := e.library.Animation(id); return ok })
		entry := actor.Animation{ID: id, Name: "New animation", Loop: true, Frames: []actor.Frame{{Sprite: sprite.ID, Ticks: 8}}}
		if action == 1 && a != nil {
			entry = *a
			entry.ID = id
			entry.Name += " copy"
			entry.Frames = slices.Clone(a.Frames)
		}
		e.library.Animations = append(e.library.Animations, entry)
		e.animation = len(e.library.Animations) - 1
		e.listOffset = max(0, e.animation-actorListHeight(w.actorLayout())+1)
		e.frame, e.previewTicks = 0, 0
		e.changed()
	case 2:
		if a != nil {
			e.field = "animation name"
			e.input = a.Name
		}
	case 3:
		if a == nil {
			return
		}
		if err := e.library.RemoveAnimation(a.ID); err != nil {
			w.warn(err)
			return
		}
		e.animation = max(0, min(e.animation, len(e.library.Animations)-1))
		e.listOffset = min(e.listOffset, e.animation)
		e.frame, e.previewTicks = 0, 0
		e.changed()
	}
}

func animationRow(layout actorLayout, index int) image.Rectangle {
	row := actorButton(layout.right, 8, 254+index*28, 192)
	row.Max.Y = row.Min.Y + 26
	return row
}

func (w *workspace) clickAnimation(cursor image.Point, layout actorLayout) {
	e, r := &w.actors, layout.right
	a := e.selectedAnimation()
	if a == nil {
		return
	}
	start := max(0, e.frame-7)
	for i := start; i < min(start+8, len(a.Frames)); i++ {
		if cursor.In(animationRow(layout, i-start)) {
			e.frame = i
			return
		}
	}
	switch {
	case cursor.In(actorButton(r, 8, 38, 92)):
		e.playing = !e.playing
		return
	case cursor.In(actorButton(r, 108, 38, 92)):
		e.previewTicks = 0
		return
	case cursor.In(actorButton(r, 8, 74, 92)):
		a.Loop = !a.Loop
	case cursor.In(actorButton(r, 108, 74, 92)):
		if sprite := e.selectedSprite(); sprite != nil && len(a.Frames) < 127 {
			a.Frames = append(a.Frames, actor.Frame{Sprite: sprite.ID, Ticks: 8})
			e.frame = len(a.Frames) - 1
		}
	case cursor.In(actorButton(r, 8, 110, 92)):
		if len(a.Frames) > 1 {
			a.Frames = slices.Delete(a.Frames, e.frame, e.frame+1)
			e.frame = min(e.frame, len(a.Frames)-1)
		}
	case cursor.In(actorButton(r, 108, 110, 92)):
		e.field = "frame duration"
		e.input = strconv.Itoa(int(a.Frames[e.frame].Ticks))
		return
	case cursor.In(actorButton(r, 8, 146, 92)):
		if e.frame > 0 {
			a.Frames[e.frame], a.Frames[e.frame-1] = a.Frames[e.frame-1], a.Frames[e.frame]
			e.frame--
		}
	case cursor.In(actorButton(r, 108, 146, 92)):
		if e.frame+1 < len(a.Frames) {
			a.Frames[e.frame], a.Frames[e.frame+1] = a.Frames[e.frame+1], a.Frames[e.frame]
			e.frame++
		}
	case cursor.In(actorButton(r, 8, 182, 192)):
		index := slices.IndexFunc(e.library.Sprites, func(sprite actor.Sprite) bool { return sprite.ID == a.Frames[e.frame].Sprite })
		a.Frames[e.frame].Sprite = e.library.Sprites[(index+1)%len(e.library.Sprites)].ID
	default:
		return
	}
	e.previewTicks = 0
	e.changed()
}

func (w *workspace) finishAnimationField(field, value string) bool {
	e := &w.actors
	a := e.selectedAnimation()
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
		if err != nil || duration == 0 || a.Duration()-uint32(a.Frames[e.frame].Ticks)+uint32(duration) > 65535 {
			return false
		}
		a.Frames[e.frame].Ticks = uint16(duration)
		e.previewTicks = 0
	default:
		return false
	}
	e.changed()
	return true
}

func (w *workspace) drawAnimation(screen *ebiten.Image, layout actorLayout) {
	e, r := &w.actors, layout.right
	a := e.selectedAnimation()
	if a == nil {
		return
	}
	w.label(screen, "Frame animation", r.Min.X+8, r.Min.Y+8, ink)
	play := "Play"
	if e.playing {
		play = "Pause"
	}
	for i, label := range []string{play, "Restart", "Loop", "Add frame", "Remove", "Duration", "Earlier", "Later"} {
		w.button(screen, actorButton(r, 8+i%2*100, 38+i/2*36, 92), label, i == 2 && a.Loop)
	}
	w.button(screen, actorButton(r, 8, 182, 192), "Next frame sprite", false)
	w.label(screen, "Timeline", r.Min.X+8, r.Min.Y+225, ink)
	start := max(0, e.frame-7)
	for i := start; i < min(start+8, len(a.Frames)); i++ {
		frame := a.Frames[i]
		sprite, _ := e.library.Sprite(frame.Sprite)
		w.button(screen, animationRow(layout, i-start), w.short(fmt.Sprintf("%d  %s · %d", i+1, sprite.Name, frame.Ticks), 174), i == e.frame)
	}
	canvas := screen.SubImage(layout.canvas).(*ebiten.Image)
	canvas.Fill(color.RGBA{R: 29, G: 36, B: 48, A: 255})
	id := a.Frames[e.frame].Sprite
	if e.playing || e.previewTicks != 0 {
		id = a.FrameAt(e.previewTicks)
	}
	if sprite, ok := e.library.Sprite(id); ok {
		graphics, _ := w.tiles.Snapshot()
		anchor := layout.canvas.Min.Add(layout.canvas.Size().Div(2))
		top := anchor.Sub(image.Pt(sprite.OriginX*e.zoom, sprite.OriginY*e.zoom))
		drawSpriteComposition(canvas, top, e.zoom, sprite, graphics, w.spritePalette(graphics), -1)
	}
}
