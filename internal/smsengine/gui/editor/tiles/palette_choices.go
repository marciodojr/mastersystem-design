package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type paletteChoices struct {
	menu        ui.Dropdown
	open        bool
	slot, first int
}

// Changing the artwork pair is explicit and never assigns game slots.
func (e *editor) tileColors(s *ebiten.Image, clip, body image.Rectangle, left bool) {
	p := &e.colors.choices
	y := body.Min.Y
	for slot := range 2 {
		if e.palettes == nil {
			break
		}
		menu := ui.NewDropdown(box(body.Min.X, y, body.Dx(), ui.DropdownTriggerHeight))
		b := menu.Trigger()
		if s != nil {
			theme.DrawDropdown(s, e.face, menu, e.slotLabel(slot), p.open && p.slot == slot)
			ui.Hint(s, b, fmt.Sprintf("Choose artwork palette %d for this tile set only", slot))
		} else if left && e.cursor.In(clip.Intersect(b)) {
			above, below := b.Min.Y-clip.Min.Y, clip.Max.Y-b.Max.Y
			if above > below {
				menu = menu.Above()
			}
			p.menu = menu.WithRowLimit(max(1, min(7, max(above, below)/ui.DropdownRowHeight)))
			p.open, p.slot = true, slot
			p.first = max(0, e.palettes.Index(e.activeSet().PaletteIDs[slot])+1-p.menu.VisibleRows(len(e.palettes.Assets)))
			return
		}
		y += ui.DropdownTriggerHeight + ui.PanelButtonGap
	}
	if s != nil {
		n := e.sheet.usage
		e.caption(s, box(body.Min.X, y, body.Dx(), 22), fmt.Sprintf("0 · %s     1 · %s", tileCountLabel(n[0]), tileCountLabel(n[1])))
	}
	y += 24
	b := box(body.Min.X, y, body.Dx(), ui.CheckboxRowHeight)
	if s != nil {
		theme.DrawCheckbox(s, e.face, b, "Show palette slots", e.colors.overlay)
		ui.Hint(s, b, "Mark background tiles by slot · Blue 0 and gold 1 · Zoom in to see numbers")
	} else if left && e.cursor.In(clip.Intersect(b)) {
		e.colors.overlay = !e.colors.overlay
	}
}

func (e *editor) updateChoices(click bool) {
	p := &e.colors.choices
	if e.Events.Pressed("cancel") || e.Events.Right.Clicked {
		p.open = false
		return
	}
	n := p.menu.VisibleRows(len(e.palettes.Assets))
	p.first = min(max(0, p.first-int(e.Events.WheelY)), len(e.palettes.Assets)-n)
	if click {
		p.open = false
		if row := p.menu.RowAt(e.cursor, n); row >= 0 {
			e.previewPalette(p.slot, e.palettes.Assets[p.first+row].ID)
		}
	}
}

func (e *editor) previewPalette(slot int, id tile.PaletteID) {
	set := e.activeSet()
	i := e.palettes.Index(id)
	if set.PaletteIDs[slot] == id || i < 0 {
		return
	}
	next := e.project.Clone()
	for j, s := range next.Catalog.Sets {
		if s.ID == set.ID {
			next.Catalog.Sets[j].PaletteIDs[slot] = id
			e.sheet.pending = &next
			e.sheet.palettePreview = true
			e.confirmDialog.Request("Change artwork palette?", fmt.Sprintf("%d · %s", slot, e.palettes.Assets[i].Name), "Apply")
			return
		}
	}
}

func (e *editor) drawChoices(s *ebiten.Image) {
	p := &e.colors.choices
	if !p.open {
		return
	}
	current := e.activeSet().PaletteIDs[p.slot]
	for row := range p.menu.VisibleRows(len(e.palettes.Assets)) {
		a := e.palettes.Assets[p.first+row]
		theme.DrawDropdownOption(s, e.face, p.menu, row, a.Name, a.ID == current)
	}
}

// Keep the canvas unobscured while previewing a change to tile colors.
func (e *editor) paletteDialog(l editorLayout) ui.Dialog {
	b := l.inspector.Inset(8)
	b.Max.Y = min(b.Max.Y, b.Min.Y+164)
	d := ui.Dialog{Bounds: b, Body: b.Inset(ui.PanelPadding)}
	d.Cancel = ui.PanelButtonBounds(b, b.Dy()-ui.PanelButtonHeight-ui.PanelPadding, 0, 2, ui.PanelButtonHeight)
	d.Confirm = ui.PanelButtonBounds(b, b.Dy()-ui.PanelButtonHeight-ui.PanelPadding, 1, 2, ui.PanelButtonHeight)
	return d
}

func (e *editor) drawPaletteDialog(screen *ebiten.Image, l editorLayout) {
	d := e.paletteDialog(l)
	rect(screen, l.inspector, theme.Panel)
	rect(screen, d.Bounds, theme.Control)
	for i, label := range []string{e.confirmDialog.Title, e.confirmDialog.Message, "Game slots stay unchanged."} {
		e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y+i*30, d.Body.Dx(), 26), label)
	}
	e.button(screen, d.Cancel, "Cancel", false)
	e.button(screen, d.Confirm, "Apply", true)
	ui.Hint(screen, d.Cancel, "Return to the previous artwork colors")
	ui.Hint(screen, d.Confirm, "Apply the previewed colors to this tile set")
}
