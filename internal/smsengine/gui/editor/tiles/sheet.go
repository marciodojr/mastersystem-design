package tiles

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The pixel tools address one scratch pattern per occurrence. Project slots
// stay untouched until the entire gesture has passed workspace validation.
type sheetView struct {
	mask    map[image.Point]bool
	layout  tile.Sheet
	pixels  []tile.Tile
	active  int
	shared  bool
	cost    string
	pending *tile.Project
}

func (v *View) OnSheetPlacement(open func(tile.SetID, image.Rectangle, map[image.Point]bool)) {
	v.placeSheet = open
}

func (v *View) OnSheetEdit(check func(tile.Project) (string, error)) { v.checkSheet = check }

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
	e.resetArt()
	e.showRoom = false
	e.zoomStep = 0
	e.sheet = &sheetView{layout: s, pixels: pixels}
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
	e.browser.reveal = true
}

func (e *editor) reloadSheet() {
	d := e.sheet
	if d == nil {
		return
	}
	s, ok := e.project.SheetFor(d.layout.Set)
	if !ok || s.Columns != d.layout.Columns || len(s.Cells) != len(d.layout.Cells) {
		e.resetArt()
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
	next, err := e.project.EditSheet(d.layout.Set, d.pixels, d.shared)
	var uses string
	if err == nil && e.tileLimit != nil && len(next.Tiles) > e.tileLimit() {
		err = fmt.Errorf("Sheet edit needs %d more pattern slots", len(next.Tiles)-e.tileLimit())
	}
	if err == nil && e.checkSheet != nil {
		uses, err = e.checkSheet(next)
	}
	if err != nil {
		e.reloadSheet()
		e.report(err.Error(), true)
		return
	}
	if d.shared {
		d.pixels, _ = next.SheetPixels(d.layout.Set)
		count := 0
		before, _ := e.project.SheetPixels(d.layout.Set)
		for i := range before {
			if before[i] != d.pixels[i] {
				count++
			}
		}
		d.pending = &next
		e.confirmDialog.Request(sheetLabel("confirm"), fmt.Sprintf("%d cells%s. Check game code.", count, uses), sheetLabel("apply"))
		return
	}
	e.commitSheet(next)
}

func (e *editor) slotFor(id tile.TileID) int {
	return slices.IndexFunc(e.project.Catalog.Slots, func(slot tile.TileSlot) bool { return slot.ID == id })
}

func (e *editor) commitSheet(next tile.Project) {
	added := len(next.Tiles) - len(e.project.Tiles)
	e.project = next
	e.reloadSheet()
	e.markDirty()
	e.report(fmt.Sprintf("Sheet updated · %d new patterns", added), false)
}

func sheetLabel(id string) string { return sheetOps[sheetOps.index(id)].label }
func sheetHint(id string) string  { return sheetOps[sheetOps.index(id)].hint }

func (e *editor) drawSheetInfo(s *ebiten.Image, r image.Rectangle, click func(image.Rectangle, string, bool) bool) {
	d := e.sheet
	for i, id := range []string{"local", "shared"} {
		b := box(r.Min.X+i*r.Dx()/2, r.Min.Y, r.Dx()/2-3, 26)
		if click(b, sheetLabel(id), d.shared == (i == 1)) {
			d.shared = i == 1
		}
		ui.Hint(s, b, sheetHint(id))
	}
	place := box(r.Max.X-90, r.Min.Y+46, 90, 26)
	if e.placeSheet != nil && click(place, sheetLabel("place"), false) {
		a := e.art.area()
		e.placeSheet(d.layout.Set, image.Rectangle{Min: a.Min.Div(8), Max: a.Max.Add(image.Pt(7, 7)).Div(8)}, d.mask)
	}
	if s == nil {
		return
	}
	c := d.layout.Cells[d.active]
	if e.placeSheet != nil {
		ui.Hint(s, place, sheetHint("place"))
	}
	uses := 0
	for _, other := range d.layout.Cells {
		if c.TileID == other.TileID {
			uses++
		}
	}
	transform := string(c.Transform)
	if transform == "" {
		transform = "identity"
	}
	e.caption(s, box(r.Min.X, r.Min.Y+30, r.Dx(), 21), fmt.Sprintf("#%d · %s · P%d · ×%d", c.TileID, transform, c.Palette, uses))
	e.caption(s, box(r.Min.X, r.Min.Y+52, r.Dx()-94, 20), sheetLabel("hint"))
	b := box(r.Min.X, r.Min.Y+76, r.Dx(), r.Dy()-80)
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
	for i, t := range d.pixels {
		pos := origin.Add(image.Pt(i%d.layout.Columns, i/d.layout.Columns).Mul(8))
		if box(pos.X, pos.Y, 8, 8).Overlaps(b) {
			tilepreview.Draw(v, pos, 1, t, e.bank(d.layout.Cells[i].Palette == 1), false)
		}
	}
}
