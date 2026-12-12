package ui

import (
	"image"
	"testing"
)

func TestCanvasPanelGeometry(t *testing.T) {
	bounds := image.Rect(112, 82, 756, 604)
	definition := EditorCanvas.WithScrollbars(true)
	plain := definition.WithScrollbars(false).Layout(bounds)
	gutter := image.Pt(12, 16)
	definition.ScrollbarGutter = gutter
	scroll := definition.Layout(bounds)
	if !definition.Scrollbars {
		t.Fatal("instance override changed the shared definition")
	}
	content := plain.Content(image.Pt(1000, 1000), image.Pt(18, 32))
	if !content.Bars[0].Track.Empty() || !content.Bars[1].Track.Empty() || content.Offset != image.Pt(18, 32) {
		t.Fatal("disabled bars must leave panning available")
	}
	if plain.Viewport.Min != scroll.Viewport.Min || plain.Viewport.Max.Sub(scroll.Viewport.Max) != gutter || plain.Header != scroll.Header || plain.Status != scroll.Status {
		t.Fatal("scrollbars should reserve space only inside the viewport")
	}
	for _, panel := range []CanvasPanel{plain, scroll, definition.Layout(image.Rect(10, 10, 66, 80))} {
		if !panel.Viewport.In(panel.Bounds) || !panel.Header.In(panel.Bounds) || !panel.Status.In(panel.Bounds) || panel.Header.Overlaps(panel.Viewport) || panel.Status.Overlaps(panel.Viewport) || panel.Header.Overlaps(panel.Status) {
			t.Fatalf("overlapping canvas regions: %+v", panel)
		}
	}
}

func TestCanvasScrollbarsUseConfiguredGutters(t *testing.T) {
	bounds := image.Rect(12, 26, 540, 440)
	for _, gutter := range []image.Point{{12, 16}, {6, 8}, {0, 0}} {
		definition := EditorCanvas.WithScrollbars(true)
		definition.ScrollbarGutter = gutter
		panel := definition.Layout(bounds)
		for _, excess := range []image.Point{{-50, -50}, {100, 0}, {0, 120}, {100, 120}} {
			content := panel.Content(panel.Viewport.Size().Add(excess), image.Pt(400, 400))
			if content.Offset != image.Pt(max(0, excess.X), max(0, excess.Y)) {
				t.Fatal("unclamped scroll", content)
			}
			for axis, bar := range content.Bars {
				want := []bool{excess.X > 0 && gutter.Y > 0, excess.Y > 0 && gutter.X > 0}[axis]
				if want == bar.Thumb.Empty() || bar.Track.Overlaps(panel.Viewport) || bar.Track.Overlaps(panel.Status) || !bar.Track.In(panel.Bounds) {
					t.Fatalf("gutter %v excess %v axis %d: %+v", gutter, excess, axis, bar)
				}
			}
		}
	}
}
