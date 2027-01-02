package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type paletteChoices struct {
	menu        ui.Dropdown
	open        bool
	slot, first int
}

type paletteComparison struct {
	from          string
	before, after [tile.Colors]byte
	sprite        bool
}

type tileColorsLayout struct {
	height, step int
	compact      bool
}

func (e *editor) layoutTileColors(clip image.Rectangle) tileColorsLayout {
	h := 24 + ui.CheckboxRowHeight
	if e.showSlotControls() {
		h += slotCaptionHeight + 36
	}
	if e.palettes == nil {
		return tileColorsLayout{height: h}
	}
	// In short inspectors put the usage counts in the selectors. Both
	// palettes keep the same full width as the Painting swatches.
	step := ui.DropdownTriggerHeight + 2 + tilepreview.PaletteGridHeight + ui.PanelButtonGap
	compact := clip.Dy() < ui.ExpansionHeight(h+2*step, false)
	if compact {
		h -= 24
		step -= 2
	}
	return tileColorsLayout{height: h + 2*step, step: step, compact: compact}
}

// Changing the artwork pair is explicit and never assigns game slots.
func (e *editor) tileColors(s *ebiten.Image, inspector, clip image.Rectangle, panel ui.Expansion, left bool) {
	body := panel.Content
	p := &e.colors.choices
	y := body.Min.Y
	layout := e.layoutTileColors(clip)
	for slot := range 2 {
		if e.palettes == nil {
			break
		}
		trigger := box(body.Min.X, y, body.Dx(), ui.DropdownTriggerHeight)
		menu := ui.NewDropdown(trigger)
		b := menu.Trigger()
		if s != nil {
			name := e.slotLabel(slot)
			if layout.compact {
				name += " · " + tileCountLabel(e.sheet.usage[slot])
			}
			theme.DrawDropdown(s, e.face, menu, name, p.open && p.slot == slot)
			grid := tilepreview.PaletteBounds(body, b.Max.Y+2, inspector.Dx())
			tilepreview.DrawPaletteGrid(s, e.face, grid, e.setPalette(e.activeSet(), slot), slot == 1 && e.spritePreview())
			if !p.open {
				ui.Hint(s, b, fmt.Sprintf("Choose artwork palette %d for this tile set only", slot))
				ui.PlaceHintAbove(s, b, panel.Header.Union(panel.Body).Intersect(clip))
			}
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
		y += layout.step
	}
	if !layout.compact {
		if s != nil {
			n := e.sheet.usage
			e.caption(s, box(body.Min.X, y, body.Dx(), 22), fmt.Sprintf("%s   0 · %s   1 · %s", tileLabels["tile_set_usage"], tileCountLabel(n[0]), tileCountLabel(n[1])))
		}
		y += 24
	}
	b := box(body.Min.X, y, body.Dx(), ui.CheckboxRowHeight)
	if s != nil {
		theme.DrawCheckbox(s, e.face, b, "Show palette slots", e.colors.overlay)
		hint := "Mark background tiles by slot · Blue 0 and gold 1 · Zoom in to see numbers"
		if e.spritePreview() {
			hint = "Slot markers are hidden in Sprite. Switch to Background to see them."
		}
		ui.Hint(s, b, hint)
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
			e.sheet.palettePreview = &paletteComparison{
				from: e.slotLabel(slot), before: e.setPalette(set, slot),
				after: e.palettes.Assets[i].Colors, sprite: slot == 1 && e.spritePreview(),
			}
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
	ui.ResetModalCursor(s)
	ui.Pointer(s, p.menu.Trigger())
	current := e.activeSet().PaletteIDs[p.slot]
	for row := range p.menu.VisibleRows(len(e.palettes.Assets)) {
		a := e.palettes.Assets[p.first+row]
		theme.DrawDropdownOption(s, e.face, p.menu, row, a.Name, a.ID == current)
	}
	// Keep the full option clickable. This is a position cue, not a drag target.
	if bar := p.menu.ScrollIndicator(len(e.palettes.Assets), p.first); !bar.Thumb.Empty() {
		rect(s, bar.Track, theme.Panel)
		rect(s, bar.Thumb, theme.SecondaryText)
	}
}

// Keep the canvas unobscured while previewing a change to tile colors.
func (e *editor) paletteDialog(l editorLayout) ui.Dialog {
	b := l.inspector.Inset(8)
	// Align the captions and actions with the two Import-width grids.
	b.Min.X = l.inspector.Min.X + tilepreview.PaletteScrollGutter/2
	b.Max.X = l.inspector.Max.X - tilepreview.PaletteScrollGutter/2
	b.Max.Y = b.Min.Y + 156 + 2*tilepreview.PaletteGridHeight
	d := ui.Dialog{Bounds: b, Body: b.Inset(ui.PanelPadding)}
	d.Cancel = ui.PanelButtonBounds(b, b.Dy()-ui.PanelButtonHeight-ui.PanelPadding, 0, 2, ui.PanelButtonHeight)
	d.Confirm = ui.PanelButtonBounds(b, b.Dy()-ui.PanelButtonHeight-ui.PanelPadding, 1, 2, ui.PanelButtonHeight)
	return d
}

func (e *editor) drawPaletteDialog(screen *ebiten.Image, l editorLayout) {
	ui.ResetModalCursor(screen)
	d := e.paletteDialog(l)
	rect(screen, l.inspector, theme.Panel)
	rect(screen, d.Bounds, theme.Control)
	change := e.sheet.palettePreview
	x, y, w := d.Body.Min.X, d.Body.Min.Y, d.Body.Dx()
	e.caption(screen, box(x, y, w, 24), e.confirmDialog.Title)
	y += 24
	for i, label := range []string{"Before · " + change.from, "After · " + e.confirmDialog.Message} {
		caption := box(x, y, w, 20)
		e.caption(screen, caption, label)
		ui.Hint(screen, caption, label)
		colors := change.before
		if i == 1 {
			colors = change.after
		}
		grid := tilepreview.PaletteBounds(d.Bounds, caption.Max.Y, l.inspector.Dx())
		tilepreview.DrawPaletteGrid(screen, e.face, grid, colors, change.sprite)
		y = grid.Max.Y + 4
	}
	e.caption(screen, box(x, y, w, 20), "Game slots stay unchanged.")
	e.button(screen, d.Cancel, "Cancel", false)
	e.button(screen, d.Confirm, "Apply", true)
	ui.Hint(screen, d.Cancel, "Return to the previous artwork colors")
	ui.Hint(screen, d.Confirm, "Apply the previewed colors to this tile set")
}
