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
	resetModalCursor(screen)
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
