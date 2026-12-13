package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

type paletteLayout struct{ rail, canvas, inspector, browser image.Rectangle }

func (w *workspace) paletteLayout() paletteLayout {
	body := w.contentBounds()
	h := w.palettes.height
	if h == 0 {
		h = paletteBrowserHeight
	}
	_, cols, browser := ui.LayoutArtworkEditor(body.Size(), h)
	return paletteLayout{cols.Left.Add(body.Min), cols.Center.Add(body.Min), cols.Right.Add(body.Min), browser.Add(body.Min)}
}

type palettePass struct {
	*workspace
	s      *ebiten.Image
	cursor image.Point
	click  bool
}

func paletteBox(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }
func (v palettePass) hit(r image.Rectangle) bool {
	if v.s != nil {
		ui.Pointer(v.s, r)
	}
	return v.click && v.cursor.In(r)
}
func (v palettePass) label(r image.Rectangle, label string) {
	if v.s != nil {
		theme.DrawCaption(v.s, v.face.Source, r, label)
	}
}
func (v palettePass) button(r image.Rectangle, label string, on bool) bool {
	if v.s != nil {
		theme.DrawCenteredButton(v.s, v.face.Source, r, label, workspaceButtonState(on, v.cursor.In(r)), 1)
	}
	return v.hit(r)
}
func (v palettePass) fill(r image.Rectangle, c color.Color) {
	if v.s != nil {
		ui.FillRect(v.s, r, c)
	}
}

func (w *workspace) palettePanel(s *ebiten.Image, cursor image.Point, click bool) {
	p := &w.palettes
	if len(p.catalog.Assets) == 0 {
		return
	}
	v := palettePass{w, s, cursor, click}
	l := w.paletteLayout()
	b := l.browser
	grip := paletteBox(b.Min.X, b.Min.Y, b.Dx(), 8)
	if s != nil {
		ui.CursorTarget(s, grip, ebiten.CursorShapeNSResize)
		if p.resizing {
			ui.CaptureCursor(ebiten.CursorShapeNSResize)
		}
	}
	if s == nil {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			p.cancel()
			p.search.Blur()
			p.resizing = false
			return
		}
		if p.resizing {
			p.resizing = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
			p.height = max(100, min(b.Max.Y-cursor.Y+p.grab, b.Dy()+l.canvas.Dy()-300))
			return
		}
		if v.hit(grip) {
			p.resizing = true
			p.grab = cursor.Y - b.Min.Y
			return
		}
	}
	for _, r := range []image.Rectangle{l.rail, l.canvas, l.inspector, b} {
		v.fill(r, theme.Panel)
	}
	v.fill(paletteBox(b.Min.X+b.Dx()/2-25, b.Min.Y+2, 50, 3), theme.Border)
	for i, m := range paletteModes {
		r := ui.ToolButtonBounds(l.rail, i)
		if s != nil {
			theme.DrawIconButton(s, w.face.Source, r, m.Label, workspaceButtonState(p.browse == (i == 1), cursor.In(r)), func(x, y float32, c color.Color) { ui.DrawModeIcon(s, m.ID, x, y, c) })
		}
		if v.hit(r) {
			p.cancel()
			p.search.Blur()
			p.query = ""
			p.browse = i == 1
			p.publish = false
			p.galleryOffset = 0
			p.refresh()
			return
		}
	}
	if v.toolbar() {
		return
	}
	if v.browser(b) {
		return
	}
	art := p.catalog.Assets[p.selected]
	if p.browse {
		if v.gallery(l.canvas.Inset(10)) {
			return
		}
		if !p.publish && len(p.entries) > 0 {
			entry := p.entries[p.libraryIndex]
			art = projectassets.Palette{Name: entry.Name, Colors: p.previews[entry.ID]}
		}
	} else if v.grid(l.canvas.Inset(10), art) {
		return
	}
	v.inspector(l.inspector.Inset(10), art)
}

var paletteTools = []string{"New", "Duplicate", "Delete"}

func (v palettePass) toolbar() bool {
	if v.palettes.browse {
		return false
	}
	for i, name := range paletteTools {
		b := v.secondaryToolbar().CenteredButton(i+2, len(paletteTools)+2)
		if v.s != nil {
			theme.DrawActionFormat(v.s, v.face.Source, b, ui.IconOnly, name, name, workspaceButtonState(false, v.cursor.In(b)))
		}
		if v.hit(b) {
			v.palettes.search.Blur()
			v.palettes.begin(name)
			return true
		}
	}
	return false
}

func (v palettePass) card(b image.Rectangle, a projectassets.Palette, selected bool) bool {
	hit := v.hit(b)
	c := theme.Background
	if selected {
		c = theme.Accent
	} else if v.cursor.In(b) {
		c = theme.Control
	}
	v.fill(b, c)
	b = b.Inset(6)
	v.label(paletteBox(b.Min.X, b.Min.Y, b.Dx(), 20), a.Name)
	b.Min.Y += 22
	for i, col := range a.Colors {
		x, y := i%8, i/8
		v.fill(image.Rect(b.Min.X+x*b.Dx()/8, b.Min.Y+y*b.Dy()/2, b.Min.X+(x+1)*b.Dx()/8, b.Min.Y+(y+1)*b.Dy()/2), tilepreview.Color(col))
	}
	return hit
}

func (v palettePass) browser(b image.Rectangle) bool {
	p := &v.palettes
	x, y := b.Min.X+10, b.Min.Y+10
	v.label(paletteBox(x, y, 146, 28), "Project palettes")
	field := paletteBox(x+148, y, 170, 28)
	if !p.browse {
		if v.s != nil {
			theme.DrawTextInput(v.s, v.face.Source, field, p.search, p.query, "Find palette", true)
		} else {
			q, captured := p.search.Update(field, v.cursor, v.click, p.query, 48, nil)
			if q != p.query {
				p.query = q
				p.offset = 0
			}
			if captured {
				p.cancel()
				return true
			}
		}
		for i, name := range []string{"New", "Rename", "Duplicate", "Delete"} {
			if v.button(paletteBox(b.Max.X-10-(4-i)*94, y, 90, 28), name, false) {
				p.begin(name)
				return true
			}
		}
	} else {
		v.label(paletteBox(x+150, y, 400, 28), "Select a project palette to publish")
	}
	var matches []int
	for i, a := range p.catalog.Assets {
		if p.browse || strings.Contains(strings.ToLower(a.Name), strings.ToLower(p.query)) {
			matches = append(matches, i)
		}
	}
	cols := max(1, (b.Dx()-16)/152)
	rows := max(1, (b.Dy()-42)/65)
	n := cols * rows
	if v.s == nil && v.cursor.In(b) {
		_, wheel := ebiten.Wheel()
		p.offset -= int(wheel)
	}
	p.offset = max(0, min(p.offset, len(matches)-n))
	if len(matches) == 0 {
		v.label(paletteBox(x, y+34, 300, 28), "No matching palettes")
	}
	for j := 0; j < min(n, len(matches)-p.offset); j++ {
		i := matches[j+p.offset]
		width, height := (b.Dx()-16)/cols, (b.Dy()-42)/rows
		r := paletteBox(x+j%cols*width, y+32+j/cols*height, width-7, height-6)
		a := p.catalog.Assets[i]
		if v.card(r, a, i == p.selected || a.ID == p.replacement) {
			if p.action == "Delete" {
				if i != p.selected {
					p.replacement = a.ID
					p.problem = ""
				}
			} else {
				p.cancel()
				p.selected = i
				p.publish = p.browse
				p.query = ""
				p.galleryOffset = 0
			}
			return true
		}
	}
	return false
}

func (v palettePass) gallery(r image.Rectangle) bool {
	p := &v.palettes
	x, y := r.Min.X, r.Min.Y
	for i, label := range []string{"Browse", "Publish"} {
		if v.button(paletteBox(x+i*r.Dx()/2, y, r.Dx()/2-3, 30), label, p.publish == (i == 1)) {
			p.cancel()
			p.publish = i == 1
			p.query = ""
			p.galleryOffset = 0
			p.search.Blur()
			return true
		}
	}
	field := paletteBox(x, y+38, r.Dx(), 30)
	if v.s != nil {
		theme.DrawTextInput(v.s, v.face.Source, field, p.search, p.query, "Search palettes", true)
	} else {
		q, captured := p.search.Update(field, v.cursor, v.click, p.query, 48, nil)
		if q != p.query {
			p.query = q
			p.galleryOffset = 0
			if !p.publish {
				for i, entry := range p.entries {
					if strings.Contains(strings.ToLower(entry.Name), strings.ToLower(q)) {
						p.libraryIndex = i
						break
					}
				}
			}
		}
		if captured {
			p.cancel()
			return true
		}
	}
	items := p.catalog.Assets
	if !p.publish {
		items = make([]projectassets.Palette, len(p.entries))
		for i, a := range p.entries {
			items[i] = projectassets.Palette{Name: a.Name, Colors: p.previews[a.ID]}
		}
	}
	var filtered []int
	for i, a := range items {
		if strings.Contains(strings.ToLower(a.Name), strings.ToLower(p.query)) {
			filtered = append(filtered, i)
		}
	}
	cols := max(1, r.Dx()/170)
	rows := max(1, (r.Dy()-78)/102)
	if v.s == nil && v.cursor.In(r) {
		_, wheel := ebiten.Wheel()
		p.galleryOffset -= int(wheel) * cols
	}
	p.galleryOffset = max(0, min(p.galleryOffset, ((len(filtered)+cols-1)/cols-rows)*cols))
	if len(filtered) == 0 {
		v.label(paletteBox(x, y+84, r.Dx(), 30), "No matching palettes")
		if p.problem == "" {
			return true
		}
	}
	for j := 0; j < min(rows*cols, len(filtered)-p.galleryOffset); j++ {
		i := filtered[p.galleryOffset+j]
		b := paletteBox(x+j%cols*(r.Dx()/cols), y+78+j/cols*102, r.Dx()/cols-6, 96)
		if v.card(b, items[i], p.publish && p.selected == i || !p.publish && p.libraryIndex == i) {
			p.cancel()
			if p.publish {
				p.selected = i
			} else {
				p.libraryIndex = i
			}
			return true
		}
	}
	return false
}

func (v palettePass) grid(r image.Rectangle, a projectassets.Palette) bool {
	p := &v.palettes
	step := min(r.Dx()/8, (r.Dy()-52)/10)
	x := r.Min.X + (r.Dx()-8*step)/2
	y := r.Min.Y + (r.Dy()-10*step-52)/2
	v.label(paletteBox(x, y, step*8, 24), "SMS master colors")
	swatch := func(b image.Rectangle, c byte, active bool) {
		if active {
			v.fill(b, theme.Text)
			v.fill(b.Inset(2), theme.Canvas)
		} else if v.cursor.In(b) {
			v.fill(b, theme.SecondaryText)
		}
		v.fill(b.Inset(3), tilepreview.Color(c))
	}
	for i := range 64 {
		c := byte(i%4 + (i/8%4)*4 + (i/4%2+i/32*2)*16)
		b := paletteBox(x+i%8*step, y+24+i/8*step, step, step)
		swatch(b, c, c == a.Colors[p.index])
		if p.action == "" && v.hit(b) {
			v.applyPalette("color", int(c))
			return true
		}
	}
	y += 24 + 8*step
	width := min(r.Dx()/8, max(step, 48))
	x = r.Min.X + (r.Dx()-8*width)/2
	v.label(paletteBox(x, y, width*8, 28), "Active palette  ·  "+a.Name)
	for i, c := range a.Colors {
		b := paletteBox(x+i%8*width, y+28+i/8*step, width, step)
		swatch(b, c, i == p.index)
		tag := paletteBox(b.Min.X+3, b.Min.Y+3, 14, 16)
		v.fill(tag, theme.Canvas)
		v.label(tag, fmt.Sprintf("%X", i))
		if p.action == "" && v.hit(b) {
			p.index = i
			return true
		}
	}
	return false
}
