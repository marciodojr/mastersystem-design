package tiles

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"os/exec"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Image readback needs a running Ebitengine loop on the main thread.
// Isolate that loop so ordinary editor tests never open a game window.
const renderTestEnv = "SMSENGINE_TEST_TILE_RENDER"

type renderTestGame struct {
	tests *testing.M
	code  int
}

func (g *renderTestGame) Update() error {
	g.code = g.tests.Run()
	return ebiten.Termination
}
func (*renderTestGame) Draw(*ebiten.Image)         {}
func (*renderTestGame) Layout(int, int) (int, int) { return 1, 1 }

func TestMain(m *testing.M) {
	if os.Getenv(renderTestEnv) != "1" {
		m.Run()
		return
	}
	g := &renderTestGame{tests: m, code: 1}
	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
	os.Exit(g.code)
}

func TestSheetPreviewRendering(t *testing.T) {
	if os.Getenv(renderTestEnv) != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), renderTestEnv+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("render test: %v\n%s", err, output)
		}
		return
	}
	v := newMirroredSheetView(t)
	v.project.Palette = [tile.Colors]byte{0, 63, 48}
	alt := [tile.Colors]byte{15, 12, 3}
	v.SetAlternatePalette(alt)
	v.project.Catalog.Sheets[0].Cells[1].Palette = 1
	for i := range v.project.Tiles[0] {
		if i%8 >= 4 {
			v.project.Tiles[0][i] = 2
		}
	}
	v.reloadSheet()
	v.selectedColor, v.secondary = 1, 0
	w, h := v.Layout(1160, 820)
	screen := ebiten.NewImage(w, h)
	defer screen.Deallocate()
	pixels := image.NewRGBA(screen.Bounds())
	l := v.layout()
	for _, sprite := range []bool{false, true, false} {
		v.SetSpritePreview(sprite)
		screen.Clear()
		v.inspect(screen, l, false, false)
		screen.ReadPixels(pixels.Pix)
		panels := v.inspectorLayout(l.inspector.Inset(8))
		preview := panels.section("preview").Content
		origin := preview.Min.Add(preview.Size().Sub(image.Pt(24, 8)).Div(2))
		check := func(pt image.Point, want color.RGBA) {
			t.Helper()
			if got := pixels.RGBAAt(pt.X, pt.Y); got != want {
				t.Fatalf("sprite=%v at %v: got %v, want %v", sprite, pt, got, want)
			}
		}
		for y := 0; y < 8; y++ {
			for x := 0; x < 24; x++ {
				palette := v.project.Palette
				middle := x >= 8 && x < 16
				if middle || sprite {
					palette = alt
				}
				ink := 0
				if (x%8 >= 4) != middle {
					ink = 2
				}
				want := tilepreview.Color(palette[ink])
				if sprite && ink == 0 {
					want = tilepreview.CheckerColor(x, y, 4)
				}
				check(origin.Add(image.Pt(x, y)), want)
			}
		}
		inks := panels.section("colors").Content
		secondary := inks.Min.Add(image.Pt((inks.Dx()-2*ui.IconOnlyButtonSize-ui.ButtonMargin)/2, 0))
		if sprite {
			check(inks.Min.Add(image.Pt(3, 3)), tilepreview.Color(alt[1]))
			check(secondary.Add(image.Pt(3, 3)), tilepreview.CheckerColor(3, 3, 6))
			check(secondary.Add(image.Pt(9, 3)), tilepreview.CheckerColor(9, 3, 6))
		} else {
			check(inks.Min.Add(image.Pt(3, 3)), tilepreview.Color(63))
			check(secondary.Add(image.Pt(3, 3)), tilepreview.Color(0))
		}
	}

	t.Run("slot preview preserves the proposed colors", func(t *testing.T) {
		v.art.selection, v.art.step = image.Rect(0, 0, 8, 8), 8
		v.colors.overlay = true
		v.applySlot(1)
		if v.sheet.palettePreview == nil || v.slotMarkers(4) != slotMarkerHidden {
			t.Fatal("preview should hide the saved slot markers")
		}
		v.drawTileCanvas(screen, l)
		screen.ReadPixels(pixels.Pix)
		origin := l.content.Bounds.Min.Add(l.inset.Mul(l.pixelSize))
		at := origin.Add(image.Pt(2, 2).Mul(l.pixelSize))
		if got, want := pixels.RGBAAt(at.X, at.Y), tilepreview.Color(alt[0]); got != want {
			t.Fatalf("preview ink 0 at %v: got %v, want %v without a selection tint", at, got, want)
		}
		v.CancelGesture()
		if v.slotMarkers(4) != slotMarkerNumbered || v.sheetPalette(0) != v.project.Palette {
			t.Fatal("cancel did not restore slot markers and artwork colors")
		}
		v.colors.overlay = false
	})

	t.Run("pending offset crop", func(t *testing.T) {
		// Keeping cells 1 and 2 would shift palette 1 to position 0. Until
		// confirmation both renderers must still use the three original cells.
		v.art.selection = image.Rect(8, 0, 24, 8)
		preview := image.Rect(0, 0, 24, 8)
		render := func() []byte {
			screen.Clear()
			v.drawTileCanvas(screen, l)
			v.drawSheetPreview(screen, preview)
			data := make([]byte, preview.Dx()*preview.Dy()*4)
			screen.SubImage(preview).(*ebiten.Image).ReadPixels(data)
			return data
		}
		original := render()
		v.groupAction("frame", -1)
		if !v.confirmDialog.Open || v.sheet.pending == nil || v.confirmDialog.Message != "3 × 1 → 2 × 1 tiles · 1 tile will be removed" {
			t.Fatalf("unexpected crop prompt %q (%s)", v.confirmDialog.Message, v.status)
		}
		if !bytes.Equal(original, render()) {
			t.Fatal("pending crop shifted the displayed palettes")
		}
		v.Events = interaction.Input{Keys: []string{"Enter"}}
		if err := v.UpdateAt(-1, -1); err != nil {
			t.Fatal(err)
		}
		if v.sheet.layout.Columns != 2 || v.sheetPalette(0) != alt || v.sheetPalette(1) != v.project.Palette {
			t.Fatal("confirmed crop lost the retained palette assignments")
		}
	})
}
