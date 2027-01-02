package tiles

import (
	"fmt"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestOpenSelectedArtworkPalette(t *testing.T) {
	e := commandView(t)
	v := &View{e}
	defer v.Dispose()
	l := e.layout()
	panel := l.inspector.Inset(8)
	e.cursor = image.Pt(panel.Max.X-ui.IconOnlyButtonSize*3/2-ui.ButtonMargin, panel.Min.Y+ui.PanelHeaderHeight+ui.PanelPadding+ui.IconOnlyButtonSize/2)
	var opened []int
	v.OnOpenPalette(func(slot, ink int) { opened = append(opened, slot, ink) })
	e.selectedColor = 9
	e.colors.bank = true
	e.inspect(nil, l, true, false)
	e.colors.bank = false
	e.inspect(nil, l, true, false)
	if !reflect.DeepEqual(opened, []int{1, 9, 0, 9}) {
		t.Fatal(opened)
	}
}

func TestMixedSheetBrushAndFill(t *testing.T) {
	p := tile.NewProject()
	p.Palette = [16]byte{3: 3, 4: 48}
	id, err := p.SizeSheet(0, "Mixed", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithSheetPalette(id, []int{1, 2}, 1)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.EditSheet(id, []tile.Tile{{1}, {1}, {}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	catalog := projectassets.NewPalettes(p.Palette)
	alt := [16]byte{7: 3}
	catalog.Slots[1], _ = catalog.Add("Other", alt)
	v.SetPalettes(catalog)
	v.RevealImportedSet(id)
	v.locateCell(1)
	if v.inkSlot() != 0 || v.inkRows() != 2 {
		t.Fatal("moving to a different tile switched inks")
	}
	before := v.CaptureHistory()
	if v.sheet.usage != [2]int{1, 2} {
		t.Fatal(v.sheet.usage)
	}
	v.selectedColor = 3
	for i, want := range []string{"Ink 3 matches", "Ink 3 → 7", "Ink 3 uses slot 0"} {
		if got, color, ok := v.brushFeedback(image.Pt(i*8, 0)); !ok || got != want || color != 3 {
			t.Fatal(i, got, color, ok)
		}
	}
	v.selectedColor = 4
	if _, _, ok := v.brushFeedback(image.Pt(8, 0)); ok || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("hover accepted an unavailable ink or changed artwork")
	}
	v.brushSize = 2
	if _, _, ok := v.brushFeedback(image.Pt(7, 0)); ok {
		t.Fatal("wide tip crosses into incompatible tile")
	}
	v.art.selection = image.Rect(0, 0, 8, 8)
	if _, _, ok := v.brushFeedback(image.Pt(7, 0)); !ok {
		t.Fatal("excluded neighbor must not block the tip")
	}
	v.art.selection = image.Rectangle{}
	v.brushSize = 1
	v.startStroke(image.Pt(7, 0), false)
	v.dragStroke(image.Pt(10, 0))
	v.gesture.Release()
	if !v.failed || !reflect.DeepEqual(before, v.CaptureHistory()) || v.EditRevision() != 0 || v.sheet.pixels[0][7] != 0 {
		t.Fatal("conflicting stroke left partial changes")
	}
	v.selectedColor = 3
	v.startStroke(image.Pt(7, 0), false)
	v.dragStroke(image.Pt(16, 0))
	v.gesture.Release()
	if v.sheet.pixels[0][7] != 3 || v.sheet.pixels[1][0] != 7 || v.sheet.layout.Cells[1].Palette != 1 || v.sheet.pixels[2][0] != 3 || v.sheet.layout.Cells[2].Palette != 0 || v.EditRevision() != 1 {
		t.Fatal("wrong mixed-bank stroke", v.sheet.layout.Cells, v.sheet.pixels)
	}
	v.RestoreHistory(before)
	v.art.selection = image.Rect(7, 0, 17, 1)
	v.selectedColor = 4
	v.applyPixels("fill")
	if v.sheet.pixels[0][7] != 0 || v.sheet.pixels[1][0] != 1 {
		t.Fatal("partial fill after a conflict")
	}
	if v.status != "Fill cancelled at tile (1, 0). Pick a color in both palettes." {
		t.Fatal(v.status)
	}
	v.selectedColor = 3
	v.applyPixels("fill")
	if v.sheet.pixels[1][0] != 7 || v.sheet.layout.Cells[2].Palette != 0 {
		t.Fatal("fill did not follow brush rules")
	}
	v.previewPalette(0, catalog.Slots[1])
	if v.sheetPalette(0) != alt || v.activeSet().PaletteIDs[0] != 1 {
		t.Fatal("missing non-destructive preview")
	}
	v.CancelGesture()
	if v.sheetPalette(0) != p.Palette || v.confirmDialog.Open {
		t.Fatal("cancel")
	}
}

func TestSingleBankFollowsAssignmentAndUndo(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Single", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.RevealImportedSet(id)
	v.tool = "select_tiles"
	v.dispatch("select_all", v.layout())
	before := v.CaptureHistory()
	v.applySlot(1)
	v.SetAlternatePalette([16]byte{1: 42})
	if v.inkRows() != 1 || v.inkSlot() != 1 || !v.colors.secondaryBank || v.sheet.usage != [2]int{0, 2} {
		t.Fatal("one occupied slot must drive both mouse inks", v.sheet.usage)
	}
	v.RestoreHistory(before)
	if v.inkRows() != 1 || v.inkSlot() != 0 || v.colors.secondaryBank || v.sheet.usage != [2]int{2, 0} {
		t.Fatal("undo left the wrong palette visible")
	}
}

func paletteDropdownInput(t *testing.T, v *View, slot int) (image.Point, func(image.Point)) {
	t.Helper()
	click := func(pt image.Point) {
		t.Helper()
		v.Events = interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
		if err := v.UpdateAt(pt.X, pt.Y); err != nil {
			t.Fatal(err)
		}
	}
	panel := func(name string) ui.Expansion { return v.inspectorLayout(v.layout().inspector.Inset(8)).section(name) }
	click(panel("colors").Header.Min.Add(image.Pt(12, 12)))
	click(panel("tile_colors").Header.Min.Add(image.Pt(12, 12)))
	step := v.layoutTileColors(v.layout().inspector.Inset(8)).step
	return panel("tile_colors").Content.Min.Add(image.Pt(10, 10+slot*step)), click
}

func TestArtworkPaletteIsolation(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		for slot := range 2 {
			t.Run(fmt.Sprintf("%v/slot%d", size, slot), func(t *testing.T) {
				p := tile.NewProject()
				id, err := p.SizeSheet(0, "Study", 2, 1, 0)
				if err != nil {
					t.Fatal(err)
				}
				p, err = p.WithSheetPalette(id, []int{1}, 1)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = p.SizeSheet(0, "Neighbor", 2, 1, 0); err != nil {
					t.Fatal(err)
				}
				v, err := NewEmbedded(p, t.TempDir(), nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(v.Dispose)
				catalog := projectassets.NewPalettes(p.Palette)
				sun := [tile.Colors]byte{2: 15}
				target, err := catalog.Add("Sun", sun)
				if err != nil {
					t.Fatal(err)
				}
				v.SetPalettes(catalog)
				v.RevealImportedSet(id)
				v.Layout(size.X, size.Y)
				before, assets, rev := v.project.Clone(), catalog.Clone(), v.EditRevision()
				trigger, click := paletteDropdownInput(t, v, slot)
				choose := func() {
					t.Helper()
					click(trigger)
					if !v.colors.choices.open || v.colors.choices.slot != slot {
						t.Fatal("wrong dropdown")
					}
					click(v.colors.choices.menu.Row(1).Min.Add(image.Pt(10, 10)))
				}
				choose()
				if !v.confirmDialog.Open || v.sheetPalette(slot) != sun || v.sheetPalette(1-slot) != p.Palette || !reflect.DeepEqual(v.project, before) || !reflect.DeepEqual(*catalog, assets) {
					t.Fatal("preview leaked outside the selected slot")
				}
				if c := v.sheet.palettePreview; c == nil || c.before != p.Palette || c.after != sun || c.from != v.slotLabel(slot) {
					t.Fatal("confirmation did not compare the current and proposed artwork colors")
				}
				click(v.paletteDialog(v.layout()).Cancel.Min.Add(image.Pt(8, 8)))
				if v.sheet.pending != nil || v.sheet.palettePreview != nil || v.EditRevision() != rev || !reflect.DeepEqual(v.project, before) || !reflect.DeepEqual(*catalog, assets) {
					t.Fatal("cancel changed project or palettes")
				}
				choose()
				click(v.paletteDialog(v.layout()).Confirm.Min.Add(image.Pt(8, 8)))
				choose()
				want := before.Clone()
				for i, set := range want.Catalog.Sets {
					if set.ID == id {
						want.Catalog.Sets[i].PaletteIDs[slot] = target
					}
				}
				if v.confirmDialog.Open || v.sheet.pending != nil || v.EditRevision() != rev+1 || !reflect.DeepEqual(v.project, want) || !reflect.DeepEqual(*catalog, assets) {
					t.Fatal("expected one edit confined to the active set and slot")
				}
			})
		}
	}
}

func TestLongArtworkPaletteDropdown(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		for slot := range 2 {
			t.Run(fmt.Sprintf("%v/slot%d", size, slot), func(t *testing.T) {
				v := newTwoBankSwatchView(t, size)
				catalog := v.palettes.Clone()
				for i := range 10 {
					if _, err := catalog.Add(fmt.Sprintf("Extra %d", i), [tile.Colors]byte{2: byte(i + 17)}); err != nil {
						t.Fatal(err)
					}
				}
				v.SetPalettes(&catalog)
				before := catalog.Clone()
				count := len(catalog.Assets)
				last := catalog.Assets[count-1]
				other, original := v.ArtworkPalette(1-slot), v.ArtworkPalette(slot)
				trigger, click := paletteDropdownInput(t, v, slot)
				click(trigger)
				choices := &v.colors.choices
				rows := choices.menu.VisibleRows(count)
				if !choices.open || choices.slot != slot || rows >= count || choices.first != 0 {
					t.Fatal("expected a scrolling list at the first option")
				}
				end := choices.menu.Row(rows - 1).Min.Add(image.Pt(10, 10))
				scroll := func(delta float64, want int) {
					t.Helper()
					v.Events = interaction.Input{WheelY: delta}
					if err := v.UpdateAt(end.X, end.Y); err != nil {
						t.Fatal(err)
					}
					if choices.first != want {
						t.Fatalf("first visible index %d, want %d", choices.first, want)
					}
				}
				for _, apply := range []bool{false, true} {
					scroll(-float64(count+1), count-rows)
					click(end)
					if !v.confirmDialog.Open || v.sheetPalette(slot) != last.Colors || v.ArtworkPalette(slot) != original {
						t.Fatal("last option did not preview independently")
					}
					dialog := v.paletteDialog(v.layout())
					if apply {
						click(dialog.Confirm.Min.Add(image.Pt(8, 8)))
					} else {
						click(dialog.Cancel.Min.Add(image.Pt(8, 8)))
						if v.sheet.pending != nil || v.ArtworkPalette(slot) != original {
							t.Fatal("cancel kept the preview")
						}
					}
					click(trigger)
				}
				if !choices.open || choices.first != count-rows || v.ArtworkPalette(slot) != last.ID {
					t.Fatal("reopened list did not reveal the applied palette")
				}
				scroll(float64(count+1), 0)
				if v.ArtworkPalette(1-slot) != other || !reflect.DeepEqual(catalog, before) {
					t.Fatal("changed other artwork slot or game palette catalog")
				}
			})
		}
	}
}

func TestPaletteScrollIndicator(t *testing.T) {
	menu := ui.NewDropdown(image.Rect(10, 200, 200, 236)).WithRowLimit(4)
	for _, above := range []bool{false, true} {
		p := paletteChoices{menu: menu}
		if above {
			p.menu = menu.Above()
		}
		for _, count := range []int{0, 3, 4} {
			if !p.menu.ScrollIndicator(count, p.first).Thumb.Empty() {
				t.Fatalf("indicator for %d options that fit", count)
			}
		}
		for _, offset := range []int{0, 4, 8} {
			p.first = offset
			bar := p.menu.ScrollIndicator(12, p.first)
			if bar.Thumb.Empty() || !bar.Thumb.In(bar.Track) {
				t.Fatal("indicator outside track", bar)
			}
			top, bottom := bar.Thumb.Min.Y == bar.Track.Min.Y, bar.Thumb.Max.Y == bar.Track.Max.Y
			if above {
				top, bottom = bottom, top
			}
			if top != (offset == 0) || bottom != (offset == 8) {
				t.Fatalf("wrong indicator position above=%t offset=%d: %+v", above, offset, bar)
			}
		}
	}
}

func TestShowPaletteSlots(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newTwoBankSwatchView(t, size)
			defer v.Dispose()
			_, click := paletteDropdownInput(t, v, 0)
			body := v.inspectorLayout(v.layout().inspector.Inset(8)).section("tile_colors").Content
			checkbox := body.Min.Add(image.Pt(10, body.Dy()-ui.CheckboxRowHeight/2))
			label := checkbox.Add(image.Pt(80, 0))
			before, rev := v.CaptureHistory(), v.EditRevision()
			toggle := func(p image.Point, want bool) {
				t.Helper()
				click(p)
				for _, down := range []bool{true, false} {
					v.Events = interaction.Input{Left: interaction.Button{Down: down}}
					if err := v.UpdateAt(p.X, p.Y); err != nil {
						t.Fatal(err)
					}
					if v.colors.overlay != want {
						t.Fatalf("at %v with down=%v, overlay=%v, want %v", p, down, v.colors.overlay, want)
					}
					if v.EditRevision() != rev || !reflect.DeepEqual(before, v.CaptureHistory()) {
						t.Fatal("overlay changed drawing history")
					}
				}
			}
			check := func(low, high slotMarkerMode) {
				t.Helper()
				if a, b := v.slotMarkers(2), v.slotMarkers(3); a != low || b != high {
					t.Fatalf("markers at 2× and 3× = %v, %v, want %v, %v", a, b, low, high)
				}
			}
			check(slotMarkerHidden, slotMarkerHidden)
			toggle(checkbox, true)
			check(slotMarkerCompact, slotMarkerNumbered)
			v.SetSpritePreview(true)
			check(slotMarkerHidden, slotMarkerHidden)
			toggle(label, false)
			toggle(checkbox, true)
			check(slotMarkerHidden, slotMarkerHidden)
			v.SetSpritePreview(false)
			check(slotMarkerCompact, slotMarkerNumbered)
			toggle(label, false)
			check(slotMarkerHidden, slotMarkerHidden)
		})
	}
}

func TestQuickStrokeAcrossMirroredPalettes(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			v, send := newSheetZoomView(t, size)
			v.project.Tiles[0][29] = 4
			v.project.Palette[3] = 63
			v.project.Palette[4] = 2
			v.project.Palette[5] = 12
			cells := v.project.Catalog.Sheets[0].Cells
			cells[1].Palette, cells[2].Palette = 1, 1
			catalog := projectassets.NewPalettes(v.project.Palette)
			var err error
			catalog.Slots[1], err = catalog.Add("Other", [tile.Colors]byte{7: 63, 4: 2})
			if err != nil {
				t.Fatal(err)
			}
			v.SetPalettes(catalog)
			v.RevealImportedSet(1)
			l := v.layout()
			at := func(x int) image.Point {
				return l.content.Bounds.Min.Add(l.inset.Add(image.Pt(x, 3)).Mul(l.pixelSize)).Add(image.Pt(l.pixelSize/2, l.pixelSize/2))
			}
			// The release is the first sample on the other side of the seam.
			stroke := func(from, to int) {
				send(at(from), interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				send(at(to), interaction.Input{})
			}
			before := v.CaptureHistory()
			rev := v.EditRevision()
			calls := 0
			v.OnTilesChanged(func(projectassets.TileChange) { calls++ })
			v.selectedColor = 5
			stroke(6, 17)
			if !v.failed || v.status != "Stroke cancelled at tile (1, 0). Pick a color in both palettes." || calls != 0 || v.EditRevision() != rev || !reflect.DeepEqual(before, v.CaptureHistory()) {
				t.Fatal("expected rollback at the first incompatible tile", v.status)
			}

			v.selectedColor = 3
			stroke(6, 10)
			after := v.CaptureHistory()
			if calls != 1 || v.EditRevision() != rev+1 || v.confirmDialog.Open || v.failed {
				t.Fatal("expected one successful edit", calls, v.status)
			}
			want, err := before.Project.SheetPixels(1)
			if err != nil {
				t.Fatal(err)
			}
			want[0][30], want[0][31] = 3, 3
			want[1][24], want[1][25], want[1][26] = 7, 7, 7
			got, err := after.Project.SheetPixels(1)
			if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(v.sheet.pixels, want) {
				t.Fatal("wrong displayed pixels", err)
			}
			sheet := after.Project.Catalog.Sheets[0]
			if len(sheet.Stored) != 2 || sheet.Cells[0].TileID == sheet.Cells[1].TileID ||
				sheet.Cells[0].TileID == 1 || sheet.Cells[1].TileID == 1 || sheet.Cells[2] != cells[2] ||
				sheet.Cells[1].Transform != tile.FlipHorizontal || sheet.Cells[1].Palette != 1 ||
				!reflect.DeepEqual(before.Project.Tiles, after.Project.Tiles) || !reflect.DeepEqual(before.Project.Catalog.Slots, after.Project.Catalog.Slots) {
				t.Fatal("expected two private references, original orientation and unchanged slots")
			}
			status := v.status
			stroke(10, 6)
			if calls != 1 || v.EditRevision() != rev+1 || v.status != status || !reflect.DeepEqual(after, v.CaptureHistory()) {
				t.Fatal("reverse retrace published another edit")
			}

			// Cancel a second stroke while the first edit is still unsaved.
			hold := interaction.Input{Left: interaction.Button{Down: true}}
			send(at(4), interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
			send(at(12), hold)
			if v.sheet.pixels[0][28] != 3 || v.sheet.pixels[1][28] != 7 {
				t.Fatal("expected a preview in both palettes")
			}
			send(at(12), interaction.Input{Left: hold.Left, Keys: []string{"Escape"}})
			if v.failed || v.status != "Stroke cancelled" || !reflect.DeepEqual(v.sheet.pixels, want) {
				t.Fatal("Escape did not restore the earlier stroke", v.status)
			}
			send(at(14), hold)
			send(at(14), interaction.Input{})
			if !v.HasUnsavedChanges() || calls != 1 || v.EditRevision() != rev+1 ||
				!reflect.DeepEqual(after, v.CaptureHistory()) || !reflect.DeepEqual(v.sheet.pixels, want) {
				t.Fatal("cancelled stroke changed the unsaved sheet or published an edit")
			}
		})
	}
}
