package ui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

func TestWrappedConfirmation(t *testing.T) {
	source, err := DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	face := &text.GoTextFace{Source: source, Size: BodyFontSize}
	var dialog ConfirmDialog
	for _, name := range []string{"elm", "Default Tile Set", strings.Repeat("Oak ", 24), strings.Repeat("W", 96)} {
		prompt := DialogPrompt{Message: "Remove \"" + name + "\" (32 × 24 tiles)? Numeric ROM references may change."}
		for _, action := range []DialogAction{DialogCancel, DialogConfirm} {
			dialog.ShowWrapped(prompt, source, image.Pt(1160, 820))
			for _, size := range []image.Point{{1160, 820}, {848, 620}, {500, 620}} {
				dialog.Update(interaction.Input{}, size, image.Point{}, false)
				d := dialog.Dialog
				if strings.Join(dialog.lines, "") != prompt.Message || len(dialog.lines)*confirmLineHeight > d.Body.Dy() || !d.Bounds.In(image.Rectangle{Max: size}) || d.Body.Overlaps(d.Confirm) || d.Body.Overlaps(d.Cancel) {
					t.Fatalf("invalid layout for %q at %v: %+v", name, size, d)
				}
				for _, line := range dialog.lines {
					if width, _ := text.Measure(line, face, 0); width > float64(d.Body.Dx()) {
						t.Fatalf("%q exceeds %v", line, d.Body)
					}
				}
				if name == "elm" && size.X >= 848 && d != LayoutDialog(size, 560, 68) {
					t.Fatal("short prompt moved actions")
				}
			}
			button := dialog.Dialog.Cancel
			if action == DialogConfirm {
				button = dialog.Dialog.Confirm
			}
			if got := dialog.Update(interaction.Input{}, image.Pt(500, 620), button.Min, true); got != action {
				t.Fatalf("got %v, want %v", got, action)
			}
		}
	}
	dialog.Request("Other", "Short", "Apply")
	dialog.Update(interaction.Input{}, image.Pt(848, 620), image.Point{}, false)
	if dialog.lines != nil || dialog.Dialog != LayoutDialog(image.Pt(848, 620), 560, 68) {
		t.Fatal("previous wrapping leaked to another prompt")
	}
}
