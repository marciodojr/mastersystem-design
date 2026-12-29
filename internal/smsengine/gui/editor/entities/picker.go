package entities

import (
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

type menu struct {
	bounds, search image.Rectangle
	matches        []int
	rows           int
}

func (w Editor) graphicMenu(l actorview.Layout) menu {
	e := w.State
	var m menu
	query := strings.ToLower(strings.TrimSpace(e.GraphicPicker.Query))
	for i := 0; i < e.GraphicChoiceCount(); i++ {
		if strings.Contains(strings.ToLower(e.GraphicChoice(i).Label), query) {
			m.matches = append(m.matches, i)
		}
	}
	m.bounds = l.Right.Inset(ui.PanelPadding)
	m.search = m.bounds.Inset(ui.PanelButtonGap)
	m.search.Max.Y = m.search.Min.Y + ui.PanelButtonHeight
	m.rows = max(1, min(len(m.matches), 10, (m.bounds.Dy()-48)/ui.DropdownRowHeight))
	m.bounds.Max.Y = m.search.Max.Y + 2*ui.PanelButtonGap + m.rows*ui.DropdownRowHeight
	return m
}

func (m menu) row(i int) image.Rectangle {
	return m.search.Add(image.Pt(0, ui.PanelButtonHeight+ui.PanelButtonGap+i*ui.DropdownRowHeight))
}

func (w Editor) UpdatePicker(cursor image.Point, l actorview.Layout, clicked bool, wheel float64) bool {
	e := w.State
	d := e.SelectedDefinition()
	p := &e.GraphicPicker
	if !p.Open {
		if d == nil || !clicked || l.ActionAt(cursor) != "graphic" {
			return false
		}
		p.Open = true
		p.Field.Focus("")
		p.Active = e.SelectedGraphicChoice(*d)
		p.First = max(0, p.Active-w.graphicMenu(l).rows+1)
		return true
	}
	closePicker := func() { *p = actorview.Picker{} }
	if d == nil || w.Events.Pressed("cancel") {
		closePicker()
		return true
	}
	m := w.graphicMenu(l)
	p.First = min(p.First, max(0, len(m.matches)-m.rows))
	chosen := -1
	switch {
	case clicked && !cursor.In(m.search):
		for i := range m.rows {
			if cursor.In(m.row(i)) {
				chosen = p.First + i
			}
		}
		closePicker()
	case w.Events.Pressed("confirm") && len(m.matches) > 0:
		chosen = p.Active
		closePicker()
	case w.Events.Pressed("entity.previous"), w.Events.Pressed("entity.next"):
		if w.Events.Pressed("entity.previous") {
			p.Active--
		} else {
			p.Active++
		}
		p.Active = max(0, min(len(m.matches)-1, p.Active))
		p.First = max(0, min(p.Active, max(p.First, p.Active-m.rows+1)))
	case wheel != 0 && cursor.In(m.bounds):
		p.First = max(0, min(len(m.matches)-m.rows, p.First-int(wheel)))
	default:
		query, _ := ui.EditTextInput(w.Face.Source, &p.Field, w.Events, m.search, cursor, clicked, p.Query, 96, nil)
		if query != p.Query {
			p.Query = query
			p.Active, p.First = 0, 0
		}
	}
	if chosen >= 0 && chosen < len(m.matches) && m.matches[chosen] != e.SelectedGraphicChoice(*d) {
		e.SetEntityGraphic(d, e.GraphicChoice(m.matches[chosen]))
	}
	return true
}

func (w Editor) drawChoice(s *ebiten.Image, r image.Rectangle, index int, g tile.Project) {
	e := w.State
	c := e.GraphicChoice(index)
	cell := r.Inset(3)
	cell.Max.X = cell.Min.X + 26
	if c.ID != "" {
		d := actor.Definition{Sprite: c.ID}
		if c.Animation {
			d.Sprite, d.Animation = "", c.ID
		}
		if sp, ok := e.Library.Graphic(d, 0); ok {
			e.DrawThumbnail(s, cell, sp, g, w.Palette(g), 3)
		}
	}
	label := r
	label.Min.X = cell.Max.X + 4
	face := &text.GoTextFace{Source: w.Face.Source, Size: ui.DropdownFontSize}
	theme.DrawCaption(s, w.Face.Source, label, ui.ShortLabel(face, c.Label, label.Dx()))
	ui.Hint(s, r, c.Label+" · "+c.ID)
	ui.Pointer(s, r)
}

func (w Editor) drawPicker(screen *ebiten.Image, l actorview.Layout) {
	e := w.State
	p := e.GraphicPicker
	if !p.Open {
		return
	}
	m := w.graphicMenu(l)
	ui.FillRect(screen, m.bounds.Inset(-1), theme.Focus)
	ui.FillRect(screen, m.bounds, theme.Background)
	theme.DrawTextInput(screen, w.Face.Source, m.search, p.Field, p.Query, l.View.GroupSearch, true)
	if p.Query == "" {
		label := m.search
		label.Min.X += 11
		theme.DrawCaption(screen, w.Face.Source, label, l.View.GroupSearch)
	}
	if len(m.matches) == 0 {
		theme.DrawCaption(screen, w.Face.Source, m.row(0), "No matching graphics")
		return
	}
	g := w.Graphics()
	first := min(p.First, len(m.matches)-m.rows)
	current := slices.Index(m.matches, e.SelectedGraphicChoice(*e.SelectedDefinition()))
	for i := range m.rows {
		r := m.row(i)
		fill := theme.Control
		if first+i == p.Active {
			fill = theme.Accent
		} else if ui.Hovered(screen, r) {
			fill = theme.Hover
		}
		ui.FillRect(screen, r, fill)
		if first+i == current {
			ui.FillRect(screen, image.Rect(r.Min.X, r.Min.Y, r.Min.X+3, r.Max.Y), theme.Focus)
		}
		w.drawChoice(screen, r, m.matches[first+i], g)
	}
}
