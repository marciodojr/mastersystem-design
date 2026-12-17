package ui

import (
	"image"
	"testing"
)

func TestPanelStateKeepsIndependentVisibilityCollapseAndScroll(t *testing.T) {
	options := PanelOptions{HeaderHeight: 24, ContentExtent: 400, ViewportExtent: 160, Scrollable: true, Collapsible: true}
	bounds := image.Rect(200, 20, 700, 420)
	first := NewPanelState(true, 300)
	second := NewPanelState(true, 300)
	if !first.Update(bounds, options, image.Pt(500, 30), true, true, 0) {
		t.Fatal("header click was not captured")
	}
	if !first.Collapsed || second.Collapsed || !second.Visible {
		t.Fatalf("panel instances shared mutable state: first=%+v second=%+v", first, second)
	}
	first.Visible = false
	if regions := first.Layout(bounds, options); !regions.Header.Empty() || !regions.Body.Empty() {
		t.Fatalf("hidden panel retained visible geometry: %+v", regions)
	}
	first.Visible = true
	first.Collapsed = false
	body := first.Layout(bounds, options).Body
	if !first.Update(bounds, options, image.Pt(body.Min.X+10, body.Min.Y+10), false, false, -3) || first.Scroll != 72 {
		t.Fatalf("wheel did not scroll within panel body: %+v", first)
	}
}

func TestPanelStateResizesWithinConfiguredLimits(t *testing.T) {
	options := PanelOptions{MinimumWidth: 220, MaximumWidth: 360, HeaderHeight: 24, Resizable: true}
	bounds := image.Rect(200, 20, 700, 420)
	state := NewPanelState(true, 300)
	handle := state.Layout(bounds, options).Resize
	if !state.Update(bounds, options, image.Pt(handle.Min.X+1, 40), true, true, 0) {
		t.Fatal("resize handle did not capture pointer")
	}
	state.Update(bounds, options, image.Pt(200, 40), false, true, 0)
	if state.Width != 360 {
		t.Fatalf("resized width %d, want maximum 360", state.Width)
	}
	state.Update(bounds, options, image.Pt(900, 40), false, true, 0)
	if state.Width != 220 {
		t.Fatalf("resized width %d, want minimum 220", state.Width)
	}
}

func TestScrollbarOffsetAtHandlesNoTravel(t *testing.T) {
	bar := LayoutScrollbar(image.Rect(0, 0, 8, 24), true, 10, 20, 0)
	if got := bar.OffsetAt(image.Pt(4, 12), 0); got != 0 {
		t.Fatalf("offset with no thumb travel = %d, want 0", got)
	}
}

func TestResizeWhileAnotherPanelIsCollapsed(t *testing.T) {
	var panels [2]PanelState
	bounds := [2]image.Rectangle{image.Rect(12, 500, 380, 590), image.Rect(400, 500, 768, 590)}
	options := PanelOptions{MinimumWidth: 140, MaximumWidth: 360, HeaderHeight: PanelHeaderHeight, Resizable: true, Collapsible: true}
	panels[0] = NewPanelState(true, 280)
	panels[1] = NewPanelState(true, 300)
	firstHeader := panels[0].Layout(bounds[0], options).Header
	if !panels[0].Update(bounds[0], options, firstHeader.Min.Add(image.Pt(40, 12)), true, true, 0) {
		t.Fatal("first panel header did not capture collapse input")
	}
	if !panels[0].Collapsed || panels[1].Collapsed {
		t.Fatalf("panel instances shared collapse state: %+v", panels)
	}
	secondHandle := panels[1].Layout(bounds[1], options).Resize
	if !panels[1].Update(bounds[1], options, secondHandle.Min.Add(image.Pt(1, 40)), true, true, 0) {
		t.Fatal("second panel resize handle did not capture input")
	}
	panels[1].Update(bounds[1], options, image.Pt(secondHandle.Min.X-20, 40), false, true, 0)
	if panels[0].Width != 280 || panels[1].Width <= 300 || !panels[0].Collapsed || panels[1].Collapsed {
		t.Fatalf("panel instances did not retain independent resize and collapse state: %+v", panels)
	}
}

func TestExpansionMatchesImportArtwork(t *testing.T) {
	for _, width := range []int{262, 364} {
		bounds := image.Rect(12, -8, 12+width, -8+ExpansionHeight(84, false))
		p := LayoutExpansion(bounds)
		if p.Header.Dy() != PanelHeaderHeight || p.Body.Min.Y != p.Header.Max.Y || p.Header.Union(p.Body) != bounds ||
			p.Content.Min != p.Body.Min.Add(image.Pt(PanelButtonGap, PanelPadding)) || p.Content.Max != p.Body.Max.Sub(image.Pt(PanelButtonGap, PanelPadding)) || p.Content.Dy() != 84 {
			t.Fatalf("expansion geometry: %+v", p)
		}
		bounds.Max.Y = bounds.Min.Y + ExpansionHeight(84, true)
		closed := LayoutExpansion(bounds)
		if closed.Header != p.Header || !closed.Body.Empty() || !closed.Content.Empty() {
			t.Fatalf("closed expansion: %+v", closed)
		}
	}
}
