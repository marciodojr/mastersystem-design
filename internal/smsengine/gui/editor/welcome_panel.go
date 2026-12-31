package editor

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (p welcomePainter) paragraph(x, y, width, limit int, s string, c color.Color) int {
	f := p.face(15, false)
	lines := ui.WrapLabel(f, s, width)
	if limit < 1 {
		return y
	}
	if len(lines) > limit {
		ui.Hint(p.dst, boxAt(x, y, width, 20*limit), s)
		lines[limit-1] = ui.ShortLabel(f, strings.Join(lines[limit-1:], ""), width)
		lines = lines[:limit]
	}
	for _, line := range lines {
		ui.DrawLabel(p.dst, f, line, image.Pt(x, y), c)
		y += 20
	}
	return y
}

func (p welcomePainter) releasePanel(x, y int) {
	p.badge(x, y, 45, "rocket")
	p.label(x+58, y+1, 18, shell.ReleaseName, ink.Course, true)
	date := shell.ReleaseDate
	if date == "" {
		date = shell.Projects["preview"].Title
	}
	p.label(x+58, y+24, 14, date, theme.SecondaryText, false)
	ui.FillRect(p.dst, boxAt(x, y+61, 456, 1), theme.Border)
	y += 80
	for _, item := range shell.ReleaseHighlights {
		p.label(x, y, 16, item.Title, theme.Text, true)
		y = p.paragraph(x, y+24, 456, 3, item.Message, theme.SecondaryText) + 14
	}
}

func (p welcomePainter) drawWelcomePanel(l welcomeLayout) {
	h := p.hub
	item := shell.Projects[h.courseLabel(h.page)]
	x, y := l.panel.Min.X+26, l.panel.Min.Y
	p.surface(l.panel, ink.Card, theme.Border)
	title := item.Title
	if h.page == "release" {
		title = item.Message + " " + shell.ReleaseVersion
	}
	if h.page == "recover" && h.lesson > 0 {
		title = h.lessonTitle(h.lesson - 1)
	}
	p.label(x, y+21, 22, title, theme.Text, true)
	switch {
	case h.page == "icons":
		p.iconPanelLabels(l)
	case h.page == "importProject":
		p.paragraph(x, y+60, 456, 2, item.Message, theme.SecondaryText)
		r := boxAt(x, y+98, 456, 32)
		p.line(r, 16, p.displayPath(h.parent), theme.Text, true)
		ui.Hint(p.dst, r, h.parent)
		if h.message != "" {
			p.paragraph(x, y+188, 456, 3, h.message, theme.Warning)
		}
	case h.page == "path":
		p.paragraph(x, y+60, 456, 2, item.Message, theme.SecondaryText)
		p.label(x, y+102, 14, shell.Projects["field"].Message, theme.Text, false)
		if h.message != "" {
			p.paragraph(x, y+185, 456, 3, h.message, theme.Warning)
		} else {
			p.paragraph(x, y+185, 456, 5, h.name, theme.SecondaryText)
		}
	case !l.field.Empty():
		p.paragraph(x, y+60, 456, 2, item.Message, theme.SecondaryText)
		label := shell.Projects["field"].Title
		if h.page == "setup" {
			label = shell.Projects["courseName"].Title
		}
		p.label(x, y+102, 14, label, theme.Text, false)
		p.label(x, y+171, 14, shell.Projects["field"].Message, theme.Text, false)
		r := boxAt(x, y+192, 456, 36)
		p.surface(r, ink.Base, theme.Border)
		r.Min.X += 10
		if h.page != "recover" {
			r.Max.X -= 110
		}
		p.line(r, 15, p.displayPath(h.parent), theme.Text, false)
		ui.Hint(p.dst, r, h.parent)
		if h.message != "" {
			p.paragraph(x, y+240, 456, 3, h.message, theme.Warning)
		} else {
			p.paragraph(x, y+240, 456, 3, p.displayPath(h.destination), theme.SecondaryText)
		}
	case h.page == "release":
		p.releasePanel(x, y+68)
	case h.page == "recent":
		if l.count < len(p.desktop.Recent) {
			p.label(x, l.panel.Max.Y-39, 14, fmt.Sprintf("%d–%d of %d   ·   Scroll for more", l.first+1, l.first+l.count, len(p.desktop.Recent)), theme.SecondaryText, false)
		}
	case h.page == "tools":
		p.line(boxAt(x, y+60, 456, 28), 15, h.courseRoot(p.desktop), theme.SecondaryText, false)
	case h.page == "guideTiles" || h.page == "guideSprite" || h.page == "guideSound":
		p.paragraph(x, y+62, 456, 2, item.Message, theme.SecondaryText)
		for i, step := range strings.Split(item.Confirm, "\n") {
			sy := y + 112 + 63*i
			p.caption(boxAt(x, sy-3, 26, 26), "", fmt.Sprint(i+1), "", 16, true, ink.Primary)
			p.paragraph(x+38, sy, 418, 3, step, theme.Text)
		}
	default:
		next := p.paragraph(x, y+59, 456, 2, item.Message, theme.SecondaryText)
		if h.message != "" {
			p.paragraph(x, next+9, 456, (l.panel.Max.Y-next-76)/20, h.message, theme.Text)
		}
	}
	hot := l.hit(p.Events.Cursor)
	for i, c := range l.controls {
		focused := i == h.focus && h.keyboard
		if c.key == "field" {
			theme.DrawTextInput(p.dst, p.Face.Source, c.bounds, h.field, h.name, "", true)
		} else {
			if i == hot {
				ui.Pointer(p.dst, c.bounds)
			}
			p.panelButton(c, i == hot || focused)
		}
		if focused {
			p.outline(c.bounds.Inset(-2), theme.Focus)
		}
	}
	p.focusPath(l)
}

func (p welcomePainter) panelButton(c welcomeControl, active bool) {
	r := c.bounds
	bg, fg := theme.Control, theme.Text
	if active {
		bg = theme.Hover
	}
	title, tail := shell.Projects[p.hub.courseLabel(c.key)].Title, ""
	switch c.key {
	case "icon":
		p.iconCell(c, active)
		return
	case "prevIcons", "nextIcons":
		p.surface(r, bg, theme.Border)
		glyph := "‹"
		if c.key == "nextIcons" {
			glyph = "›"
		}
		p.caption(r, "", glyph, "", 21, true, fg)
		ui.Hint(p.dst, r, title)
		return
	case "changeIcon":
		p.surface(r, bg, theme.Border)
		p.projectIcon(boxAt(r.Min.X+6, r.Min.Y, 36, r.Dy()), p.hub.icon)
		p.line(boxAt(r.Min.X+48, r.Min.Y, r.Dx()-52, r.Dy()), 15, title, fg, true)
		ui.Hint(p.dst, r, iconName(p.hub.icon))
		return
	case "useIcon", "openSelected":
		title = shell.Projects[p.hub.courseLabel(p.hub.page)].Confirm
	case "recentIcon":
		p.recentIcon(c, active)
		return
	case "entry":
		p.recentRow(r, c.index, active)
		return
	case "back":
		if active {
			p.surface(r, bg, nil)
		}
		p.caption(r, "close", "", "", 16, false, theme.SecondaryText)
		ui.Hint(p.dst, r, shell.Projects["back"].Title)
		return
	case "lesson", "lessonURL":
		title = p.hub.lessonTitle(c.index)
	case "create":
		title = shell.Projects[p.hub.courseLabel(p.hub.page)].Confirm
	case "cancel":
		title = shell.Projects["back"].Title
	}
	switch c.key {
	case "lessonURL", "playFirst", "notes", "downloads", "read":
		tail = "out"
	}
	if c.key == "lesson" || c.key == "lessonURL" || p.hub.page == "tools" {
		p.surface(r, bg, nil)
		p.label(r.Min.X+14, r.Min.Y+11, 16, title, fg, false)
		if tail == "" {
			tail = "right"
		}
		p.image(tail, boxAt(r.Max.X-32, r.Min.Y+12, 18, 18), theme.SecondaryText)
		return
	}
	switch c.key {
	case "useIcon", "openSelected", "quit", "create", "resume", "downloads", "read", "locate", "setup":
		if c.key != "setup" || p.hub.page == "lessons" {
			bg, fg = ink.Primary, ink.Ink
			if active {
				bg = theme.Text
			}
		}
	}
	p.surface(r, bg, theme.Border)
	p.caption(r, "", title, tail, 15, true, fg)
}
