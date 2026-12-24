package tiles

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetTabs(t *testing.T) {
	p := tile.NewProject()
	for _, name := range []string{"Oak", "Elm", "Ash", "Pine"} {
		if err := p.CreateSet(name); err != nil {
			t.Fatal(err)
		}
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.Layout(848, 620)
	l := v.layout()
	if !l.tabs.Empty() {
		t.Fatal("single sheet consumed canvas space")
	}
	input := func(pt image.Point, in interaction.Input) {
		t.Helper()
		v.Events = in
		if err := v.UpdateAt(pt.X, pt.Y); err != nil {
			t.Fatal(err)
		}
		v.Events = interaction.Input{}
		v.UpdateAt(-1, -1)
	}
	card := l.browser.Min.Add(image.Pt(245, 64))
	v.zoomStep = 7
	v.pixelOffset = image.Pt(25, 31)
	input(card, interaction.Input{Primary: true, WheelY: 1})
	if v.browser.sheets.zoom != 1 || v.zoomStep != 7 {
		t.Fatal("wheel zoom leaked")
	}
	input(card, interaction.Input{Keys: []string{"NumpadSubtract"}})
	if v.browser.sheets.zoom != 0 || v.zoomStep != 7 {
		t.Fatal("keyboard zoom leaked")
	}
	click := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
	input(card, click)
	input(card, click)
	bar := v.layout().tabs
	if bar.Empty() || len(v.tabs.ids) != 2 || v.ActiveSheet() != 2 || v.EditRevision() != 0 {
		t.Fatal("opening duplicate tab", v.tabs.ids)
	}
	v.zoomStep = 5
	before := v.CaptureHistory()
	v.startStroke(image.Pt(0, 0), false)
	v.gesture.Release()
	after := v.CaptureHistory()
	if !v.tabDirty(2) || v.tabDirty(1) {
		t.Fatal("wrong dirty tab")
	}
	input(bar.Min.Add(image.Pt(34, 12)), click)
	if v.ActiveSheet() != 1 || v.zoomStep != 7 || v.pixelOffset != image.Pt(25, 31) {
		t.Fatal("lost first camera")
	}
	input(bar.Min.Add(image.Pt(182, 12)), click)
	if v.zoomStep != 5 {
		t.Fatal("lost second zoom")
	}
	input(bar.Min.Add(image.Pt(280, 12)), click)
	if !v.layout().tabs.Empty() || v.ActiveSheet() != 1 || !v.tabDirty(2) {
		t.Fatal("close discarded edits or left tab bar")
	}
	input(card, click)
	if v.sheet.pixels[0][0] != 1 {
		t.Fatal("reopen lost paint")
	}
	v.RestoreHistory(before)
	if v.tabDirty(2) {
		t.Fatal("undo to baseline")
	}
	v.RestoreHistory(after)
	v.MarkSaved()
	if v.tabDirty(2) {
		t.Fatal("save")
	}
	v.RestoreHistory(before)
	if !v.tabDirty(2) {
		t.Fatal("undo away from save")
	}
	v.RestoreHistory(after)
	if v.tabDirty(2) {
		t.Fatal("redo to save")
	}
	for _, id := range []tile.SetID{3, 4, 5} {
		v.chooseSet(id)
	}
	input(image.Point{}, interaction.Input{})
	if v.tabs.strip.First == 0 {
		t.Fatal("overflow hid newly opened tab")
	}
	input(bar.Min.Add(image.Pt(20, 10)), interaction.Input{WheelY: 1})
	if v.tabs.strip.First != 2 {
		t.Fatal("tab scroll", v.tabs.strip.First)
	}
}
