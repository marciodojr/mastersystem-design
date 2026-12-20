package tiles

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestGeneratorCanvasWheel(t *testing.T) {
	e := commandView(t)
	e.selectMode(tileModeGenerator)
	p := &e.generation
	panel := ui.CanvasPanel{Viewport: image.Rect(30, 40, 158, 168)}
	p.previewZoom, p.previewOffset = 2, image.Pt(32, 32)
	e.cursor = image.Pt(94, 104)
	for _, tc := range []struct {
		shift, ctrl bool
		want        image.Point
		scale       int
	}{
		{false, false, image.Pt(32, 56), 2},
		{true, false, image.Pt(56, 56), 2},
		{false, true, image.Pt(0, 0), 1},
	} {
		e.Events = interaction.Input{WheelY: -1, Shift: tc.shift, Primary: tc.ctrl}
		e.draftInput(panel, false)
		if p.previewOffset != tc.want || p.previewZoom != tc.scale {
			t.Fatal(p.previewOffset, p.previewZoom)
		}
	}
	p.previewOffset = image.Pt(1000, 1000)
	if p.content(panel).Bounds.Max != panel.Viewport.Max {
		t.Fatal("far edge not reachable")
	}
}

func TestLibraryCanvasWheel(t *testing.T) {
	v := navigationView(t, 848, 620, 30)
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	p.publish = true
	v.refreshLocalTileSet()
	b := v.activeBrowser()
	l := v.layout()
	v.cursor = l.browser.Min.Add(image.Pt(50, 60))
	v.Events = interaction.Input{WheelY: -1}
	v.updateTileSetLibrary(l, false)
	if b.offset != 1 || b.zoom != 0 {
		t.Fatal("library dock scroll", b.offset)
	}
	v.Events = interaction.Input{WheelY: 1, Primary: true}
	v.updateTileSetLibrary(l, false)
	if b.zoom != 1 || b.offset != 1 || v.browser.sheets.zoom != 0 {
		t.Fatal("card zoom lost hovered row or changed Editor")
	}
	panel := ui.CanvasPanel{Viewport: image.Rect(30, 40, 158, 168)}
	v.cursor = image.Pt(94, 104)
	p.previewZoom, p.previewOffset = 32, image.Pt(32, 32)
	v.Events = interaction.Input{WheelY: -1}
	v.libraryCanvasInput(panel, false)
	if p.previewOffset != image.Pt(32, 56) {
		t.Fatal("preview scroll", p.previewOffset)
	}
	v.Events.Shift = true
	v.libraryCanvasInput(panel, false)
	if p.previewOffset != image.Pt(56, 56) {
		t.Fatal("horizontal scroll", p.previewOffset)
	}
	v.Events = interaction.Input{WheelY: -1, Primary: true}
	v.libraryCanvasInput(panel, false)
	if p.previewZoom != 31 || b.zoom != 1 || b.offset != 1 {
		t.Fatal("preview zoom changed dock")
	}
}
