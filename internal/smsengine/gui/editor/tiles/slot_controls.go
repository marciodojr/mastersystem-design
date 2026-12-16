package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (v *View) OnPaletteNames(name func(int) string, copyReference func(string)) {
	v.paletteName, v.copyPalette = name, copyReference
}

func (e *editor) slotLabel(slot int) string {
	if e.paletteName != nil {
		return e.paletteName(slot)
	}
	return fmt.Sprintf("Slot %d", slot)
}

func (e *editor) visibleSection(id string) bool {
	switch id {
	case "preview":
		return e.sheet == nil
	case "selected_slots":
		return e.sheet != nil && !e.spritePreview() && (e.tool == "select_tiles" || e.art.step == 8 && !e.art.selection.Empty())
	}
	return true
}

// Hover follows the occurrence under the pencil without changing the active
// cell or the slot inherited by new cells outside the sheet.
func (e *editor) inkSlot(l editorLayout) int {
	if e.spritePreview() {
		return 1
	}
	if e.sheet != nil && !e.showRoom && e.cursor.In(l.panel.Viewport) {
		if pt, ok := l.cell(e.cursor); ok && e.art.occupied(pt) {
			return int(e.sheet.layout.Cells[pt.Y/8*e.art.columns+pt.X/8].Palette)
		}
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
	_, mask := e.selectedSlots(func(i int) { cells = append(cells, i) })
	if mask == 0 || mask == 1<<slot {
		return
	}
	next, err := e.project.WithSheetPalette(e.sheet.layout.Set, cells, byte(slot))
	e.reviewSheet(next, err)
}

type panelButton func(image.Rectangle, string, bool) bool

func (e *editor) slotControls(s *ebiten.Image, r image.Rectangle, count, mask int, button panelButton) {
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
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

func (e *editor) referenceControls(s *ebiten.Image, clip, r image.Rectangle, left bool, button panelButton) {
	for slot, id := range e.previewIDs() {
		x, y, w := r.Min.X, r.Min.Y+slot*(ui.DropdownTriggerHeight+42), r.Dx()
		if s != nil {
			e.caption(s, box(x, y, 22, 28), fmt.Sprint(slot))
		}
		menu := box(x+24, y, w-24-120, ui.DropdownTriggerHeight)
		e.previewTrigger(s, clip, menu, slot, left)
		ui.Hint(s, menu, "Choose a library reference for publication · Game colors stay unchanged")
		ref, available := e.colors.previews.assets[id]
		b := box(r.Max.X-116, y, 116, ui.DropdownTriggerHeight)
		if available && e.copyPalette != nil {
			if button(b, tileLabels["copy_palette"], false) {
				e.copyPalette(id)
				return
			}
		} else if s != nil {
			theme.DrawCenteredButton(s, e.face, b, tileLabels["copy_palette"], ui.ButtonDisabled, 1)
		}
		ui.Hint(s, b, "Create an editable project copy without assigning it")
		if s != nil {
			for row, label := range []string{"Reference", "Game"} {
				yy := y + ui.DropdownTriggerHeight + row*18
				e.caption(s, box(x, yy, 78, 18), label)
				colors := e.mapBank(slot)
				if row == 0 && available {
					colors = ref.colors
				}
				tilepreview.DrawStrip(s, box(x+80, yy+3, w-80, 12), colors)
			}
		}
	}
}
