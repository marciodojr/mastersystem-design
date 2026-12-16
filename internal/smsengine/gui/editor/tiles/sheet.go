package tiles

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The pixel tools address one scratch pattern per occurrence. Project slots
// stay untouched until the entire gesture has passed workspace validation.
type sheetView struct {
	groupsOpen   bool
	focusedGroup uint64
	layout       tile.Sheet
	pixels       []tile.Tile
	active       int
	pending      *tile.Project
}

func (v *View) OnSheetPlacement(open func(tile.SetID, image.Rectangle, map[image.Point]bool)) {
	v.placeSheet = open
}

func (v *View) OnPatternUses(count func(map[int]bool) (int, int)) { v.patternUses = count }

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
	e.browser.sheets.reveal = true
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
	next, err := e.project.PaintSheet(d.layout.Set, d.pixels, e.stroke.outside, bank, e.sheetLimit())
	e.reviewSheet(next, err, true)
}

func (e *editor) sheetLimit() int {
	if e.tileLimit != nil {
		return e.tileLimit()
	}
	return tile.MaxTiles
}

func (e *editor) detachCell() {
	d := e.sheet
	next, err := e.project.DetachCell(d.layout.Set, d.active, e.sheetLimit())
	e.reviewSheet(next, err, false)
}

func (e *editor) reviewSheet(next tile.Project, err error, painting bool) {
	d := e.sheet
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
	if painting {
		before, _ := e.project.SheetPixels(d.layout.Set)
		changed := map[tile.TileID]bool{}
		for i, p := range before {
			if p != d.pixels[i] {
				changed[d.layout.Cells[i].TileID] = true
			}
		}
		count := 0
		for _, c := range d.layout.Cells {
			if changed[c.TileID] {
				count++
			}
		}
		if count > len(changed) {
			if preview, _ := next.SheetPixels(d.layout.Set); len(preview) == len(before) {
				d.pixels = preview
			}
			d.pending = &next
			e.confirmDialog.Request(sheetLabel("confirm"), fmt.Sprintf("%d cells in %d groups%s. Check game code.", count, len(linkedGroups(d.layout, changed)), uses), sheetLabel("apply"))
			return
		}
	}
	e.commitSheet(next)
}

func linkedGroups(s tile.Sheet, ids map[tile.TileID]bool) []string {
	var names []string
	for _, group := range s.Groups {
		r := group.Bounds()
		found := false
		for y := r.Min.Y; y < r.Max.Y && !found; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if ids[s.Cells[y*s.Columns+x].TileID] {
					names = append(names, group.Name)
					found = true
					break
				}
			}
		}
	}
	return names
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
	width := r.Dx() / 3
	label := box(r.Min.X, r.Min.Y, width-3, 26)
	fill := label.Add(image.Pt(width, 0))
	detach := label.Add(image.Pt(width*2, 0))
	if click(label, sheetLabel("groups"), false) {
		d.groupsOpen = true
		e.colors.scroll = 0
		return
	}
	if click(fill, sheetLabel("fillRegion"), false) {
		e.fillRegion()
		return
	}
	if click(detach, sheetLabel("detach"), false) {
		e.detachCell()
		return
	}
	if s != nil {
		ui.Hint(s, label, sheetHint("groups"))
		ui.Hint(s, fill, sheetHint("fillRegion"))
		ui.Hint(s, detach, sheetHint("detach"))
	}
	place := box(r.Max.X-90, r.Min.Y+46, 90, 26)
	if r.Dy() < 80 {
		place = place.Sub(image.Pt(0, 16))
	}
	if e.placeSheet != nil && click(place, sheetLabel("place"), false) {
		a := e.art.area()
		e.placeSheet(d.layout.Set, image.Rectangle{Min: a.Min.Div(8), Max: a.Max.Add(image.Pt(7, 7)).Div(8)}, e.art.placementMask())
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
	usageBox := box(r.Min.X, r.Min.Y+28, r.Dx(), 22)
	if ui.Hovered(s, usageBox) {
		rooms, parts := 0, 0
		if slot := e.slotFor(c.TileID); slot >= 0 && e.patternUses != nil {
			rooms, parts = e.patternUses(map[int]bool{slot: true})
		}
		names := linkedGroups(d.layout, map[tile.TileID]bool{c.TileID: true})
		hint := fmt.Sprintf("Shared edit · %d cells · %d map uses · %d sprite parts", uses, rooms, parts)
		if len(names) > 0 {
			hint += " · " + strings.Join(names, ", ")
		}
		ui.Hint(s, usageBox, hint)
	}
	widthInfo := r.Dx()
	if r.Dy() < 80 {
		widthInfo -= 94
	}
	e.caption(s, box(r.Min.X, r.Min.Y+30, widthInfo, 21), fmt.Sprintf("#%d · %s · P%d · ×%d", c.TileID, transform, c.Palette, uses))
	if r.Dy() < 80 {
		return
	}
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
