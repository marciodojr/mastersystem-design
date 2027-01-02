package palettes

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

// Each mode remembers a project identity, never a list index. Zero values
// select the built-in drawings. A zero cell shows the entire sheet.
type previewState struct {
	sprite   bool
	set      tile.SetID
	spriteID string
	cell     int

	picture *ebiten.Image
	colors  [tile.Colors]byte
	open    bool
	menu    ui.Dropdown
	first   int
	clip    image.Rectangle
}

func (p *Editor) ClosePreviewMenu() { p.preview.open = false }

type previewChoices struct {
	label    string
	sets     []tile.TileSet
	sprites  []actor.Sprite
	selected int
}

func (p *Editor) choices(g tile.Project) previewChoices {
	s := &p.preview
	var c previewChoices
	if s.sprite {
		c.label = p.PreviewLabels.Sprite
		c.sprites = p.Sprites()
		if s.spriteID != "" {
			c.selected = 1 + slices.IndexFunc(c.sprites, func(a actor.Sprite) bool { return a.ID == s.spriteID })
			if c.selected == 0 {
				s.choose(c, 0)
			}
		}
	} else {
		c.label = p.PreviewLabels.Tile
		c.sets = view.TileSetChoices(g)
		if s.set != 0 {
			c.selected = 1 + slices.IndexFunc(c.sets, func(a tile.TileSet) bool { return a.ID == s.set })
			if c.selected == 0 {
				s.choose(c, 0)
			}
		}
	}
	return c
}

func (c previewChoices) count() int { return 1 + len(c.sets) + len(c.sprites) }

func (c previewChoices) name(i int) string {
	if i == 0 {
		return c.label
	}
	if len(c.sprites) != 0 {
		return c.sprites[i-1].Name
	}
	return c.sets[i-1].Name
}

func (p *previewState) choose(c previewChoices, i int) {
	p.clearImage()
	if p.sprite {
		p.spriteID = ""
		if i > 0 {
			p.spriteID = c.sprites[i-1].ID
		}
	} else {
		p.set, p.cell = 0, 0
		if i > 0 {
			p.set = c.sets[i-1].ID
		}
	}
}

func (v palettePass) preview(r, clip image.Rectangle, colors [tile.Colors]byte) {
	p := &v.Editor.preview
	x, y, width := r.Min.X, r.Min.Y, r.Dx()
	for i, label := range []string{"Tile", "Sprite"} {
		if v.button(paletteBox(x+i*width/2, y, width/2-3, 26), label, p.sprite == (i == 1)) {
			p.sprite = i == 1
			p.clearImage()
			return
		}
	}

	g := v.Graphics()
	c := v.choices(g)
	area := paletteBox(x, y+31, width, r.Dy()-31-ui.DropdownTriggerHeight-5)
	v.fill(area, theme.Canvas)
	name := c.name(c.selected)
	var sprite actor.Sprite
	var sheet tile.Sheet
	if p.sprite && c.selected > 0 {
		sprite = c.sprites[c.selected-1]
	} else if !p.sprite && p.set != 0 {
		sheet, _ = g.SheetFor(p.set)
		if p.cell > 0 && (len(sheet.Cells) <= 1 || p.cell > len(sheet.Cells)) {
			p.cell = 0
			p.clearImage()
		}
		if p.cell > 0 {
			name = fmt.Sprintf("%d / %d · %s", p.cell, len(sheet.Cells), name)
		}
	}
	if v.s != nil && area.Overlaps(clip) {
		p.draw(v.s, area, g, sprite, colors)
	}

	if len(sheet.Cells) > 1 && v.inspectCell(area, sheet) {
		return
	}

	trigger := paletteBox(x, r.Max.Y-ui.DropdownTriggerHeight, width, ui.DropdownTriggerHeight)
	if c.count() == 1 {
		v.label(trigger, name)
		return
	}
	for _, delta := range []int{-1, 1} {
		b, label := paletteBox(x, trigger.Min.Y, trigger.Dy(), trigger.Dy()), "<"
		if delta > 0 {
			b, label = b.Add(image.Pt(width-b.Dx(), 0)), ">"
		}
		if v.button(b, label, false) {
			if !p.sprite && p.cell > 0 {
				p.cell = 1 + (p.cell-1+delta+len(sheet.Cells))%len(sheet.Cells)
				p.clearImage()
			} else {
				p.choose(c, (c.selected+delta+c.count())%c.count())
			}
			return
		}
	}
	trigger.Min.X += trigger.Dy() + ui.PanelButtonGap
	trigger.Max.X -= trigger.Dy() + ui.PanelButtonGap
	menu := ui.NewDropdown(trigger)
	if v.s != nil && trigger.Overlaps(clip) {
		theme.DrawDropdown(v.s, v.Face.Source, menu, ui.ShortLabel(v.Face, name, trigger.Dx()-42), p.open)
		ui.Hint(v.s, trigger, "Choose a preview · "+name)
	}
	if v.hit(trigger) {
		above, below := trigger.Min.Y-clip.Min.Y, clip.Max.Y-trigger.Max.Y
		if above > below {
			menu = menu.Above()
		}
		p.menu = menu.WithRowLimit(max(1, min(7, max(above, below)/ui.DropdownRowHeight)))
		p.open, p.clip = true, clip
		p.first = max(0, c.selected+1-p.menu.VisibleRows(c.count()))
	}
}

func (v palettePass) inspectCell(area image.Rectangle, sheet tile.Sheet) bool {
	p := &v.Editor.preview
	if p.cell != 0 {
		ui.Pointer(v.s, area)
		ui.Hint(v.s, area, "Show the whole tile set")
		if v.hit(area) {
			p.cell = 0
			p.clearImage()
			return true
		}
		return false
	}
	b := previewBounds(area, tilepreview.SheetRasterSize(sheet))
	if !v.cursor.In(b) {
		return false
	}
	at := v.cursor.Sub(b.Min)
	col, row := at.X*sheet.Columns/b.Dx(), at.Y*sheet.Rows/b.Dy()
	cell := row*sheet.Columns + col
	if cell >= len(sheet.Cells) {
		return false
	}
	if v.s != nil {
		origin := b.Min.Add(image.Pt(col*b.Dx()/sheet.Columns, row*b.Dy()/sheet.Rows))
		theme.DrawCanvasHover(v.s, origin, max(1, b.Dx()/sheet.Columns))
		ui.Pointer(v.s, b)
		ui.Hint(v.s, b, fmt.Sprintf("Inspect tile %d of %d", cell+1, len(sheet.Cells)))
	}
	if v.hit(b) {
		p.cell = cell + 1
		p.clearImage()
		return true
	}
	return false
}

// Handle the open list before the inspector, swatches or browser can consume
// a click. Draw it last, as in the Tiles artwork palette selector.
func (v palettePass) previewMenu(clip image.Rectangle) {
	p := &v.Editor.preview
	if !p.open {
		return
	}
	if clip.Max != p.clip.Max || clip.Min.X != p.clip.Min.X || v.s == nil && (v.Events.Right.Clicked || v.Events.Pressed("cancel")) {
		p.open = false
		return
	}
	c := v.choices(v.Graphics())
	n := p.menu.VisibleRows(c.count())
	limit := c.count() - n
	if v.s == nil {
		p.first = min(limit, max(0, p.first-int(v.Events.WheelY)))
		if v.click {
			p.open = false
			if row := p.menu.RowAt(v.cursor, n); row >= 0 {
				p.choose(c, p.first+row)
			}
		}
		return
	}
	ui.ResetModalCursor(v.s)
	first := min(p.first, limit)
	for row := range n {
		i := first + row
		theme.DrawDropdownOption(v.s, v.Face.Source, p.menu, row, c.name(i), i == c.selected)
	}
	if bar := p.menu.ScrollIndicator(c.count(), first); !bar.Thumb.Empty() {
		v.fill(bar.Track, theme.Panel)
		v.fill(bar.Thumb, theme.SecondaryText)
	}
}
