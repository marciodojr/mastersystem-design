package main

import (
	"os"
	"strings"
	"testing"
)

func TestCanvasComponent(t *testing.T) {
	const config = `version: 1
id: editor_canvas
type: canvas
padding: panel_padding
header_height: canvas_header_height
status_height: canvas_status_height
scrollbars: true
scrollbar_thickness: canvas_scrollbar_thickness
scrollbar_gutter: {right: 12, bottom: 16}
`
	disabled, err := generateCanvas([]byte(strings.Replace(config, "scrollbars: true", "scrollbars: false", 1)))
	if err != nil || !strings.Contains(string(disabled), "Scrollbars: false") {
		t.Fatalf("disabled canvas: %s %v", disabled, err)
	}
	for _, variant := range []struct{ from, to string }{
		{"id: editor_canvas", "id: unknown"},
		{"padding: panel_padding", "padding: bad_dimension"},
		{"scrollbar_thickness: canvas_scrollbar_thickness", "scrollbar_thickness: unknown"},
		{"right: 12", "right: -1"},
		{"bottom: 16", "bottom: 129"},
		{"scrollbars:", "unsupported:"},
	} {
		input := strings.Replace(config, variant.from, variant.to, 1)
		if _, err := generateCanvas([]byte(input)); err == nil {
			t.Errorf("accepted %s", variant.to)
		}
	}
}

func TestEditorsReferenceSharedCanvas(t *testing.T) {
	for _, tc := range []struct {
		path, content string
		generate      func([]byte) ([]byte, error)
	}{
		{"../smsengine/gui/editor/maps/ui/workspaces/map.yaml", "map_canvas", generateWorkspace},
		{"../smsengine/gui/editor/tiles/ui/modes.yaml", "tile_canvas", generateTileModes},
	} {
		data, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		source, err := tc.generate(data)
		if err != nil || !strings.Contains(string(source), "Canvas: ui.EditorCanvas") {
			t.Fatalf("%s missing shared canvas: %v", tc.path, err)
		}
		if !strings.Contains(string(data), "content: "+tc.content) {
			t.Fatalf("missing canvas content %s", tc.content)
		}
		if _, err := tc.generate([]byte(strings.Replace(string(data), "component: editor_canvas", "component: missing", 1))); err == nil {
			t.Errorf("%s accepted unknown component", tc.path)
		}
	}
}
