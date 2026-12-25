package shell

import (
	"image"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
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

func TestFolderPaste(t *testing.T) {
	font, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	w := State{Face: &text.GoTextFace{Source: font, Size: ui.BodyFontSize}, Folder: "/A", Dialog: FolderDialog}
	w.FolderField.SelectAll(w.Folder)
	paste := func(value string) {
		t.Helper()
		w.Events = interaction.Input{Keys: []string{"V"}, Primary: true, Text: []rune(value)}
		if err := w.UpdateDialog(image.Point{}, false); err != nil {
			t.Fatal(err)
		}
	}
	paste("/B\n/C")
	if first, last := w.FolderField.Selection(); first != 0 || last != 2 || w.Folder != "/A" || w.FolderError == "" {
		t.Fatal("multiple paths should leave selection intact for correction")
	}
	paste("/Gémas do jogo\r\n")
	if w.Folder != "/Gémas do jogo" || w.FolderError != "" || w.Dialog != FolderDialog {
		t.Fatal("paste must replace the selection without opening the project", w.Folder, w.FolderError)
	}
	w.FolderField.Blur()
	paste("/D")
	if w.Folder != "/Gémas do jogo" {
		t.Fatal("unfocused path accepted a paste")
	}
}
