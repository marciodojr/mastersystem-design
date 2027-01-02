package editor

import (
	"fmt"
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/docs/guides"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

// A reader owns only display state. The article remains readable if its
// illustration fails to decode.
type helpReader struct {
	articles      [3]guides.Article
	expanded      bool
	current       int
	panel         ui.PanelState
	width, extent int
	lines         []articleLine
}

type articleLine struct {
	y, size int
	title   bool
	text    string
}

func (a *helpReader) layout(size image.Point) helpLayout {
	var l helpLayout
	l.panel = image.Rectangle{Max: size}.Inset(8)
	if !a.expanded {
		width, height := min(1140, size.X-24), min(876, size.Y-24)
		l.panel = boxAt((size.X-width)/2, (size.Y-height)/2, width, height)
	}
	r := l.panel
	l.back = boxAt(r.Min.X+12, r.Min.Y+9, 162, 40)
	l.leave = boxAt(r.Max.X-196, r.Min.Y+9, 184, 40)
	if a.expanded {
		l.picture = image.Rect(r.Min.X+8, r.Min.Y+58, r.Max.X-8, r.Max.Y-8)
		l.pause = boxAt(l.leave.Min.X-220, l.back.Min.Y, 108, 40)
		l.replay = boxAt(l.leave.Min.X-110, l.back.Min.Y, 108, 40)
		return l
	}
	// Keep the figure and article links visible while the text scrolls.
	right := r.Max.X - 24
	top := r.Min.Y + 121
	width := (r.Dx() - 76) * 43 / 100
	x := right - width
	l.body = image.Rect(r.Min.X+26, top, x-22, r.Max.Y-20)
	l.picture = boxAt(x, top, width, min(width*2/3, l.body.Dy()-236))
	l.caption = boxAt(x+4, l.picture.Max.Y+8, width-8, 40)
	button := width / 3
	l.pause = boxAt(x, l.caption.Max.Y, button, 36)
	l.replay = boxAt(x+button, l.caption.Max.Y, button, 36)
	l.expand = boxAt(x+2*button, l.caption.Max.Y, width-2*button, 36)
	l.contents = boxAt(x, l.expand.Max.Y+12, width, 30)
	for i := range l.articles {
		l.articles[i] = boxAt(x, l.contents.Max.Y+i*38, width, 36)
	}
	return l
}

func (w *workspace) openArticle(step int) {
	h := &w.help
	t := w.Tab.NavigationItem().Tasks[h.task]
	a := &helpReader{}
	for i := range a.articles {
		article, err := guides.ReadArticle(t.Topic, i+1)
		if err != nil {
			h.failed = true
			return
		}
		a.articles[i] = article
	}
	h.failed = false
	h.reader = a
	w.selectArticle(step)
}

func (w *workspace) selectArticle(step int) {
	h := &w.help
	a := h.reader
	a.current = step
	a.panel = ui.NewPanelState(true, 0)
	a.width = 0
	t := w.Tab.NavigationItem().Tasks[h.task]
	frame := t.Steps[step].Frame
	if c := h.clip; c != nil && frame >= 0 && frame < len(c.data.Image) {
		c.seek(frame)
	} else {
		h.clip.dispose()
		h.clip, _ = openHelpGIF(t.GIF, frame)
	}
	a.reflow(welcomePainter{workspace: w}, a.layout(w.Size).body)
}

// Cache measured lines until the article or the column width changes.
func (a *helpReader) reflow(p welcomePainter, r image.Rectangle) {
	if a.width == r.Dx() {
		return
	}
	a.width = r.Dx()
	a.lines = nil
	y := 0
	add := func(s string, size, advance int, heading bool) {
		for _, line := range ui.WrapLabel(p.face(size, heading), s, r.Dx()-24) {
			a.lines = append(a.lines, articleLine{y, size, heading, line})
			y += advance
		}
		y += 12
	}
	article := a.articles[a.current]
	add(article.Lead, 17, 25, false)
	for _, section := range article.Sections {
		y += 9
		add(section.Title, 21, 29, true)
		for _, body := range section.Paragraphs {
			add(body, 16, 23, false)
		}
	}
	a.extent = y
}

func (a *helpReader) options(r image.Rectangle) ui.PanelOptions {
	return ui.PanelOptions{Scrollable: true, ContentExtent: a.extent, ViewportExtent: r.Dy()}
}

func (w *workspace) updateArticle(l helpLayout, now time.Time) {
	h, in := &w.help, w.Events
	a, c := h.reader, h.clip
	click := func(b image.Rectangle) bool { return in.Left.Clicked && in.Cursor.In(b) }
	switch {
	case click(l.back) || in.Pressed("cancel"):
		if a.expanded {
			a.expanded = false
			return
		}
		c.dispose()
		h.reader, h.clip = nil, nil
		return
	case c != nil && (click(l.expand) || click(l.picture) || in.Pressed("help.expand")):
		a.expanded = !a.expanded
		return
	case c != nil && (click(l.pause) || in.Pressed("help.play")):
		c.toggle(now)
	case c != nil && click(l.replay):
		c.seek(w.Tab.NavigationItem().Tasks[h.task].Steps[a.current].Frame)
		c.paused = false
	case c != nil:
		c.advance(now)
	}
	if a.expanded {
		return
	}
	a.reflow(welcomePainter{workspace: w}, l.body)
	step := -1
	switch {
	case in.Pressed("help.next"):
		step = (a.current + 1) % len(a.articles)
	case in.Pressed("help.previous"):
		step = (a.current + len(a.articles) - 1) % len(a.articles)
	case in.Pressed("help.up"):
		a.panel.Scroll -= 46
	case in.Pressed("help.down"):
		a.panel.Scroll += 46
	case in.Pressed("help.page_up"):
		a.panel.Scroll -= l.body.Dy() - 46
	case in.Pressed("help.page_down"):
		a.panel.Scroll += l.body.Dy() - 46
	case in.Pressed("help.home"):
		a.panel.Scroll = 0
	case in.Pressed("help.end"):
		a.panel.Scroll = a.extent
	}
	for i, b := range l.articles {
		if click(b) || in.Pressed(helpStepKeys[i]) {
			step = i
		}
	}
	if step >= 0 {
		w.selectArticle(step)
		return
	}
	a.panel.Update(l.body, a.options(l.body), in.Cursor, in.Left.Clicked, in.Left.Down, in.WheelY*2)
}

func (p welcomePainter) drawArticle(l helpLayout) {
	a, c := p.help.reader, p.help.clip
	item := p.Tab.NavigationItem()
	back := shell.Projects["helpGIF"].Confirm
	if a.expanded {
		back = shell.Projects["helpArticle"].Confirm
	}
	p.helpLink(l.back, "Back", back)
	ui.Hint(p.dst, l.back, interaction.Shortcut("cancel").Hint(back))
	start, end := l.back.Max.X+24, l.leave.Min.X-16
	task := item.Tasks[p.help.task].Title
	breadcrumb := item.Label + "   /   " + task
	if a.expanded {
		end = l.pause.Min.X - 10
		if end-start < 320 {
			breadcrumb = task
		}
	}
	title := image.Rect(start, l.back.Min.Y, end, l.back.Max.Y)
	ui.DrawActionIcon(p.dst, item.Label, float32(start+9), float32(title.Min.Y+20), ink.Primary)
	title.Min.X += 28
	p.line(title, 16, breadcrumb, theme.SecondaryText, true)
	if c != nil {
		play := shell.Projects["helpPlayback"]
		icon, label := "Pause", play.Title
		if c.paused {
			icon, label = "Play", play.Message
		}
		p.helpLink(l.pause, icon, label)
		ui.Hint(p.dst, l.pause, interaction.Shortcut("help.play").Hint(label))
		p.helpLink(l.replay, "Restart", play.Confirm)
		ui.Pointer(p.dst, l.picture)
		c.draw(p.dst, l.picture)
		if a.expanded {
			return
		}
		label = shell.Projects["helpFigure"].Title
		p.helpLink(l.expand, "Fit", label)
		ui.Hint(p.dst, l.expand, interaction.Shortcut("help.expand").Hint(label))
	} else {
		p.surface(l.picture, ink.Base, nil)
		p.caption(l.picture, "", shell.Projects["helpGIF"].Message, "", 15, false, theme.Warning)
	}
	p.label(l.body.Min.X, l.panel.Min.Y+58, 28, a.articles[a.current].Title, theme.Text, true)
	ui.FillRect(p.dst, boxAt(l.body.Min.X, l.body.Min.Y-16, l.picture.Max.X-l.body.Min.X, 1), theme.Border)
	a.reflow(p, l.body)
	bar := a.panel.Layout(l.body, a.options(l.body)).Scrollbar
	theme.DrawScrollbar(p.dst, bar)
	body := p
	body.dst = p.dst.SubImage(l.body).(*ebiten.Image)
	for _, line := range a.lines {
		y := l.body.Min.Y + line.y - a.panel.Scroll
		if y+line.size+6 < l.body.Min.Y || y >= l.body.Max.Y {
			continue
		}
		body.label(l.body.Min.X, y, line.size, line.text, theme.Text, line.title)
		if line.title {
			ui.FillRect(body.dst, boxAt(l.body.Min.X, y+30, l.body.Dx()-24, 1), theme.Border)
		}
	}
	p.paragraph(l.caption.Min.X, l.caption.Min.Y, l.caption.Dx(), 2, a.articles[a.current].Caption, theme.SecondaryText)
	p.line(l.contents, 18, shell.Projects["helpArticle"].Title, theme.Text, true)
	for i, b := range l.articles {
		p.helpHighlight(b, i == a.current)
		ui.DrawActionIcon(p.dst, "Forward", float32(b.Min.X+17), float32(b.Min.Y+18), ink.Primary)
		b.Min.X += 34
		p.line(b, 15, fmt.Sprintf("%d   %s", i+1, a.articles[i].Title), ink.Primary, i == a.current)
	}
}
