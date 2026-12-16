package shell

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestReplacementDestinationLabel(t *testing.T) {
	font, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	w := State{Face: &text.GoTextFace{Source: font, Size: ui.BodyFontSize}, Folder: "/projects/Gemas"}
	if label := w.destinationLabel(400); label != w.Folder {
		t.Fatal(label)
	}
	w.Folder = strings.Repeat("/coleção", 24) + "/Gemas"
	label := w.destinationLabel(240)
	width, _ := text.Measure(label, w.Face, 0)
	if !strings.HasPrefix(label, "…") || !strings.HasSuffix(label, "/Gemas") || !utf8.ValidString(label) || width > 240 {
		t.Fatalf("destination %q width %v", label, width)
	}
	w.Folder = "/A\n/B"
	if label := w.destinationLabel(400); strings.ContainsAny(label, "\r\n") {
		t.Fatal("multiline path overlaps actions")
	}
}
