package tiles

import (
	"fmt"
	"image"
	"strings"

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

// SetAlternatePalette supplies the map-owned bank for read-only previews.
func (v *View) SetAlternatePalette(bank [tile.Colors]byte) { v.colors.alternate = &bank }

func (e *editor) bank(second bool) [tile.Colors]byte {
	if second {
		return e.setPalette(e.activeSet(), 1)
	}
	return e.setPalette(e.activeSet(), 0)
}

func (e *editor) previewBank(index int, second bool) [tile.Colors]byte {
	slot := 0
	if second {
		slot = 1
	}
	return e.setPalette(e.project.SetForSlot(index), slot)
}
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

func (e *editor) palette() [tile.Colors]byte { return e.bank(e.colors.bank) }

func (e *editor) setColor(value byte) {
	if !e.previewReadOnly() && value < 64 && e.project.Palette[e.selectedColor] != value {
		e.project.Palette[e.selectedColor] = value
		e.markDirty()
	}
}

func sectionHeight(id string) int {
	switch id {
	case "preview":
		return 102
	case "colors":
		return 42
	case "palette":
		return 103 + ui.DropdownTriggerHeight
	case "inspector":
		return 128
	case "master":
		return 160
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
		sheetHeight = 80 + min(256, e.art.bounds().Dy())
	}
	total := sheetHeight
	for i, sec := range tileSections {
		if sec.id == "preview" && e.sheet != nil {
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
		if sec.id == "preview" && e.sheet != nil {
			continue
		}
		closed := sec.collapsed != p.toggled[i]
		head := box(x, y, w, 26)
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
			if e.previewReadOnly() && sec.id == "inspector" {
				label = "Preview color · read only"
			}
			if hit(head) {
				rect(s, head, theme.Control)
			}
			e.label(s, prefix+label, x+2, y+1, ui.CompactFontSize, theme.SecondaryText)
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
		pal := e.palette()
		value := pal[e.selectedColor]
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
				xx := x + j*(w-60)/2
				if s != nil {
					rect(s, box(xx, y, 36, 36), tilepreview.Color(pal[index]))
					border(s, box(xx, y, 36, 36), 1, theme.Text)
					e.caption(s, box(xx+40, y, 68, 36), fmt.Sprintf("%s %X", []string{"L", "R"}[j], index))
				}
			}
			swap := box(x+w-60, y, 60, 36)
			if button(swap, strings.ReplaceAll(tileLabels["swap"], "{swap}", interaction.Shortcut("tile.editor.swap").Primary()), false) {
				e.dispatch("swap", l)
			}
			if ui.Hovered(s, swap) {
				ui.Hint(s, swap, interaction.Shortcut("tile.editor.swap").Hint("Swap primary and secondary inks"))
			}
		case "palette":
			for j, item := range palettesOps {
				alternate := item.id == "alternate"
				label := item.label
				if alternate && p.alternate == nil && e.previewIDs() == [2]string{} {
					label += " " + tileLabels["mirror"]
				}
				if button(box(x+j*w/2, y, w/2-3, 26), label, p.bank == alternate) {
					p.bank = alternate
				}
				e.previewTrigger(s, r, box(x+j*w/2, y+30, w/2-3, ui.DropdownTriggerHeight), j, left)
			}
			for j, v := range pal {
				b := box(x+j%8*(w/8), y+35+ui.DropdownTriggerHeight+j/8*32, w/8-3, 29)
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
				rect(s, b, tilepreview.Color(v))
				ui.Pointer(s, b)
				if ui.Hovered(s, b) {
					ui.Hint(s, b, fmt.Sprintf("Ink %X · Left click for primary, right click for secondary", j))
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
		case "inspector":
			if s != nil {
				c := tilepreview.Color(value)
				rect(s, box(x, y, 38, 38), c)
				e.caption(s, box(x+46, y, w-46, 19), fmt.Sprintf("Index %X    SMS $%02X    #%02X%02X%02X", e.selectedColor, value, c.R, c.G, c.B))
				e.caption(s, box(x+46, y+19, w-46, 19), fmt.Sprintf("RGB   %d, %d, %d", c.R, c.G, c.B))
			}
			for row, item := range channelsOps {
				name := item.label
				j := map[string]int{"red": 0, "green": 1, "blue": 2}[item.id]
				yy := y + 42 + row*28
				if s != nil {
					e.caption(s, box(x, yy, 58, 24), name)
				}
				for k := range 4 {
					b := box(x+60+k*((w-60)/4), yy, (w-60)/4-4, 24)
					if e.previewReadOnly() {
						if s != nil {
							theme.DrawCenteredButton(s, e.face, b, fmt.Sprint(k), ui.ButtonDisabled, 1)
						}
						continue
					}
					if button(b, fmt.Sprint(k), int(value>>(2*j)&3) == k) {
						e.setColor(value&^(3<<(2*j)) | byte(k<<(2*j)))
					}
					if ui.Hovered(s, b) {
						ui.Hint(s, b, fmt.Sprintf("Set %s intensity to %d", name, k))
					}
				}
			}
		case "master":
			for j := range 64 {
				b := box(x+j%8*(w/8), y+j/8*20, w/8-2, 18)
				v := byte((j % 4) + ((j/8)%4)*4 + ((j/4)%2+j/32*2)*16)
				if left && hit(b) {
					e.setColor(v)
				}
				if !e.previewReadOnly() {
					ui.Pointer(s, b)
					if ui.Hovered(s, b) {
						ui.Hint(s, b, fmt.Sprintf("Assign SMS color %02X to the selected ink", v))
					}
				} else if ui.Hovered(s, b) {
					ui.Hint(s, b, fmt.Sprintf("SMS color %02X · Read only", v))
				}
				if s != nil {
					rect(s, b, tilepreview.Color(v))
					if hit(b) || v == value {
						border(s, b, 2, theme.Text)
						border(s, b.Inset(2), 1, theme.Canvas)
					}
				}
			}
		case "info":
			if s != nil {
				var seen [16]bool
				count := 0
				for _, v := range e.project.Tiles[e.selectedTile] {
					if !seen[v] {
						seen[v] = true
						count++
					}
				}
				e.caption(s, box(x, y, w, 22), fmt.Sprintf("#%d   %s", e.tileID(e.selectedTile), e.project.SetForSlot(e.selectedTile).Name))
				e.caption(s, box(x, y+23, w, 22), fmt.Sprintf("8 × 8    %d indexes    32 bytes", count))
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
