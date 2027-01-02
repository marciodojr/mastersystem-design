package palettes

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (p *Editor) BeginImport(name string, colors [tile.Colors]byte) {
	p.Begin("Import")
	p.Imported, p.Name = colors, name
	p.Field.Focus(name)
}

// ComparePair uses the same room and sprite preview as a single slot change.
func (p *Editor) ComparePair(ids [2]tile.PaletteID) {
	next := p.Catalog.Clone()
	copy(next.Slots, ids[:])
	pair, err := next.Resolve()
	if err != nil {
		p.Problem = err.Error()
		return
	}
	p.Cancel()
	p.FocusInk(p.Catalog.Index(ids[0]), 0)
	p.assignPair, p.assignSlot, p.Action = ids, -1, "Assign"
	current, _ := p.Catalog.Resolve()
	p.compare(current, pair)
}

// The two preview frames live only for the duration of this confirmation.
func (p *Editor) compareSlot(slot int) {
	if p.Catalog.Slots[slot] == p.Catalog.Assets[p.Selected].ID {
		return
	}
	pair, err := p.Catalog.Resolve()
	if err != nil {
		p.Problem = err.Error()
		return
	}
	p.Cancel()
	p.Search.Blur()
	p.assignSlot, p.Action = slot, "Assign"
	next := pair
	next[slot] = p.Catalog.Assets[p.Selected].Colors
	p.compare(pair, next)
}

func (p *Editor) compare(before, after tile.PalettePair) {
	if p.RoomPreview == nil {
		return
	}
	for i, pair := range []tile.PalettePair{before, after} {
		if scene := p.RoomPreview(pair); scene != nil {
			p.comparison[i] = ebiten.NewImageFromImage(scene)
		}
	}
}

const (
	gameSlotStep    = 28 + 2 + tilepreview.PaletteGridHeight + ui.PanelButtonGap
	gameSlotsHeight = 2*gameSlotStep + 18 // Sprite reminder
)

func (v palettePass) slots(r image.Rectangle, inspectorWidth int) {
	p := v.Editor
	a := p.Catalog.Assets[p.Selected]
	for slot, id := range p.Catalog.Slots {
		y := r.Min.Y + slot*gameSlotStep
		label := paletteBox(r.Min.X, y, r.Dx()-96, 28)
		v.label(label, p.SlotLabel(slot))
		ui.Hint(v.s, label, p.SlotLabel(slot))
		if v.s != nil {
			grid := tilepreview.PaletteBounds(r, y+30, inspectorWidth)
			tilepreview.DrawPaletteGrid(v.s, v.Face.Source, grid, p.Catalog.Assets[p.Catalog.Index(id)].Colors, false)
		}
		b := paletteBox(r.Max.X-92, y, 92, 28)
		if a.ID == id {
			v.label(b, "In use")
			continue
		}
		if v.button(b, "Assign here", false) {
			p.compareSlot(slot)
			return
		}
		ui.Hint(v.s, b, fmt.Sprintf("Preview %s in game slot %d", a.Name, slot))
	}
	v.label(paletteBox(r.Min.X, r.Max.Y-18, r.Dx(), 18), "Slot 1 also supplies sprite colors")
}

func (v palettePass) assignment(l Layout) {
	p := v.Editor
	slot := p.assignSlot
	old := p.Catalog.Index(p.Catalog.Slots[max(0, slot)])
	title := fmt.Sprintf("Change game slot %d in every room?", slot)
	if slot < 0 {
		title = "Use the artwork palettes in every room and for sprites?"
	}
	// The browser is inactive during confirmation. Use its height for the
	// second palette in each column and keep the room previews visible.
	area := l.Canvas.Union(l.Inspector)
	if slot < 0 {
		area.Max.Y = l.Browser.Max.Y
	}
	area = area.Inset(16)
	x, y, width := area.Min.X, area.Min.Y, area.Dx()
	v.fill(area, theme.Background)
	v.label(paletteBox(x+10, y+4, width-20, 26), title)
	for i, index := range []int{old, p.Selected} {
		if v.s == nil {
			break
		}
		a := p.Catalog.Assets[index]
		b := paletteBox(x+10+i*width/2, y+34, width/2-20, area.Dy()-122)
		label := a.Name
		grid := tilepreview.PaletteBounds(b, b.Min.Y+26, l.Inspector.Dx())
		tilepreview.DrawPaletteGrid(v.s, v.Face.Source, grid, a.Colors, false)
		if slot < 0 {
			other := p.Catalog.Slots[1]
			if i == 1 {
				other = p.assignPair[1]
			}
			second := p.Catalog.Assets[p.Catalog.Index(other)]
			label += " / " + second.Name
			grid = grid.Add(image.Pt(0, grid.Dy()+2*ui.PanelButtonGap))
			tilepreview.DrawPaletteGrid(v.s, v.Face.Source, grid, second.Colors, false)
		}
		caption := paletteBox(grid.Min.X, b.Min.Y, grid.Dx(), 24)
		v.label(caption, []string{"Before · ", "After · "}[i]+label)
		ui.Hint(v.s, caption, label)
		b.Min.Y = grid.Max.Y + ui.PanelButtonGap
		if b.Empty() {
			continue
		}
		if img := p.comparison[i]; img != nil {
			scale := min(float64(b.Dx())/float64(img.Bounds().Dx()), float64(b.Dy())/float64(img.Bounds().Dy()))
			var op ebiten.DrawImageOptions
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(b.Min.X)+(float64(b.Dx())-scale*float64(img.Bounds().Dx()))/2, float64(b.Min.Y))
			v.s.DrawImage(img, &op)
		} else {
			// Without a room, compare the same visible drawing in both palettes.
			if z := min(b.Dx(), b.Dy()) / tile.Side; z > 0 {
				tilepreview.Draw(v.s, previewBounds(b, image.Pt(tile.Side, tile.Side)).Min, z, gem, a.Colors, false)
			}
		}
	}
	msg := "All uses of this slot will change."
	if slot == 1 {
		msg += " Sprites will change too."
	}
	if slot < 0 {
		msg = "Both game slots will change. Existing tiles and placements keep their indices."
	} else if p.Catalog.Slots[1-slot] == p.Catalog.Assets[p.Selected].ID {
		msg += " Both slots will share one palette."
	}
	v.label(paletteBox(x+10, area.Max.Y-76, width-20, 26), msg)
	if v.button(paletteBox(area.Max.X-256, area.Max.Y-42, 100, 32), "Cancel", false) {
		p.Cancel()
		return
	}
	apply := paletteBox(area.Max.X-148, area.Max.Y-42, 138, 32)
	label, action := fmt.Sprintf("Use in slot %d", slot), "assign"
	if slot < 0 {
		label, action = "Use palettes", "assignPair"
	}
	if v.button(apply, label, true) || v.s == nil && p.Events.Pressed("confirm") {
		p.Apply(action, slot)
	}
	ui.Hint(v.s, apply, "Apply the previewed game colors to every room")
}
