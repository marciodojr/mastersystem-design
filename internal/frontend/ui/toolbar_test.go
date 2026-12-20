package ui

import (
	"image"
	"testing"
)

func TestToolbarCentersSameButtonAcrossItsOrientation(t *testing.T) {
	horizontal := Toolbar{Bounds: image.Rect(30, 50, 430, 104), Orientation: ToolbarHorizontal}
	if got, want := horizontal.Button(12), image.Rect(42, 52, 118, 102); got != want {
		t.Fatalf("horizontal button = %v, want %v", got, want)
	}

	vertical := Toolbar{Bounds: image.Rect(12, 66, 100, 400), Orientation: ToolbarVertical}
	if got, want := vertical.Button(8), image.Rect(18, 74, 94, 124); got != want {
		t.Fatalf("vertical button = %v, want %v", got, want)
	}

	first, second := ToolButtonBounds(vertical.Bounds, 0), ToolButtonBounds(vertical.Bounds, 1)
	if second.Min.Y-first.Max.Y != ToolbarButtonGap || first.Size() != horizontal.Button(0).Size() {
		t.Fatalf("rail buttons should use the same size and margin: %v, %v", first, second)
	}
}

func TestEditorToolbarUsesCommonPaddingAndButtonSize(t *testing.T) {
	toolbar, body := LayoutEditorToolbar(image.Pt(780, 540))
	left, right, grid := toolbar.Left(0), toolbar.Right(0), toolbar.GridButton()
	wantSize := image.Pt(ToolbarButtonWidth, ToolbarButtonHeight)
	if left.Size() != wantSize || right.Size() != wantSize || grid.Size() != wantSize ||
		body.Min.Y != toolbar.Bounds.Max.Y || left.Min.X-toolbar.Bounds.Min.X != PanelPadding ||
		toolbar.Bounds.Max.X-right.Max.X != PanelPadding || left.Min.Y != right.Min.Y {
		t.Fatalf("unexpected toolbar padding or geometry: left %v, right %v, grid %v, body %v", left, right, grid, body)
	}
}

func TestLayoutWorkspaceRegionsKeepsCenterAndOptionalRegionsWithinBounds(t *testing.T) {
	bounds := image.Rect(20, 30, 820, 630)
	for _, widths := range [][2]int{{0, 0}, {ToolRailWidth, InspectorWidth(800)}} {
		regions := LayoutWorkspaceRegions(bounds, widths[0], widths[1], 120, WorkspacePanelGap)
		if !regions.Center.In(bounds) || !regions.Bottom.In(bounds) || regions.Bottom.Min.Y < regions.Center.Min.Y || regions.Bottom.Dx() != bounds.Dx() {
			t.Fatalf("invalid workspace regions for side widths %v: %+v", widths, regions)
		}
		if widths[0] == 0 && !regions.Left.Empty() || widths[1] == 0 && !regions.Right.Empty() {
			t.Fatalf("optional regions should collapse when omitted: %+v", regions)
		}
	}
}

func TestLayoutStackAndGridStayInsideBoundsWhenResized(t *testing.T) {
	for _, bounds := range []image.Rectangle{image.Rect(20, 30, 820, 630), image.Rect(20, 30, 52, 46)} {
		stack := LayoutStack(bounds, Horizontal, 12, []RegionSize{
			{Fixed: 180, Minimum: 120},
			{Flexible: true, Minimum: 240},
			{Fixed: 220, Minimum: 160},
		})
		for i, region := range stack {
			if !region.In(bounds) {
				t.Fatalf("stack region %d escaped %v: %v", i, bounds, region)
			}
			if i > 0 && stack[i-1].Max.X > region.Min.X {
				t.Fatalf("stack regions overlap: %v and %v", stack[i-1], region)
			}
		}
		grid := LayoutGrid(bounds, 3, 2, 8)
		for i, cell := range grid {
			if !cell.In(bounds) {
				t.Fatalf("grid cell %d escaped %v: %v", i, bounds, cell)
			}
		}
		first, second := LayoutSplit(bounds, Vertical, 96, 60, 80, 10)
		if !first.In(bounds) || !second.In(bounds) || first.Max.Y > second.Min.Y {
			t.Fatalf("split panes exceed or overlap %v: %v, %v", bounds, first, second)
		}
	}
}

func TestCompactToolbarRows(t *testing.T) {
	bar := CompactToolbar{Format: IconOnly, Gap: 4, Separator: 10}
	width := 2*PanelPadding + 4*IconOnlyButtonSize + 3*bar.Gap + bar.Separator
	for _, w := range []int{width, width - 1} {
		var buttons []image.Rectangle
		extra := bar.Rows(w, 4, func(i int) bool { return i == 2 }, func(i int, r image.Rectangle, sep bool) {
			if sep != (w == width && i == 2) {
				t.Fatal("unexpected separator", i)
			}
			buttons = append(buttons, r)
		})
		if len(buttons) != 4 || (extra > 0) != (w < width) || buttons[2].Min.Y-buttons[0].Min.Y != extra || buttons[3].Min.Y != buttons[2].Min.Y {
			t.Fatal(w, buttons, extra)
		}
	}
}

func TestToolbarButtonFormats(t *testing.T) {
	toolbar, _ := LayoutEditorToolbar(image.Pt(980, 716))
	for _, tt := range []struct {
		format ButtonFormat
		size   image.Point
	}{
		{IconName, image.Pt(ButtonWidth, ButtonHeight)},
		{IconOnly, image.Pt(IconOnlyButtonSize, IconOnlyButtonSize)},
	} {
		bar := CompactToolbar{Format: tt.format, Gap: ButtonMargin}
		var first image.Rectangle
		bar.Rows(toolbar.Bounds.Dx(), 4, func(int) bool { return false }, func(i int, b image.Rectangle, _ bool) {
			if b.Size() != tt.size || b.Min.Y != (EditorToolbarHeight-tt.size.Y)/2 {
				t.Fatalf("unexpected button %v for format %v", b, tt.format)
			}
			if i > 0 && b.Min.X-first.Max.X != ButtonMargin {
				t.Fatal("wrong tool spacing")
			}
			first = b
		})
	}
}
