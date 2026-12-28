package sound

import (
	"fmt"
	"image"
	"image/color"
	"sort"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func (e *editor) drawTimeline(screen *ebiten.Image, l soundLayout) {
	a := e.axis(l)
	ss := e.sequence()
	p := l.panel
	p.Header.Max.X = l.rollToggle().Min.X - 6
	title := fmt.Sprintf("%s   /   %d steps   ·   %d fr   ·   %.1f ms", e.displayEffect().Name, len(ss), a.total, sound.PreviewMilliseconds(a.total))
	if e.pianoRoll {
		title = fmt.Sprintf("%s / %d fr · %.1f ms", e.displayEffect().Name, a.total, sound.PreviewMilliseconds(a.total))
	}
	v := buttonTheme.DrawCanvas(screen, e.face, p, title, "")
	e.drawRollToggle(screen, l)
	e.moveButton(screen, l.page(0), soundLabels["previous"], e.stepIndex() > 0)
	e.moveButton(screen, l.page(1), soundLabels["next"], e.stepIndex()+1 < len(ss))
	if e.pianoRoll {
		e.drawPianoRoll(v, p, a)
		return
	}
	selectable := a.area
	selectable.Min.Y -= 29
	ui.Pointer(v, selectable)
	ui.Hint(v, selectable, "Select a timeline step and channel")
	if e.activeTimeline().drag != nil {
		ui.CaptureCursor(ebiten.CursorShapeEWResize)
	}
	left, top := a.area.Min.X, a.area.Min.Y
	e.label(v, soundLabels["frames"], p.Viewport.Min.X+6, top-56, ui.ButtonFontSize, buttonTheme.SecondaryText)
	e.label(v, "Step", p.Viewport.Min.X+6, top-26, ui.ButtonFontSize, buttonTheme.SecondaryText)
	for i, name := range trackNames {
		r := a.track(i)
		r.Min.X = p.Viewport.Min.X
		r.Max.X = left - 3
		r.Max.Y -= 2
		fill(v, r, buttonTheme.Panel)
		if i == e.activeTimeline().channel {
			fill(v, r, buttonTheme.Control)
			fill(v, image.Rect(r.Min.X, r.Min.Y, r.Min.X+3, r.Max.Y), trackColors[i])
		}
		if e.generation.open {
			e.label(v, name, r.Min.X+9, r.Min.Y+r.Dy()/2-10, ui.CompactFontSize, trackColors[i])
			continue
		}
		e.label(v, name, r.Min.X+9, r.Min.Y+r.Dy()/2-22, ui.CompactFontSize, trackColors[i])
		e.button(v, a.mixButton(i, false), soundLabels["mute"], e.monitor.muted&(1<<i) != 0)
		e.button(v, a.mixButton(i, true), soundLabels["solo"], e.monitor.solo&(1<<i) != 0)
		ui.Hint(v, a.mixButton(i, false), "Toggle mute for "+name)
		ui.Hint(v, a.mixButton(i, true), "Listen to "+name+" in isolation")
	}
	region := a.area
	region.Min.Y = p.Viewport.Min.Y
	body := v.SubImage(region).(*ebiten.Image)
	stride := 1
	for a.x(stride)-a.x(0) < 52 {
		stride *= 2
	}
	for f := int(float64(a.offset)*float64(a.total)/float64(a.extent)) / stride * stride; f <= a.total; f += stride {
		x := a.x(f)
		if x >= region.Max.X {
			break
		}
		fill(body, image.Rect(x, top-41, x+1, top-33), buttonTheme.Border)
		e.label(body, strconv.Itoa(f), x+3, top-58, ui.ButtonFontSize, buttonTheme.SecondaryText)
	}
	first := sort.Search(len(ss), func(i int) bool { return a.x(ss[i].end) > left })
	for i := first; i < len(ss); i++ {
		s := ss[i]
		x, y := a.x(s.start), a.x(s.end)
		if x >= a.area.Max.X {
			break
		}
		if y <= x {
			continue
		}
		header := image.Rect(x, top-30, y, top-2)
		if !e.generation.open {
			ui.CursorTarget(v, image.Rect(y-5, top-29, y+6, top).Intersect(selectable), ebiten.CursorShapeEWResize)
		}
		shade := buttonTheme.Panel
		if i == e.stepIndex() {
			shade = buttonTheme.Accent
		} else if e.cursor.In(header) {
			shade = buttonTheme.Hover
		}
		fill(body, header.Intersect(region), shade)
		if min(y, region.Max.X)-max(x, left) > 30 {
			buttonTheme.DrawCaption(body, e.face, image.Rect(max(x, left)+6, top-30, min(y, region.Max.X), top-2), fmt.Sprintf("%02d", i+1))
		}
		if !e.generation.open && y-x >= 8 && y <= region.Max.X {
			fill(body, image.Rect(y-4, top-24, y-2, top-8), buttonTheme.SecondaryText)
		}
		for ch, c := range s.channels {
			r := a.track(ch)
			r.Min.X = x
			r.Max.X = y - min(2, (y-x)/3)
			r.Max.Y -= 2
			e.drawInterval(body, r, c, trackColors[ch])
			if e.cursor.In(r) || i == e.stepIndex() && ch == e.activeTimeline().channel {
				ui.FillRect(body, image.Rect(x, r.Min.Y, y, r.Min.Y+3).Intersect(region), buttonTheme.Text)
			}
		}
	}
	e.drawMonitor(v, a)
	buttonTheme.DrawScrollbar(v, a.bar)
	hint := "Solid: update     Striped: hold     Dark: silent"
	if e.activeTimeline().drag != nil || e.cursor.In(image.Rect(left, top-30, a.area.Max.X, top)) {
		hint = "Drag a step edge to change its duration"
	}
	for ch := range 4 {
		switch {
		case e.cursor.In(a.mixButton(ch, false)):
			hint = "Mute " + trackNames[ch] + " during preview"
		case e.cursor.In(a.mixButton(ch, true)):
			hint = "Solo " + trackNames[ch] + " during preview"
		}
		_, field, slider := l.number(numberControl{attenuationField, ch})
		if (e.cursor.In(field) || e.cursor.In(slider)) && ss[e.stepIndex()].channels[ch].written {
			hint = "Attenuation: 0 = loudest, 15 = silent (nonlinear)"
		}
	}
	if e.generation.open {
		hint = "Read-only preview   ·   Solid: update     Striped: hold     Dark: silent"
	}
	e.label(v, hint, p.Viewport.Min.X+6, p.Viewport.Max.Y-18, ui.ButtonFontSize, buttonTheme.SecondaryText)
}

func (e *editor) drawInterval(v *ebiten.Image, r image.Rectangle, c channelState, tint color.RGBA) {
	visible := r.Intersect(v.Bounds())
	if visible.Empty() {
		return
	}
	shade := buttonTheme.Background
	if !c.silent() {
		shade = tint
		if !c.written {
			shade = buttonTheme.Control
		}
	}
	fill(v, visible, shade)
	if !c.written {
		for x := visible.Min.X; x < visible.Max.X; x += 6 {
			fill(v, image.Rect(x, r.Min.Y+4, x+1, r.Min.Y+10), tint)
		}
	}
	if visible.Dx() < 42 {
		return
	}
	label := soundLabels["hold"]
	if c.written {
		label = c.value()
	}
	if c.silent() {
		label = "Silent"
	}
	ink := buttonTheme.Text
	if c.written && !c.silent() {
		ink = buttonTheme.Canvas
	}
	clip := v.SubImage(visible).(*ebiten.Image)
	y := r.Min.Y + r.Dy()/2 - 10
	if c.known && r.Dy() >= 52 {
		y -= 10
		sub := fmt.Sprintf("Att %d", c.Attenuation)
		if !c.written && !c.silent() {
			sub = c.value()
		}
		e.label(clip, sub, visible.Min.X+6, y+20, ui.ButtonFontSize, ink)
	}
	e.label(clip, label, visible.Min.X+6, y, ui.ButtonFontSize, ink)
}
