package tiles

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
)

type tileSection struct {
	id, label string
	collapsed bool
}
type colorPanel struct {
	choices              paletteChoices
	overlay              bool
	secondaryBank        bool
	bank, compare, whole bool
	alternate            *[tile.Colors]byte
	closed               [len(tileSections)]*bool
	repeat, scroll       int
}

// SetAlternatePalette supplies the second game palette for rendering.
func (v *View) SetAlternatePalette(bank [tile.Colors]byte) { v.colors.alternate = &bank }

func (e *editor) bank(second bool) [tile.Colors]byte {
	if second {
		return e.setPalette(e.activeSet(), 1)
	}
	return e.setPalette(e.activeSet(), 0)
}

func (e *editor) setPalette(set tile.TileSet, slot int) [tile.Colors]byte {
	if e.palettes != nil {
		if i := e.palettes.Index(set.PaletteIDs[slot]); i >= 0 {
			return e.palettes.Assets[i].Colors
		}
	}
	return e.mapBank(slot)
}

func (e *editor) artworkPair(set tile.TileSet) tile.PalettePair {
	return tile.PalettePair{e.setPalette(set, 0), e.setPalette(set, 1)}
}

func (e *editor) mapBank(slot int) [tile.Colors]byte {
	if slot == 1 && e.colors.alternate != nil {
		return *e.colors.alternate
	}
	return e.project.Palette
}

func (e *editor) palette() [tile.Colors]byte { return e.bank(e.spritePreview() || e.colors.bank) }

func (v *View) OnOpenPalette(open func(slot, ink int)) { v.openPalette = open }

func (e *editor) inkLabelHeight() int {
	if e.palettes == nil && e.inkRows() == 1 {
		return 0
	}
	return 22
}

func (e *editor) inkRows() int {
	if e.spritePreview() || e.sheet == nil || e.sheet.usage[0] == 0 || e.sheet.usage[1] == 0 {
		return 1
	}
	return 2
}

const activeColorsHeight = ui.IconOnlyButtonSize + ui.PanelButtonGap

type inspectorLayout struct {
	panels        [len(tileSections)]ui.Expansion
	limit, scroll int
}

func (l inspectorLayout) section(id string) ui.Expansion {
	for i, sec := range tileSections {
		if sec.id == id {
			return l.panels[i]
		}
	}
	return ui.Expansion{}
}

// Keep the Preview header visible in short inspectors without shrinking the stepper.
func inkRowHeight(r image.Rectangle) int {
	if r.Dy() < 300 {
		return 28
	}
	return 32
}

// Use one layout for drawing, hit testing and the group browser's text input.
func (e *editor) inspectorLayout(r image.Rectangle) inspectorLayout {
	var layout inspectorLayout
	var heights [len(tileSections)]int
	total := 0
	for i, sec := range tileSections {
		closed := sec.collapsed
		height := 0
		switch sec.id {
		case "colors":
			height = activeColorsHeight + e.inkRows()*(e.inkLabelHeight()+2*inkRowHeight(r)) + ui.PanelButtonGap + brushStepSize
		case "tile_colors":
			if e.sheet == nil {
				continue
			}
			height = ui.CheckboxRowHeight + 24
			if e.palettes != nil {
				height += 2 * (ui.DropdownTriggerHeight + ui.PanelButtonGap)
			}
			if e.showSlotControls() {
				height += slotCaptionHeight + 36
			}
		case "selection":
			height = 112
			if generatedTileTransforms.Visible {
				height += 58
			}
		case "groups":
			if e.sheet == nil {
				continue
			}
			body := ui.LayoutExpansion(r).Content
			height = groupHeader + groupgrid.PreferredHeight(body.Dx(), body.Dy()-groupHeader) + 4
		case "preview":
			height = 102
			if e.sheet != nil {
				height = min(256, e.art.bounds().Dy()) + 4
				closed = closed || r.Dy() < 440
			}
		}
		if choice := e.colors.closed[i]; choice != nil {
			closed = *choice
		}
		heights[i] = ui.ExpansionHeight(height, closed)
		total += heights[i] + ui.PanelButtonGap
	}
	layout.limit = max(0, total-ui.PanelButtonGap-r.Dy())
	layout.scroll = min(max(0, e.colors.scroll), layout.limit)
	y := r.Min.Y - layout.scroll
	for i, height := range heights {
		if height == 0 {
			continue
		}
		layout.panels[i] = ui.LayoutExpansion(box(r.Min.X, y, r.Dx(), height))
		y += height + ui.PanelButtonGap
	}
	return layout
}

func (e *editor) inspect(s *ebiten.Image, l editorLayout, left, right bool) {
	p := &e.colors
	r := l.inspector.Inset(8)
	slot := e.inkSlot()
	if s == nil {
		p.scroll -= int(e.Events.WheelY * 38)
	}
	layout := e.inspectorLayout(r)
	p.scroll = layout.scroll
	if s != nil {
		if layout.limit > 0 {
			total := layout.limit + r.Dy()
			rect(s, box(r.Max.X+3, r.Min.Y+p.scroll*r.Dy()/total, 3, r.Dy()*r.Dy()/total), theme.Accent)
		}
		// Keep the scroll cue in the bottom inset, clear of panel hit targets.
		if layout.scroll < layout.limit {
			x := r.Min.X + r.Dx()/2
			ui.Hint(s, image.Rect(x-12, r.Max.Y, x+13, l.inspector.Max.Y), "Scroll down to see more controls.")
			for i := 0; i < 5; i++ {
				rect(s, box(x-6+i, r.Max.Y+1+i, 3, 1), theme.Text)
				rect(s, box(x+4-i, r.Max.Y+1+i, 3, 1), theme.Text)
			}
		}
		s = s.SubImage(r).(*ebiten.Image)
	}
	hit := func(b image.Rectangle) bool { return e.cursor.In(r) && e.cursor.In(b) }
	button := func(b image.Rectangle, label string, on bool) bool {
		if s != nil && b.Overlaps(r) {
			e.button(s, b, label, on)
		}
		return left && hit(b)
	}
	for i, sec := range tileSections {
		panel := layout.panels[i]
		if panel.Header.Empty() {
			continue
		}
		if left && hit(panel.Header) {
			closed := !panel.Body.Empty()
			p.closed[i] = &closed
			next := e.inspectorLayout(r)
			p.scroll = next.scroll
			if !closed {
				opened := next.panels[i]
				p.scroll += min(opened.Header.Min.Y-r.Min.Y, max(0, opened.Body.Max.Y-r.Max.Y))
			}
			return
		}
		label := sec.label
		if sec.id == "preview" && e.sheet != nil {
			label += " · 1:1"
		}
		theme.DrawExpansion(s, e.face, panel, label)
		if s != nil && sec.id == "colors" && panel.Body.Empty() && panel.Header.Overlaps(r) {
			e.drawPaintingSummary(s, panel.Header, slot)
		}
		if !panel.Content.Overlaps(r) {
			continue
		}
		x, y, w := panel.Content.Min.X, panel.Content.Min.Y, panel.Content.Dx()
		pal := e.setPalette(e.activeSet(), slot)
		switch sec.id {
		case "groups":
			e.groupPanel(s, panel.Content, button)
		case "preview":
			if e.sheet != nil {
				e.drawSheetPreview(s, panel.Content)
				continue
			}
			n := []int{2, 3, 5}[p.repeat]
			for j, item := range previewOps {
				label := item.label
				selected := false
				switch item.id {
				case "region":
					selected = p.whole
				case "compare":
					selected = p.compare
				case "repeat":
					selected = true
					label = fmt.Sprintf("%d × %d", n, n)
				}
				bounds := box(x+j*w/3, y, w/3-ui.ButtonMargin, 24)
				clicked := button(bounds, label, selected)
				ui.Hint(s, bounds, item.hint)
				if clicked {
					switch item.id {
					case "region":
						p.whole = !p.whole
					case "compare":
						p.compare = !p.compare
					case "repeat":
						p.repeat = (p.repeat + 1) % 3
					}
				}
			}
			if s != nil {
				a := e.region()
				if !p.whole {
					a = artwork{slots: []int{e.selectedTile}, columns: 1}
				}
				for j := range 3 {
					area := box(x+j*w/3, y+28, w/3-3, 70)
					rect(s, area, theme.Canvas)
					scale := max(1, min(area.Dx()/a.bounds().Dx(), area.Dy()/a.bounds().Dy()))
					times := 1
					if j == 0 {
						scale = 1
					}
					if j == 2 {
						times = n
						scale = max(1, scale/n)
						if p.compare {
							pal = e.bank(!p.bank)
						}
					}
					origin := area.Min.Add(area.Size().Sub(a.bounds().Size().Mul(scale * times)).Div(2))
					clip := s.SubImage(area).(*ebiten.Image)
					for row := range times {
						for col := range times {
							base := origin.Add(image.Pt(col*a.bounds().Dx(), row*a.bounds().Dy()).Mul(scale))
							for k, slot := range a.slots {
								pos := base.Add(image.Pt(k%a.columns, k/a.columns).Mul(8 * scale))
								if box(pos.X, pos.Y, 8*scale, 8*scale).Overlaps(area) {
									tilepreview.Draw(clip, pos, scale, e.project.Tiles[slot], pal, false)
								}
							}
						}
					}
				}
			}
		case "colors":
			for j, index := range []byte{e.selectedColor, e.secondary} {
				xx := x + j*(w-2*ui.IconOnlyButtonSize-ui.ButtonMargin)/2
				if s != nil {
					e.drawActiveInk(s, box(xx, y, 36, 36), pal, index, j == 1)
					label := fmt.Sprintf("%s %X", []string{"L", "R"}[j], index)
					if e.inkRows() > 1 {
						bank := slot
						if j == 1 {
							bank = 0
							if p.secondaryBank {
								bank = 1
							}
						}
						label = fmt.Sprintf("%s %d·%X", []string{"L", "R"}[j], bank, index)
					}
					e.caption(s, box(xx+40, y, 56, 36), label)
				}
			}
			const size = ui.IconOnlyButtonSize
			swap := box(x+w-size, y, size, size)
			open := swap.Sub(image.Pt(size+ui.ButtonMargin, 0))
			editable := e.openPalette != nil
			if left && hit(open) && editable {
				e.openPalette(slot, int(e.selectedColor))
				return
			}
			if s != nil && open.Overlaps(r) {
				state := ui.SelectionState(false, hit(open))
				hint := tileLabels["open_palette"] + " · " + e.slotLabel(slot)
				if !editable {
					state = ui.ButtonDisabled
				}
				theme.DrawActionFormat(s, e.face, open, ui.IconOnly, hint, "Palettes", state)
				if ui.Hovered(s, open) {
					ui.Hint(s, open, hint)
					ui.PlaceHintAbove(s, open, panel.Header.Union(panel.Body).Intersect(r))
				}
			}
			const cmd = "tile.editor.swap"
			if left && hit(swap) {
				e.execute(cmd, l)
			}
			if s != nil && swap.Overlaps(r) {
				state := ui.ButtonDefault
				if !e.commands.Enabled(cmd) {
					state = ui.ButtonDisabled
				} else if hit(swap) {
					state = ui.ButtonHovered
				}
				theme.DrawToolbarButton(s, e.face, swap, ui.IconOnly, tileLabels["swap"], state, func(x, y float32, tint color.Color) {
					drawToolIcon(s, "Swap", x, y, tint)
				})
				if ui.Hovered(s, swap) {
					ui.Hint(s, swap, interaction.Shortcut(cmd).Hint(tileLabels["swap"]))
					ui.PlaceHintAbove(s, swap, panel.Header.Union(panel.Body).Intersect(r))
				}
			}
			y += activeColorsHeight
			stride := inkRowHeight(r)
			for row := range e.inkRows() {
				bank := row
				if e.inkRows() == 1 {
					bank = slot
				}
				if s != nil && e.inkLabelHeight() > 0 {
					e.caption(s, box(x, y, w-48, e.inkLabelHeight()), e.slotLabel(bank))
					if e.inkRows() > 1 {
						b := box(x+w-42, y+2, 17, 17)
						tilepreview.DrawInk(s, b, e.setPalette(e.activeSet(), bank)[e.selectedColor], false)
						e.caption(s, box(x+w-20, y, 20, 22), fmt.Sprintf("%X", e.selectedColor))
						ui.Hint(s, b, "Same index in "+e.slotLabel(bank))
					}
				}
				y += e.inkLabelHeight()
				for j, v := range e.setPalette(e.activeSet(), bank) {
					b := box(x+j%8*(w/8), y+j/8*stride, w/8-3, stride-3)
					if hit(b) {
						if left {
							e.selectedColor = byte(j)
							if !e.spritePreview() {
								p.bank = bank == 1
							}
						}
						if right {
							e.secondary = byte(j)
							if !e.spritePreview() {
								p.secondaryBank = bank == 1
							}
						}
					}
					if s == nil {
						continue
					}
					tilepreview.DrawInk(s, b, v, e.spritePreview() && j == 0)
					ui.Pointer(s, b)
					primary := byte(j) == e.selectedColor && bank == slot
					secondary := byte(j) == e.secondary && (e.inkRows() == 1 || p.secondaryBank == (bank == 1))
					if ui.Hovered(s, b) {
						rgb := tilepreview.Color(v)
						name := fmt.Sprintf("%s · Ink %X", e.slotLabel(bank), j)
						switch {
						case primary && secondary:
							name += " (L + R)"
						case primary:
							name += " (L)"
						case secondary:
							name += " (R)"
						}
						name += fmt.Sprintf(" · RGB %d, %d, %d", rgb.R, rgb.G, rgb.B)
						if e.spritePreview() && j == 0 {
							name += " · Transparent"
						}
						ui.Hint(s, b, name+" · Left click for primary, right click for secondary")
						ui.PlaceHintAbove(s, b, panel.Body.Intersect(r))
					}
					if hit(b) {
						border(s, b, 2, theme.Text)
					}
					tag := box(b.Min.X, b.Min.Y, 15, 18)
					rect(s, tag, theme.Canvas)
					e.caption(s, tag, fmt.Sprintf(" %X", j))
					if byte(j) == e.selectedColor && bank != slot {
						border(s, b, 2, theme.Focus)
					}
					if primary {
						rect(s, box(b.Min.X, b.Max.Y-5, b.Dx(), 5), theme.Canvas)
						rect(s, box(b.Min.X+1, b.Max.Y-4, b.Dx()-2, 3), theme.Focus)
					}
					if secondary {
						rect(s, box(b.Max.X-5, b.Min.Y, 5, b.Dy()), theme.Canvas)
						rect(s, box(b.Max.X-4, b.Min.Y+1, 3, b.Dy()-2), theme.Caution)
					}
				}
				y += 2 * stride
			}
			e.brushStepper(s, box(x, y+ui.PanelButtonGap, w, brushStepSize), button)
		case "tile_colors":
			e.tileColors(s, r, panel, left)
			if e.showSlotControls() {
				count, mask := e.selectedSlots(nil)
				e.slotControls(s, box(x, panel.Content.Max.Y-34-slotCaptionHeight, w, 34+slotCaptionHeight), count, mask, button)
			}
		case "selection":
			e.selectionPanel(s, panel.Content, l, button)
		}
	}
}

func (e *editor) selectionPanel(s *ebiten.Image, body image.Rectangle, l editorLayout, button panelButton) {
	x, y, w := body.Min.X, body.Min.Y, body.Dx()
	all := box(body.Max.X-86, y, 86, ui.PanelHeaderHeight)
	if button(all, tileLabels["select_all"], false) {
		e.dispatch("select_all", l)
		return
	}
	ui.Hint(s, all, e.selectAllHint())
	count, mask := e.selectedSlots(nil)
	if s != nil {
		e.caption(s, box(x, y, w-90, 28), e.selectionLabel(count, mask))
		e.caption(s, box(x, y+30, w, 22), sheetLabel("hint"))
	}
	y += 56
	if s != nil {
		var seen [16]bool
		count := 0
		pixels := e.project.Tiles[e.selectedTile]
		name := e.project.SetForSlot(e.selectedTile).Name
		if d := e.sheet; d != nil {
			pixels = d.pixels[d.active]
			name = fmt.Sprintf("Column %d · Row %d", d.active%d.layout.Columns+1, d.active/d.layout.Columns+1)
		}
		for _, v := range pixels {
			if !seen[v] {
				seen[v] = true
				count++
			}
		}
		e.caption(s, box(x, y, w, 22), name)
		e.caption(s, box(x, y+23, w, 22), fmt.Sprintf("8 × 8    %d inks", count))
	}
	y += 52
	if generatedTileTransforms.Visible {
		if s != nil {
			e.caption(s, box(x, y, w, 22), generatedTileTransforms.Label)
		}
		y += 24
		for i, c := range generatedTileTransforms.Controls {
			bounds := box(x+i*w/4, y, w/4-3, 28)
			if s != nil && bounds.Overlaps(s.Bounds()) {
				e.button(s, bounds, "", false)
				center := bounds.Min.Add(bounds.Size().Div(2))
				drawToolIcon(s, c.icon, float32(center.X), float32(center.Y), theme.Text)
				ui.Hint(s, bounds, e.toolbarHint(c, l))
			}
			if s == nil && e.Events.Left.Clicked && e.cursor.In(bounds.Intersect(l.inspector.Inset(8))) {
				e.execute(c.command, l)
			}
		}
	}
}

func (e *editor) drawTileInspector(s *ebiten.Image, l editorLayout) {
	e.inspect(s, l, false, false)
	e.drawChoices(s)
}

// SetMapPalettes refreshes the editor from a workspace-owned palette transaction.
func (v *View) SetMapPalettes(primary [tile.Colors]byte, alternate *[tile.Colors]byte) {
	v.colors.alternate = alternate
	if v.project.Palette != primary {
		v.project.Palette = primary
		v.advanceRevision()
	}
}

func (e *editor) selectAllHint() string {
	size := selectionDimensions(e.region().bounds().Size(), e.selectAllStep())
	return interaction.Shortcut("tile.editor.select_all").Hint(tileLabels["select_all"] + " " + size)
}

func selectionDimensions(size image.Point, step int) string {
	if step == tile.Side {
		return fmt.Sprintf("%d × %d tiles", size.X/tile.Side, size.Y/tile.Side)
	}
	return fmt.Sprintf("%d × %d pixels", size.X, size.Y)
}

func (e *editor) selectionLabel(count, mask int) string {
	if e.art.selection.Empty() {
		return "No selection"
	}
	size := e.art.selection.Size()
	if e.art.step == tile.Side {
		label := tileCountLabel(count)
		if e.art.mask == nil {
			label = selectionDimensions(size, e.art.step)
		}
		if mask == 3 {
			label += " · Mixed"
		}
		return label
	}
	if e.art.mask != nil {
		return fmt.Sprintf("%d pixels", len(e.art.mask))
	}
	return selectionDimensions(size, e.art.step)
}

const brushStepSize = 32

func (e *editor) drawActiveInk(s *ebiten.Image, bounds image.Rectangle, palette [tile.Colors]byte, index byte, secondary bool) {
	if secondary {
		palette = e.bank(e.spritePreview() || e.colors.secondaryBank)
	}
	tilepreview.DrawInk(s, bounds, palette[index], e.spritePreview() && index == 0)
	border(s, bounds, 1, theme.Text)
}

func (e *editor) brushWidthLabel() string {
	return strconv.Itoa(max(1, e.brushSize)) + " px"
}

func (e *editor) drawPaintingSummary(s *ebiten.Image, head image.Rectangle, slot int) {
	const swatch = 16
	width := box(head.Max.X-ui.PanelButtonGap-32, head.Min.Y, 32, head.Dy())
	e.caption(s, width, e.brushWidthLabel())
	right := box(width.Min.X-ui.PanelButtonGap-swatch, head.Min.Y+(head.Dy()-swatch)/2, swatch, swatch)
	left := right.Sub(image.Pt(swatch+ui.PanelButtonGap, 0))
	pal := e.setPalette(e.activeSet(), slot)
	e.drawActiveInk(s, left, pal, e.selectedColor, false)
	e.drawActiveInk(s, right, pal, e.secondary, true)
}

func (e *editor) brushStepper(s *ebiten.Image, row image.Rectangle, button func(image.Rectangle, string, bool) bool) {
	size := max(1, e.brushSize)
	plus := box(row.Max.X-brushStepSize, row.Min.Y, brushStepSize, brushStepSize)
	minus := plus.Sub(image.Pt(brushStepSize+64, 0))
	if s != nil {
		e.caption(s, row, tileLabels["brush_size"])
		value := box(minus.Max.X+16, row.Min.Y, 48, brushStepSize)
		e.caption(s, value, e.brushWidthLabel())
		ui.Hint(s, row, strings.ReplaceAll(tileLabels["brush_size_hint"], "{size}", strconv.Itoa(size)))
	}
	step := func(b image.Rectangle, label, hint, limitHint string, next int) {
		if next < 1 || next > tile.Side {
			hint = limitHint
			if s != nil {
				theme.DrawCenteredButton(s, e.face, b, label, ui.ButtonDisabled, 1)
			}
		} else if button(b, label, false) {
			e.brushSize = next
		}
		ui.Hint(s, b, tileLabels[hint])
	}
	step(minus, "−", "brush_smaller", "brush_minimum", size-1)
	step(plus, "+", "brush_larger", "brush_maximum", size+1)
}
