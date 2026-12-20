package main

import (
	"strings"
	"testing"
)

func TestTileModesValidateRegisteredModeAndIcon(t *testing.T) {
	const config = `version: 1
id: tile_editor_modes
default_mode: generator
modes:
  - {id: library, label: Library, icon: library, canvas: {component: editor_canvas, content: tileset_preview}, inspector: tileset_library}
  - {id: generator, label: Generate, icon: generator, canvas: {component: editor_canvas, content: generator_canvas}, inspector: generation_controls, bottom: {component: candidate_browser, height: 102}}
  - {id: editor, label: Editor, icon: editor, canvas: {component: editor_canvas, content: tile_canvas, scrollbars: false}, inspector: tile_palette}
`
	generated, err := generateTileModes([]byte(config))
	if err != nil {
		t.Fatal(err)
	}
	source := string(generated)
	library := strings.Index(source, "Mode: tileModeLibrary")
	generator := strings.Index(source, "Mode: tileModeGenerator")
	if !strings.Contains(source, "generatedDefaultTileMode = tileModeGenerator") ||
		!strings.Contains(source, "Canvas: ui.EditorCanvas.WithScrollbars(false)") || library < 0 || generator < 0 || library >= generator || !strings.Contains(source, `Label: "Generate"`) {
		t.Fatalf("generated config lost the default, order, or label:\n%s", source)
	}
	for _, variant := range []struct{ old, replacement, diagnostic string }{
		{"default_mode: generator", "default_mode: preview", "default_mode"},
		{"id: editor,", "id: generator,", "unique ID"},
		{"icon: library", "icon: preview", "unknown icon"},
		{"content: generator_canvas", "content: tile_canvas", "requires canvas"},
		{"component: editor_canvas", "component: other", "requires canvas"},
		{"content: tileset_preview", "content: tile_canvas", "requires canvas"},
		{"scrollbars: false", "scrollbar_gutter: {}", "scrollbar_gutter"},
		{"height: 102", "height: 12", "bottom component or height"},
	} {
		input := strings.Replace(config, variant.old, variant.replacement, 1)
		if _, err := generateTileModes([]byte(input)); err == nil || !strings.Contains(err.Error(), variant.diagnostic) {
			t.Errorf("expected %q, got %v", variant.diagnostic, err)
		}
	}
}

func TestTileModeActionValidation(t *testing.T) {
	data, err := compilerInput("tile-modes")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"id: unknown, icon: Pencil", "id: erase, icon: Pencil", "id: pencil, icon: Pencil, key: E"} {
		input := strings.Replace(string(data), "id: pencil, icon: Pencil", bad, 1)
		if _, err := generateTileModes([]byte(input)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
