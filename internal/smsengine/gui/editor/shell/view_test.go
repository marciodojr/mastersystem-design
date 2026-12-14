package shell

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestEmulatorToolbarLaysOutSeparatorsAndFlexibleSpacers(t *testing.T) {
	config := toolbarConfig{
		Alignment: "center", Spacing: 4, Padding: 10, ButtonWidth: 50, ButtonHeight: 30,
		Items: []ToolbarItem{
			{ID: "first", Type: "button"},
			{ID: "divider", Type: "separator", Width: 2},
			{ID: "flex", Type: "spacer", MinWidth: 8},
			{ID: "second", Type: "button"},
			{ID: "third", Type: "button"},
		},
	}
	bounds := EmulatorToolbarLayout(config, ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: image.Rect(0, 0, 400, 70)}}).items
	if bounds[0] != image.Rect(118, 20, 168, 50) || bounds[1] != image.Rect(172, 25, 174, 45) ||
		bounds[2] != image.Rect(178, 0, 282, 70) || bounds[3] != image.Rect(286, 20, 336, 50) ||
		bounds[4] != image.Rect(340, 20, 390, 50) || emulatorToolbarButtonCount(config) != 3 {
		t.Fatalf("toolbar items did not preserve order and flexible allocation: %v", bounds)
	}
}

func TestEmulatorToolbarUsesConfiguredAlignmentAndDimensions(t *testing.T) {
	toolbar := ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: image.Rect(40, 100, 840, 170)}}
	toolbar.Format = ui.IconOnly
	centered := EmulatorToolbarLayout(EmulatorToolbar, toolbar)
	for i, b := range append(centered.History[:], centered.items...) {
		if b != toolbar.CenteredButton(i, 6) {
			t.Fatalf("button %d = %v, want %v", i, b, toolbar.CenteredButton(i, 6))
		}
	}
	config := EmulatorToolbar
	config.Alignment = "start"
	started := EmulatorToolbarLayout(config, toolbar).History
	if started[0].Min.X != toolbar.Bounds.Min.X+config.Padding || started[0].Size() != image.Pt(config.ButtonWidth, config.ButtonHeight) {
		t.Fatalf("start-aligned toolbar ignored configured padding or dimensions: %v", started[0])
	}
	config.Alignment = "end"
	ended := EmulatorToolbarLayout(config, toolbar).items
	if ended[len(ended)-1].Max.X != toolbar.Bounds.Max.X-config.Padding {
		t.Fatalf("end-aligned toolbar ignored configured padding: %v", ended[len(ended)-1])
	}
}
