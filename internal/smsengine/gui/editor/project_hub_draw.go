package editor

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type hubLayout struct {
	panel, field, back, list image.Rectangle
	count                    int
}

const projectStride = 46

func (w *workspace) hubLayout() hubLayout {
	h := w.hub
	hasField := h.typed || h.page == "new" || h.page == "copy" || h.page == "setup" || h.lesson > 0 || isActivity(h.page)
	height := 210 + 26*len(h.included) + max(1, len(w.hubRows()))*projectStride
	if hasField {
		height += 58
	}
	if h.page == "patterns" {
		height += 126
	}
	size := image.Pt(min(796, w.Size.X-32), min(height, w.Size.Y-32))
	start := w.Size.Sub(size).Div(2)
	l := hubLayout{panel: image.Rectangle{Min: start, Max: start.Add(size)}}
	body := l.panel.Inset(24)
	l.back = image.Rect(body.Max.X-105, body.Min.Y, body.Max.X, body.Min.Y+35)
	l.list = body
	l.list.Min.Y += 104 + 26*len(h.included)
	l.list.Max.Y -= 58
	if h.page == "patterns" {
		l.list.Min.Y += 126
	}
	if hasField {
		l.field = l.list
		l.field.Max.Y = l.field.Min.Y + 38
		l.list.Min.Y += 58
	}
	l.count = max(1, l.list.Dy()/projectStride)
	return l
}

func isActivity(page string) bool { _, ok := activities[page]; return ok }
func (l hubLayout) row(i int) image.Rectangle {
	r := l.list
	r.Min.Y += projectStride * i
	r.Max.Y = r.Min.Y + projectStride - 5
	return r
}

func (w *workspace) drawDesktopActions(screen *ebiten.Image) {
	for i, key := range w.desktopKeys() {
		r := w.desktopRect(i)
		p := shell.Projects[key]
		active := key == "bundle" && w.palettes.Library.Dir == w.desktop.Library() || key == "library" && w.palettes.Library.Dir != w.desktop.Library()
		w.Button(screen, r, p.Title, active)
		ui.Hint(screen, r, p.Message)
	}
}

func (w *workspace) drawHub(screen *ebiten.Image) {
	l, h := w.hubLayout(), w.hub
	ui.FillRect(screen, l.panel, theme.Panel)
	rail := l.panel
	rail.Max.Y = rail.Min.Y + 4
	ui.FillRect(screen, rail, theme.Accent)
	x, y, width := l.list.Min.X, l.panel.Min.Y+24, l.list.Dx()
	p := shell.Projects[h.page]
	if h.typed {
		p = shell.Projects["path"]
	}
	title := p.Title
	if h.page == "home" {
		title = "SMS Engine   /   " + title
	}
	if h.lesson > 0 {
		title = shell.Projects[fmt.Sprintf("lesson%d", h.lesson)].Title
	}
	ui.DrawLabel(screen, &text.GoTextFace{Source: w.Face.Source, Size: 24}, title, image.Pt(x, y), theme.Text)
	back := "back"
	if h.page == "home" && w.project.Root == "" {
		back = "quit"
	}
	w.Button(screen, l.back, shell.Projects[back].Title, false)
	w.Label(screen, w.Short(p.Message, width), x, y+42, theme.SecondaryText)
	context := "Tab or arrows to select    ·    Enter to continue    ·    Esc to cancel"
	if w.project.Root != "" {
		context = w.name + "   /   " + w.project.Root
	}
	if h.page == "recover" {
		context = w.desktop.Course
	}
	if !l.field.Empty() {
		context = "Project name   /   " + context
		if len(h.included) > 0 {
			context = "Source   /   " + w.project.Root
		}
	}
	if h.typed {
		context = "Folder path"
	}
	w.Label(screen, w.Short(context, width), x, y+70, theme.SecondaryText)
	for i, line := range h.included {
		w.Label(screen, w.Short(line, width), x, y+96+26*i, theme.Text)
	}
	if !l.field.Empty() {
		theme.DrawTextInput(screen, w.Face.Source, l.field, h.field, h.name, "Enter a name", true)
	}
	if r := h.review; r != nil {
		for i, line := range r.lines() {
			w.Label(screen, w.Short(line, width), x, y+110+29*i, theme.Text)
		}
	}
	rows := w.hubRows()
	for i := h.first; i < min(len(rows), h.first+l.count); i++ {
		a := rows[i]
		r := l.row(i - h.first)
		c := theme.Control
		if w.Events.Cursor.In(r) || i == h.focus {
			c = theme.Hover
		}
		ui.FillRect(screen, r, c)
		if i == h.focus || a.key == "create" || a.key == "apply" {
			ui.FillRect(screen, image.Rect(r.Min.X, r.Min.Y, r.Min.X+4, r.Max.Y), theme.Accent)
		}
		w.Label(screen, w.Short(a.title, 241), x+14, r.Min.Y+9, theme.Text)
		w.Label(screen, w.Short(a.detail, width-270), x+255, r.Min.Y+9, theme.SecondaryText)
		if w.Short(a.detail, width-270) != a.detail {
			ui.Hint(screen, r, a.detail)
		}
	}
	if h.message != "" {
		line := h.message
		for i := range 2 {
			piece := w.Short(line, width)
			w.Label(screen, piece, x, l.list.Max.Y+i*24, theme.Warning)
			line = strings.TrimSpace(strings.TrimPrefix(line, strings.TrimSuffix(piece, "…")))
		}
	} else if len(rows) > l.count {
		w.Label(screen, fmt.Sprintf("%d–%d of %d   ·   Scroll for more", h.first+1, min(h.first+l.count, len(rows)), len(rows)), x, l.list.Max.Y+12, theme.SecondaryText)
	}
	if h.discard.Open {
		theme.DrawConfirmDialog(screen, w.Face.Source, h.discard)
	}
}
