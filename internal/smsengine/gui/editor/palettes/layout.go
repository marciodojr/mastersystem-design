package palettes

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

type Layout struct{ Rail, Canvas, Inspector, Browser image.Rectangle }

func (w *Editor) Layout(body image.Rectangle) Layout {

	h := w.Height
	if h == 0 {
		h = w.BrowserHeight
	}
	_, cols, browser := ui.LayoutArtworkEditor(body.Size(), h)
	return Layout{cols.Left.Add(body.Min), cols.Center.Add(body.Min), cols.Right.Add(body.Min), browser.Add(body.Min)}
}

const browserGripHeight = 6

func (l Layout) BrowserToolbar() ui.EditorToolbar {
	r := l.Browser
	r.Min.Y += browserGripHeight
	r.Max.Y = r.Min.Y + ui.IconOnlyButtonSize
	return ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: r}, Format: ui.IconOnly}
}

type palettePass struct {
	*Editor

	s       *ebiten.Image
	cursor  image.Point
	click   bool
	artwork map[projectassets.PaletteID]int
}

func paletteBox(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }
func (v palettePass) hit(r image.Rectangle) bool {
	return v.click && v.cursor.In(r)
}
func (v palettePass) label(r image.Rectangle, label string) {
	if v.s != nil {
		theme.DrawCaption(v.s, v.Face.Source, r, label)
	}
}
func (v palettePass) button(r image.Rectangle, label string, on bool) bool {
	if v.s != nil {
		theme.DrawCenteredButton(v.s, v.Face.Source, r, label, ui.SelectionState(on, v.cursor.In(r)), 1)
		if ui.Hovered(v.s, r) {
			switch label {
			case "Create":
				ui.Hint(v.s, r, "Create a project palette")
			case "Rename":
				ui.Hint(v.s, r, "Change the selected palette’s name")
			case "Duplicate":
				ui.Hint(v.s, r, "Copy the selected palette")
			case "Delete":
				ui.Hint(v.s, r, "Delete the selected palette from the project")
			case "Cancel":
				ui.Hint(v.s, r, "Cancel the palette changes")
			case "Import", "Copy to project":
				ui.Hint(v.s, r, "Copy the library palette to this project")
			case "Browse":
				ui.Hint(v.s, r, "Browse shared palettes")
			case "Publish":
				ui.Hint(v.s, r, "Share a project palette in the library")
			case "Tile", "Sprite":
				ui.Hint(v.s, r, "Preview these colors on a "+strings.ToLower(label))
			case "<":
				ui.Hint(v.s, r, "Show the previous preview sample")
			case ">":
				ui.Hint(v.s, r, "Show the next preview sample")
			}
		}
	}
	return v.hit(r)
}
func (v palettePass) fill(r image.Rectangle, c color.Color) {
	if v.s != nil {
		ui.FillRect(v.s, r, c)
	}
}

func (w *Editor) panel(s *ebiten.Image, cursor image.Point, click bool, body image.Rectangle) {
	p := w
	if len(p.Catalog.Assets) == 0 {
		return
	}
	v := palettePass{Editor: w, s: s, cursor: cursor, click: click}
	if s != nil {
		v.artwork = w.artworkCounts()
	}
	l := w.Layout(body)
	if p.preview.open {
		clip := l.Inspector.Inset(10)
		if s == nil {
			v.previewMenu(clip)
			return
		}
		defer v.previewMenu(clip)
	}
	b := l.Browser
	grip := paletteBox(b.Min.X, b.Min.Y, b.Dx(), browserGripHeight)
	for _, r := range []image.Rectangle{l.Rail, l.Canvas, l.Inspector, b} {
		v.fill(r, theme.Panel)
	}
	if s == nil && w.Events.Pressed("cancel") {
		p.Cancel()
		p.Search.Blur()
		p.Resizing = false
		return
	}
	if p.Action == "Assign" {
		v.assignment(l)
		return
	}
	if s != nil {
		ui.CursorTarget(s, grip, ebiten.CursorShapeNSResize)
		if p.Resizing {
			ui.CaptureCursor(ebiten.CursorShapeNSResize)
		}
	}
	if s == nil {
		if p.Resizing {
			p.Resizing = w.Events.Left.Down
			p.Height = max(100, min(b.Max.Y-cursor.Y+p.Grab, b.Dy()+l.Canvas.Dy()-300))
			return
		}
		if v.hit(grip) {
			p.Resizing = true
			p.Grab = cursor.Y - b.Min.Y
			return
		}
	}
	v.fill(paletteBox(b.Min.X+b.Dx()/2-25, b.Min.Y+2, 50, 3), theme.Border)
	for i, m := range w.Modes {
		r := ui.ToolButtonBounds(l.Rail, i)
		if s != nil {
			theme.DrawIconButton(s, w.Face.Source, r, m.Label, ui.SelectionState(p.Browse == (i == 1), cursor.In(r)), func(x, y float32, c color.Color) { ui.DrawModeIcon(s, m.ID, x, y, c) })
			ui.Hint(s, r, [...]string{"Edit the project palettes", "Browse and publish palettes"}[i])
		}
		if v.hit(r) {
			p.Cancel()
			p.Search.Blur()
			p.Query = ""
			p.Browse = i == 1
			p.Scroll = 0
			p.Publish = false
			p.GalleryOffset = 0
			p.Refresh()
			return
		}
	}
	if v.browser(l) {
		return
	}
	art := p.Catalog.Assets[p.Selected]
	if p.Browse {
		if v.gallery(l.Canvas.Inset(10)) {
			return
		}
		if !p.Publish && len(p.Entries) > 0 {
			entry := p.Entries[p.LibraryIndex]
			art = projectassets.Palette{Name: entry.Name, Colors: p.Previews[entry.ID]}
		}
	} else if v.grid(l.Canvas.Inset(10), l.Inspector.Dx(), art) {
		return
	}
	v.inspector(l.Inspector, art)
}

func (v palettePass) badge(id projectassets.PaletteID) string {
	switch {
	case id == v.Catalog.Slots[0] && id == v.Catalog.Slots[1]:
		return "0 + 1"
	case id == v.Catalog.Slots[0]:
		return "Slot 0"
	case id == v.Catalog.Slots[1]:
		return "Slot 1"
	case v.artwork[id] > 0:
		return "Artwork"
	default:
		return "Unused"
	}
}

func (v palettePass) card(b image.Rectangle, a projectassets.Palette, selected bool) bool {
	hit := v.hit(b)
	ui.Pointer(v.s, b)
	ui.Hint(v.s, b, "Select palette · "+a.Name)
	c := theme.Background
	if selected {
		c = theme.Accent
	} else if v.cursor.In(b) {
		c = theme.Control
	}
	v.fill(b, c)
	b = b.Inset(6)
	title := paletteBox(b.Min.X, b.Min.Y, b.Dx(), 20)
	if a.ID != 0 && !v.Browse {
		badge := v.badge(a.ID)
		title.Max.X -= 56
		v.label(paletteBox(title.Max.X, b.Min.Y, 56, 20), badge)
	}
	v.label(title, a.Name)
	b.Min.Y += 22
	for i, col := range a.Colors {
		x, y := i%8, i/8
		v.fill(image.Rect(b.Min.X+x*b.Dx()/8, b.Min.Y+y*b.Dy()/2, b.Min.X+(x+1)*b.Dx()/8, b.Min.Y+(y+1)*b.Dy()/2), tilepreview.Color(col))
	}
	return hit
}

func (v palettePass) browser(l Layout) bool {
	p := v.Editor
	b, bar := l.Browser, l.BrowserToolbar()
	x, y := b.Min.X+10, bar.Bounds.Min.Y+(bar.Bounds.Dy()-28)/2
	v.label(paletteBox(x, y, 146, 28), "Project palettes")
	field := paletteBox(x+148, y, 170, 28)
	if !p.Browse {
		if v.s != nil {
			theme.DrawTextInput(v.s, v.Face.Source, field, p.Search, p.Query, "Find palette", true)
		} else {
			q, captured := ui.EditTextInput(v.Face.Source, &p.Search, v.Events, field, v.cursor, v.click, p.Query, 48, nil)
			if q != p.Query {
				p.Query = q
				p.Offset = 0
			}
			if captured {
				p.Cancel()
				return true
			}
		}
		for i, button := range p.BrowserActions {
			r := bar.Right(len(p.BrowserActions) - 1 - i)
			if v.s != nil {
				state := ui.SelectionState(false, v.cursor.In(r))
				theme.DrawActionFormat(v.s, v.Face.Source, r, bar.Format, button.Label, button.Icon, state)
			}
			if v.hit(r) {
				p.Begin(button.Action)
				return true
			}
		}
	} else {
		v.label(paletteBox(x+150, y, 400, 28), "Select a project palette to publish")
	}
	var matches []int
	for i, a := range p.Catalog.Assets {
		if p.Browse || strings.Contains(strings.ToLower(a.Name), strings.ToLower(p.Query)) {
			matches = append(matches, i)
		}
	}
	cols := max(1, (b.Dx()-16)/152)
	cardsY := bar.Bounds.Max.Y
	rows := max(1, (b.Max.Y-cardsY)/65)
	n := cols * rows
	if v.s == nil && v.cursor.In(b) {
		wheel := v.Events.WheelY
		p.Offset -= int(wheel)
	}
	p.Offset = max(0, min(p.Offset, len(matches)-n))
	if len(matches) == 0 {
		v.label(paletteBox(x, y+34, 300, 28), "No matching palettes")
	}
	for j := 0; j < min(n, len(matches)-p.Offset); j++ {
		i := matches[j+p.Offset]
		width, height := (b.Dx()-16)/cols, (b.Max.Y-cardsY)/rows
		r := paletteBox(x+j%cols*width, cardsY+j/cols*height, width-7, height-6)
		a := p.Catalog.Assets[i]
		if v.card(r, a, i == p.Selected || a.ID == p.Replacement) {
			if p.Action == "Delete" {
				if i != p.Selected {
					p.Replacement = a.ID
					p.Problem = ""
				}
			} else {
				p.Cancel()
				p.Selected = i
				p.Publish = p.Browse
				p.Query = ""
				p.GalleryOffset = 0
			}
			return true
		}
	}
	return false
}

func (v palettePass) gallery(r image.Rectangle) bool {
	p := v.Editor
	x, y := r.Min.X, r.Min.Y
	for i, label := range []string{"Browse", "Publish"} {
		if v.button(paletteBox(x+i*r.Dx()/2, y, r.Dx()/2-3, 30), label, p.Publish == (i == 1)) {
			p.Cancel()
			p.Publish = i == 1
			p.Query = ""
			p.GalleryOffset = 0
			p.Search.Blur()
			return true
		}
	}
	field := paletteBox(x, y+38, r.Dx(), 30)
	if v.s != nil {
		theme.DrawTextInput(v.s, v.Face.Source, field, p.Search, p.Query, "Search palettes", true)
	} else {
		q, captured := ui.EditTextInput(v.Face.Source, &p.Search, v.Events, field, v.cursor, v.click, p.Query, 48, nil)
		if q != p.Query {
			p.Query = q
			p.GalleryOffset = 0
			if !p.Publish {
				for i, entry := range p.Entries {
					if strings.Contains(strings.ToLower(entry.Name), strings.ToLower(q)) {
						p.LibraryIndex = i
						break
					}
				}
			}
		}
		if captured {
			p.Cancel()
			return true
		}
	}
	items := p.Catalog.Assets
	if !p.Publish {
		items = make([]projectassets.Palette, len(p.Entries))
		for i, a := range p.Entries {
			items[i] = projectassets.Palette{Name: a.Name, Colors: p.Previews[a.ID]}
		}
	}
	var filtered []int
	for i, a := range items {
		if strings.Contains(strings.ToLower(a.Name), strings.ToLower(p.Query)) {
			filtered = append(filtered, i)
		}
	}
	cols := max(1, r.Dx()/170)
	rows := max(1, (r.Dy()-78)/102)
	if v.s == nil && v.cursor.In(r) {
		wheel := v.Events.WheelY
		p.GalleryOffset -= int(wheel) * cols
	}
	p.GalleryOffset = max(0, min(p.GalleryOffset, ((len(filtered)+cols-1)/cols-rows)*cols))
	if len(filtered) == 0 {
		v.label(paletteBox(x, y+84, r.Dx(), 30), "No matching palettes")
		if p.Problem == "" {
			return true
		}
	}
	for j := 0; j < min(rows*cols, len(filtered)-p.GalleryOffset); j++ {
		i := filtered[p.GalleryOffset+j]
		b := paletteBox(x+j%cols*(r.Dx()/cols), y+78+j/cols*102, r.Dx()/cols-6, 96)
		if v.card(b, items[i], p.Publish && p.Selected == i || !p.Publish && p.LibraryIndex == i) {
			p.Cancel()
			if p.Publish {
				p.Selected = i
			} else {
				p.LibraryIndex = i
			}
			return true
		}
	}
	return false
}

func (v palettePass) grid(r image.Rectangle, inspectorWidth int, a projectassets.Palette) bool {
	p := v.Editor
	const reserved = 24 + 28 + tilepreview.PaletteGridHeight
	step := min(r.Dx()/8, (r.Dy()-reserved)/8)
	x := r.Min.X + (r.Dx()-8*step)/2
	y := r.Min.Y + (r.Dy()-8*step-reserved)/2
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
		swatch(b, c, c == a.Colors[p.Index])
		ui.Pointer(v.s, b)
		if ui.Hovered(v.s, b) {
			ui.Hint(v.s, b, fmt.Sprintf("Assign SMS color %02X to ink %X", c, p.Index))
		}
		if p.Action == "" && v.hit(b) {
			v.Apply("color", int(c))
			return true
		}
	}
	y += 24 + 8*step
	grid := tilepreview.PaletteBounds(r, y+28, inspectorWidth)
	v.label(paletteBox(grid.Min.X, y, grid.Dx(), 28), a.Name+"  ·  "+p.usage(a.ID, v.artwork[a.ID]))
	for i, c := range a.Colors {
		b := tilepreview.PaletteCell(grid, i)
		if v.s != nil {
			ink := b
			if i == p.Index {
				v.fill(b, theme.Text)
				ink = b.Inset(3)
			} else if v.cursor.In(b) {
				v.fill(b, theme.SecondaryText)
				ink = b.Inset(2)
			}
			tilepreview.DrawIndexedInk(v.s, v.Face.Source, ink, i, c, false)
		}
		ui.Pointer(v.s, b)
		if ui.Hovered(v.s, b) {
			ui.Hint(v.s, b, fmt.Sprintf("Select ink %X to edit", i))
		}
		if p.Action == "" && v.hit(b) {
			p.Index = i
			return true
		}
	}
	return false
}

var theme = ui.DefaultTheme()
