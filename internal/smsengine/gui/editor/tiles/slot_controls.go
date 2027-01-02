package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (e *editor) slotLabel(slot int) string {
	if e.palettes != nil {
		if i := e.palettes.Index(e.activeSet().PaletteIDs[slot]); i >= 0 {
			return fmt.Sprintf("%d · %s", slot, e.palettes.Assets[i].Name)
		}
	}
	return fmt.Sprintf("Slot %d", slot)
}

func (e *editor) showSlotControls() bool {
	return e.sheet != nil && !e.spritePreview() && (e.tool == "select_tiles" || e.art.step == 8 && !e.art.selection.Empty())
}

func (e *editor) inkSlot() int {
	if e.spritePreview() {
		return 1
	}
	if e.colors.bank {
		return 1
	}
	return 0
}

func (e *editor) selectedSlots(visit func(int)) (count, mask int) {
	if e.sheet == nil || e.art.step != 8 || e.art.selection.Empty() {
		return
	}
	r := e.art.selection.Intersect(e.art.bounds())
	for y := r.Min.Y; y < r.Max.Y; y += 8 {
		for x := r.Min.X; x < r.Max.X; x += 8 {
			pt := image.Pt(x, y)
			if !e.art.occupied(pt) || !e.selectedPixel(pt) {
				continue
			}
			i := y/8*e.art.columns + x/8
			mask |= 1 << e.sheet.layout.Cells[i].Palette
			count++
			if visit != nil {
				visit(i)
			}
		}
	}
	return
}

func (e *editor) applySlot(slot int) {
	if e.spritePreview() {
		return
	}
	var cells []int
	selected, _ := e.selectedSlots(func(i int) {
		if int(e.sheet.layout.Cells[i].Palette) != slot {
			cells = append(cells, i)
		}
	})
	if len(cells) == 0 {
		return
	}
	next, err := e.project.WithSheetPalette(e.sheet.layout.Set, cells, byte(slot))
	if err != nil {
		e.reviewSheet(next, err)
		return
	}
	pair := e.artworkPair(e.activeSet())
	if pair[0] != pair[1] {
		e.sheet.pending = &next
		// Every changed tile comes from the other slot, even in a mixed selection.
		e.sheet.palettePreview = &paletteComparison{
			from:   "Palette " + e.slotLabel(1-slot),
			before: pair[1-slot], after: pair[slot],
		}
		title := fmt.Sprintf("%d of %s will change", len(cells), tileCountLabel(selected))
		if selected == 1 {
			title = "1 tile will change"
		}
		e.confirmDialog.Request(title, "Palette "+e.slotLabel(slot), "Apply")
		return
	}
	e.commitSheetWithStatus(next, fmt.Sprintf("Slot %d applied to %s · Colors unchanged", slot, tileCountLabel(len(cells))))
}

type panelButton func(image.Rectangle, string, bool) bool

const slotCaptionHeight = 24

func selectedSlotCaption(mask int) string {
	switch mask {
	case 1, 2:
		return fmt.Sprintf("%s %d", tileLabels["selected_slot"], mask-1)
	case 3:
		return tileLabels["selected_slots_mixed"]
	default:
		return tileLabels["select_for_slot"]
	}
}

func (e *editor) slotControls(s *ebiten.Image, r image.Rectangle, count, mask int, button panelButton) {
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	if s != nil {
		e.caption(s, box(x, y, w, slotCaptionHeight), selectedSlotCaption(mask))
	}
	y += slotCaptionHeight
	for i := range 2 {
		b := box(x+i*w/2, y, w/2-3, 30)
		name := e.slotLabel(i)
		if s != nil {
			face := &text.GoTextFace{Source: e.face, Size: ui.ButtonFontSize}
			name = ui.ShortLabel(face, name, b.Dx()-10)
		}
		if count == 0 {
			if s != nil {
				theme.DrawCenteredButton(s, e.face, b, name, ui.ButtonDisabled, 1)
			}
		} else if button(b, name, mask == 1<<i) {
			e.applySlot(i)
			return
		}
		ui.Hint(s, b, "Apply "+e.slotLabel(i)+" to selected tiles · Existing map placements keep their slots")
	}
}
