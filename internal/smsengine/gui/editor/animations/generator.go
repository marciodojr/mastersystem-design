package animations

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func ToolBounds(l actorview.Layout, i int) image.Rectangle {
	count := actorview.AnimationToolbarCount()
	return l.Toolbar.CenteredButton(count-len(l.View.Tools)+i, count)
}

func (w Editor) Tools(screen *ebiten.Image, l actorview.Layout, p image.Point) bool {
	e := w.State
	t := &e.Track
	for i, c := range l.View.Tools {
		r := ToolBounds(l, i)
		if screen != nil {
			label := c.Label
			if c.Action == "onion" {
				label += " · " + []string{"Off", "Previous", "Next", "Both"}[t.Onion]
			}
			active := c.Action == "onion" && t.Onion != 0 || c.Action == "bounds" && t.Boundaries
			state := ui.SelectionState(active, ui.Hovered(screen, r))
			theme.DrawActionFormat(screen, w.Face.Source, r, ui.IconOnly, label+" · "+c.Hint, c.Icon, state)
			continue
		}
		if !p.In(r) {
			continue
		}
		switch c.Action {
		case "bounds":
			t.Boundaries = !t.Boundaries
		case "skin":
			t.Draft = actorview.GenerationDraft{Kind: "skin", OnionSettings: t.OnionSettings}
		case "onion":
			if w.Events.Shift {
				t.Draft = actorview.GenerationDraft{Kind: "skin", OnionSettings: t.OnionSettings}
			} else {
				t.Onion = (t.Onion + 1) % 4
			}
		case "sets":
			w.openSets()
		case "generate", "templates":
			w.openGenerator()
			if c.Action == "templates" && t.Draft.Kind != "" {
				t.Draft.Template = 1
				t.Draft.Config.Loop = true
			}
		}
		return true
	}
	return false
}

func (w Editor) openGenerator() {
	e := w.State
	d := actorview.GenerationDraft{Kind: "generate", Duration: fmt.Sprint(w.defaultTicks()), Config: actor.Generation{Name: "New animation", Loop: true, Pattern: actor.Patterns[0], Order: actor.Orders[0]}}
	for _, f := range w.Sources() {
		s, _ := e.Library.Sprite(f.Sprite)
		d.Sources = append(d.Sources, s)
	}
	if len(d.Sources) == 0 && e.FrameSourceID == "" && e.SelectedSprite() != nil {
		d.Sources = append(d.Sources, *e.SelectedSprite())
	}
	if len(d.Sources) == 0 {
		w.Warn(fmt.Errorf("pick sprites in the bottom browser first"))
		return
	}
	e.Playing = false
	if a := e.SelectedAnimation(); a != nil {
		d.Set = a.Set
	}
	e.Track.Draft = d
}

var targets = []string{"New", "Append", "Insert", "Replace"}

func (w Editor) generate() (actor.Animation, error) {
	d := &w.State.Track.Draft
	n, err := strconv.ParseUint(d.Duration, 10, 16)
	if err != nil || n == 0 {
		return actor.Animation{}, fmt.Errorf("enter 1–65535 ticks")
	}
	d.Config.Ticks = uint16(n)
	if d.Template != 0 {
		a, err := w.templates()[d.Template-1].Build(d.Config, d.Sources)
		a.Loop = d.Config.Loop
		return a, err
	}
	return d.Config.Build(d.Sources)
}

func (w Editor) apply(a actor.Animation) error {
	e := w.State
	d := &e.Track.Draft
	current := e.SelectedAnimation()
	a.Set = d.Set
	if d.Target == 0 {
		if len(e.Library.Animations) >= 64 || len(e.Library.Sprites)+len(e.Library.Animations) >= 255 {
			return fmt.Errorf("no animation slots available")
		}
		a.ID = actorview.NextID("animation", func(id string) bool { _, ok := e.Library.Animation(id); return ok })
		e.Animation = len(e.Library.Animations)
		e.Library.Animations = append(e.Library.Animations, a)
		w.RevealAnimation()
		w.focus(0)
		e.Changed()
		return nil
	}
	if current == nil {
		return fmt.Errorf("choose New to create the first animation")
	}
	if d.Target == 3 {
		a.ID = current.ID
		w.commit(a, 0, 1)
		return nil
	}
	at := len(current.Frames)
	if d.Target == 2 {
		at = e.Frame
	}
	out, i, err := current.Splice(nil, at, a.Frames)
	if err != nil {
		return err
	}
	out.InsertEvents(i, a.Events)
	w.commit(out, i, len(a.Frames))
	return nil
}

func dialogCell(r image.Rectangle, row, col, n int) image.Rectangle {
	return ui.PanelButtonBounds(r.Inset(-ui.PanelPadding), ui.PanelPadding+row*36, col, n, ui.PanelButtonHeight)
}

// Modal owns keyboard focus. Drawing and handling share the same content-local geometry.
func (w Editor) Modal(screen *ebiten.Image, size image.Point) {
	e := w.State
	t := &e.Track
	d := &t.Draft
	draw := screen != nil
	in := w.Events
	p := w.Cursor
	clicked := !draw && in.Left.Clicked
	box := ui.LayoutDialog(size, 734, 366)
	b := box.Body
	close := func() { *d = actorview.GenerationDraft{} }
	if !draw && in.Pressed("cancel") {
		close()
		return
	}
	button := func(r image.Rectangle, label, hint string, active bool) bool {
		if draw {
			w.DrawControl(screen, r, w.Short(label, r.Dx()-12), hint, active, true)
		}
		return clicked && p.In(r)
	}
	if d.Kind == "event" {
		w.eventDialog(screen, size)
		return
	}
	if d.Kind == "sets" {
		w.setDialog(screen, size)
		return
	}
	if d.Kind == "variants" {
		w.variantDialog(screen, size)
		return
	}
	if d.Kind == "generate" && clicked && p.In(box.Cancel) {
		close()
		return
	}
	if d.Kind == "skin" {
		box = ui.LayoutDialog(size, 500, 116)
		b = box.Body
		if draw {
			theme.DrawDialog(screen, w.Face.Source, box, "Onion skin · Preview only", "Done")
		}
		colors := []string{"Blue", "Red", "Green", "White"}
		values := []string{fmt.Sprintf("Depth · %d", 1+d.Depth), fmt.Sprintf("Opacity · %d%%", (48+48*d.Opacity)*100/255), "Previous · " + colors[d.PrevTint], "Next · " + colors[(d.NextTint+1)%4]}
		for i, v := range values {
			if button(dialogCell(b, i/2, i%2, 2), v, v, false) {
				ptr := []*int{&d.Depth, &d.Opacity, &d.PrevTint, &d.NextTint}[i]
				*ptr = (*ptr + 1) % 4
			}
		}
		if action := box.Action(in, p, clicked); !draw && action != ui.DialogPending {
			if action == ui.DialogConfirm {
				t.OnionSettings = d.OnionSettings
			}
			close()
		}
		return
	}
	title, confirm := "Generate animation", "Generate"
	if d.Confirm {
		title = "Replace the current sequence and its settings?"
		confirm = "Confirm replacement"
	}
	if draw {
		theme.DrawDialog(screen, w.Face.Source, box, title, confirm)
	}
	if !draw && d.Confirm && (clicked && !p.In(box.Confirm) || len(in.Text) > 0) {
		d.Confirm = false
	}
	g := &d.Config
	for i, c := range actorview.AnimationView.Generator {
		r := dialogCell(b, i/4, i%4, 4)
		if c.Action == "name" || c.Action == "ticks" {
			field, value := &d.Name, &g.Name
			if c.Action == "ticks" {
				field, value = &d.Ticks, &d.Duration
			}
			if draw {
				theme.DrawTextInput(screen, w.Face.Source, r, *field, *value, c.Label, true)
				ui.Hint(screen, r, c.Hint)
			} else if clicked && !p.In(r) {
				field.Blur()
			} else if clicked || field.Focused() {
				*value, _ = ui.EditTextInput(w.Face.Source, field, in, r, p, clicked, *value, 64, nil)
				if len(in.Text) > 0 || len(in.Keys) > 0 {
					d.Confirm = false
				}
			}
			continue
		}
		value := map[string]string{"target": targets[d.Target], "order": g.Order, "pattern": g.Pattern, "mode": map[bool]string{true: "Loop", false: "Once"}[g.Loop], "anchor": anchorName(g.Anchor)}[c.Action]
		label := c.Label
		switch c.Action {
		case "set":
			value = setName(d.Set)
		case "template":
			if d.Template == 0 {
				value = "None"
			} else {
				value = w.templates()[d.Template-1].Name
			}
		case "pattern":
			if d.Template > 0 {
				value = "Template"
			}
		}
		if value != "" {
			label += " · " + value
		}
		if !button(r, label, c.Hint, false) {
			continue
		}
		d.Problem = ""
		switch c.Action {
		case "template":
			d.Template = (d.Template + 1) % (len(w.templates()) + 1)
			if d.Template > 0 {
				g.Loop = w.templates()[d.Template-1].Loop
			}
		case "set":
			d.Set = next(append([]string{""}, e.Library.Sets...), d.Set)
		case "directions":
			n, err := strconv.ParseUint(d.Duration, 10, 16)
			if err != nil || n == 0 {
				d.Problem = "Check duration"
				return
			}
			d.Config.Ticks = uint16(n)
			d.Kind = "variants"
			d.Directions = "North South East West"
			w.detect()
			return
		case "save_template":
			w.storeTemplate()
			return
		case "target":
			d.Target = (d.Target + 1) % 4
		case "order":
			g.Order = next(actor.Orders, g.Order)
		case "pattern":
			d.Template = 0
			g.Pattern = next(actor.Patterns, g.Pattern)
		case "mode":
			g.Loop = !g.Loop
		case "anchor":
			g.Anchor = next(actor.Anchors, g.Anchor)
		case "swap":
			d.Sources = actor.Ordered(d.Sources, g.Order)
			g.Order = "Manual"
			i := d.Selected
			j := (i + 1) % len(d.Sources)
			d.Sources[i], d.Sources[j] = d.Sources[j], d.Sources[i]
			d.Selected = j
			d.First = max(0, j-5)
		}
	}
	src := actor.Ordered(d.Sources, g.Order)
	if !draw && in.WheelY != 0 && p.Y < b.Min.Y+185 {
		d.First = max(0, min(len(src)-6, d.First-int(in.WheelY)))
	}
	if draw {
		w.Label(screen, fmt.Sprintf("%s · Select a card to move it · Wheel to browse", actorview.Count(len(src), "source")), b.Min.X, b.Min.Y+113, theme.SecondaryText)
	}
	for j := d.First; j < min(len(src), d.First+6); j++ {
		r := dialogCell(b, 4, j-d.First, 6)
		if button(r, src[j].Name, src[j].Name, j == d.Selected) {
			d.Selected = j
		}
	}
	a, err := w.generate()
	if !draw && in.WheelY != 0 && p.Y >= b.Min.Y+185 {
		d.PreviewFirst -= int(in.WheelY)
	}
	d.PreviewFirst = max(0, min(len(a.Frames)-10, d.PreviewFirst))
	if !draw {
		if box.Action(in, p, clicked) == ui.DialogConfirm && err == nil {
			if d.Target == 3 && !d.Confirm {
				d.Confirm = true
				d.Name.Blur()
				d.Ticks.Blur()
				return
			}
			if err := w.apply(a); err != nil {
				d.Problem = err.Error()
				return
			}
			close()
		}
		return
	}
	if err != nil {
		w.Label(screen, err.Error(), b.Min.X, b.Min.Y+212, theme.Warning)
		return
	}
	w.Label(screen, fmt.Sprintf("Preview   ·   %s   ·   %s", actorview.Count(len(a.Frames), "frame"), actorview.Count(int(a.Duration()), "tick")), b.Min.X, b.Min.Y+190, theme.Text)
	graphics := w.Graphics()
	palette := w.Palette(graphics)
	for i, f := range a.Frames[d.PreviewFirst:] {
		if i >= 10 {
			break
		}
		r := dialogCell(b, 6, i, 10)
		r.Max.Y += 36
		ui.FillRect(screen, r, theme.Canvas)
		sp, _ := e.Library.Sprite(f.Sprite)
		w.State.Thumbnail(screen, r.Inset(6), sp, graphics, palette)
		ui.Hint(screen, r, fmt.Sprintf("%d · %s · %d ticks", d.PreviewFirst+i+1, sp.Name, f.Ticks))
		w.Label(screen, fmt.Sprintf("%d t", f.Ticks), r.Min.X+6, r.Max.Y+4, theme.SecondaryText)
	}
	note := "Append and Insert retain the destination settings."
	if len(a.Frames) > 10 {
		note = fmt.Sprintf("Frames %d–%d · Wheel over the preview to see more", d.PreviewFirst+1, d.PreviewFirst+10)
	}
	if d.Problem != "" {
		note = d.Problem
	}
	w.Label(screen, w.Short(note, b.Dx()), b.Min.X, b.Max.Y-30, theme.Caution)
}
