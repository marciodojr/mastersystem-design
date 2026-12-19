package tiles

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The pixel tools address one scratch pattern per occurrence. Project slots
// stay untouched until the gesture commits its displayed pixels to ROMKit.
type sheetView struct {
	usage          [2]int
	sprite         bool
	focusedGroup   uint64
	layout         tile.Sheet
	pixels         []tile.Tile
	active         int
	pending        *tile.Project
	palettePreview bool
}

// The view belongs to the open tab. Painting still addresses the original
// sheet cells and their stored background palette assignments.
func (e *editor) spritePreview() bool { return e.sheet != nil && e.sheet.sprite && !e.showRoom }

func (e *editor) sheetPalette(i int) [tile.Colors]byte {
	if e.gesture.Active() && e.stroke.adopt[i] {
		return e.bank(e.stroke.bank == 1)
	}
	if e.sheet.pending != nil {
		if s, ok := e.sheet.pending.SheetFor(e.sheet.layout.Set); ok {
			slot := int(s.Cells[i].Palette)
			if e.spritePreview() {
				slot = 1
			}
			for _, set := range e.sheet.pending.Catalog.Sets {
				if set.ID == s.Set {
					return e.setPalette(set, slot)
				}
			}
		}
	}
	return e.bank(e.spritePreview() || e.sheet.layout.Cells[i].Palette == 1)
}

func (v *View) SetSpritePreview(on bool) {
	if v.sheet != nil {
		v.sheet.sprite = on
	}
}

func (e *editor) activeSet() tile.TileSet {
	if e.sheet != nil {
		for _, s := range e.project.Catalog.Sets {
			if s.ID == e.sheet.layout.Set {
				return s
			}
		}
	}
	return e.project.SetForSlot(e.selectedTile)
}

func (e *editor) paintTiles() []tile.Tile {
	if e.sheet != nil {
		return e.sheet.pixels
	}
	return e.project.Tiles
}

func (e *editor) openSheet(id tile.SetID) bool {
	e.colors.choices.open = false
	s, ok := e.project.SheetFor(id)
	if !ok {
		return false
	}
	pixels, err := e.project.SheetPixels(id)
	if err != nil {
		e.report(err.Error(), true)
		return false
	}
	camera := e.switchTab(id)
	e.resetArt()
	e.showRoom = false
	e.zoomStep, e.pixelOffset, e.zoomShift, e.panned = camera.zoom, camera.offset, camera.shift, camera.panned
	e.browser.sheets.reveal = true
	e.sheet = &sheetView{layout: s, pixels: pixels, sprite: camera.sprite}
	e.updateSlotUsage()
	e.art = artwork{columns: s.Columns, slots: make([]int, len(s.Cells))}
	for i := range e.art.slots {
		e.art.slots[i] = i
	}
	e.colors.scroll = 0
	e.colors.bank = s.Cells[0].Palette == 1
	e.colors.secondaryBank = e.colors.bank
	e.locateCell(0)
	return true
}

func (e *editor) locateCell(i int) {
	d := e.sheet
	d.active = i
	c := d.layout.Cells[i]

	if slot := e.slotFor(c.TileID); slot >= 0 {
		e.selectedTile = slot
	}
}

func (e *editor) reloadSheet() {
	d := e.sheet
	if d == nil {
		return
	}
	s, ok := e.project.SheetFor(d.layout.Set)
	if !ok {
		e.resetArt()
		return
	}
	if s.Columns != d.layout.Columns || len(s.Cells) != len(d.layout.Cells) {
		// Resizing the current sheet (including Undo and Redo) is not a tab switch.
		zoom, offset, shift, panned := e.zoomStep, e.pixelOffset, e.zoomShift, e.panned
		if e.openSheet(s.Set) {
			e.zoomStep, e.pixelOffset, e.zoomShift, e.panned = zoom, offset, shift, panned
		}
		return
	}
	d.layout = s
	e.updateSlotUsage()
	d.pixels, _ = e.project.SheetPixels(s.Set)
	d.pending = nil
	d.palettePreview = false
	e.locateCell(d.active)
}

type paintPass struct {
	bank     int
	adopt    map[int]bool
	conflict bool
}

func (e *editor) resolveInk(pass *paintPass, pt image.Point, ink byte) byte {
	if e.sheet == nil || e.spritePreview() || pass.conflict {
		return ink
	}
	i := pt.Y/8*e.art.columns + pt.X/8
	current := e.sheet.layout.Cells[i].Palette
	if pass.adopt[i] || current == byte(pass.bank) {
		return ink
	}
	slot, index, ok := e.artworkPair(e.activeSet()).BrushInk(e.sheet.pixels[i], current, byte(pass.bank), ink)
	if !ok {
		pass.conflict = true
		return ink
	}
	if slot != current {
		if pass.adopt == nil {
			pass.adopt = make(map[int]bool)
		}
		pass.adopt[i] = true
	}
	return index
}

func (e *editor) rejectInk() {
	e.reloadSheet()
	e.report("Color unavailable in this tile’s palette. Select whole tiles to change their palette.", true)
}

func (e *editor) finishPixels() {
	e.finishPaint(paintPass{bank: e.inkSlot()}, nil)
}

func (e *editor) finishPaint(pass paintPass, outside map[image.Point]byte) {
	d := e.sheet
	if d == nil {
		e.markDirty()
		return
	}
	next := e.project
	if len(pass.adopt) > 0 {
		cells := make([]int, 0, len(pass.adopt))
		for i := range pass.adopt {
			cells = append(cells, i)
		}
		var err error
		next, err = next.WithSheetPalette(d.layout.Set, cells, byte(pass.bank))
		if err != nil {
			e.reviewSheet(next, err)
			return
		}
	}
	next, err := next.PaintSheet(d.layout.Set, d.pixels, outside, byte(pass.bank))
	e.reviewSheet(next, err)
}

func (e *editor) reviewSheet(next tile.Project, err error) {
	if err != nil {
		e.reloadSheet()
		e.report(err.Error(), true)
		return
	}
	e.commitSheet(next)
}

func (e *editor) slotFor(id tile.TileID) int {
	return slices.IndexFunc(e.project.Catalog.Slots, func(slot tile.TileSlot) bool { return slot.ID == id })
}

func (e *editor) commitSheet(next tile.Project) {
	e.commitSheetWithStatus(next, "Sheet updated.")
}

func (e *editor) commitSheetWithStatus(next tile.Project, status string) {
	e.project = next
	e.reloadSheet()
	e.markDirty()
	e.report(status, false)
}

func sheetLabel(id string) string { return sheetOps[sheetOps.index(id)].label }
func sheetHint(id string) string  { return sheetOps[sheetOps.index(id)].hint }

func (e *editor) drawSheetPreview(s *ebiten.Image, b image.Rectangle) {
	d := e.sheet
	if s == nil {
		return
	}
	if !b.Overlaps(s.Bounds()) {
		return
	}
	rect(s, b, theme.Canvas)
	v := s.SubImage(b).(*ebiten.Image)
	size := e.art.bounds().Size()
	active := image.Pt(d.active%d.layout.Columns, d.active/d.layout.Columns).Mul(8)
	axis := func(total, visible, at int) int {
		if total <= visible {
			return (visible - total) / 2
		}
		return -min(total-visible, max(0, at+4-visible/2))
	}
	origin := b.Min.Add(image.Pt(axis(size.X, b.Dx(), active.X), axis(size.Y, b.Dy(), active.Y)))
	if e.spritePreview() {
		tilepreview.Checkerboard(v, image.Rectangle{Min: origin, Max: origin.Add(size)}, 4)
	}
	for i, t := range d.pixels {
		pos := origin.Add(image.Pt(i%d.layout.Columns, i/d.layout.Columns).Mul(8))
		if box(pos.X, pos.Y, 8, 8).Overlaps(b) {
			tilepreview.Draw(v, pos, 1, t, e.sheetPalette(i), e.spritePreview())
		}
	}
}

func (e *editor) updateSlotUsage() {
	d := e.sheet
	d.usage = [2]int{}
	for _, c := range d.layout.Cells {
		d.usage[c.Palette]++
	}
	if d.usage[0] == 0 || d.usage[1] == 0 {
		e.colors.bank = d.usage[1] > 0
		e.colors.secondaryBank = e.colors.bank
	}
}
