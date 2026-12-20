package ui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestCursorLayersAndCapture(t *testing.T) {
	screen := ebiten.NewImage(200, 150)
	defer screen.Dispose()
	defer TrackCursor(image.Pt(60, 80))()
	expect := func(want ebiten.CursorShapeType) {
		t.Helper()
		if cursor.shape != want {
			t.Fatalf("cursor = %v, want %v", cursor.shape, want)
		}
	}
	theme := DefaultTheme()
	bounds := screen.Bounds()
	expect(ebiten.CursorShapeDefault)
	theme.buttonFill(screen, bounds, ButtonSelected)
	expect(ebiten.CursorShapePointer)
	theme.buttonFill(screen, bounds, ButtonDisabled)
	expect(ebiten.CursorShapeDefault)
	CursorTarget(screen, bounds, ebiten.CursorShapeText)
	clip := screen.SubImage(image.Rect(0, 0, 60, 100)).(*ebiten.Image)
	Pointer(clip, bounds)
	expect(ebiten.CursorShapeText)
	Pointer(screen, bounds)
	expect(ebiten.CursorShapePointer)
	CaptureCursor(ebiten.CursorShapeNSResize)
	Pointer(screen, bounds)
	expect(ebiten.CursorShapeNSResize)
	ResetModalCursor(screen)
	expect(ebiten.CursorShapeDefault)
	Pointer(screen, bounds)
	expect(ebiten.CursorShapePointer)
}

func TestCursorSurfaceRestoresWindowCoordinates(t *testing.T) {
	screen := ebiten.NewImage(100, 100)
	defer screen.Dispose()
	defer TrackCursor(image.Pt(35, 60))()
	restore := CursorSurface(Surface{Origin: image.Pt(20, 50), Size: screen.Bounds().Size(), Scale: .5})
	Pointer(screen, image.Rect(30, 20, 31, 21))
	if cursor.shape != ebiten.CursorShapePointer {
		t.Fatal("missed scaled control")
	}
	restore()
	CursorTarget(screen, image.Rect(35, 60, 36, 61), ebiten.CursorShapeText)
	if cursor.shape != ebiten.CursorShapeText {
		t.Fatal("window coordinates not restored")
	}
}

func TestHoverHintPaintOrder(t *testing.T) {
	screen := ebiten.NewImage(300, 200)
	defer screen.Dispose()
	defer TrackCursor(image.Pt(85, 90))()
	bounds := screen.Bounds()
	buttonHint(screen, bounds, "Tiles", false, ButtonSelected)
	if cursor.hint != "Select Tiles" {
		t.Fatal(cursor.hint)
	}
	Hint(screen, bounds, "Open Tiles editor")
	if cursor.hint != "Open Tiles editor" {
		t.Fatal(cursor.hint)
	}
	Hint(screen.SubImage(image.Rect(0, 0, 85, 200)).(*ebiten.Image), bounds, "clipped")
	if cursor.hint != "Open Tiles editor" {
		t.Fatal("clipped target replaced the current hint")
	}
	restore := CursorSurface(Surface{Origin: image.Pt(80, 80), Size: bounds.Size(), Scale: .5})
	buttonHint(screen, image.Rect(10, 20, 11, 21), "Undo", true, ButtonDisabled)
	if cursor.hint != "Undo" || !cursor.disabled {
		t.Fatal("missing disabled icon hint")
	}
	restore()
	ResetModalCursor(screen)
	if cursor.hint != "" || cursor.disabled {
		t.Fatal("hint leaked into dialog")
	}
	Pointer(screen, bounds)
	Hint(screen, bounds, "Close the dialog")
	CaptureCursor(ebiten.CursorShapePointer)
	Hint(screen, bounds, "behind drag")
	if cursor.hint != "Close the dialog" {
		t.Fatal("drag accepted a new hover target")
	}
}

func TestHintPlacement(t *testing.T) {
	window := image.Rect(0, 0, 848, 620)
	for _, point := range []image.Point{{0, 0}, {847, 0}, {847, 619}, {0, 619}, {430, 300}} {
		for _, width := range []int{100, 1200} {
			r := hintBounds(window, point, width, PanelButtonHeight, EditorToolbar{})
			if !r.In(window) || point.In(r) || r.Empty() {
				t.Fatalf("hint %v at %v", r, point)
			}
		}
	}
	bar := EditorToolbar{Toolbar: Toolbar{Bounds: image.Rect(0, 70, 848, 140)}}
	if r := hintBounds(window, image.Pt(15, 100), 200, PanelButtonHeight, bar); r.Min != image.Pt(0, 140) {
		t.Fatal(r)
	}
	bar.Bounds = image.Rect(0, 70, 70, 620)
	bar.Orientation = ToolbarVertical
	if r := hintBounds(window, image.Pt(30, 600), 200, PanelButtonHeight, bar); r.Min.X != 70 || !r.In(window) {
		t.Fatal(r)
	}
}

func TestFieldErrorHintClearsPanel(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		screen := ebiten.NewImage(size.X, size.Y)
		dialog := LayoutDialog(size, 560, 68)
		field := dialog.Body
		field.Max.Y = field.Min.Y + 36
		for _, point := range []image.Point{field.Min, field.Max.Sub(image.Pt(1, 1))} {
			finish := TrackCursor(point)
			Hint(screen, field, "Edit field")
			PlaceHintAbove(screen, field, dialog.Bounds)
			if cursor.hint != "Edit field" || point.Y-cursor.hintAbove != dialog.Bounds.Min.Y-8 {
				t.Fatal("field hint overlaps dialog", point)
			}
			Hint(screen, field, "Other control")
			if cursor.hintAbove != 0 {
				t.Fatal("placement leaked to another hint")
			}
			finish()
		}
		screen.Dispose()
	}
}
