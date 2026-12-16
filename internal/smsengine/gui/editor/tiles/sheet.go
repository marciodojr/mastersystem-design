package tiles

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The pixel tools address one scratch pattern per occurrence. Project slots
// stay untouched until the gesture commits its displayed pixels to ROMKit.
type sheetView struct {
	groupsOpen, sprite bool
	focusedGroup       uint64
	layout             tile.Sheet
	pixels             []tile.Tile
	active             int
	pending            *tile.Project
}

// The view belongs to the open tab. Painting still addresses the original
// sheet cells and their stored background palette assignments.
func (e *editor) spritePreview() bool { return e.sheet != nil && e.sheet.sprite && !e.showRoom }

func (e *editor) sheetPalette(i int) [tile.Colors]byte {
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
	e.art = artwork{columns: s.Columns, slots: make([]int, len(s.Cells))}
	for i := range e.art.slots {
		e.art.slots[i] = i
	}
	e.colors.scroll = 0
	e.locateCell(0)
	return true
}

func (e *editor) locateCell(i int) {
	d := e.sheet
	d.active = i
	c := d.layout.Cells[i]
	e.colors.bank = c.Palette == 1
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
		e.openSheet(s.Set)
		return
	}
	d.layout = s
	d.pixels, _ = e.project.SheetPixels(s.Set)
	d.pending = nil
	e.locateCell(d.active)
}

func (e *editor) finishPixels() {
	d := e.sheet
	if d == nil {
		e.markDirty()
		return
	}
	var bank byte
	if e.colors.bank {
		bank = 1
	}
	next, err := e.project.PaintSheet(d.layout.Set, d.pixels, e.stroke.outside, bank)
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
	e.project = next
	e.reloadSheet()
	e.markDirty()
	e.report("Sheet updated.", false)
}

func sheetLabel(id string) string { return sheetOps[sheetOps.index(id)].label }
func sheetHint(id string) string  { return sheetOps[sheetOps.index(id)].hint }

func (e *editor) drawSheetInfo(s *ebiten.Image, r image.Rectangle, click func(image.Rectangle, string, bool) bool) {
	d := e.sheet
	label := box(r.Min.X, r.Min.Y, r.Dx(), 26)
	if click(label, sheetLabel("groups"), false) {
		d.groupsOpen = true
		e.colors.scroll = 0
		return
	}
	if s == nil {
		return
	}
	ui.Hint(s, label, sheetHint("groups"))
	e.caption(s, box(r.Min.X, r.Min.Y+30, r.Dx(), 21), sheetLabel("hint"))
	if r.Dy() < 80 {
		return
	}
	b := box(r.Min.X, r.Min.Y+60, r.Dx(), r.Dy()-64)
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
