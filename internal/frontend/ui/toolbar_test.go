package ui

import (
	"image"
	"testing"
)

func TestToolbarCentersSameButtonAcrossItsOrientation(t *testing.T) {
	horizontal := Toolbar{Bounds: image.Rect(30, 50, 430, 104), Orientation: ToolbarHorizontal}
	if got, want := horizontal.Button(12), image.Rect(42, 52, 107, 102); got != want {
		t.Fatalf("horizontal button = %v, want %v", got, want)
	}

	vertical := Toolbar{Bounds: image.Rect(12, 66, 100, 400), Orientation: ToolbarVertical}
	if got, want := vertical.Button(8), image.Rect(23, 74, 88, 124); got != want {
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
