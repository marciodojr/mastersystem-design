package gallery

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestGalleryPanelInstancesKeepIndependentCollapseAndResizeState(t *testing.T) {
	var g gallery
	bounds := galleryPanelBounds(image.Rect(12, 500, 768, 590))
	options := galleryPanelOptions()
	g.panels[0] = ui.NewPanelState(true, 280)
	g.panels[1] = ui.NewPanelState(true, 300)
	firstHeader := g.panels[0].Layout(bounds[0], options).Header
	if !g.panels[0].Update(bounds[0], options, firstHeader.Min.Add(image.Pt(40, 12)), true, true, 0) {
		t.Fatal("first panel header did not capture collapse input")
	}
	if !g.panels[0].Collapsed || g.panels[1].Collapsed {
		t.Fatalf("panel instances shared collapse state: %+v", g.panels)
	}
	secondHandle := g.panels[1].Layout(bounds[1], options).Resize
	if !g.panels[1].Update(bounds[1], options, secondHandle.Min.Add(image.Pt(1, 40)), true, true, 0) {
		t.Fatal("second panel resize handle did not capture input")
	}
	g.panels[1].Update(bounds[1], options, image.Pt(secondHandle.Min.X-20, 40), false, true, 0)
	if g.panels[0].Width == g.panels[1].Width || g.panels[0].Collapsed != true || g.panels[1].Collapsed {
		t.Fatalf("panel instances did not retain independent resize and collapse state: %+v", g.panels)
	}
}
