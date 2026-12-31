package editor

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

//go:embed shell/welcome/*.png
var welcomeFiles embed.FS

type welcomeView struct {
	tide   bool // Selected walkthrough for this desktop session.
	home   string
	art    map[string]*ebiten.Image
	bold   *text.GoTextFaceSource
	launch <-chan error
	caller *projectHub
	url    string
}

func (v *welcomeView) load() error {
	v.home, _ = os.UserHomeDir()
	bold, err := ui.BoldFont()
	if err != nil {
		return err
	}
	v.bold = bold
	files, err := welcomeFiles.ReadDir("shell/welcome")
	if err != nil {
		return err
	}
	v.art = make(map[string]*ebiten.Image, len(files))
	for _, f := range files {
		data, err := welcomeFiles.ReadFile("shell/welcome/" + f.Name())
		if err != nil {
			return err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("welcome %s: %w", f.Name(), err)
		}
		v.art[strings.TrimSuffix(f.Name(), ".png")] = ebiten.NewImageFromImage(img)
	}
	return nil
}

type welcomePainter struct {
	*workspace
	dst     *ebiten.Image
	compact bool
}

var ink = shell.Welcome

func (p welcomePainter) size(wide, small int) int {
	if p.compact {
		return small
	}
	return wide
}

func (p welcomePainter) image(key string, r image.Rectangle, tint color.Color) {
	p.stamp(p.welcome.art[key], r, tint)
}

func (p welcomePainter) stamp(src *ebiten.Image, r image.Rectangle, tint color.Color) {
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	if tint != nil {
		op.ColorScale.ScaleWithColor(tint)
	}
	p.dst.DrawImage(src, &op)
}

func (p welcomePainter) face(size int, bold bool) *text.GoTextFace {
	source := p.Face.Source
	if bold {
		source = p.welcome.bold
	}
	return &text.GoTextFace{Source: source, Size: float64(size)}
}

func (p welcomePainter) label(x, y, size int, s string, c color.Color, bold bool) {
	ui.DrawLabel(p.dst, p.face(size, bold), s, image.Pt(x, y), c)
}

func (p welcomePainter) line(r image.Rectangle, size int, s string, c color.Color, bold bool) {
	f := p.face(size, bold)
	short := ui.ShortLabel(f, s, r.Dx())
	if short != s {
		ui.Hint(p.dst, r, s)
	}
	ui.DrawLabel(p.dst, f, short, image.Pt(r.Min.X, r.Min.Y+(r.Dy()-size-3)/2), c)
}

// Stepped corners stay on the pixel grid, including the one-pixel border.
func (p welcomePainter) surface(r image.Rectangle, fill, border color.Color) {
	draw := func(r image.Rectangle, c color.Color) {
		ui.FillRect(p.dst, image.Rect(r.Min.X, r.Min.Y+4, r.Max.X, r.Max.Y-4), c)
		for i, inset := range [...]int{4, 2, 1, 1} {
			for _, y := range []int{r.Min.Y + i, r.Max.Y - i - 1} {
				ui.FillRect(p.dst, boxAt(r.Min.X+inset, y, r.Dx()-2*inset, 1), c)
			}
		}
	}
	if border != nil {
		draw(r, border)
		r = r.Inset(1)
	}
	draw(r, fill)
}

func (p welcomePainter) caption(r image.Rectangle, icon, caption, tail string, size int, bold bool, c color.Color) {
	f := p.face(size, bold)
	symbol := min(24, size+4)
	gap := 7
	width := 0
	if icon != "" {
		width += symbol + gap
	}
	if tail != "" {
		width += symbol + gap
	}
	if caption == "" {
		width = symbol
	}
	if caption != "" {
		short := ui.ShortLabel(f, caption, r.Dx()-width-8)
		if short != caption {
			ui.Hint(p.dst, r, caption)
		}
		caption = short
		n, _ := text.Measure(caption, f, 0)
		width += int(n)
	}
	x, y := r.Min.X+(r.Dx()-width)/2, r.Min.Y+r.Dy()/2
	if icon != "" {
		p.image(icon, boxAt(x, y-symbol/2, symbol, symbol), c)
		x += symbol + gap
	}
	if caption != "" {
		p.label(x, y-(size+3)/2, size, caption, c, bold)
	}
	if tail != "" {
		p.image(tail, boxAt(r.Min.X+(r.Dx()+width)/2-symbol, y-symbol/2, symbol, symbol), c)
	}
}

func (p welcomePainter) badge(x, y, size int, key string) {
	bg := ink.Purple
	switch key {
	case "tiles", "leaf":
		bg = ink.Green
	case "sprite":
		bg = ink.Teal
	case "gem", "empty":
		bg = ink.Blue
	case "rocket", "crown":
		bg = ink.Plum
	}
	r := boxAt(x, y, size, size)
	p.surface(r, bg, nil)
	icon := min(34, size-4)
	p.image(key, boxAt(x+(size-icon)/2, y+(size-icon)/2, icon, icon), nil)
}

func (p welcomePainter) recentRow(r image.Rectangle, index int, active bool) {
	if active {
		p.surface(r, theme.Control, nil)
	}
	path := p.desktop.Recent[index]
	name, detail := filepath.Base(path), p.displayPath(path)
	x, cy := r.Min.X+8, r.Min.Y+r.Dy()/2
	right := r.Max.X - 30
	p.line(image.Rect(x, cy-22, right, cy), p.size(17, 15), name, theme.Text, true)
	p.line(image.Rect(x, cy+1, right, cy+21), p.size(14, 13), detail, theme.SecondaryText, false)
	if active {
		p.image("right", boxAt(right+4, cy-8, 16, 16), theme.Focus)
	}
	ui.Hint(p.dst, r, path)
}

// Keyboard users can distinguish projects with identical or truncated names.
func (p welcomePainter) focusPath(l welcomeLayout) {
	h := p.hub
	if !h.keyboard || h.focus < 0 || h.focus >= len(l.controls) {
		return
	}
	c := l.controls[h.focus]
	if c.key != "entry" || p.Events.Cursor.In(c.bounds) {
		return
	}
	path := p.desktop.Recent[c.index]
	lines := ui.WrapLabel(p.face(15, false), path, c.bounds.Dx()-20)
	height := min(len(lines), 7)*20 + 16
	y := c.bounds.Min.Y - height - 6
	if y < 0 {
		y = c.bounds.Max.Y + 6
	}
	r := boxAt(c.bounds.Min.X, y, c.bounds.Dx(), height)
	p.surface(r, theme.Canvas, theme.Border)
	p.paragraph(r.Min.X+10, r.Min.Y+8, r.Dx()-20, 7, path, theme.Text)
}

// Stretch only the sparse star field when the skyline reaches its height limit.
func (p welcomePainter) skyline(height int) {
	width := p.Size.X
	sky := p.welcome.art["sky"]
	cityWidth := height * 1160 / 213 * 2 / 3
	if width <= height*1160/213+1 {
		p.stamp(sky, boxAt(0, 0, width, height), nil)
		return
	}
	stars, city := sky.Bounds(), sky.Bounds()
	stars.Max.X = stars.Dx() / 3
	city.Min.X = stars.Max.X
	p.stamp(sky.SubImage(stars).(*ebiten.Image), boxAt(0, 0, width-cityWidth, height), nil)
	p.stamp(sky.SubImage(city).(*ebiten.Image), boxAt(width-cityWidth, 0, cityWidth, height), nil)
}

func (w *workspace) drawWelcome(dst *ebiten.Image) {
	l := w.welcomeLayout()
	p := welcomePainter{w, dst, l.compact}
	dst.Fill(ink.Base)
	p.skyline(l.brand.Dy())
	x, y := l.brand.Min.X, l.brand.Min.Y
	p.image("logo", boxAt(x, y, p.size(448, 336), p.size(50, 38)), nil)
	p.label(x, y+p.size(64, 48), p.size(18, 15), shell.Projects["brand"].Title, theme.Text, false)
	p.label(x, l.left.Min.Y, p.size(23, 19), shell.Projects["start"].Title, theme.Text, true)
	p.label(x, l.empty.Min.Y-l.left.Dy(), p.size(23, 19), shell.Projects["recent"].Title, theme.Text, true)
	p.label(l.right.Min.X, l.right.Min.Y, p.size(23, 19), shell.Projects["guides"].Title, theme.Text, true)
	if len(w.desktop.Recent) == 0 {
		r := l.empty.Inset(1)
		p.surface(r, ink.Base, ink.Line)
		cy := r.Min.Y + r.Dy()/2
		p.badge(r.Min.X+r.Dx()/2-22, cy-59, 45, "empty")
		p.caption(boxAt(x, cy, l.empty.Dx(), 24), "", shell.Projects["empty"].Title, "", 16, true, theme.Text)
		p.caption(boxAt(x, cy+31, l.empty.Dx(), 22), "", shell.Projects["empty"].Message, "", p.size(14, 13), false, theme.SecondaryText)
	}
	course, art, tint := shell.Projects["lessons"], "suns", ink.Course
	if w.welcome.tide {
		course, art, tint = shell.Projects["tideLessons"], "tidewatch", ink.Primary
	}
	p.image(art, l.feature, nil)
	bx, by := l.feature.Min.X+p.size(24, 17), l.feature.Min.Y+p.size(27, 19)
	p.label(bx, by, p.size(12, 11), course.Confirm, tint, true)
	p.label(bx, by+p.size(22, 18), p.size(24, 18), course.Title, theme.Text, true)
	ui.FillRect(dst, boxAt(0, l.footer.Min.Y, w.Size.X, 1), ink.Line)
	if w.project.Root == "" {
		cy := l.footer.Min.Y + l.footer.Dy()/2
		for i, key := range []string{"navigate", "select", "quit"} {
			span := []int{44, 51, 36}[i]
			r := boxAt(x, cy-12, span, 24)
			p.surface(r, theme.Panel, theme.Border)
			p.caption(r, "", []string{"↑ ↓", "Enter", "Esc"}[i], "", 13, false, theme.Text)
			p.label(r.Max.X+6, cy-8, 13, shell.Projects[key].Title, theme.SecondaryText, false)
			x += span + []int{80, 68, 48}[i]
		}
	}
	active := w.hub.page == "home" && !w.hub.discard.Open
	hot := -1
	if active {
		hot = l.hit(w.Events.Cursor)
	}
	for i, c := range l.controls {
		focused := active && w.hub.focus == i && w.hub.keyboard
		p.homeControl(c, hot == i, focused)
	}
	if active {
		p.focusPath(l)
	}
	if w.hub.page != "home" {
		ui.ResetModalCursor(dst)
		ui.FillRect(dst, dst.Bounds(), color.NRGBA{A: 165})
		p.compact = false
		p.drawWelcomePanel(w.welcomePanel())
	}
	if w.hub.discard.Open {
		theme.DrawConfirmDialog(dst, w.Face.Source, w.hub.discard)
		focus := w.hub.discard.Dialog.Confirm
		if w.hub.cancelFocused {
			focus = w.hub.discard.Dialog.Cancel
		}
		p.outline(focus.Inset(-2), theme.Focus)
	}
}

func (p welcomePainter) courseColor() color.RGBA {
	if p.welcome.tide {
		return ink.Primary
	}
	return ink.Course
}

func (p welcomePainter) homeControl(c welcomeControl, hot, focused bool) {
	r := c.bounds
	x, y := r.Min.X, r.Min.Y
	title := welcomeTitle(c.key)
	if hot {
		ui.Pointer(p.dst, r)
	}
	active := hot || focused
	switch c.key {
	case "new", "open":
		bg, fg, icon := theme.Control, theme.Text, "folder"
		if c.key == "new" {
			bg, fg, icon = ink.Primary, ink.Ink, "file"
			if active {
				bg = theme.Text
			}
		} else if active {
			bg = theme.Hover
		}
		p.surface(r, bg, theme.Border)
		p.caption(r, icon, title, "", p.size(17, 15), true, fg)
	case "coursePrev", "courseNext", "redChoice", "tideChoice":
		bg, fg, size := ink.Card, theme.Text, p.size(14, 12)
		if active {
			bg = theme.Hover
		}
		switch {
		case c.key == "coursePrev" || c.key == "courseNext":
			size = 22
			ui.Hint(p.dst, r, shell.Projects[c.key].Message)
		case c.key == "redChoice" && !p.welcome.tide:
			bg, fg = ink.Course, ink.Ink
		case c.key == "tideChoice" && p.welcome.tide:
			bg, fg = ink.Primary, ink.Ink
		}
		p.surface(r, bg, nil)
		p.caption(r, "", title, "", size, true, fg)
	case "recent":
		p.caption(r, "", title, "arrow", 14, false, theme.Focus)
	case "recentIcon":
		p.recentIcon(c, active)
	case "entry":
		if c.index > 0 {
			ui.FillRect(p.dst, boxAt(x+5, y, r.Dx()-15, 1), ink.Line)
		}
		p.recentRow(r, c.index, active)
	case "lessons":
		if active {
			p.outline(r, p.courseColor())
		}
	case "setup", "practice":
		bg := p.courseColor()
		if p.welcome.tide && c.key == "setup" {
			title = shell.Projects["tideSetup"].Title
		}
		if active {
			bg = theme.Text
		}
		p.surface(r, bg, nil)
		p.caption(r, "", title, "arrow", p.size(14, 13), true, ink.Ink)
	case "tools":
		p.surface(r, theme.Control, theme.Border)
		p.caption(r, "more", "", "", 15, false, theme.Text)
		ui.Hint(p.dst, r, shell.Projects["tools"].Message)
	case "guideTiles", "guideSprite", "guideSound":
		bg := ink.Card
		if active {
			bg = theme.Control
		}
		p.surface(r, bg, ink.Line)
		s := p.size(50, 40)
		p.badge(x+15, y+(r.Dy()-s)/2, s, walkthroughs[c.index].icon)
		cx, cy := x+s+30, y+r.Dy()/2
		p.label(cx, cy-p.size(21, 19), p.size(17, 15), title, theme.Text, true)
		p.label(cx, cy+3, p.size(14, 13), shell.Projects[c.key].Message, theme.SecondaryText, false)
		p.image("right", boxAt(r.Max.X-34, cy-8, 16, 16), theme.SecondaryText)
	case "release":
		s := p.size(14, 12)
		badge := boxAt(x, y+1, p.size(88, 80), r.Dy()-2)
		p.surface(badge, ink.Teal, theme.Border)
		p.caption(badge, "tag", shell.ReleaseVersion, "", s, true, theme.Success)
		p.label(badge.Max.X+10, y+(r.Dy()-s-3)/2, s, shell.ReleaseName, theme.Text, false)
		p.caption(boxAt(r.Max.X-108, y, 108, r.Dy()), "", title, "arrow", s, false, theme.Focus)
		if hot {
			p.outline(r, theme.Focus)
		}
	case "docs", "back", "copy":
		icon, tail := "book", "out"
		if c.key == "back" {
			icon, title, tail = "quit", shell.Projects["quit"].Title, ""
			if p.workspace.project.Root != "" {
				icon, title = "back", shell.Projects["return"].Title+" "+p.name
				if p.hasUnsavedChanges() || p.importer.changed() {
					title += " •"
				}
			}
		} else if c.key == "copy" {
			icon, tail = "copy", ""
		}
		fg := theme.SecondaryText
		if active {
			fg = theme.Focus
		}
		p.caption(r, icon, title, tail, 14, false, fg)
	}
	if focused {
		p.outline(r.Inset(-2), theme.Focus)
	}
}

func (p welcomePainter) outline(r image.Rectangle, c color.Color) {
	ui.FillRect(p.dst, boxAt(r.Min.X, r.Min.Y, r.Dx(), 2), c)
	ui.FillRect(p.dst, boxAt(r.Min.X, r.Max.Y-2, r.Dx(), 2), c)
	ui.FillRect(p.dst, boxAt(r.Min.X, r.Min.Y, 2, r.Dy()), c)
	ui.FillRect(p.dst, boxAt(r.Max.X-2, r.Min.Y, 2, r.Dy()), c)
}
