package ui

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestFitStatusMessage(t *testing.T) {
	source, err := DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	face := &text.GoTextFace{Source: source, Size: CompactFontSize}
	short := "Success · Project saved · /home/João/Gems/smsengine.json"
	if got := fitStatusMessage(face, short, 600); got != short {
		t.Fatal(got)
	}
	long := "Success · Project saved · /home/" + strings.Repeat("São Paulo/", 20) + "Gems/smsengine.json"
	for _, width := range []int{0, 10, 480, 800} {
		got := fitStatusMessage(face, long, width)
		size, _ := text.Measure(got, face, 0)
		if size > float64(width) || !utf8.ValidString(got) {
			t.Fatal(width, got)
		}
		if width >= 480 && (!strings.HasPrefix(got, "Success · Project saved") || !strings.Contains(got, "...") || !strings.HasSuffix(got, "Gems/smsengine.json")) {
			t.Fatal(got)
		}
	}
}
