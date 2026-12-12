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
