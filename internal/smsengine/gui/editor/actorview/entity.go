package actorview

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
)

// EntityUse is a read-only projection of a live placement, in map cells.
type EntityUse struct {
	Room, RoomID, ID string
	Column, Row      int
}

type HitboxDrag struct {
	Start  image.Point
	Box    actor.Hitbox
	Resize bool
}

const (
	EntityToolbarCount = 7 // Undo, Redo, Grid, Center and three playback controls.
	UseRowHeight       = 30
)

func (l Layout) EntityTool(i int) image.Rectangle {
	rail := func(action string) bool { return action == "preview" || action == "hitbox" }
	side := rail(l.View.Tools[i].Action)
	slot := 0
	for _, b := range l.View.Tools[:i] {
		if rail(b.Action) == side {
			slot++
		}
	}
	if side {
		return ui.ToolButtonBounds(l.List, slot)
	}
	return l.Toolbar.CenteredButton(3+slot, EntityToolbarCount)
}

func (l Layout) CompactEntity() bool { return l.Right.Dy() < 500 }

func (p *Inspector) ShowHitbox() {
	open := false
	p.closed[1] = &open
	p.ResetScroll()
}

// The compact pickup row leaves the placement count visible at minimum size.
// Keep a fixed slot for Pickup so collapsing it never collapses Used in maps.
func (p *Inspector) LayoutEntity(l *Layout, e *actor.Definition) {
	compact := l.CompactEntity()
	clip := l.Right.Inset(ui.PanelPadding)
	gap, pad := ui.PanelButtonGap, 8
	rows := [4]int{72, 52, 66, max(1, len(l.Uses)) * UseRowHeight}
	if compact {
		clip.Min.Y -= 7
		clip.Max.Y += 7
		gap, pad = 4, 4
		rows[0], rows[1], rows[2] = 70, 48, 30
	}
	total := -gap
	for i, h := range rows {
		if (e == nil && i > 0) || (i == 2 && e.Pickup == nil) {
			rows[i] = 0
			continue
		}
		if e == nil {
			h = 30
		}
		closed := compact && i == 3
		if p.closed[i] != nil {
			closed = *p.closed[i]
		}
		rows[i] = ui.PanelHeaderHeight
		if !closed {
			rows[i] += h + 2*pad
		}
		total += rows[i] + gap
	}
	p.arrange(l, clip, rows[:], total, 0, gap)
	for i, panel := range l.Panels {
		if panel.Body.Empty() {
			continue
		}
		l.Panels[i].Content.Min.Y = panel.Body.Min.Y + pad
		l.Panels[i].Content.Max.Y = panel.Body.Max.Y - pad
	}
}

func (l Layout) EntityControl(action string) image.Rectangle {
	if action == "save_entity" {
		return l.BrowserButton(-1)
	}
	section := 0
	switch action {
	case "x", "y", "width", "height":
		section = 1
	case "effect", "value":
		section = 2
	}
	r := l.Panels[section].Content
	if r.Empty() {
		return image.Rectangle{}
	}
	gap, label := 6, 70
	if l.CompactEntity() {
		gap, label = 4, 59
	}
	switch section {
	case 0:
		r.Min.X += label
		if action == "kind" {
			r.Max.Y = r.Min.Y + ui.PanelButtonHeight
		} else {
			r.Min.Y = r.Max.Y - ui.DropdownTriggerHeight
		}
	case 1:
		col := 0
		for _, c := range l.View.Controls {
			if c.Action == action {
				break
			}
			switch c.Action {
			case "x", "y", "width", "height":
				col++
			}
		}
		step := (r.Dx() + gap) / 4
		r.Min.X += step * col
		r.Max.X = r.Min.X + step - gap
		r.Min.Y = r.Max.Y - ui.PanelButtonHeight
	case 2:
		if l.CompactEntity() {
			if action == "effect" {
				r.Min.X += 42
				r.Max.X -= 108
			} else {
				r.Min.X = r.Max.X - 58
			}
		} else {
			r.Min.X += label
			if action == "effect" {
				r.Max.Y = r.Min.Y + ui.PanelButtonHeight
			} else {
				r.Min.Y = r.Max.Y - ui.PanelButtonHeight
			}
		}
	}
	return r
}

func (l Layout) NewEntityButton() image.Rectangle {
	center := l.Canvas.Viewport.Min.Add(l.Canvas.Viewport.Size().Div(2))
	at := center.Sub(image.Pt(ui.IconOnlyButtonSize/2, 0))
	return image.Rectangle{Min: at, Max: at.Add(ui.IconOnly.Size())}
}
