package tiles

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type tileSection struct {
	id, label string
	collapsed bool
}
type colorPanel struct {
	previews             previewChoices
	bank, compare, whole bool
	alternate            *[tile.Colors]byte
	toggled              [6]bool
	repeat, scroll       int
}

// SetAlternatePalette supplies the second game palette for rendering.
func (v *View) SetAlternatePalette(bank [tile.Colors]byte) { v.colors.alternate = &bank }

func (e *editor) bank(second bool) [tile.Colors]byte {
	if second {
		return e.mapBank(1)
	}
	return e.mapBank(0)
}

// Reference palettes are used only for library comparisons and publication.
func (e *editor) setPalette(set tile.TileSet, slot int) [tile.Colors]byte {
	if choice, ok := e.colors.previews.assets[set.PreviewPaletteIDs[slot]]; ok {
		return choice.colors
	}
	return e.mapBank(slot)
}
func (e *editor) mapBank(slot int) [tile.Colors]byte {
	if slot == 1 && e.colors.alternate != nil {
		return *e.colors.alternate
	}
	return e.project.Palette
}

func (e *editor) palette() [tile.Colors]byte { return e.bank(e.spritePreview() || e.colors.bank) }

func (v *View) OnOpenPalette(open func(slot, ink int)) { v.openPalette = open }

func sectionHeight(id string) int {
	switch id {
	case "preview":
		return 102
	case "colors":
		return 42
	case "palette":
		return 64
	case "selected_slots":
		return 34
	case "references":
		return 2 * (ui.DropdownTriggerHeight + 42)
	default:
		return 52
	}
}

// Both passes use the same clipped, scrollable section geometry.
func (e *editor) inspect(s *ebiten.Image, l editorLayout, left, right bool) {
	p := &e.colors
	r := l.inspector.Inset(8)
	sheetHeight := 0
	if e.sheet != nil {
		// Let ink selection and the two game slots fit before the 1:1 preview.
		available := r.Dy() - 80 - 2*28 - sectionHeight("colors") - sectionHeight("palette")
		if e.visibleSection("selected_slots") {
			available -= 28 + sectionHeight("selected_slots")
		}
		sheetHeight = 80 + min(256, e.art.bounds().Dy(), max(0, available))
		if available < 0 {
			sheetHeight = 60
		}
	}
	slot := e.inkSlot(l)
	count, mask := e.selectedSlots(nil)
	total := sheetHeight
	for i, sec := range tileSections {
		if !e.visibleSection(sec.id) {
			continue
		}
		total += 28
		if sec.collapsed == p.toggled[i] {
			total += sectionHeight(sec.id)
		}
	}
	if generatedTileTransforms.Visible {
		total += 58
	}
	if e.sheet != nil && e.sheet.groupsOpen {
		total = groupHeader + groupRow*(len(e.sheet.layout.Groups)+1)
	}
	if s == nil {
		wheel := e.Events.WheelY
		p.scroll -= int(wheel * 38)
	}
	p.scroll = min(max(0, p.scroll), max(0, total-r.Dy()))
	if s != nil {
		if total > r.Dy() {
			rect(s, box(r.Max.X+3, r.Min.Y+p.scroll*r.Dy()/total, 3, r.Dy()*r.Dy()/total), theme.Accent)
		}
		s = s.SubImage(r).(*ebiten.Image)
	}
	x, y, w := r.Min.X, r.Min.Y-p.scroll, r.Dx()
	hit := func(b image.Rectangle) bool { return e.cursor.In(r) && e.cursor.In(b) }
	button := func(b image.Rectangle, label string, on bool) bool {
		if s != nil && b.Overlaps(r) {
			e.button(s, b, label, on)
		}
		return left && hit(b)
	}
	if e.sheet != nil {
		if e.sheet.groupsOpen {
			e.groupPanel(s, box(x, y, w, total), button)
			return
		}
		e.drawSheetInfo(s, box(x, y, w, sheetHeight), button)
		y += sheetHeight
	}
	for i, sec := range tileSections {
		if !e.visibleSection(sec.id) {
			continue
		}
		closed := sec.collapsed != p.toggled[i]
		head := box(x, y, w, 26)
		if sec.id == "selected_slots" {
			all := box(head.Max.X-86, y, 86, 26)
			head.Max.X = all.Min.X - 4
			if button(all, tileLabels["select_all"], false) {
				e.dispatch("select_all", l)
				return
			}
			ui.Hint(s, all, interaction.Shortcut("tile.editor.select_all").Hint("Select every tile in the set"))
		}
		if left && hit(head) {
			p.toggled[i] = !p.toggled[i]
			return
		}
		if s != nil && head.Overlaps(r) {
			ui.Pointer(s, head)
			ui.SectionHint(s, head, sec.label, closed)
			prefix := "–  "
			if closed {
				prefix = "+  "
			}
			label := sec.label
			if sec.id == "palette" {
				label += " · " + e.slotLabel(slot)
			}
			if sec.id == "selected_slots" {
				label = tileCountLabel(count)
				if count == 0 {
					label = sec.label
				} else if mask == 3 {
					label += " · Mixed"
				}
			}
			if hit(head) {
				rect(s, head, theme.Control)
			}
			e.label(s.SubImage(head).(*ebiten.Image), prefix+label, x+2, y+1, ui.CompactFontSize, theme.SecondaryText)
		}
		y += 28
		if closed {
			continue
		}
		h := sectionHeight(sec.id)
		if !box(x, y, w, h).Overlaps(r) {
			y += h
			continue
		}
		pal := e.mapBank(slot)
		switch sec.id {
		case "preview":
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
					tilepreview.DrawInk(s, box(xx, y, 36, 36), pal[index], e.spritePreview() && index == 0)
					border(s, box(xx, y, 36, 36), 1, theme.Text)
					e.caption(s, box(xx+40, y, 68, 36), fmt.Sprintf("%s %X", []string{"L", "R"}[j], index))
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
				}
			}
		case "palette":
			for j, v := range pal {
				b := box(x+j%8*(w/8), y+j/8*32, w/8-3, 29)
				if hit(b) {
					if left {
						e.selectedColor = byte(j)
					}
					if right {
						e.secondary = byte(j)
					}
				}
				if s == nil {
					continue
				}
				tilepreview.DrawInk(s, b, v, e.spritePreview() && j == 0)
				ui.Pointer(s, b)
				if ui.Hovered(s, b) {
					name := fmt.Sprintf("Ink %X", j)
					if e.spritePreview() && j == 0 {
						name += " · Transparent"
					}
					ui.Hint(s, b, name+" · Left click for primary, right click for secondary")
				}
				if hit(b) {
					border(s, b, 2, theme.Text)
				}
				tag := box(b.Min.X, b.Min.Y, 15, 18)
				rect(s, tag, theme.Canvas)
				e.caption(s, tag, fmt.Sprintf(" %X", j))
				if byte(j) == e.selectedColor {
					rect(s, box(b.Min.X, b.Max.Y-5, b.Dx(), 5), theme.Canvas)
					rect(s, box(b.Min.X+1, b.Max.Y-4, b.Dx()-2, 3), theme.Focus)
				}
				if byte(j) == e.secondary {
					rect(s, box(b.Max.X-5, b.Min.Y, 5, b.Dy()), theme.Canvas)
					rect(s, box(b.Max.X-4, b.Min.Y+1, 3, b.Dy()-2), theme.Caution)
				}
			}
		case "selected_slots":
			e.slotControls(s, box(x, y, w, h), count, mask, button)
		case "references":
			e.referenceControls(s, r, box(x, y, w, h), left, button)
		case "info":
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
		}
		y += h
	}
	if generatedTileTransforms.Visible {
		if s != nil {
			e.caption(s, box(x, y, w, 22), generatedTileTransforms.Label)
		}
		y += 24
		for i, c := range generatedTileTransforms.Controls {
			bounds := box(x+i*w/4, y, w/4-3, 28)
			if s != nil && bounds.Overlaps(r) {
				e.drawTransformButton(s, bounds, c.Transform)
				ui.Hint(s, bounds, c.Label)
			}
			if left && hit(bounds) {
				e.transformTile(c.Transform)
			}
		}
	}
}

func (e *editor) drawTileInspector(s *ebiten.Image, l editorLayout) {
	e.inspect(s, l, false, false)
	e.drawPreviewChoices(s)
}

// SetMapPalettes refreshes the editor from a workspace-owned palette transaction.
func (v *View) SetMapPalettes(primary [tile.Colors]byte, alternate *[tile.Colors]byte) {
	v.colors.alternate = alternate
	if v.project.Palette != primary {
		v.project.Palette = primary
		v.advanceRevision()
	}
}
