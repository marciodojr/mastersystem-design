package animations

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func anchorName(a string) string {
	if a == "" {
		return "Origin"
	}
	return a
}

func next(values []string, v string) string { return values[(slices.Index(values, v)+1)%len(values)] }

func (w Editor) property(action string) {
	e := w.State
	a := e.SelectedAnimation()
	f := a.Frames[e.Frame]
	switch action {
	case "anchor":
		if !w.Events.Shift {
			a.Anchor = next(actor.Anchors, a.Anchor)
			e.Changed()
			return
		}
		e.Field = "anchor x,y"
		e.Input = fmt.Sprintf("%d,%d", a.AnchorX, a.AnchorY)
	case "offset":
		e.Field = "offset x,y"
		e.Input = fmt.Sprintf("%d,%d", f.X, f.Y)
	case "default":
		e.Field = "default ticks"
		e.Input = fmt.Sprint(w.defaultTicks())
	case "reset":
		w.modify(func(f *actor.Frame) { f.X, f.Y = 0, 0 })
		return
	default:
		return
	}
	e.Playing = false
	e.InputField.SelectAll(e.Input)
}

func (w Editor) finishProperty(field, value string) bool {
	a := w.State.SelectedAnimation()
	if field == "default ticks" {
		n, err := strconv.ParseUint(value, 10, 16)
		if err != nil || n == 0 {
			return false
		}
		if uint16(n) != w.defaultTicks() {
			a.DefaultTicks = uint16(n)
			w.State.Changed()
		}
		return true
	}
	left, right, ok := strings.Cut(value, ",")
	x, ex := strconv.ParseInt(strings.TrimSpace(left), 10, 16)
	y, ey := strconv.ParseInt(strings.TrimSpace(right), 10, 16)
	if !ok || ex != nil || ey != nil {
		return false
	}
	if field == "anchor x,y" {
		if a.Anchor != "custom" || a.AnchorX != int16(x) || a.AnchorY != int16(y) {
			a.Anchor = "custom"
			a.AnchorX, a.AnchorY = int16(x), int16(y)
			w.State.Changed()
		}
		return true
	}
	if field != "offset x,y" {
		return false
	}
	w.modify(func(f *actor.Frame) { f.X, f.Y = int16(x), int16(y) })
	return true
}

func (w Editor) translate(p image.Point) {
	clamp := func(n int) int16 { return int16(max(-32768, min(n, 32767))) }
	w.modify(func(f *actor.Frame) { f.X = clamp(int(f.X) + p.X); f.Y = clamp(int(f.Y) + p.Y) })
}

func (w Editor) alignInput(l actorview.Layout, p image.Point) bool {
	in := w.Events
	e := w.State
	if in.Shift && len(in.Keys) > 0 {
		for k, delta := range map[interaction.Shortcut]image.Point{"animation.up": {0, -1}, "animation.down": {0, 1}, "animation.left": {-1, 0}, "animation.right": {1, 0}} {
			if in.Pressed(k) {
				w.translate(delta)
				return true
			}
		}
	}
	if in.Left.Clicked && !in.Space && p.In(l.Canvas.Viewport) {
		e.Playing = false
		e.Track.Drag = interaction.TrackDrag{Start: p, Kind: "align"}
		return true
	}
	return false
}

func (w Editor) drawPose(canvas *ebiten.Image, origin image.Point, z int) {
	e := w.State
	t := &e.Track
	a := e.SelectedAnimation()
	g := w.Graphics()
	palette := w.Palette(g)
	tints := []color.RGBA{theme.Focus, theme.Warning, theme.Success, theme.Text}
	draw := func(i int, ghost bool) {
		f := a.Frames[i]
		s, ok := e.Library.Sprite(f.Sprite)
		if !ok {
			return
		}
		s = a.Aligned(s, f)
		top := origin.Sub(image.Pt(s.OriginX, s.OriginY).Mul(z))
		if !ghost && t.Drag.Kind == "align" {
			top = top.Add(t.Drag.Delta.Div(z).Mul(z))
		}
		for _, part := range s.Parts {
			if part.Tile < 0 || part.Tile >= len(g.Tiles) {
				continue
			}
			at := top.Add(image.Pt(part.X, part.Y).Mul(z))
			pattern := e.SpritePattern(g, part.Tile, palette)
			if ghost {
				tint := tints[t.PrevTint]
				if i > e.Frame {
					tint = tints[(t.NextTint+1)%len(tints)]
				}
				pattern.DrawTint(canvas, at, z, tint, uint8(48+48*t.Opacity))
			} else {
				pattern.Draw(canvas, at, z)
				if t.Boundaries {
					vector.StrokeRect(canvas, float32(at.X), float32(at.Y), float32(z*8), float32(z*8), 1, theme.SecondaryText, false)
				}
			}
		}
	}
	if t.Onion != 0 {
		for n := t.Depth + 1; n >= 1; n-- {
			if t.Onion&1 != 0 && e.Frame >= n {
				draw(e.Frame-n, true)
			}
			if t.Onion&2 != 0 && e.Frame+n < len(a.Frames) {
				draw(e.Frame+n, true)
			}
		}
	}
	draw(e.Frame, false)
	x, y := float32(origin.X), float32(origin.Y)
	vector.StrokeLine(canvas, x-6, y, x+6, y, 1, theme.Warning, false)
	vector.StrokeLine(canvas, x, y-6, x, y+6, 1, theme.Warning, false)
}
