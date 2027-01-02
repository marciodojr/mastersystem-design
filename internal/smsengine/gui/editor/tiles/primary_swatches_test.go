package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestPrimarySwatches(t *testing.T) {
	testSwatches(t, false)
}

func TestSecondarySwatches(t *testing.T) {
	testSwatches(t, true)
}

func testSwatches(t *testing.T, right bool) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newTwoBankSwatchView(t, size)
			v.selectedColor, v.secondary = 10, 10
			v.colors.bank = true
			v.colors.secondaryBank = true
			send := func(pt image.Point, button interaction.Button) {
				t.Helper()
				if right {
					v.Events = interaction.Input{Right: button}
				} else {
					v.Events = interaction.Input{Left: button}
				}
				if err := v.UpdateAt(pt.X, pt.Y); err != nil {
					t.Fatal(err)
				}
			}
			for _, sprite := range []bool{false, true} {
				v.SetSpritePreview(sprite)
				layout := v.layout()
				clip := layout.inspector.Inset(8)
				body := v.inspectorLayout(clip).section("colors").Content
				rows := 2
				if sprite {
					rows = 1
				}
				for row := range rows {
					bank := row
					if sprite {
						bank = 1
					}
					cell := image.Pt(tile.Side*bank, 0)
					target := layout.content.Bounds.Min.Add(layout.inset.Add(cell).Mul(layout.pixelSize))
					target = target.Add(image.Pt(layout.pixelSize/2, layout.pixelSize/2))
					top := activeColorsHeight + row*(tilepreview.PaletteGridHeight+v.inkLabelHeight()) + v.inkLabelHeight()
					grid := tilepreview.PaletteBounds(body, body.Min.Y+top, layout.inspector.Dx())
					// Start at 1 and finish at 0 so even zero must replace a painted pixel.
					for i := 1; i <= tile.Colors; i++ {
						ink := i % tile.Colors
						pos := tilepreview.PaletteCell(grid, ink).Min.Add(image.Pt(8, 8))
						before, rev := v.CaptureHistory(), v.EditRevision()
						for range 2 {
							send(pos, interaction.Button{Clicked: true, Down: true})
							send(pos, interaction.Button{Down: true})
							send(pos, interaction.Button{})
						}
						picked, other := v.selectedColor, v.secondary
						pickedBank, otherBank := v.colors.bank, v.colors.secondaryBank
						if right {
							picked, other = other, picked
							pickedBank, otherBank = otherBank, pickedBank
						}
						if picked != byte(ink) || pickedBank != (bank == 1) || other != 10 || !otherBank {
							t.Fatalf("sprite=%t slot=%d ink=%X: picked %X (bank1=%t), other %X (bank1=%t)", sprite, bank, ink, picked, pickedBank, other, otherBank)
						}
						if !reflect.DeepEqual(before, v.CaptureHistory()) || rev != v.EditRevision() {
							t.Fatal("swatch changed drawing history")
						}
						send(target, interaction.Button{Clicked: true, Down: true})
						if !v.gesture.Active() || v.stroke.right != right || v.stroke.ink != byte(ink) || v.stroke.bank != bank {
							t.Fatalf("slot %d: press did not start a stroke with ink %X", bank, ink)
						}
						send(target, interaction.Button{})
						if v.gesture.Active() || v.EditRevision() != rev+1 {
							t.Fatalf("slot %d: release did not commit one stroke for ink %X", bank, ink)
						}
						if got := v.sheet.pixels[bank][0]; got != byte(ink) {
							t.Fatalf("slot %d: painted %X, want %X", bank, got, ink)
						}
					}
				}
			}
		})
	}
}

func newTwoBankSwatchView(t *testing.T, size image.Point) *View {
	t.Helper()
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Study", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithSheetPalette(id, []int{1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Dispose)
	catalog := projectassets.NewPalettes(p.Palette)
	catalog.Slots[1], err = catalog.Add("Meadow", [tile.Colors]byte{2: 12})
	if err != nil {
		t.Fatal(err)
	}
	v.SetPalettes(catalog)
	v.RevealImportedSet(id)
	v.Layout(size.X, size.Y)
	v.tool = "pencil"

	return v
}

func TestSwapSameIndexAcrossBanks(t *testing.T) {
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newTwoBankSwatchView(t, size)
			v.selectedColor, v.secondary = 2, 2
			v.colors.bank, v.colors.secondaryBank = false, true
			l := v.layout()
			body := v.inspectorLayout(l.inspector.Inset(8)).section("colors").Content
			v.cursor = image.Pt(body.Max.X-ui.IconOnlyButtonSize/2, body.Min.Y+ui.IconOnlyButtonSize/2)
			before, rev := v.CaptureHistory(), v.EditRevision()
			check := func(primaryBank, secondaryBank bool) {
				t.Helper()
				if v.colors.bank != primaryBank || v.colors.secondaryBank != secondaryBank {
					t.Fatalf("bank flags after swap: primary=%t secondary=%t", v.colors.bank, v.colors.secondaryBank)
				}
				if v.selectedColor != 2 || v.secondary != 2 {
					t.Fatalf("swap changed indices to %X and %X", v.selectedColor, v.secondary)
				}
				if v.EditRevision() != rev || !reflect.DeepEqual(before, v.CaptureHistory()) {
					t.Fatal("swap changed drawing history")
				}
			}
			for range 10 {
				v.inspect(nil, l, true, false)
				check(true, false)
				if !v.toolbarShortcut(l, pressed("tile.editor.swap")) {
					t.Fatal("X did not trigger Swap")
				}
				check(false, true)
			}
		})
	}
}
