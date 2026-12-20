package ui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestLongHintFitsWindow(t *testing.T) {
	source, err := DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	face := &text.GoTextFace{Source: source, Size: ButtonFontSize}
	for _, width := range []int{848, 1160} {
		window := image.Rect(0, 0, width, 620)
		limit := width - 2*ButtonPadding
		for _, prefix := range []string{strings.Repeat("W", 96), strings.Repeat("traveller walking south ", 4)} {
			label := prefix + " 1 → " + prefix + " 6"
			lines, w := hintLines(face, label, limit)
			natural, _ := text.Measure(label, face, 0)
			if (len(lines) > 1) != (natural > float64(limit)) || strings.Join(lines, "") != label {
				t.Fatalf("unexpected wrapping: %q", lines)
			}
			for _, line := range lines {
				if measured, _ := text.Measure(line, face, 0); measured > float64(limit) || w > limit {
					t.Fatalf("line %.1f exceeds %d: %q", measured, limit, line)
				}
			}
			point := image.Pt(width/2, window.Max.Y-5)
			bounds := hintBounds(window, point, w+2*ButtonPadding, PanelButtonHeight+(len(lines)-1)*buttonLineHeight, EditorToolbar{})
			if !bounds.In(window) || point.In(bounds) {
				t.Fatal(bounds)
			}
		}
	}
}
